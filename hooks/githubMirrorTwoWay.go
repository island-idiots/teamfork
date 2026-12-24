package hooks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	git "github.com/ganigeorgiev/go-git/v6"
	"github.com/ganigeorgiev/go-git/v6/config"
	"github.com/ganigeorgiev/go-git/v6/plumbing"
)

// Upgrading/downgrading an imported repo to/from two-way sync, exporting a
// TeamFork-native repo to a brand-new GitHub repo, outbound push, and the
// two-way-aware variant of inbound content sync - see
// docs/features/github-two-way-mirroring.md.

// handleSetMirrorDirection toggles a repository between "oneWay" (the
// existing, permanently-read-only import behavior) and "twoWay" (local
// pushes accepted and mirrored to GitHub) - see spec §7.1.
func handleSetMirrorDirection(e *core.RequestEvent) error {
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
		return e.BadRequestError("Repository is not linked to GitHub", nil)
	}

	var body struct {
		Direction string `json:"direction"`
	}
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("Invalid request body", err)
	}

	switch body.Direction {
	case "twoWay":
		if err := upgradeToTwoWay(e.App, repo); err != nil {
			return e.BadRequestError(err.Error(), err)
		}
	case "oneWay":
		if err := downgradeToOneWay(e.App, repo); err != nil {
			return e.InternalServerError("Failed to downgrade to one-way", err)
		}
	default:
		return e.BadRequestError(`"direction" must be "oneWay" or "twoWay"`, nil)
	}

	fresh, err := e.App.FindRecordById("repositories", repo.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	return e.JSON(http.StatusOK, fresh)
}

