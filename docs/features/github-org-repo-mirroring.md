# Spec: Mirroring GitHub Org Repos into a BugStage Project via GitHub Apps

Status: Draft
Date: 2026-12-22

## 1. Summary

Let a maintainer attach a GitHub App to a BugStage project, install that App
on a GitHub organization, and pick repositories from that org to mirror into
the project as BugStage `repositories`. This is one-way, pull-only mirroring
(GitHub → BugStage). There is no outbound sync — BugStage never pushes to
GitHub, and does not need to be reachable from the public internet to operate.

## 2. Goals

- A BugStage project can register its own GitHub App — credentials are
  per-project, not global instance config.
- Setup requires no inbound HTTP surface from BugStage: no webhook endpoint,
  no OAuth-style redirect/callback endpoint. Every interaction with GitHub is
  an outbound call BugStage initiates. This lets BugStage run on a fully
  local/private instance with no public ingress.
- A maintainer can pick specific repos from an installed org to import; each
  becomes a `repositories` record whose contents are kept up to date by
  periodically fetching from GitHub (cron-polled, not webhook-driven).
- Maintainers can see import/sync status (pending / syncing / synced /
  failed / access revoked), the upstream GitHub URL, and last-synced commit
  from the BugStage UI, and can trigger an on-demand re-check instead of
  waiting for the next cron tick.

## 3. Non-goals (out of scope for this spec)

- Outbound mirroring (BugStage → GitHub/GitLab) — a separate concern, not
  addressed here.
- Any GitHub webhook integration. No `push`, `installation`, or
  `installation_repositories` event handling. All change detection is via
  polling.
- Any GitHub OAuth / App-install HTTP callback hosted by BugStage. Installing
  the App and obtaining the installation id happens entirely on github.com;
  the maintainer transcribes the installation id into BugStage by hand.
- Two-way sync (issues/PRs on GitHub are not reflected into BugStage
  discussions).
- Mirroring branches other than the repo's default branch, tags, or
  releases.
- Importing an existing GitHub repo's history in a way that preserves write
  access from BugStage back to GitHub — imported repos are treated as
  read-only mirrors of an upstream source (see §7.5).
- GitLab support (this spec is GitHub-App-specific; a prior draft covering
  both providers for outbound mirroring has been superseded and removed).

## 4. Terminology

- **GitHub App**: a project-owned GitHub App registration (App ID + private
  key), created manually on github.com and attached to exactly one BugStage
  project.
- **Installation**: the result of installing a project's GitHub App onto a
  GitHub org, granting it access to a chosen set of repos in that org.
  Identified by GitHub's numeric `installation_id`.
- **Import**: a `repositories` record created from one repo accessible to an
  installation, kept in sync by polling.

## 5. Why per-project Apps, and why no webhooks/callbacks

- **Per-project App, not instance-global config.** A single shared App
  across all BugStage projects would mean one GitHub rate-limit budget and
  one blast radius shared by every project. Scoping the App (and its
  private key) to the project that owns it keeps isolation consistent with
  how every other integration-ish concern in this codebase is already
  project-scoped (`categories`, `labels`, `repositories` all key off
  `project`).
- **No webhooks.** Accepting a webhook means exposing an inbound HTTP
  endpoint on the BugStage instance and verifying a signature on every
  delivery. The instance running this feature may not be reachable from the
  internet at all. Polling trades sync latency for zero inbound surface.
- **No install/OAuth callback.** Same reasoning — even though a callback
  redirect is browser-mediated rather than server-to-server, it still
  requires BugStage to host a reachable endpoint. Instead, the maintainer
  performs the GitHub-side steps (create App, install App, note the
  installation id) entirely on github.com and pastes the one piece of
  resulting state — the installation id — into BugStage by hand. BugStage
  then validates it asynchronously via its own outbound call.

## 6. Data model

### 6.1 New collection: `githubApps`

Scoped to `project`, following the existing per-project collection pattern
(write-gated to maintainers, same as `repositories`/`categories`/`labels`).

