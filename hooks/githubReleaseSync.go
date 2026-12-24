package hooks

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// Two-way sync of releases (metadata + assets) between GitHub and
// TeamFork for any GitHub-linked repository, regardless of
// mirrorDirection - see docs/features/github-release-sync.md.

// GithubReleaseSync registers the create/update hooks that push a newly
// published (or edited) release to GitHub, and the on-demand "sync now"
// route for a single release. The periodic/inbound half rides the
// existing content-sync cron (see hooks/githubMirror.go's
// runGithubContentSync, which calls syncRepositoryReleases for every
// GitHub-linked repo on every tick) rather than a separate cron job.
func GithubReleaseSync(app core.App) {
	app.OnRecordAfterCreateSuccess("releases").BindFunc(func(e *core.RecordEvent) error {
		releaseId := e.Record.Id
		routine.FireAndForget(func() {
			if err := pushReleaseToGithubAsync(e.App, releaseId); err != nil {
				e.App.Logger().Warn("Failed to sync new release to GitHub", "release", releaseId, "error", err)
			}
		})

		return e.Next()
	})

	app.OnRecordAfterUpdateSuccess("releases").BindFunc(func(e *core.RecordEvent) error {
		releaseId := e.Record.Id
		routine.FireAndForget(func() {
			if err := pushReleaseToGithubAsync(e.App, releaseId); err != nil {
				e.App.Logger().Warn("Failed to sync updated release to GitHub", "release", releaseId, "error", err)
			}
		})

		return e.Next()
	})

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.POST("/api/github/releases/{id}/sync", handleSyncReleaseNow)
		return se.Next()
	})
}

// handleSyncReleaseNow runs a full (inbound + outbound) release sync for
// the repository a single release belongs to - simpler and just as
// effective as syncing only that one release, since repos typically have
// few releases and this reuses syncRepositoryReleases verbatim.
func handleSyncReleaseNow(e *core.RequestEvent) error {
	release, err := e.App.FindRecordById("releases", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("Missing or invalid release", err)
	}

	repo, err := findReleaseRepository(e.App, release)
	if err != nil {
		return e.InternalServerError("Failed to resolve release repository", err)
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
	if !githubMirroringConfigured() {
		return e.BadRequestError("This instance has no GitHub App/installation configured", nil)
	}
	if getGithubInstallationStatus().Status != "connected" {
		return e.BadRequestError("Installation is not connected - validate it first", nil)
	}

	token, _, err := mintGithubInstallationToken(e.Request.Context(), githubInstallationID())
	if err != nil {
		return e.InternalServerError("Failed to mint installation token", err)
	}

	if err := syncRepositoryReleases(e.App, repo, token); err != nil {
		e.App.Logger().Warn("Manual release sync reported errors", "release", release.Id, "error", err)
	}

	fresh, err := e.App.FindRecordById("releases", release.Id)
	if err != nil {
		return e.InternalServerError("", err)
	}

	return e.JSON(http.StatusOK, fresh)
}

// findReleaseRepository resolves a releases record up through its channel
// to the owning repository - same chain already used by
// hooks/notificationsCreate.go's createReleaseNotifications.
func findReleaseRepository(app core.App, release *core.Record) (*core.Record, error) {
	channel, err := app.FindRecordById("channels", release.GetString("channel"))
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve release channel: %w", err)
	}

	repo, err := app.FindRecordById("repositories", channel.GetString("repository"))
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve release repository: %w", err)
	}

	return repo, nil
}

