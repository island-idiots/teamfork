package hooks

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem/blob"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"github.com/gabriel-vasile/mimetype"
	"github.com/ganigeorgiev/go-git/v6"
	"github.com/ganigeorgiev/go-git/v6/plumbing"
	"github.com/ganigeorgiev/go-git/v6/plumbing/object"
	"golang.org/x/sync/singleflight"
)

// GitWebApis registers Git HTTP API routes used mostly in the web interface.
func GitWebApis(app core.App) {
	// exclude cached git archives from the backups
	app.OnBackupCreate().BindFunc(func(e *core.BackupEvent) error {
		e.Exclude = append(e.Exclude, "storage/"+GitArchivesDirName)
		return e.Next()
	})

	// auto cleanup old cached git archives
	app.Cron().Add("gitArchivesCleanup", "5 * * * *", func() {
		err := deleteOldArchives(app, 1*time.Hour)
		if err != nil {
			app.Logger().Warn("Failed to cleanup all outdated git archives", "error", err)
		}
	})

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		gitGroup := se.Router.Group("/api/git/{projectName}/{repoName}").
			Bind(requireReadRepositoriesMiddleware(false))

		gitGroup.GET("/commits", handleCommitsList)
		gitGroup.GET("/commits/{hash}", handleCommitView)
		gitGroup.GET("/commits/{hash}/diff", handleCommitDiff).Bind(requireReadRepositoriesMiddleware(true))

		gitGroup.GET("/refs", handleRefsList)
		gitGroup.GET("/tree/{dirPath...}", handleDirList)
		gitGroup.GET("/content/{contentPath...}", handleFileContent).Bind(requireReadRepositoriesMiddleware(true))
		gitGroup.GET("/archive", handleArchive).Bind(requireReadRepositoriesMiddleware(true))

		return se.Next()
	})
}

// requireReadRepositoriesMiddleware ensures the requesting auth record holds
// the readRepositories permission on the target repository's project (see
// docs/features/project-roles-rbac.md §5 - repositories/channels/releases
// are the one collection group gated by an explicit permission rather than
// plain project membership).
//
// This is a separate, hardcoded check from the repositories/channels/
// releases collections' own PocketBase rules (reconciled by
// hooks/openProjects.go) - it gates the actual file content APIs (and the
// git-clone-over-HTTP transport, hooks/gitOverHTTP.go) which don't go
// through those rules at all, so TEAMFORK_OPEN_REPOS needs its own bypass
// here too, or a flipped collection rule alone wouldn't make any content
// actually readable.
func requireReadRepositoriesMiddleware(allowFileTokenFallback bool) *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id: "requireReadRepositoriesMiddleware",
		Func: func(e *core.RequestEvent) error {
			repoName := e.Request.PathValue("repoName")
			projectName := e.Request.PathValue("projectName")

			repo, err := e.App.FindFirstRecordByFilter(
				"repositories",
				"name={:repoName} && project.name={:projectName}",
				dbx.Params{
					"repoName":    repoName,
					"projectName": projectName,
				},
			)
			if err != nil {
				return e.NotFoundError("Missing or invalid repository", err)
			}

			if teamforkOpenRepos() {
				return e.Next()
			}

			authRecord := e.Auth

			if authRecord == nil && allowFileTokenFallback {
				token := e.Request.URL.Query().Get("token")
				if token == "" {
					return e.NotFoundError("", errors.New("missing required file token"))
				}

				authRecord, err = e.App.FindAuthRecordByToken(token, core.TokenTypeFile)
				if err != nil {
					return e.NotFoundError("", fmt.Errorf("failed to find auth record with the provided file token: %w", err))
				}
			}

			if authRecord == nil {
				return e.NotFoundError("", errors.New("missing required auth"))
			}

			if authRecord.IsSuperuser() {
				return e.Next()
			}

			hasAccess, err := userHasProjectPermission(e.App, authRecord.Id, repo.GetString("project"), PermReadRepositories)
			if err != nil {
				return e.InternalServerError("Failed to check repository read permission", err)
			}
			if !hasAccess {
				return e.NotFoundError("", fmt.Errorf("the auth record %q lacks readRepositories on this project", authRecord.Id))
			}

			return e.Next()
		},
	}
}

// -------------------------------------------------------------------

const GitArchivesDirName = "@gitArchives"

var archiveCreateGroup singleflight.Group

