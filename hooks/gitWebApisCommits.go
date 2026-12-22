package hooks

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"github.com/ganigeorgiev/go-git/v6"
	"github.com/ganigeorgiev/go-git/v6/plumbing"
	"github.com/spf13/cast"
)

var commitHashRegex = regexp.MustCompile(`^[0-9a-fA-F]{5,40}$`)

func safeRevision(hashOrRef string) (plumbing.Revision, error) {
	if hashOrRef == "" || strings.EqualFold("HEAD", hashOrRef) {
		return plumbing.Revision("HEAD"), nil
	}

	if strings.HasPrefix(hashOrRef, "refs/heads/") || strings.HasPrefix(hashOrRef, "refs/tags/") {
		ref := plumbing.ReferenceName(hashOrRef)
		if err := ref.Validate(); err != nil {
			return "", err
		}

		if !ref.IsSafe() {
			return "", errors.New("named ref is unsafe")
		}

		return plumbing.Revision(ref.String()), nil
	}

	length := len(hashOrRef)
	if length > 40 || !commitHashRegex.MatchString(hashOrRef) {
		return "", errors.New("invalid commit hash")
	}

	return plumbing.Revision(hashOrRef), nil
}

type CommitData struct {
	Hash    string `json:"hash"`
	Date    string `json:"date"`
	Message string `json:"message"`
	Author  string `json:"author"`
	IsRoot  bool   `json:"isRoot"`
}

func handleCommitsList(e *core.RequestEvent) error {
	rev, err := safeRevision(e.Request.URL.Query().Get("rev"))
	if err != nil {
		return e.BadRequestError("Invalid or missing commit hash or reference", err)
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

	// Resolve the branch name, tag, or revision string to a commit hash
	revHash, err := gitRepo.ResolveRevision(rev)
	if err != nil {
		// probably an empty repo
		if rev.String() == plumbing.HEAD.String() && errors.Is(err, plumbing.ErrReferenceNotFound) {
			return e.JSON(http.StatusOK, []CommitData{})
		}

		return e.BadRequestError("Failed to resolve revision", err)
	}

	logOptions := &git.LogOptions{From: *revHash}

	var skipCursorLog bool
	cursor := e.Request.URL.Query().Get("cursor")
	if cursor != "" && commitHashRegex.MatchString(cursor) {
		cursorHash := plumbing.NewHash(cursor)

		cursorCommit, err := gitRepo.CommitObject(cursorHash)
		if err != nil {
			return e.InternalServerError("Failed to resolve cursor commit object", err)
		}

		refCommit, err := gitRepo.CommitObject(*revHash)
		if err != nil {
			return e.InternalServerError("Failed to resolve reference commit object", err)
		}

		// validate that the cursor is ancestor of the refName
		isAncestor, err := cursorCommit.IsAncestor(refCommit)
		if err != nil || !isAncestor {
			return e.InternalServerError("Invalid cursor commit hash", err)
		}

		logOptions.From = cursorHash
		skipCursorLog = true
	}

	// extract the logs since the resolved hash reference
	logsIter, err := gitRepo.Log(logOptions)
	if err != nil {
		return e.InternalServerError("Failed to resolve git commit logs", err)
	}
	defer logsIter.Close()

	perPage := cast.ToInt(e.Request.URL.Query().Get("perPage"))
	if perPage <= 0 {
		perPage = 30
	} else if perPage > 100 {
		perPage = 100
	}

	commits := make([]CommitData, 0, perPage)
	found := 0

	for {
		if found >= perPage {
			break
		}

		gitCommit, err := logsIter.Next()
		if err != nil {
			if err != io.EOF {
				return e.InternalServerError("Failed to resolve git commit logs", err)
			}

			// mark the last fetch commit as root
			if total := len(commits); total > 0 {
				commits[total-1].IsRoot = true
			}

			break
		}

		// don't include the cursor commit itself in the list
		if skipCursorLog {
			skipCursorLog = false
			continue
		}

		date, _ := types.ParseDateTime(gitCommit.Author.When)

		commits = append(commits, CommitData{
			Hash:    gitCommit.Hash.String(),
			Date:    date.String(),
			Message: gitCommit.Message,
			Author:  gitCommit.Author.Name,
		})

		found++
	}

	return e.JSON(http.StatusOK, commits)
}

func handleCommitView(e *core.RequestEvent) error {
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

	hashParam := e.Request.PathValue("hash")
	if hashParam == "" || len(hashParam) > 40 || !commitHashRegex.MatchString(hashParam) {
		return e.NotFoundError("Invalid or missing commit hash", nil)
	}

	rev, err := safeRevision(hashParam)
	if err != nil {
		return e.NotFoundError("Invalid or missing commit hash", err)
	}

	// resolve as revision so that it can work with both short and full commit hashes
	revHash, err := gitRepo.ResolveRevision(rev)
	if err != nil {
		return e.NotFoundError("Invalid or missing revision", err)
	}

	gitCommit, err := gitRepo.CommitObject(*revHash)
	if err != nil {
		return e.NotFoundError("Failed to resolve hash commit", err)
	}

	date, _ := types.ParseDateTime(gitCommit.Author.When)
	commit := CommitData{
		Hash:    gitCommit.Hash.String(),
		Date:    date.String(),
		Message: gitCommit.Message,
		Author:  gitCommit.Author.Name,
	}

	_, err = gitCommit.Parent(0)
	if err != nil {
		commit.IsRoot = true
	}

	return e.JSON(http.StatusOK, commit)
}

func handleCommitDiff(e *core.RequestEvent) error {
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

	hashParam := e.Request.PathValue("hash")
	if hashParam == "" || len(hashParam) > 40 || !commitHashRegex.MatchString(hashParam) {
		return e.NotFoundError("Invalid or missing commit hash", nil)
	}

	// resolve as revision so that it can work with both short and full commit hashes
	rev, err := safeRevision(hashParam)
	if err != nil {
		return e.NotFoundError("Invalid or missing commit hash", err)
	}

	revHash, err := gitRepo.ResolveRevision(rev)
	if err != nil {
		return e.NotFoundError("Invalid or missing revision", err)
	}

	gitCommit, err := gitRepo.CommitObject(*revHash)
	if err != nil {
		return e.NotFoundError("Failed to resolve hash commit", err)
	}

	gitParrentCommit, err := gitCommit.Parent(0)
	if err != nil {
		return e.NotFoundError("Root commits don't have diff.", err)
	}

	e.Response.Header().Set("Content-Type", "text/x-diff")

	// resolve early as generating the diff could be slow
	if e.Request.Method == http.MethodHead {
		e.Response.WriteHeader(http.StatusOK)
		return nil
	}

	ctx, cancel := context.WithTimeout(e.Request.Context(), 150*time.Second)
	defer cancel()

	diff, err := gitParrentCommit.PatchContext(ctx, gitCommit)
	if err != nil {
		return e.InternalServerError("Failed to resolve commit diff", err)
	}

	e.Response.WriteHeader(http.StatusOK)
	return diff.Encode(e.Response)
}