// pushReleaseToGithubAsync loads a single release + its repository, mints
// its own installation token, and pushes it to GitHub - used by the
// create/update hooks, which (unlike the periodic cron) don't already
// have a shared token to reuse.
func pushReleaseToGithubAsync(app core.App, releaseId string) error {
	if !githubMirroringConfigured() {
		return nil
	}

	release, err := app.FindRecordById("releases", releaseId)
	if err != nil {
		return err
	}

	if release.GetBool("draft") {
		return nil
	}

	repo, err := findReleaseRepository(app, release)
	if err != nil {
		return err
	}

	if repo.GetString("githubFullName") == "" {
		return nil
	}

	if getGithubInstallationStatus().Status != "connected" {
		return nil // reconciliation will deal with a non-connected installation
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	token, _, err := mintGithubInstallationToken(ctx, githubInstallationID())
	if err != nil {
		return fmt.Errorf("failed to mint installation token: %w", err)
	}

	return pushReleaseToGithub(ctx, app, release, repo, token)
}

// syncRepositoryReleases does both halves of release sync for one
// GitHub-linked repository: pulling in every non-draft GitHub release
// (creating/updating/conflict-flagging the matching TeamFork release,
// §7.3), then pushing/retrying every non-draft TeamFork release for that
// repo (§7.4). Called from the same content-sync tick as branch/tag sync
// (hooks/githubMirror.go's runGithubContentSync) and from the manual
// "sync now" route, regardless of mirrorDirection (spec §5).
func syncRepositoryReleases(app core.App, repo *core.Record, token string) error {
	fullName := repo.GetString("githubFullName")
	if fullName == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	ghReleases, err := listGithubReleases(ctx, token, fullName)
	if err != nil {
		return fmt.Errorf("failed to list GitHub releases for %q: %w", fullName, err)
	}

	var errs []error

	for _, ghRelease := range ghReleases {
		if ghRelease.Draft {
			continue // never synced in either direction (spec §3)
		}
		if err := reconcileInboundRelease(ctx, app, repo, token, ghRelease); err != nil {
			errs = append(errs, err)
		}
	}

	tfReleases, err := findRepositoryReleases(app, repo.Id)
	if err != nil {
		errs = append(errs, err)
	} else {
		for _, release := range tfReleases {
			if release.GetBool("draft") {
				continue
			}
			if err := pushReleaseToGithub(ctx, app, release, repo, token); err != nil {
				errs = append(errs, err)
			}
		}
	}

	return errors.Join(errs...)
}

// findRepositoryReleases returns every releases record belonging to repo,
// across all of its channels.
func findRepositoryReleases(app core.App, repoId string) ([]*core.Record, error) {
	return app.FindRecordsByFilter(
		"releases",
		"channel.repository = {:repo}",
		"",
		0,
		0,
		dbx.Params{"repo": repoId},
	)
}

// Inbound: a GitHub release appears in TeamFork
// -------------------------------------------------------------------

func reconcileInboundRelease(ctx context.Context, app core.App, repo *core.Record, token string, ghRelease githubReleaseInfo) error {
	existing, err := app.FindFirstRecordByFilter(
		"releases",
		"channel.repository = {:repo} && tag = {:tag}",
		dbx.Params{"repo": repo.Id, "tag": ghRelease.TagName},
	)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to look up release for tag %q: %w", ghRelease.TagName, err)
		}
		return createInboundRelease(ctx, app, repo, token, ghRelease)
	}

	return updateInboundRelease(ctx, app, token, existing, repo, ghRelease)
}

// createInboundRelease lands on the repo's existing "default" channel
// (hooks/defaultChannel.go) - GitHub has no concept of channels, and this
// avoids a new UI step just to pick one (spec §7.1).
func createInboundRelease(ctx context.Context, app core.App, repo *core.Record, token string, ghRelease githubReleaseInfo) error {
	defaultChannel, err := app.FindFirstRecordByFilter(
		"channels",
		"repository = {:repo} && name = {:name}",
		dbx.Params{"repo": repo.Id, "name": DefaultChannelName},
	)
	if err != nil {
		return fmt.Errorf("failed to find default channel: %w", err)
	}

	collection, err := app.FindCachedCollectionByNameOrId("releases")
	if err != nil {
		return err
	}

	effectiveBody := githubReleaseEffectiveBody(ghRelease)

	release := core.NewRecord(collection)
	release.Set("channel", defaultChannel.Id)
	release.Set("tag", ghRelease.TagName)
	release.Set("name", ghRelease.Name)
	release.Set("content", effectiveBody)
	release.Set("prerelease", ghRelease.Prerelease)
	release.Set("draft", false)
	release.Set("githubReleaseId", ghRelease.Id)
	release.Set("githubSyncedAt", types.NowDateTime())
	release.Set("githubSyncStatus", "synced")
	release.Set("githubLastSyncedHash", releaseSyncHash(ghRelease.Name, effectiveBody, ghRelease.Prerelease))

	if err := attachInboundAssets(ctx, app, release, token, ghRelease.Assets); err != nil {
		release.Set("githubSyncStatus", "failed")
		release.Set("githubSyncError", err.Error())
	}

	return app.Save(release)
}