| field | type | notes |
|---|---|---|
| `id` | text (system) | same 15-char pattern as other collections |
| `project` | relation → `projects` | `cascadeDelete: true`, required |
| `name` | text | maintainer-facing label, e.g. "Acme Org Mirror" |
| `appId` | text | GitHub App ID, as shown on the App's settings page |
| `appSlug` | text | optional, used only for display / linking to the App's GitHub page |
| `privateKey` | text, **secret/hidden**, encrypted at rest | PEM-encoded App private key, pasted in by the maintainer |
| `status` | select (`draft`, `configured`, `error`) | `configured` only after BugStage verifies the key against GitHub (see §7.2) |
| `lastVerifiedAt` | date | last time `GET /app` succeeded with this key |
| `lastError` | text | surfaced in the UI |
| `createdBy` | relation → `users` | which maintainer registered it |
| `created` / `updated` | autodate | |

No `webhookSecret` field — webhooks are out of scope (§3), and the App must
be created on GitHub with its webhook toggled inactive (§7.1).

### 6.2 New collection: `githubInstallations`

| field | type | notes |
|---|---|---|
| `id` | text (system) | |
| `githubApp` | relation → `githubApps` | `cascadeDelete: true`, required |
| `installationId` | text | pasted in by the maintainer; the only GitHub-side identifier BugStage needs to start |
| `accountLogin` | text | org login, populated by BugStage after verification, not entered by hand |
| `status` | select (`pending`, `connected`, `error`, `access_revoked`) | `pending` until the reconciliation cron (or a manual "Validate now") confirms it |
| `installationToken` | text, **secret/hidden**, encrypted at rest | cached short-lived token, reused until near expiry |
| `tokenExpiresAt` | date | installation tokens are ~1hr-lived; refresh when within a few minutes of expiry |
| `lastReconciledAt` | date | last time the repo list / validity was checked |
| `lastError` | text | |
| `created` / `updated` | autodate | |

Index: unique on (`githubApp`, `installationId`).

### 6.3 New fields on `repositories`

| field | type | notes |
|---|---|---|
| `githubInstallation` | relation → `githubInstallations` | optional; set only for imported repos |
| `githubFullName` | text | `{org}/{repo}` as it exists on GitHub |
| `githubDefaultBranch` | text | branch BugStage fetches and mirrors |
| `importStatus` | select (`importing`, `synced`, `syncing`, `failed`, `access_revoked`) | empty/unset for non-imported repos |
| `lastSyncedSha` | text | SHA last successfully fetched from GitHub's default branch |
| `lastSyncedAt` | date | |
| `lastSyncError` | text | |
| `readOnlyMirror` | bool | true for all imported repos; enforced at the git-transport layer (§7.5) |

`githubInstallation`/import fields are maintainer-writable only, same rule
as the rest of `repositories`' `updateRule`. The existing unique index on
(`project`, `name`) already prevents two repos of the same name in one
project, so a GitHub repo name colliding with an existing BugStage repo
surfaces as a normal create-time validation error — no special-casing
needed beyond that.

## 7. Flows

### 7.1 Registering a GitHub App for a project

1. Maintainer goes to **Project settings → Integrations → New GitHub App**.
2. BugStage shows setup instructions for creating the App directly on
   github.com:
   - Webhook: **inactive** (no URL/secret needed).
   - "Request user authorization (OAuth) during installation": unchecked.
   - Callback URL: leave blank.
   - Repository permissions: `Contents: Read-only`, `Metadata: Read-only`.
   - No event subscriptions needed.
3. Maintainer creates the App, generates a private key on its settings page,
   and pastes the App ID + private key (+ optional slug) into BugStage's
   form. This creates a `githubApps` record with `status: draft`.
4. BugStage immediately attempts to verify the key: sign a JWT, call
   `GET /app`. On success, sets `status: configured` and `lastVerifiedAt`;
   on failure, `status: error` with `lastError` (e.g. malformed key, App ID
   mismatch) surfaced inline — the maintainer fixes and retries.

### 7.2 Installing the App on an org and registering the installation