// upgradeToTwoWay opts a one-way import into two-way sync, seeding one
// githubMirrorBranches row per existing local branch. Every branch is
// assumed to already be in sync with GitHub - the import/sync machinery
// already guarantees that for any repo that isn't failed/access_revoked/
// still importing (spec §7.1, §11).
func upgradeToTwoWay(app core.App, repo *core.Record) error {
	switch repo.GetString("importStatus") {
	case "failed", "access_revoked", "importing":
		return fmt.Errorf(
			"repository must be cleanly synced before enabling two-way sync (current status: %s)",
			repo.GetString("importStatus"),
		)
	}

	path := filepath.Join(RepositoriesDir(app), repo.Id)

	gitRepo, err := git.PlainOpen(path)
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer gitRepo.Close()

	branchIter, err := gitRepo.Branches()
	if err != nil {
		return err
	}

	tagIter, err := gitRepo.Tags()
	if err != nil {
		return err
	}

	var errs []error
	seedRow := func(kind string, ref *plumbing.Reference) error {
		row, err := getOrCreateMirrorBranchRow(app, repo.Id, kind, ref.Name().Short())
		if err != nil {
			errs = append(errs, err)
			return nil
		}

		row.Set("lastSyncedSha", ref.Hash().String())
		row.Set("status", "synced")
		row.Set("lastSyncError", "")

		if err := app.Save(row); err != nil {
			errs = append(errs, err)
		}

		return nil
	}

	if iterErr := branchIter.ForEach(func(ref *plumbing.Reference) error {
		return seedRow("branch", ref)
	}); iterErr != nil {
		errs = append(errs, iterErr)
	}
	if iterErr := tagIter.ForEach(func(ref *plumbing.Reference) error {
		return seedRow("tag", ref)
	}); iterErr != nil {
		errs = append(errs, iterErr)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	repo.Set("mirrorDirection", "twoWay")
	repo.Set("readOnlyMirror", false)

	return app.Save(repo)
}

// downgradeToOneWay reverts a two-way repo back to the original,
// permanently-read-only import behavior, clearing its per-branch sync
// state (nothing left to track once every branch is force-fetch
// read-only again) - spec §7.1.
func downgradeToOneWay(app core.App, repo *core.Record) error {
	rows, err := app.FindRecordsByFilter(
		"githubMirrorBranches",
		"repository = {:repo}",
		"",
		0,
		0,
		dbx.Params{"repo": repo.Id},
	)
	if err != nil {
		return err
	}

	var errs []error
	for _, row := range rows {
		if err := app.Delete(row); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	repo.Set("mirrorDirection", "oneWay")
	repo.Set("readOnlyMirror", true)

	return app.Save(repo)
}

// getOrCreateMirrorBranchRow returns the existing githubMirrorBranches row
// for (repoId, kind, name), creating an empty one (lastSyncedSha: "",
// status: synced) if it doesn't exist yet - e.g. a brand-new local branch
// or tag pushed for the first time on an already-twoWay repo. kind is
// "branch" or "tag" (see docs/features/github-release-sync.md §6.1's
// migration, which widened this collection's unique index to
// (repository, kind, name) so a branch and tag sharing a name can't
// collide).
func getOrCreateMirrorBranchRow(app core.App, repoId, kind, name string) (*core.Record, error) {
	row, err := app.FindFirstRecordByFilter(
		"githubMirrorBranches",
		"repository = {:repo} && kind = {:kind} && name = {:name}",
		dbx.Params{"repo": repoId, "kind": kind, "name": name},
	)
	if err == nil {
		return row, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	collection, err := app.FindCachedCollectionByNameOrId("githubMirrorBranches")
	if err != nil {
		return nil, err
	}

	row = core.NewRecord(collection)
	row.Set("repository", repoId)
	row.Set("kind", kind)
	row.Set("name", name)
	row.Set("status", "synced")

	if err := app.Save(row); err != nil {
		return nil, err
	}

	return row, nil
}

// Outbound push
// -------------------------------------------------------------------

// pushAllBranchesToGithub pushes every local branch of repo to its linked
// GitHub repo, skipping any branch whose tip already matches what GitHub
// is known to have (per its githubMirrorBranches row). Used both for
// ongoing two-way outbound sync (triggered after a local push over SSH -
// see hooks/gitOverSSH.go) and for the initial push during export (see
// exportRepositoryToGithub) - one push implementation reused both ways,
// mirroring the existing single fetchAllGithubBranches implementation
// already reused for import + inbound sync.
//
// See docs/features/github-two-way-mirroring.md §7.2.
func pushAllBranchesToGithub(app core.App, repo *core.Record) error {
	fullName := repo.GetString("githubFullName")
	if fullName == "" {
		return nil
	}

	if !githubMirroringConfigured() {
		return errors.New("no GitHub App/installation configured on this instance")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	token, _, err := mintGithubInstallationToken(ctx, githubInstallationID())
	if err != nil {
		return fmt.Errorf("failed to mint installation token: %w", err)
	}

	path := filepath.Join(RepositoriesDir(app), repo.Id)

	gitRepo, err := git.PlainOpen(path)
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}
	defer gitRepo.Close()

	branchIter, err := gitRepo.Branches()
	if err != nil {
		return err
	}

	var refs []*plumbing.Reference
	if err := branchIter.ForEach(func(ref *plumbing.Reference) error {
		refs = append(refs, ref)
		return nil
	}); err != nil {
		return err
	}

	tagIter, err := gitRepo.Tags()
	if err != nil {
		return err
	}
	if err := tagIter.ForEach(func(ref *plumbing.Reference) error {
		refs = append(refs, ref)
		return nil
	}); err != nil {
		return err
	}

	var failures []error
	sawConflict := false
	for _, ref := range refs {
		conflicted, err := pushOneRefToGithub(ctx, app, repo, gitRepo, token, fullName, ref)
		if err != nil {
			failures = append(failures, err)
		}
		if conflicted {
			sawConflict = true
		}
	}

	if len(failures) == 0 {
		return nil
	}

	cause := errors.Join(failures...)

	// a conflict already updated its own branch row and alerted
	// (pushOneBranchToGithub) - only ordinary failures (network, auth,
	// etc.) go through the repo-level failure-streak/alert path, since a
	// conflict needs a human regardless of how many times it's seen (spec
	// §7.2, §7.3)
	if !sawConflict {
		_ = recordSyncFailure(app, repo.Id, cause)
	}

	return cause
}

// pushOneRefToGithub pushes a single branch or tag, fast-forward only
// (Force: false - a non-fast-forward is rejected by construction rather
// than by an extra check beforehand). Returns conflicted=true when the
// rejection was specifically non-fast-forward on a *branch* (i.e. GitHub
// has commits this branch doesn't have) - a tag push failure is never
// treated as a conflict (see docs/features/github-release-sync.md §7.2,
// §13: tags are conventionally immutable, so there's no divergence to
// detect/alert on the way there is for a branch with two independent
// authors).
func pushOneRefToGithub(
	ctx context.Context,
	app core.App,
	repo *core.Record,
	gitRepo *git.Repository,
	token, fullName string,
	ref *plumbing.Reference,
) (conflicted bool, err error) {
	isTag := ref.Name().IsTag()
	kind := "branch"
	refPrefix := "refs/heads/"
	if isTag {
		kind = "tag"
		refPrefix = "refs/tags/"
	}

	name := ref.Name().Short()
	tip := ref.Hash().String()

	row, err := getOrCreateMirrorBranchRow(app, repo.Id, kind, name)
	if err != nil {
		return false, err
	}

	if row.GetString("lastSyncedSha") == tip {
		return false, nil // nothing changed, nothing to push
	}

	remote, err := gitRepo.CreateRemoteAnonymous(&config.RemoteConfig{
		Name: "anonymous",
		URLs: []string{githubCloneURL(token, fullName)},
	})
	if err != nil {
		return false, err
	}

	refSpec := config.RefSpec(fmt.Sprintf("%s%s:%s%s", refPrefix, name, refPrefix, name))

	pushErr := remote.PushContext(ctx, &git.PushOptions{
		RemoteName: "anonymous", // must match the anonymous remote's Name above, or Push rejects it outright
		RefSpecs:   []config.RefSpec{refSpec},
	})
	if errors.Is(pushErr, git.NoErrAlreadyUpToDate) {
		pushErr = nil
	}

	if pushErr == nil {
		row.Set("lastSyncedSha", tip)
		row.Set("status", "synced")
		row.Set("lastSyncError", "")
		return false, app.Save(row)
	}

	if isTag || !isNonFastForwardError(pushErr) {
		row.Set("lastSyncError", pushErr.Error())
		if err := app.Save(row); err != nil {
			return false, err
		}
		return false, fmt.Errorf("failed to push %s %q: %w", kind, name, pushErr)
	}

	// non-fast-forward on a branch: GitHub has commits this branch doesn't
	// have - divergence, never auto-merged/force-pushed (spec §5)
	wasAlreadyConflict := row.GetString("status") == "conflict"

	row.Set("status", "conflict")
	row.Set("lastSyncError", pushErr.Error())
	if err := app.Save(row); err != nil {
		return true, err
	}

	if !wasAlreadyConflict {
		if err := alertMaintainersOfBranchConflict(app, repo, name, pushErr); err != nil {
			app.Logger().Warn(
				"Failed to raise branch-conflict alert",
				"repository", repo.Id,
				"branch", name,
				"error", err,
			)
		}
	}

	return true, fmt.Errorf("branch %q diverged from GitHub: %w", name, pushErr)
}

// isNonFastForwardError reports whether err came from GitHub/go-git
// rejecting a push as non-fast-forward. go-git doesn't export a matchable
// sentinel for this (only for worktree pulls, not remote pushes - see
// github.com/ganigeorgiev/go-git/v6's remote.go), so this matches on the
// message it's known to produce.
func isNonFastForwardError(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "non-fast-forward")
}

func alertMaintainersOfBranchConflict(app core.App, repo *core.Record, branchName string, cause error) error {
	userIds, err := usersWithProjectPermission(app, repo.GetString("project"), PermManageRepositories)
	if err != nil {
		return err
	}

	notifications, err := app.FindCachedCollectionByNameOrId("githubSyncNotifications")
	if err != nil {
		return err
	}

	message := fmt.Sprintf(
		"Branch %q of %q has diverged between TeamFork and GitHub and needs to be resolved manually: %s",
		branchName,
		repo.GetString("githubFullName"),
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

// Inbound sync for two-way repos
// -------------------------------------------------------------------

// fetchGithubBranchesIntoRemoteTrackingNamespace fetches every branch of
// fullName into refs/remotes/github/* rather than directly onto the live
// refs/heads/* branches, so a two-way repo's local branches are never
// force-overwritten by an inbound fetch the way a one-way import's are -
// see reconcileTwoWayBranch for how the two namespaces get reconciled per
// branch (spec §7.3). Tags, by contrast, are force-fetched straight onto
// the live refs/tags/* the same way a one-way repo's branches are - tags
// are conventionally immutable once pushed, so there's no divergence to
// reconcile the way there is for a branch (see
// docs/features/github-release-sync.md §7.2, §13).
func fetchGithubBranchesIntoRemoteTrackingNamespace(ctx context.Context, gitRepo *git.Repository, token, fullName string) error {
	remote, err := gitRepo.CreateRemoteAnonymous(&config.RemoteConfig{
		Name: "anonymous",
		URLs: []string{githubCloneURL(token, fullName)},
	})
	if err != nil {
		return err
	}

	refSpecs := []config.RefSpec{
		"+refs/heads/*:refs/remotes/github/*",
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

// recordSyncedTags upserts a githubMirrorBranches row (kind: "tag") for
// every local tag, reflecting its current tip as already in sync. Unlike
// branches, there's no reconciliation step for tags (see
// fetchGithubBranchesIntoRemoteTrackingNamespace) - this just keeps the
// bookkeeping rows outbound push relies on (pushOneRefToGithub) up to
// date after an inbound fetch brought in a new/updated tag.
func recordSyncedTags(app core.App, gitRepo *git.Repository, repo *core.Record) error {
	tagIter, err := gitRepo.Tags()
	if err != nil {
		return err
	}

	var errs []error
	iterErr := tagIter.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().Short()
		tip := ref.Hash().String()

		row, err := getOrCreateMirrorBranchRow(app, repo.Id, "tag", name)
		if err != nil {
			errs = append(errs, err)
			return nil
		}

		if row.GetString("lastSyncedSha") == tip && row.GetString("status") == "synced" {
			return nil
		}

		row.Set("lastSyncedSha", tip)
		row.Set("status", "synced")
		row.Set("lastSyncError", "")
		if err := app.Save(row); err != nil {
			errs = append(errs, err)
		}

		return nil
	})
	if iterErr != nil {
		errs = append(errs, iterErr)
	}

	return errors.Join(errs...)
}

// syncTwoWayRepositoryContent is the twoWay counterpart of
// syncRepositoryContent - force-always-wins is unsafe once local pushes
// are possible, so each branch is reconciled individually instead (spec
// §7.3).
func syncTwoWayRepositoryContent(app core.App, repo *core.Record, token string) error {
	fullName := repo.GetString("githubFullName")
	if fullName == "" {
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

	if err := fetchGithubBranchesIntoRemoteTrackingNamespace(ctx, gitRepo, token, fullName); err != nil {
		return recordSyncFailure(app, repo.Id, fmt.Errorf("fetch failed: %w", err))
	}

	if err := recordSyncedTags(app, gitRepo, repo); err != nil {
		return recordSyncFailure(app, repo.Id, fmt.Errorf("tag bookkeeping failed: %w", err))
	}

	rows, err := app.FindRecordsByFilter(
		"githubMirrorBranches",
		"repository = {:repo} && kind = 'branch'",
		"",
		0,
		0,
		dbx.Params{"repo": repo.Id},
	)
	if err != nil {
		return recordSyncFailure(app, repo.Id, err)
	}

	var errs []error
	for _, row := range rows {
		if err := reconcileTwoWayBranch(app, gitRepo, repo, row); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return recordSyncFailure(app, repo.Id, errors.Join(errs...))
	}

	fresh, err := app.FindRecordById("repositories", repo.Id)
	if err != nil {
		return err
	}

	fresh.Set("importStatus", "synced")
	fresh.Set("lastSyncedAt", types.NowDateTime())
	fresh.Set("lastSyncError", "")
	fresh.Set("consecutiveSyncFailures", 0)

	return app.Save(fresh)
}

// reconcileTwoWayBranch compares one branch's local tip and GitHub tip
// (refs/remotes/github/{name}, just fetched) against the last SHA both
// sides are known to agree on, and either fast-forwards the local branch,
// leaves it alone (outbound-pending), or flags true divergence as a
// conflict - never auto-merges (spec §7.3). A branch deleted on either
// side is left alone entirely (spec §3, §11) - only a save/infra failure
// here is treated as an error; detecting a conflict is a normal, handled
// outcome, not a failure of the sync itself.
func reconcileTwoWayBranch(app core.App, gitRepo *git.Repository, repo *core.Record, row *core.Record) error {
	branchName := row.GetString("name")
	lastSyncedSha := row.GetString("lastSyncedSha")

	localRef, localErr := gitRepo.Reference(plumbing.NewBranchReferenceName(branchName), true)
	remoteRef, remoteErr := gitRepo.Reference(plumbing.NewRemoteReferenceName("github", branchName), true)
	if localErr != nil || remoteErr != nil {
		return nil
	}

	localTip := localRef.Hash().String()
	remoteTip := remoteRef.Hash().String()

	if localTip == lastSyncedSha && remoteTip == lastSyncedSha {
		return nil // nothing changed on either side
	}

	if localTip == lastSyncedSha {
		// no local-only commits - safe to fast-forward the local branch to
		// match GitHub
		newRef := plumbing.NewHashReference(plumbing.NewBranchReferenceName(branchName), remoteRef.Hash())
		if err := gitRepo.Storer.SetReference(newRef); err != nil {
			return err
		}

		row.Set("lastSyncedSha", remoteTip)
		row.Set("status", "synced")
		row.Set("lastSyncError", "")
		return app.Save(row)
	}

	if remoteTip == lastSyncedSha {
		// GitHub hasn't moved - local has outbound-pending commits, which
		// the outbound push path (not this fetch) reconciles
		return nil
	}

	// both sides moved past lastSyncedSha - true divergence
	wasAlreadyConflict := row.GetString("status") == "conflict"

	cause := fmt.Errorf(
		"branch %q has diverged: local is at %s, GitHub is at %s (last agreed: %s)",
		branchName, localTip, remoteTip, lastSyncedSha,
	)

	row.Set("status", "conflict")
	row.Set("lastSyncError", cause.Error())
	if err := app.Save(row); err != nil {
		return err
	}

	if !wasAlreadyConflict {
		if err := alertMaintainersOfBranchConflict(app, repo, branchName, cause); err != nil {
			app.Logger().Warn(
				"Failed to raise branch-conflict alert",
				"repository", repo.Id,
				"branch", branchName,
				"error", err,
			)
		}
	}

	return nil
}

// Export
// -------------------------------------------------------------------

// handleExportRepository creates a brand-new GitHub repository and pushes
// a TeamFork-native repository's existing content into it, establishing a
// two-way mirror in one step - spec §7.6.
func handleExportRepository(e *core.RequestEvent) error {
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

	if repo.GetString("githubFullName") != "" {
		return e.BadRequestError("Repository is already linked to GitHub", nil)
	}

	if getGithubInstallationStatus().Status != "connected" {
		return e.BadRequestError("Installation is not connected - validate it first", nil)
	}

	var body struct {
		Name    string `json:"name"`
		Private bool   `json:"private"`
	}
	if err := e.BindBody(&body); err != nil {
		return e.BadRequestError("Invalid request body", err)
	}
	if body.Name == "" {
		return e.BadRequestError(`"name" is required`, nil)
	}

	repo.Set("importStatus", "importing")
	if err := e.App.Save(repo); err != nil {
		return e.InternalServerError("Failed to update repository", err)
	}

	repoId := repo.Id
	name := body.Name
	private := body.Private

	routine.FireAndForget(func() {
		if err := exportRepositoryToGithub(e.App, repoId, name, private); err != nil {
			e.App.Logger().Error(
				"Failed to export repository to GitHub",
				"repository", repoId,
				"name", name,
				"error", err,
			)
		}
	})

	fresh, err := e.App.FindRecordById("repositories", repoId)
	if err != nil {
		return e.InternalServerError("", err)
	}

	return e.JSON(http.StatusOK, fresh)
}

// exportRepositoryToGithub does the actual work behind handleExportRepository,
// run out-of-band so a slow/large initial push doesn't block the request
// (same pattern as cloneGithubImport for the import direction). Creating
// the GitHub repo and setting githubFullName are split into their own,
// separately-committed step before the push so a retry after a partial
// failure skips repo creation entirely (spec §7.6 step 7) rather than
// erroring on an already-taken name.
func exportRepositoryToGithub(app core.App, repoId, name string, private bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if !githubMirroringConfigured() {
		return markImportFailed(app, repoId, errors.New("no GitHub App/installation configured on this instance"))
	}

	status := getGithubInstallationStatus()
	if status.Status != "connected" || status.AccountLogin == "" {
		return markImportFailed(app, repoId, errors.New("GitHub installation is not connected"))
	}

	repo, err := app.FindRecordById("repositories", repoId)
	if err != nil {
		return err
	}

	token, _, err := mintGithubInstallationToken(ctx, githubInstallationID())
	if err != nil {
		return markImportFailed(app, repoId, fmt.Errorf("failed to mint installation token: %w", err))
	}

	path := filepath.Join(RepositoriesDir(app), repoId)

	gitRepo, err := git.PlainOpen(path)
	if err != nil {
		return markImportFailed(app, repoId, fmt.Errorf("failed to open repository: %w", err))
	}
	defer gitRepo.Close()

	if repo.GetString("githubFullName") == "" {
		info, err := createGithubRepository(ctx, token, status.AccountLogin, name, private)
		if err != nil {
			return markImportFailed(app, repoId, fmt.Errorf("failed to create GitHub repository: %w", err))
		}

		defaultBranch := "main"
		if head, err := gitRepo.Head(); err == nil {
			defaultBranch = head.Name().Short()
		}

		repo.Set("githubFullName", info.FullName)
		repo.Set("githubDefaultBranch", defaultBranch)
		repo.Set("githubSource", "exported")
		if err := app.Save(repo); err != nil {
			return markImportFailed(app, repoId, fmt.Errorf("repository was created on GitHub as %q but failed to save: %w", info.FullName, err))
		}
	}

	if err := pushAllBranchesToGithub(app, repo); err != nil {
		return markImportFailed(app, repoId, fmt.Errorf("failed to push to %q: %w", repo.GetString("githubFullName"), err))
	}

	fresh, err := app.FindRecordById("repositories", repoId)
	if err != nil {
		return err
	}

	fresh.Set("mirrorDirection", "twoWay")
	fresh.Set("readOnlyMirror", false)
	fresh.Set("importStatus", "synced")
	fresh.Set("lastSyncedAt", types.NowDateTime())
	fresh.Set("lastSyncError", "")
	fresh.Set("consecutiveSyncFailures", 0)

	return app.Save(fresh)
}