// updateInboundRelease compares the last-known-agreed hash against both
// sides' current state (spec §7.3 step 5): unchanged, GitHub-only change,
// TeamFork-only change (left for the outbound pass), or a genuine
// both-sides conflict.
func updateInboundRelease(ctx context.Context, app core.App, token string, release, repo *core.Record, ghRelease githubReleaseInfo) error {
	lastHash := release.GetString("githubLastSyncedHash")
	effectiveBody := githubReleaseEffectiveBody(ghRelease)
	ghHash := releaseSyncHash(ghRelease.Name, effectiveBody, ghRelease.Prerelease)
	tfHash := releaseSyncHash(release.GetString("name"), release.GetString("content"), release.GetBool("prerelease"))

	release.Set("githubReleaseId", ghRelease.Id)

	switch {
	case ghHash == lastHash && tfHash == lastHash:
		// nothing changed on either side - still worth reconciling assets
		// in case a previous attempt left some missing
		assetErr := attachInboundAssets(ctx, app, release, token, ghRelease.Assets)
		if assetErr == nil && release.GetString("githubSyncStatus") == "synced" {
			return nil // truly nothing to do
		}
		if assetErr != nil {
			release.Set("githubSyncStatus", "failed")
			release.Set("githubSyncError", assetErr.Error())
		} else {
			release.Set("githubSyncStatus", "synced")
			release.Set("githubSyncError", "")
		}
		return app.Save(release)

	case tfHash == lastHash:
		// GitHub changed, TeamFork didn't - pull GitHub's values in
		release.Set("name", ghRelease.Name)
		release.Set("content", effectiveBody)
		release.Set("prerelease", ghRelease.Prerelease)
		release.Set("githubSyncedAt", types.NowDateTime())
		release.Set("githubSyncStatus", "synced")
		release.Set("githubSyncError", "")
		release.Set("githubLastSyncedHash", ghHash)

		if err := attachInboundAssets(ctx, app, release, token, ghRelease.Assets); err != nil {
			release.Set("githubSyncStatus", "failed")
			release.Set("githubSyncError", err.Error())
		}

		return app.Save(release)

	case ghHash == lastHash:
		// TeamFork changed, GitHub didn't - the outbound pass (later in
		// the same tick) reconciles this, not inbound
		return nil

	default:
		// both sides changed since the last sync - true divergence, same
		// treatment as a branch conflict (two-way mirroring spec §7.3)
		return markReleaseConflict(app, release, repo, fmt.Errorf(
			"release %q has diverged: edited in both TeamFork and GitHub since the last sync",
			release.GetString("tag"),
		))
	}
}

// githubReleaseEffectiveBody normalizes a GitHub release's body for
// hashing/storage: GitHub allows an empty body, but releases.content is
// required in TeamFork, so an empty body falls back to the release name
// and then the tag. Applying the same fallback on every comparison (not
// just at creation) keeps both sides' hashes comparing like for like
// going forward.
func githubReleaseEffectiveBody(ghRelease githubReleaseInfo) string {
	if ghRelease.Body != "" {
		return ghRelease.Body
	}
	if ghRelease.Name != "" {
		return ghRelease.Name
	}
	return ghRelease.TagName
}