1. Maintainer installs the App on their GitHub org themselves, entirely on
   github.com (via the App's public install page or the org's own "Install
   App" flow), choosing which repos to grant access to. BugStage is not
   involved in this step.
2. Maintainer copies the resulting installation id (visible in the URL on
   the org's "Installed GitHub Apps" settings page) and pastes it into
   BugStage under the `githubApps` record → **Add installation**. This
   creates a `githubInstallations` record with `status: pending`.
3. Validation happens asynchronously, either by the next reconciliation cron
   tick (§7.4) or immediately via a **"Validate now"** button that runs the
   same check on demand:
   - Mint an installation token for the pasted id using this App's JWT.
   - On success, call `GET /app/installations/{id}` for account info, set
     `accountLogin`, `status: connected`.
   - On failure (id doesn't exist, or isn't an installation of this App),
     set `status: error` with a clear message (e.g. "installation id not
     found for this App").

### 7.3 Importing a repository

1. Once an installation is `connected`, the maintainer opens a repo picker
   in the project's Integrations tab, backed by `GET /installation/repositories`
   using a fresh/cached installation token.
2. Picking a repo creates a `repositories` record with `githubInstallation`,
   `githubFullName`, `githubDefaultBranch` set, `importStatus: importing`,
   `readOnlyMirror: true`.
3. `hooks/syncRepositoryOnDisk.go`'s `OnRecordAfterCreateSuccess("repositories")`
   handler (currently always `git.PlainInit`s a fresh repo — see existing
   lines 23-33) gains a branch: if the record has a `githubInstallation`,
   clone from `https://x-access-token:{token}@github.com/{githubFullName}.git`
   using `go-git` (already a dependency) instead of initializing empty.
4. On success: `importStatus: synced`, `lastSyncedSha`/`lastSyncedAt` set.
   On failure (clone error, repo too large, timeout): `importStatus: failed`,
   `lastSyncError` set; the maintainer can retry from the UI.

### 7.4 Ongoing sync — two cron jobs, no webhooks

Both registered the same way existing cron jobs already are in this codebase
(`app.Cron().Add(...)`, see `hooks/notificationsProcess.go:23`,
`hooks/bans.go:27`, `hooks/gitWebApis.go:38`).

**Content sync** (e.g. every 10 minutes, batched/round-robined so a large
number of imported repos doesn't spike every tick):
- For each `repositories` record with `importStatus` not `access_revoked`,
  use its installation's cached token (minting/refreshing only if expired)
  to `git fetch` the default branch and fast-forward the local ref.
- Unlike an outbound mirror, an upstream force-push is expected and normal
  here: if the fetch is non-fast-forward, force-update the local mirror ref
  rather than failing — GitHub is the source of truth for an import.
- On success: `importStatus: synced`, update `lastSyncedSha`/`lastSyncedAt`.
- On failure: `importStatus: failed`, `lastSyncError` set; retried next tick
  rather than immediately retried in-loop.

**Reconciliation** (less frequent, e.g. hourly):
- For each `githubInstallations` record, attempt a token mint + call
  `GET /installation/repositories`.
- A failed mint (404/410/suspended) flips the installation to
  `access_revoked`/`error`; all its imported repos flip to
  `importStatus: access_revoked`, surfaced in the UI, and content sync skips
  them.
- A repo that disappears from the installation's accessible list but still
  has a `repositories` record flips that repo to `access_revoked`
  individually (the installation itself may still be fine — access to one
  repo can be revoked independently).
- This is the polling replacement for the `installation` /
  `installation_repositories` webhook events this spec deliberately avoids.

### 7.5 Imported repos are read-only in BugStage

Since content flows one way (GitHub → BugStage), a local push to an
imported repo would silently diverge from the upstream the next time content
sync runs and force-updates the ref. `readOnlyMirror: true` must be checked
by the existing git transport handlers (`hooks/gitOverSSH.go`,
`hooks/gitOverHTTP.go`, `hooks/gitWebApis.go`) and reject pushes to such
repos with a clear error rather than accepting them and having them
overwritten on the next sync tick.

## 8. UI surfaces

- **Project settings → Integrations tab**: list of `githubApps` (name,
  status, "Add installation" action); per App, list of `githubInstallations`
  (org login, status, "Validate now", "Browse repos to import").
- **Repo picker modal**: repos visible to a connected installation, with
  already-imported ones shown as such (disabled from re-import).
- **Repository manage modal**: for imported repos, a read-only "Mirrored
  from GitHub" section — upstream URL, import/sync status badge, last
  synced commit + timestamp, last error (if any), manual "Sync now" action.

## 9. Permissions

All `githubApps`/`githubInstallations` writes and repo-import actions are
maintainer-only, consistent with every other project-scoped collection's
`createRule`/`updateRule` (`@request.auth.maintainers_via_user.id ?!= ""`).
Regular/anonymous users can at most view import status + upstream URL on
non-private repos, same visibility rule already used for
`repositories.viewRule`.

## 10. Security considerations

- `privateKey` (on `githubApps`) and `installationToken` (on
  `githubInstallations`) are hidden/secret fields, encrypted at rest, never
  returned by any list/view API response.
- No inbound HTTP endpoints are introduced by this feature at all — no
  webhook route, no callback route — which removes an entire class of
  signature-verification and CSRF concerns that an inbound flow would carry.
- Installation tokens are minted with the minimum permission set
  (`Contents: Read-only`, `Metadata: Read-only`) — BugStage never requests
  write access to anything on GitHub for this feature.
- Deleting a `githubApps` or `githubInstallations` record cascade-deletes
  dependent records (consistent with `cascadeDelete: true` used elsewhere)
  but never calls out to GitHub to uninstall/revoke anything remotely —
  that's a GitHub-side action the maintainer takes if desired.

## 11. Edge cases

- **Installation id pasted incorrectly or for a different App:** caught at
  validation time (§7.2), surfaced as `status: error` with a specific
  message; never silently treated as connected.
- **Repo removed from the installation's grant, or installation
  suspended/deleted on GitHub:** caught by the reconciliation cron (§7.4),
  not instantly — there is a window (bounded by the reconciliation interval)
  where BugStage doesn't yet know access was revoked. Acceptable trade-off
  for avoiding webhooks; worth surfacing the reconciliation interval in the
  UI so maintainers understand the lag.
- **Name collision on import** (GitHub repo name already used by another
  repo in the same BugStage project): rejected by the existing
  `(project, name)` unique index at create time; maintainer must rename
  during import.
- **Repo too large / fetch timeout:** `importStatus: failed` with a
  descriptive `lastSyncError`; should respect a configurable timeout
  similar in spirit to the existing `BUGSTAGE_SMART_HTTP_MAX_EXEC_TIME`
  pattern (`hooks/gitOverHTTP.go:31`).
- **Upstream default branch renamed:** next sync tick fails against the old
  `githubDefaultBranch`; reconciliation (or a manual re-check) should detect
  the new default branch and update the field rather than requiring the
  maintainer to re-import.
- **Project deleted:** `githubApps`/`githubInstallations` cascade-delete
  with the project; imported repos' on-disk git directories are cleaned up
  by the existing `OnRecordAfterDeleteSuccess("repositories")` handler in
  `hooks/syncRepositoryOnDisk.go` (lines 15-21), unchanged.

## 12. Rollout

- Fully opt-in and project-scoped — existing projects are unaffected until
  a maintainer visits the new Integrations tab and registers an App.
- No instance-level feature flag is needed (unlike an outbound-mirroring
  feature, there's no shared App-client-id/secret to configure at the
  instance level to begin with — see §5).

## 13. Open questions (need a decision before implementation)

- **OQ-1:** Content-sync interval and batching strategy — fixed interval for
  all repos vs. staggered/round-robin for installations with many repos?
  Spec above assumes ~10 minutes with batching, but the right number depends
  on expected installation sizes.
- **OQ-2:** Should a project be limited to exactly one `githubApps` record,
  or allowed several (e.g. one per external org)? A single App can itself be
  installed on multiple orgs, which may cover most cases without needing
  more than one App per project.
- **OQ-3:** Should `readOnlyMirror` ever be toggleable off (letting a
  maintainer "fork" an imported repo into a normal, independently-writable
  BugStage repo, detaching it from sync)? Spec above assumes imports stay
  read-only for their lifetime; detaching would need an explicit, separate
  action.
- **OQ-4:** Should failed content syncs (§7.4) alert maintainers via the
  existing notifications system after N consecutive failures, the same way
  the (removed) outbound-mirroring draft proposed for push failures?