func handleArchive(e *core.RequestEvent) error {
	rev, err := safeRevision(e.Request.URL.Query().Get("rev"))
	if err != nil {
		return e.BadRequestError("Invalid or missing revision", err)
	}

	repo, err := e.App.FindFirstRecordByFilter("repositories", "project.name={:projectName} && name={:repoName}", dbx.Params{
		"projectName": e.Request.PathValue("projectName"),
		"repoName":    e.Request.PathValue("repoName"),
	})
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}

	repoPath := filepath.Join(RepositoriesDir(e.App), repo.Id)

	gitRepo, err := git.PlainOpen(repoPath)
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}
	defer gitRepo.Close()

	hash, err := gitRepo.ResolveRevision(rev)
	if err != nil {
		return e.NotFoundError("Missing or invalid reference", err)
	}

	key := path.Join(GitArchivesDirName, repo.Id, hash.String())

	// we don't tie it to the request as the first time can take a
	// little longer and we want to keep generating a cached file even
	// if the user closes the browser in mid execution
	ctx, cancelFunc := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancelFunc()

	fsys, err := e.App.NewFilesystem()
	if err != nil {
		return e.InternalServerError("", fmt.Errorf("failed to init app filesystem: %w", err))
	}
	defer fsys.Close()

	fsys.SetContext(ctx)

	downloadName := repo.GetString("name") + "_" + hash.String() + ".zip"

	// check if the archive was already generated
	_, err = fsys.Attributes(key)
	if err != nil {
		if !errors.Is(err, filesystem.ErrNotFound) {
			return e.InternalServerError("", fmt.Errorf("failed to retrieve archive file attributes: %w", err))
		}

		// generate a zip and cache it into the configured app filesystem
		_, err, _ = archiveCreateGroup.Do(key, func() (any, error) {
			archiveOpts := &git.ArchiveOptions{
				Format:  "zip",
				Treeish: hash.String(),
			}

			reader, err := gitRepo.Archive(archiveOpts)
			if err != nil {
				return "", fmt.Errorf("failed to create git archive: %w", err)
			}
			defer reader.Close()

			writeOpts := &blob.WriterOptions{
				ContentType: "application/zip",
				Metadata: map[string]string{
					filesystem.MetadataOriginalName: downloadName,
				},
			}

			w, err := fsys.NewWriter(key, writeOpts)
			if err != nil {
				return "", fmt.Errorf("failed to init filesystem writer: %w", err)
			}

			_, err = w.ReadFrom(reader)
			if err != nil {
				_ = w.Close()
				return nil, fmt.Errorf("failed to cache git archive %q: %w", key, err)
			}

			return w.Close(), nil
		})
		if err != nil {
			return e.InternalServerError("", err)
		}
	}

	return fsys.Serve(e.Response, e.Request, key, downloadName)
}

func deleteOldArchives(app core.App, olderThan time.Duration) error {
	fsys, err := app.NewFilesystem()
	if err != nil {
		return err
	}
	defer fsys.Close()

	objs, err := fsys.List(GitArchivesDirName)
	if err != nil {
		return err
	}

	now := time.Now()

	var errs []error

	for _, obj := range objs {
		if now.Sub(obj.ModTime) >= olderThan {
			// it is technically racy with the archive download handler
			// but it is accepted risk as the worst that could happen
			// is to get a one time file error
			err := fsys.Delete(obj.Key)
			if err != nil {
				errs = append(errs, fmt.Errorf("failed to auto delete archive %q: %w", obj.Key, err))
			}
		}
	}

	return errors.Join(errs...)
}

// -------------------------------------------------------------------

const (
	refTypeBranch = "branch"
	refTypeTag    = "tag"
)

type RepoTreeEntry struct {
	Path     string           `json:"path"`
	IsDir    bool             `json:"isDir"`
	Children []*RepoTreeEntry `json:"children,omitempty"`
}

func sortRepoFilesFunc(a, b *RepoTreeEntry) int {
	if a.IsDir && !b.IsDir {
		return -1
	}

	if !a.IsDir && b.IsDir {
		return 1
	}

	return cmp.Compare(a.Path, b.Path)
}