// attachInboundAssets downloads every GitHub asset not yet present (by
// filename) in release.files and appends it - never overwrites an
// existing file (spec §3). Mutates release in place without saving; the
// caller is responsible for persisting it alongside whatever other
// metadata changes it's also making in the same Save.
func attachInboundAssets(ctx context.Context, app core.App, release *core.Record, token string, ghAssets []githubReleaseAssetInfo) error {
	existing := make(map[string]struct{}, len(release.GetStringSlice("files")))
	for _, name := range release.GetStringSlice("files") {
		existing[name] = struct{}{}
	}

	var errs []error
	for _, asset := range ghAssets {
		if _, ok := existing[asset.Name]; ok {
			continue
		}

		data, err := downloadGithubReleaseAsset(ctx, token, asset.Url)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to download asset %q: %w", asset.Name, err))
			continue
		}

		fsFile, err := filesystem.NewFileFromBytes(data, asset.Name)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to prepare asset %q: %w", asset.Name, err))
			continue
		}

		release.Set("files+", fsFile)
	}

	return errors.Join(errs...)
}

// Outbound: a TeamFork release appears on GitHub
// -------------------------------------------------------------------

// pushReleaseToGithub creates or updates the GitHub release matching
// release's tag, then syncs its assets - spec §7.4. A release already
// fully synced (status "synced", hash unchanged, already linked) is a
// cheap no-op; one still in "failed"/"conflict"/unset status is always
// retried in full, since a prior attempt may have only partially
// completed (e.g. metadata ok, one asset failed).
func pushReleaseToGithub(ctx context.Context, app core.App, release *core.Record, repo *core.Record, token string) error {
	fullName := repo.GetString("githubFullName")
	if fullName == "" || release.GetBool("draft") {
		return nil
	}

	currentHash := releaseSyncHash(release.GetString("name"), release.GetString("content"), release.GetBool("prerelease"))
	lastHash := release.GetString("githubLastSyncedHash")
	githubReleaseId := release.GetInt64("githubReleaseId")

	if release.GetString("githubSyncStatus") == "synced" && currentHash == lastHash && githubReleaseId != 0 {
		return nil // already fully synced, nothing changed
	}

	var ghRelease *githubReleaseInfo
	var err error

	switch {
	case githubReleaseId == 0:
		ghRelease, err = createGithubRelease(
			ctx, token, fullName,
			release.GetString("tag"), release.GetString("name"), release.GetString("content"),
			release.GetBool("prerelease"),
		)
		if err != nil {
			return markReleaseSyncFailed(app, release, fmt.Errorf("failed to create GitHub release: %w", err))
		}

	case currentHash != lastHash:
		// re-check GitHub's current state right before updating, to catch
		// a conflict that landed since the last sync (spec §7.4 step 3)
		current, getErr := getGithubRelease(ctx, token, fullName, githubReleaseId)
		if getErr != nil {
			return markReleaseSyncFailed(app, release, fmt.Errorf("failed to fetch current GitHub release state: %w", getErr))
		}

		ghHash := releaseSyncHash(current.Name, githubReleaseEffectiveBody(*current), current.Prerelease)
		if ghHash != lastHash {
			return markReleaseConflict(app, release, repo, fmt.Errorf(
				"release %q has diverged: edited in both TeamFork and GitHub since the last sync",
				release.GetString("tag"),
			))
		}

		ghRelease, err = updateGithubRelease(
			ctx, token, fullName, githubReleaseId,
			release.GetString("name"), release.GetString("content"), release.GetBool("prerelease"),
		)
		if err != nil {
			return markReleaseSyncFailed(app, release, fmt.Errorf("failed to update GitHub release: %w", err))
		}

	default:
		// metadata already in sync - this retry is only for assets still
		// missing from a previous partial failure
		ghRelease, err = getGithubRelease(ctx, token, fullName, githubReleaseId)
		if err != nil {
			return markReleaseSyncFailed(app, release, fmt.Errorf("failed to fetch current GitHub release state: %w", err))
		}
	}

	assetErr := syncOutboundReleaseAssets(ctx, app, release, token, fullName, ghRelease.Id, ghRelease.Assets)

	release.Set("githubReleaseId", ghRelease.Id)
	release.Set("githubSyncedAt", types.NowDateTime())
	release.Set("githubLastSyncedHash", currentHash)

	if assetErr != nil {
		release.Set("githubSyncStatus", "failed")
		release.Set("githubSyncError", assetErr.Error())
	} else {
		release.Set("githubSyncStatus", "synced")
		release.Set("githubSyncError", "")
	}

	return app.Save(release)
}

