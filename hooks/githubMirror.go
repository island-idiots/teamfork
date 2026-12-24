package hooks

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	git "github.com/ganigeorgiev/go-git/v6"
	"github.com/ganigeorgiev/go-git/v6/config"
	"github.com/ganigeorgiev/go-git/v6/plumbing"
)

// syncFailureAlertThreshold is the number of consecutive content-sync
// failures after which maintainers are alerted (see
// docs/features/github-org-repo-mirroring.md §7.3). The check for equality
// (rather than >=) further down ensures this fires exactly once per
// failure streak.
const syncFailureAlertThreshold = 3

// githubInstallationStatus is the in-memory (never persisted) runtime state
// of the instance's single GitHub org connection, configured entirely via
// env vars (see hooks/githubApp.go). There is nothing in the database to
// represent "the installation" - this is just a cached result of the last
// reconciliation, refreshed by the cron job, the on-demand validate
// endpoint, or once at startup.
type githubInstallationStatus struct {
	Status           string `json:"status"` // "pending", "connected", or "error"
	AccountLogin     string `json:"accountLogin"`
	LastReconciledAt string `json:"lastReconciledAt"`
	LastError        string `json:"lastError"`
}

var (
	githubInstallationStatusMu sync.RWMutex
	cachedGithubInstallation   = githubInstallationStatus{Status: "pending"}
)

func getGithubInstallationStatus() githubInstallationStatus {
	githubInstallationStatusMu.RLock()
	defer githubInstallationStatusMu.RUnlock()
	return cachedGithubInstallation
}

func setGithubInstallationStatus(s githubInstallationStatus) {
	githubInstallationStatusMu.Lock()
	cachedGithubInstallation = s
	githubInstallationStatusMu.Unlock()
}

// GithubMirrorSync registers the cron jobs that keep repositories imported
// from the instance's single GitHub org installation up to date.
//
// Everything no-ops when the instance has no GitHub App + installation id
// configured via env vars (see hooks/githubApp.go).
func GithubMirrorSync(app core.App) {
	// populate the status cache once at startup instead of leaving it blank
	// until the first hourly reconciliation tick
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		if githubMirroringConfigured() {
			if err := reconcileInstallation(app); err != nil {
				app.Logger().Warn("Initial GitHub installation reconciliation failed", "error", err)
			}
		}

		return se.Next()
	})

	app.Cron().Add("githubMirrorContentSync", "*/5 * * * *", func() {
		if !githubMirroringConfigured() {
			return
		}

		if err := runGithubContentSync(app); err != nil {
			app.Logger().Error("GitHub mirror content sync failed", "error", err)
		}
	})

	app.Cron().Add("githubMirrorReconcile", "0 * * * *", func() {
		if !githubMirroringConfigured() {
			return
		}

		if err := reconcileInstallation(app); err != nil {
			app.Logger().Error("GitHub mirror reconciliation failed", "error", err)
		}
	})

	// on-demand equivalents of the two cron jobs above, for the "Validate
	// now" / "Sync now" UI actions described in
	// docs/features/github-org-repo-mirroring.md §7.1/§8, rather than
	// waiting for the next scheduled tick.
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		g := se.Router.Group("/api/github")

		// the underlying GitHub org connection is instance-wide, but these
		// are only ever called as part of importing into one particular
		// project (see ui/src/repositories/githubImportModal.js), so they're
		// gated by manageRepositories on that project (passed as a
		// "project" query param) rather than a global/instance-wide
		// permission - any Project Manager can import, not just Admins
		g.GET("/installation", handleGetInstallationStatus).Bind(requireManageRepositoriesMiddleware())
		g.POST("/installation/validate", handleValidateInstallation).Bind(requireManageRepositoriesMiddleware())
		g.GET("/repositories/available", handleListAvailableRepositories).Bind(requireManageRepositoriesMiddleware())

		// these are tied to an already-existing repository, so they're
		// gated per-project by manageRepositories instead (checked inside
		// the handler, since the target project is only known after
		// resolving the repository by id) - see
		// docs/features/github-two-way-mirroring.md §9
		g.POST("/repositories/{id}/sync", handleSyncRepositoryNow)
		g.POST("/repositories/{id}/mirror-direction", handleSetMirrorDirection)
		g.POST("/repositories/{id}/export", handleExportRepository)

		return se.Next()
	})
}