func childrenFromObjectTree(tree *object.Tree, parentPath string) []*RepoTreeEntry {
	files := make([]*RepoTreeEntry, len(tree.Entries))

	for i, entry := range tree.Entries {
		file := &RepoTreeEntry{
			IsDir: !entry.Mode.IsFile(),
		}

		if parentPath != "" {
			file.Path = path.Join(parentPath, entry.Name)
		} else {
			file.Path = entry.Name
		}

		files[i] = file
	}

	slices.SortFunc(files, sortRepoFilesFunc)

	return files
}

// mimetypeOfObjectFile returns the MIME type of the file object.
//
// Note that the result is always a valid mimetype string.
// If the detection fail, it returns "application/octet-stream".
func mimetypeOfObjectFile(file *object.File) string {
	reader, err := file.Reader()
	if err != nil {
		return "application/octet-stream"
	}
	defer reader.Close()

	mt, _ := mimetype.DetectReader(reader)

	return mt.String()
}

func handleDirList(e *core.RequestEvent) error {
	rev, err := safeRevision(e.Request.URL.Query().Get("rev"))
	if err != nil {
		return e.BadRequestError("Invalid or missing revision", err)
	}

	project, err := e.App.FindFirstRecordByData("projects", "name", e.Request.PathValue("projectName"))
	if err != nil {
		return e.NotFoundError("Missing or invalid project context", err)
	}

	repo, err := e.App.FindFirstRecordByFilter("repositories", "project={:projectId} && name={:repoName}", dbx.Params{
		"projectId": project.Id,
		"repoName":  e.Request.PathValue("repoName"),
	})
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}

	gitRepo, err := git.PlainOpen(filepath.Join(RepositoriesDir(e.App), repo.Id))
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}
	defer gitRepo.Close()

	dirPath := strings.Trim(e.Request.PathValue("dirPath"), "/")

	isEmptyHEAD := func(err error) bool {
		return dirPath == "" && errors.Is(err, plumbing.ErrReferenceNotFound) && rev.String() == plumbing.HEAD.String()
	}

	hash, err := gitRepo.ResolveRevision(rev)
	if err != nil && isEmptyHEAD(err) {
		// try again in case of custom non-linked default branch
		_, err = getOrInitHEAD(gitRepo)
		if err == nil {
			hash, err = gitRepo.ResolveRevision(rev)
		}
	}
	if err != nil {
		if isEmptyHEAD(err) {
			return e.JSON(http.StatusOK, &RepoTreeEntry{
				Path:  "",
				IsDir: true,
			})
		}

		return e.NotFoundError("Missing or invalid reference", err)
	}

	commit, err := gitRepo.CommitObject(*hash)
	if err != nil {
		return e.NotFoundError("Missing or invalid reference commit object", err)
	}

	rootTree, err := commit.Tree()
	if err != nil {
		return e.InternalServerError("Failed to resolve commit reference", err)
	}

	if dirPath == "" {
		children := childrenFromObjectTree(rootTree, "")

		responseTree := &RepoTreeEntry{
			Path:  dirPath,
			IsDir: true,
		}

		if len(children) > 0 {
			responseTree.Children = children
		}

		return e.JSON(http.StatusOK, responseTree)
	}

	rootEntry, err := rootTree.FindEntry(dirPath)
	if err != nil {
		return e.NotFoundError("Invalid or missing repo directory", err)
	}

	responseTree := &RepoTreeEntry{
		Path:  dirPath,
		IsDir: !rootEntry.Mode.IsFile(),
	}

	if responseTree.IsDir {
		subTree, err := rootTree.Tree(dirPath)
		if err != nil {
			return e.NotFoundError("Failed to resolve repo directory path", err)
		}

		children := childrenFromObjectTree(subTree, dirPath)
		if len(children) > 0 {
			responseTree.Children = children
		}
	}

	return e.JSON(http.StatusOK, responseTree)
}