// syncOutboundReleaseAssets uploads every local file not yet present (by
// filename) on the GitHub release - never overwrites an existing asset
// (spec §3).
func syncOutboundReleaseAssets(ctx context.Context, app core.App, release *core.Record, token, fullName string, githubReleaseId int64, ghAssets []githubReleaseAssetInfo) error {
	localFiles := release.GetStringSlice("files")
	if len(localFiles) == 0 {
		return nil
	}

	ghAssetNames := make(map[string]struct{}, len(ghAssets))
	for _, a := range ghAssets {
		ghAssetNames[a.Name] = struct{}{}
	}

	fsys, err := app.NewFilesystem()
	if err != nil {
		return err
	}
	defer fsys.Close()

	var errs []error
	for _, filename := range localFiles {
		if _, ok := ghAssetNames[filename]; ok {
			continue
		}

		fileKey := release.BaseFilesPath() + "/" + filename

		reader, err := fsys.GetReader(fileKey)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to read asset %q: %w", filename, err))
			continue
		}

		contentType := reader.ContentType()
		data, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to read asset %q: %w", filename, err))
			continue
		}
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		if err := uploadGithubReleaseAsset(ctx, token, fullName, githubReleaseId, filename, contentType, data); err != nil {
			errs = append(errs, fmt.Errorf("failed to upload asset %q: %w", filename, err))
			continue
		}
	}

	return errors.Join(errs...)
}

// Shared failure/conflict helpers
// -------------------------------------------------------------------

func markReleaseSyncFailed(app core.App, release *core.Record, cause error) error {
	release.Set("githubSyncStatus", "failed")
	release.Set("githubSyncError", cause.Error())

	if err := app.Save(release); err != nil {
		return errors.Join(cause, err)
	}

	return cause
}

// markReleaseConflict alerts once per conflict streak (wasAlreadyConflict),
// the same pattern as a branch conflict (hooks/githubMirrorTwoWay.go's
// pushOneRefToGithub/reconcileTwoWayBranch) - never auto-merged, resolved
// only by a human editing either side so the hashes line up again.
func markReleaseConflict(app core.App, release *core.Record, repo *core.Record, cause error) error {
	wasAlreadyConflict := release.GetString("githubSyncStatus") == "conflict"

	release.Set("githubSyncStatus", "conflict")
	release.Set("githubSyncError", cause.Error())
	if err := app.Save(release); err != nil {
		return errors.Join(cause, err)
	}

	if !wasAlreadyConflict {
		if err := alertMaintainersOfReleaseConflict(app, release, repo, cause); err != nil {
			app.Logger().Warn(
				"Failed to raise release-conflict alert",
				"release", release.Id,
				"repository", repo.Id,
				"error", err,
			)
		}
	}

	return cause
}

func alertMaintainersOfReleaseConflict(app core.App, release *core.Record, repo *core.Record, cause error) error {
	userIds, err := usersWithProjectPermission(app, repo.GetString("project"), PermManageRepositories)
	if err != nil {
		return err
	}

	notifications, err := app.FindCachedCollectionByNameOrId("githubSyncNotifications")
	if err != nil {
		return err
	}

	message := fmt.Sprintf(
		"Release %q of %q has diverged between TeamFork and GitHub and needs to be resolved manually: %s",
		release.GetString("tag"),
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

func releaseSyncHash(name, content string, prerelease bool) string {
	h := sha256.New()
	h.Write([]byte(name))
	h.Write([]byte{0})
	h.Write([]byte(content))
	h.Write([]byte{0})
	if prerelease {
		h.Write([]byte{1})
	}
	return hex.EncodeToString(h.Sum(nil))
}