// requireManageRepositoriesMiddleware requires the caller to hold
// manageRepositories on the project identified by the "project" query
// param - used by the GitHub-import-related routes, which are only ever
// invoked in the context of importing into one specific project (see
// ui/src/repositories/githubImportModal.js).
func requireManageRepositoriesMiddleware() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Id: "requireManageRepositoriesMiddleware",
		Func: func(e *core.RequestEvent) error {
			if e.HasSuperuserAuth() {
				return e.Next()
			}

			if e.Auth == nil {
				return e.ForbiddenError("Requires manageRepositories on the target project", nil)
			}

			projectId := e.Request.URL.Query().Get("project")
			if projectId == "" {
				return e.BadRequestError("Missing required \"project\" query parameter", nil)
			}

			ok, err := userHasProjectPermission(e.App, e.Auth.Id, projectId, PermManageRepositories)
			if err != nil {
				return e.InternalServerError("Failed to check permission", err)
			}
			if !ok {
				return e.ForbiddenError("Requires manageRepositories on the target project", nil)
			}

			return e.Next()
		},
	}
}

func handleGetInstallationStatus(e *core.RequestEvent) error {
	if !githubMirroringConfigured() {
		return e.JSON(http.StatusOK, githubInstallationStatus{Status: "unconfigured"})
	}

	return e.JSON(http.StatusOK, getGithubInstallationStatus())
}

func handleValidateInstallation(e *core.RequestEvent) error {
	if !githubMirroringConfigured() {
		return e.BadRequestError("This instance has no GitHub App/installation configured", nil)
	}

	if err := reconcileInstallation(e.App); err != nil {
		e.App.Logger().Warn("Manual installation validation reported errors", "error", err)
	}

	return e.JSON(http.StatusOK, getGithubInstallationStatus())
}

// handleListAvailableRepositories lists every repo the instance's org
// installation has been granted access to, for the "Import from GitHub"
// repo picker.
func handleListAvailableRepositories(e *core.RequestEvent) error {
	if !githubMirroringConfigured() {
		return e.BadRequestError("This instance has no GitHub App/installation configured", nil)
	}

	token, _, err := mintGithubInstallationToken(e.Request.Context(), githubInstallationID())
	if err != nil {
		return e.InternalServerError("Failed to mint installation token", err)
	}

	repos, err := listGithubInstallationRepositories(e.Request.Context(), token)
	if err != nil {
		return e.InternalServerError("Failed to list installation repositories", err)
	}

	return e.JSON(http.StatusOK, repos)
}