func handleFileContent(e *core.RequestEvent) error {
	contentPath := strings.Trim(path.Clean(e.Request.PathValue("contentPath")), "/")
	if contentPath == "" {
		return e.BadRequestError("Missing required file path", nil)
	}

	rev, err := safeRevision(e.Request.URL.Query().Get("rev"))
	if err != nil {
		return e.BadRequestError("Invalid or missing revision", err)
	}

	project, err := e.App.FindFirstRecordByData("projects", "name", e.Request.PathValue("projectName"))
	if err != nil {
		return e.NotFoundError("Missing or invalid project context", err)
	}

	repo, err := e.App.FindFirstRecordByFilter("repositories", "project={:projectId} && name={:repoName}", dbx.Params{
		"projectId": project.Id,
		"repoName":  e.Request.PathValue("repoName"),
	})
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}

	gitRepo, err := git.PlainOpen(filepath.Join(RepositoriesDir(e.App), repo.Id))
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}
	defer gitRepo.Close()

	hash, err := gitRepo.ResolveRevision(rev)
	if err != nil {
		return e.NotFoundError("Missing or invalid reference", err)
	}

	commit, err := gitRepo.CommitObject(*hash)
	if err != nil {
		return e.NotFoundError("Missing or invalid reference commit object", err)
	}

	rootTree, err := commit.Tree()
	if err != nil {
		return e.InternalServerError("Failed to resolve commit reference", err)
	}

	file, err := rootTree.File(contentPath)
	if err != nil {
		return e.NotFoundError("Missing or invalid file path", err)
	}

	isBinary, err := file.IsBinary()
	if err != nil {
		return e.InternalServerError("Failed to resolve commit reference", fmt.Errorf("IsBinary failed: %w", err))
	}

	// force plain text for non-binary files (except .svg since they can be previewed)
	mimetype := "text/plain; charset=utf-8"
	if strings.HasSuffix(file.Name, ".svg") {
		mimetype = "image/svg+xml"
	} else if isBinary {
		mimetype = mimetypeOfObjectFile(file)
	}

	reader, err := file.Reader()
	if err != nil {
		return err
	}
	defer reader.Close()

	header := e.Response.Header()
	header.Del("X-Frame-Options")
	header.Set("Content-Security-Policy", "default-src 'none'; media-src 'self'; style-src 'unsafe-inline'; sandbox")
	header.Set("Content-Length", strconv.FormatInt(file.Size, 10))
	header.Set("Content-Type", mimetype)

	rs, ok := reader.(io.ReadSeeker)
	if ok {
		// note: for modtime we are using the commit date and not the actual file's one because it is less expensive
		http.ServeContent(e.Response, e.Request, file.Name, commit.Author.When, rs)
		return nil
	}

	e.Response.WriteHeader(http.StatusOK)

	if e.Request.Method == http.MethodHead {
		return nil
	}

	_, err = io.Copy(e.Response, reader)
	return err
}

type RepoRef struct {
	Name   string `json:"name"`
	Hash   string `json:"hash"`
	IsHead bool   `json:"isHead"` // if it is the same as the current checkout state (aka. the same as the "default" branch)
}

func getBranches(gitRepo *git.Repository, headHash plumbing.ObjectID) ([]RepoRef, error) {
	branchesIter, err := gitRepo.Branches()
	if err != nil {
		return nil, err
	}
	defer branchesIter.Close()

	var refs []RepoRef

	branchesIter.ForEach(func(ref *plumbing.Reference) error {
		hash := ref.Hash()

		refs = append(refs, RepoRef{
			Hash:   hash.String(),
			Name:   ref.Name().String(),
			IsHead: headHash.Equal(hash),
		})

		return nil
	})

	slices.SortStableFunc(refs, func(a, b RepoRef) int {
		return cmp.Compare(a.Name, b.Name)
	})

	return refs, nil
}

func getTags(gitRepo *git.Repository, headHash plumbing.ObjectID) ([]RepoRef, error) {
	tagsIter, err := gitRepo.Tags()
	if err != nil {
		return nil, err
	}
	defer tagsIter.Close()

	var refs []RepoRef

	tagsIter.ForEach(func(ref *plumbing.Reference) error {
		hash := ref.Hash()

		refs = append(refs, RepoRef{
			Hash:   hash.String(),
			Name:   ref.Name().String(),
			IsHead: headHash.Equal(hash),
		})

		return nil
	})

	slices.SortStableFunc(refs, func(a, b RepoRef) int {
		return compareVersionsDesc(path.Base(a.Name), path.Base(b.Name))
	})

	return refs, nil
}