func handleSyncRepositoryNow(e *core.RequestEvent) error {
	if !githubMirroringConfigured() {
		return e.BadRequestError("This instance has no GitHub App/installation configured", nil)
	}

	repo, err := e.App.FindRecordById("repositories", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("Missing or invalid repository", err)
	}

	if !e.HasSuperuserAuth() {
		if e.Auth == nil {
			return e.ForbiddenError("Requires manageRepositories on this project", nil)
		}

		ok, err := userHasProjectPermission(e.App, e.Auth.Id, repo.GetString("project"), PermManageRepositories)
		if err != nil {
			return e.InternalServerError("Failed to check permission", err)
		}
		if !ok {
			return e.ForbiddenError("Requires manageRepositories on this project", nil)
		}
	}

	if repo.GetString("githubFullName") == "" {
		return e.BadRequestError("Repository is not a GitHub import", nil)
	}

	if getGithubInstallationStatus().Status != "connected" {
		return e.BadRequestError("Installation is not connected - validate it first", nil)
	}

	token, _, err := mintGithubInstallationToken(e.Request.Context(), githubInstallationID())
	if err != nil {
		return e.InternalServerError("Failed to mint installation token", err)
	}

	if err := syncRepositoryContentDispatch(e.App, repo, token); err != nil {
		e.App.Logger().Warn("Manual repository sync reported errors", "repository", repo.Id, "error", err)
	}

	if err := syncRepositoryReleases(e.App, repo, token); err != nil {
		e.App.Logger().Warn("Manual release sync reported errors", "repository", repo.Id, "error", err)
	}

	fresh, err := e.App.FindRecordById("repositories", repo.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	return e.JSON(http.StatusOK, fresh)
}

// fetchAllGithubBranches mirrors every branch and tag of fullName into
// gitRepo, fast-forwarding or force-updating each refs/heads/*/refs/tags/*
// ref to match GitHub exactly (including removing local branches/tags
// deleted upstream). Used for both the initial import and every
// subsequent content-sync tick - an import is just "fetch everything into
// an empty repo".
//
// Tags are force-fetched the same as branches here, even on a twoWay repo
// where branches get the more careful remote-tracking-namespace treatment
// (fetchGithubBranchesIntoRemoteTrackingNamespace) - tags are
// conventionally immutable once pushed, so there's no real divergence to
// reconcile the way there is for a branch with two independent authors
// (see docs/features/github-release-sync.md §7.2, §13).
//
// Uses an anonymous (unconfigured/unsaved) remote rather than a named
// "origin" so this works the same whether or not the repo already has one
// configured, and so a freshly minted installation token never needs to be
// persisted into the repo's on-disk git config.
func fetchAllGithubBranches(ctx context.Context, gitRepo *git.Repository, token, fullName string) error {
	remote, err := gitRepo.CreateRemoteAnonymous(&config.RemoteConfig{
		Name: "anonymous",
		URLs: []string{githubCloneURL(token, fullName)},
	})
	if err != nil {
		return err
	}

	refSpecs := []config.RefSpec{
		"+refs/heads/*:refs/heads/*",
		"+refs/tags/*:refs/tags/*",
	}

	err = remote.FetchContext(ctx, &git.FetchOptions{
		RefSpecs: refSpecs,
		Force:    true,
		Prune:    true,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return err
	}

	return nil
}

// cloneGithubImport performs the initial import for a newly imported repo:
// an empty repo with HEAD pointed at the configured default branch, then a
// full fetch of every branch (see fetchAllGithubBranches). It's meant to be
// called out-of-band (see hooks/syncRepositoryOnDisk.go) so a slow/large
// upstream fetch doesn't block the record create request.
func cloneGithubImport(app core.App, repoId, fullName, defaultBranch, path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if !githubMirroringConfigured() {
		return markImportFailed(app, repoId, errors.New("no GitHub App/installation configured on this instance"))
	}

	token, _, err := mintGithubInstallationToken(ctx, githubInstallationID())
	if err != nil {
		return markImportFailed(app, repoId, fmt.Errorf("failed to mint installation token: %w", err))
	}

	gitRepo, err := git.PlainInit(path, false, git.WithDefaultBranch(plumbing.NewBranchReferenceName(defaultBranch)))
	if err != nil {
		return markImportFailed(app, repoId, fmt.Errorf("failed to init repository: %w", err))
	}
	defer gitRepo.Close()

	if err := fetchAllGithubBranches(ctx, gitRepo, token, fullName); err != nil {
		return markImportFailed(app, repoId, fmt.Errorf("failed to fetch %q: %w", fullName, err))
	}

	sha := ""
	if ref, err := gitRepo.Reference(plumbing.NewBranchReferenceName(defaultBranch), true); err == nil {
		sha = ref.Hash().String()
	}

	repo, err := app.FindRecordById("repositories", repoId)
	if err != nil {
		return err
	}

	repo.Set("importStatus", "synced")
	repo.Set("lastSyncedSha", sha)
	repo.Set("lastSyncedAt", types.NowDateTime())
	repo.Set("lastSyncError", "")
	repo.Set("consecutiveSyncFailures", 0)

	return app.Save(repo)
}

func markImportFailed(app core.App, repoId string, cause error) error {
	repo, err := app.FindRecordById("repositories", repoId)
	if err != nil {
		return errors.Join(cause, err)
	}

	repo.Set("importStatus", "failed")
	repo.Set("lastSyncError", cause.Error())

	if err := app.Save(repo); err != nil {
		return errors.Join(cause, err)
	}

	return cause
}

// Content sync
// -------------------------------------------------------------------

func runGithubContentSync(app core.App) error {
	if getGithubInstallationStatus().Status != "connected" {
		return nil // reconciliation will deal with a non-connected installation
	}

	repos, err := app.FindRecordsByFilter(
		"repositories",
		"githubFullName != '' && importStatus != 'access_revoked' && importStatus != 'importing'",
		"",
		0,
		0,
	)
	if err != nil {
		return err
	}

	if len(repos) == 0 {
		return nil
	}

	// mint a single installation token for this whole tick, reused across
	// every repo
	token, _, err := mintGithubInstallationToken(context.Background(), githubInstallationID())
	if err != nil {
		return err
	}

	var errs []error
	for _, repo := range repos {
		if err := syncRepositoryContentDispatch(app, repo, token); err != nil {
			errs = append(errs, err)
		}

		// release sync runs regardless of mirrorDirection - the Releases
		// API doesn't go through git push/fetch at all (see
		// docs/features/github-release-sync.md §5)
		if err := syncRepositoryReleases(app, repo, token); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// syncRepositoryContentDispatch runs the one-way (force-always-wins) or
// two-way (per-branch, never-force) content sync depending on the repo's
// mirrorDirection - see docs/features/github-two-way-mirroring.md §7.3.
func syncRepositoryContentDispatch(app core.App, repo *core.Record, token string) error {
	if repo.GetString("mirrorDirection") == "twoWay" {
		return syncTwoWayRepositoryContent(app, repo, token)
	}
	return syncRepositoryContent(app, repo, token)
}

func syncRepositoryContent(app core.App, repo *core.Record, token string) error {
	fullName := repo.GetString("githubFullName")
	defaultBranch := repo.GetString("githubDefaultBranch")
	if fullName == "" || defaultBranch == "" {
		return nil
	}

	path := filepath.Join(RepositoriesDir(app), repo.Id)

	gitRepo, err := git.PlainOpen(path)
	if err != nil {
		return recordSyncFailure(app, repo.Id, fmt.Errorf("failed to open repository: %w", err))
	}
	defer gitRepo.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if err := fetchAllGithubBranches(ctx, gitRepo, token, fullName); err != nil {
		return recordSyncFailure(app, repo.Id, fmt.Errorf("fetch failed: %w", err))
	}

	sha := ""
	if ref, err := gitRepo.Reference(plumbing.NewBranchReferenceName(defaultBranch), true); err == nil {
		sha = ref.Hash().String()
	}

	fresh, err := app.FindRecordById("repositories", repo.Id)
	if err != nil {
		return err
	}

	fresh.Set("importStatus", "synced")
	fresh.Set("lastSyncedSha", sha)
	fresh.Set("lastSyncedAt", types.NowDateTime())
	fresh.Set("lastSyncError", "")
	fresh.Set("consecutiveSyncFailures", 0)

	return app.Save(fresh)
}

func recordSyncFailure(app core.App, repoId string, cause error) error {
	repo, err := app.FindRecordById("repositories", repoId)
	if err != nil {
		return errors.Join(cause, err)
	}

	count := repo.GetInt("consecutiveSyncFailures") + 1

	repo.Set("importStatus", "failed")
	repo.Set("lastSyncError", cause.Error())
	repo.Set("consecutiveSyncFailures", count)

	if err := app.Save(repo); err != nil {
		return errors.Join(cause, err)
	}

	if count == syncFailureAlertThreshold {
		if err := alertMaintainersOfSyncFailure(app, repo, cause); err != nil {
			app.Logger().Warn("Failed to raise sync-failure alert", "repository", repoId, "error", err)
		}
	}

	return cause
}

func alertMaintainersOfSyncFailure(app core.App, repo *core.Record, cause error) error {
	userIds, err := usersWithProjectPermission(app, repo.GetString("project"), PermManageRepositories)
	if err != nil {
		return err
	}

	notifications, err := app.FindCachedCollectionByNameOrId("githubSyncNotifications")
	if err != nil {
		return err
	}

	message := fmt.Sprintf(
		"Mirroring %q has failed %d times in a row: %s",
		repo.GetString("githubFullName"),
		syncFailureAlertThreshold,
		cause.Error(),
	)

	var errs []error
	for _, userId := range userIds {
		n := core.NewRecord(notifications)
		n.Set("user", userId)
		n.Set("repository", repo.Id)
		n.Set("message", message)

		if err := app.Save(n); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// Reconciliation
// -------------------------------------------------------------------

// reconcileInstallation refreshes the in-memory installation status cache
// (see githubInstallationStatus) by calling GitHub, and reconciles which
// imported repos still have access.
func reconcileInstallation(app core.App) error {
	if !githubMirroringConfigured() {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	installationId := githubInstallationID()

	info, err := getGithubInstallation(ctx, installationId)
	if err != nil {
		return deactivateInstallation(app, err)
	}

	token, _, err := mintGithubInstallationToken(ctx, installationId)
	if err != nil {
		return deactivateInstallation(app, err)
	}

	accessible, err := listGithubInstallationRepositories(ctx, token)
	if err != nil {
		cur := getGithubInstallationStatus()
		cur.LastError = err.Error()
		cur.LastReconciledAt = types.NowDateTime().String()
		setGithubInstallationStatus(cur)
		return err
	}

	accessibleNames := make(map[string]struct{}, len(accessible))
	for _, r := range accessible {
		accessibleNames[r.FullName] = struct{}{}
	}

	setGithubInstallationStatus(githubInstallationStatus{
		Status:           "connected",
		AccountLogin:     info.Account.Login,
		LastError:        "",
		LastReconciledAt: types.NowDateTime().String(),
	})

	importedRepos, err := app.FindRecordsByFilter(
		"repositories",
		"githubFullName != ''",
		"",
		0,
		0,
	)
	if err != nil {
		return err
	}

	var errs []error
	for _, repo := range importedRepos {
		_, stillAccessible := accessibleNames[repo.GetString("githubFullName")]
		currentStatus := repo.GetString("importStatus")

		switch {
		case !stillAccessible && currentStatus != "access_revoked":
			repo.Set("importStatus", "access_revoked")
			if err := app.Save(repo); err != nil {
				errs = append(errs, err)
			}
		case stillAccessible && currentStatus == "access_revoked":
			// access restored - let the next content sync tick pick it back up
			repo.Set("importStatus", "failed")
			if err := app.Save(repo); err != nil {
				errs = append(errs, err)
			}
		}
	}

	return errors.Join(errs...)
}

// deactivateInstallation flips the cached status to an unusable state (the
// App-level lookup or token mint failed - e.g. suspended, uninstalled, or a
// bad installation id) and revokes every imported repo, since every import
// in this instance depends on this one org.
func deactivateInstallation(app core.App, cause error) error {
	setGithubInstallationStatus(githubInstallationStatus{
		Status:           "error",
		LastError:        cause.Error(),
		LastReconciledAt: types.NowDateTime().String(),
	})

	dependents, err := app.FindRecordsByFilter(
		"repositories",
		"githubFullName != ''",
		"",
		0,
		0,
	)
	if err != nil {
		return errors.Join(cause, err)
	}

	var errs []error
	for _, repo := range dependents {
		repo.Set("importStatus", "access_revoked")
		if err := app.Save(repo); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(append([]error{cause}, errs...)...)
}