// Tags are sorted DESC by their version (e.g. v1.10.0, v1.0.0, v0.3.0, etc.).
// Branches are sorted ASC by name (e.g. branchA, branchB, etc.).
func handleRefsList(e *core.RequestEvent) error {
	project, err := e.App.FindFirstRecordByData("projects", "name", e.Request.PathValue("projectName"))
	if err != nil {
		return e.NotFoundError("Missing or invalid project context", err)
	}

	repo, err := e.App.FindFirstRecordByFilter("repositories", "project={:projectId} && name={:repoName}", dbx.Params{
		"projectId": project.Id,
		"repoName":  e.Request.PathValue("repoName"),
	})
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}

	gitRepo, err := git.PlainOpen(filepath.Join(RepositoriesDir(e.App), repo.Id))
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}
	defer gitRepo.Close()

	queryRefType := e.Request.URL.Query().Get("type")
	if queryRefType != "" && queryRefType != refTypeBranch && queryRefType != refTypeTag {
		return e.BadRequestError("Unsupported reference type", nil)
	}

	headRef, err := getOrInitHEAD(gitRepo)
	if err != nil {
		// probably an empty repo
		if errors.Is(err, plumbing.ErrReferenceNotFound) {
			return e.JSON(http.StatusOK, []RepoRef{})
		}

		return e.InternalServerError("Unable to resolve repo HEAD reference", err)
	}
	headHash := headRef.Hash()

	var refs []RepoRef

	if queryRefType == "" || queryRefType == refTypeBranch {
		branchRefs, err := getBranches(gitRepo, headHash)
		if err != nil {
			return e.InternalServerError("Failed to retrieve all branches for the specified repository", err)
		}

		refs = slices.Concat(refs, branchRefs)
	}

	if queryRefType == "" || queryRefType == refTypeTag {
		tagRefs, err := getTags(gitRepo, headHash)
		if err != nil {
			return e.InternalServerError("Failed to retrieve all tags for the specified repository", err)
		}

		refs = slices.Concat(refs, tagRefs)
	}

	// always serialize as array
	if refs == nil {
		refs = []RepoRef{}
	}

	return e.JSON(http.StatusOK, refs)
}

func compareVersionsDesc(a, b string) int {
	aSplit := strings.Split(strings.TrimPrefix(a, "v"), ".")
	aTotal := len(aSplit)

	bSplit := strings.Split(strings.TrimPrefix(b, "v"), ".")
	bTotal := len(bSplit)

	// order stable releases before prereleases
	if aTotal > 3 || bTotal > 3 {
		if aTotal < bTotal && strings.HasPrefix(b, a) {
			return -1
		}
		if aTotal > bTotal && strings.HasPrefix(a, b) {
			return 1
		}
	}

	maxTotal := max(aTotal, bTotal)
	for i := range maxTotal {
		var x int
		if i < aTotal {
			x, _ = strconv.Atoi(aSplit[i])
		}

		var y int
		if i < bTotal {
			y, _ = strconv.Atoi(bSplit[i])
		}

		if x < y {
			return 1
		}

		if x > y {
			return -1
		}
	}

	return 0
}

// getOrInitHEAD returns the repo HEAD refererence or if it doesn't exist yet,
// is tries to initialize it to one of the available branches.
//
// If all attempts fail, returns [plumbing.ErrReferenceNotFound].
//
// This is usually invoked as part of the refs and tree list as initilization
// fallback in case the user is using a default branch different than "main".
func getOrInitHEAD(gitRepo *git.Repository) (*plumbing.Reference, error) {
	headRef, err := gitRepo.Head()
	if err == nil {
		return headRef, nil
	}

	if !errors.Is(err, plumbing.ErrReferenceNotFound) {
		return nil, err
	}

	branches, err := getBranches(gitRepo, plumbing.ObjectID{})
	if err != nil {
		return nil, err
	}

	if len(branches) == 0 {
		return nil, plumbing.ErrReferenceNotFound
	}

	// it has only 1 branch it should be safe to assume that it is the "default"
	if len(branches) == 1 {
		return changeHead(gitRepo, plumbing.ReferenceName(branches[0].Name))
	}

	// prioritize "master" or "main"
	commonDefaults := []plumbing.ReferenceName{plumbing.Master, plumbing.Main}
	for _, b := range branches {
		name := plumbing.ReferenceName(b.Name)
		if slices.Contains(commonDefaults, name) {
			return changeHead(gitRepo, name)
		}
	}

	// pick any
	return changeHead(gitRepo, plumbing.ReferenceName(branches[0].Name))
}

func changeHead(gitRepo *git.Repository, name plumbing.ReferenceName) (*plumbing.Reference, error) {
	err := gitRepo.Storer.SetReference(plumbing.NewSymbolicReference(plumbing.HEAD, name))
	if err != nil {
		return nil, err
	}

	return gitRepo.Head()
}
