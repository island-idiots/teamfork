# Spec: Mirroring a GitHub Org's Repos into TeamFork Projects via a GitHub App

Status: Implemented (backend; UI not yet built)
Date: 2026-12-22

## 1. Summary

A TeamFork instance connects to a single GitHub org via a single GitHub App,
configured entirely through instance environment variables — no database
record represents the connection at all. That one org is the instance's
single source of mirrorable repos — any project can pick repos from it and
import them in as TeamFork `repositories`, grouping that org's repos across
whichever projects make sense. This is one-way, pull-only mirroring
(GitHub → TeamFork). There is no outbound sync — TeamFork never pushes to
GitHub, and does not need to be reachable from the public internet to
operate.

## 2. Goals

- One GitHub App + one org installation per TeamFork instance, configured
  entirely via env vars — not a per-project resource, and not a database
  record at all.
- **Any** project can import repos from that org — multiple projects can
  group different repos (or even the same repo, independently) from the
  same org.
- Setup requires no inbound HTTP surface from TeamFork: no webhook endpoint,
  no OAuth-style redirect/callback endpoint. Every interaction with GitHub is
  an outbound call TeamFork initiates. This lets TeamFork run on a fully
  local/private instance with no public ingress.
- A maintainer can pick specific repos from the org to import into any
  project; each becomes a `repositories` record kept up to date by
  periodically fetching from GitHub (cron-polled, not webhook-driven).
- Maintainers can see import/sync status (importing / syncing / synced /
  failed / access revoked), the upstream GitHub URL, and last-synced commit,
  and can trigger an on-demand re-check instead of waiting for the next cron
  tick.
- Repeated sync failures for a given repo alert maintainers instead of
  failing silently forever.

## 3. Non-goals (out of scope for this spec)

- Outbound mirroring (TeamFork → GitHub/GitLab) — a separate concern, not
  addressed here.
- More than one GitHub org per instance. If a second org is ever needed,
  that's a deliberate future extension, not something this design leaves a
  half-built door open for.
- Any GitHub webhook integration. No `push`, `installation`, or
  `installation_repositories` event handling. All change detection is via
  polling.
- Any GitHub OAuth / App-install HTTP callback hosted by TeamFork. Installing
  the App and obtaining the installation id happens entirely on github.com;
  an operator copies the installation id into the instance's env config by
  hand.
- Two-way sync (issues/PRs on GitHub are not reflected into TeamFork
  discussions).
- Mirroring tags or releases (every branch is mirrored, see §7.2/§7.3, but
  tags/releases are out of scope for this spec).
- Making an imported repo writable from TeamFork — imports are permanent
  read-only mirrors of an upstream source (see §7.4).
- GitLab support.

## 4. Terminology

- **The GitHub App**: a single, instance-wide GitHub App registration (App
  ID + private key), created manually on github.com and configured into
  TeamFork via environment variables.
- **The installation**: the result of installing the App onto the instance's
  one GitHub org, identified by GitHub's numeric `installation_id`, also
  configured via an env var. There is no database representation of "the
  installation" at all — see §6.1/§6.2.
- **Import**: a `repositories` record, belonging to one project, created
  from one repo accessible to the installation, kept in sync by polling.

## 5. Why pure env-var config, and why no webhooks/callbacks

- **One instance-wide App + org, not per-project, not a database record.**
  TeamFork's existing permission model already treats "maintainer" as an
  instance-wide role (see `migrations/1797883116_maintainer_bool_field.go`
  — any maintainer can manage any project's
  `repositories`/`categories`/`labels`), not a per-project one. The GitHub
  connection follows the same shape: one App, one org, shared by every
  project. Keeping it entirely in env vars — alongside the App
  ID/private key, which already had to live there since there's no safe
  place in the database for a private key — means there is exactly one way
  this instance talks to GitHub, configured once at deploy time, with
  nothing to create, delete, or get into an inconsistent state via the API.
  An earlier draft modeled the installation as a database singleton row;
  that added a create/delete/guard-hook surface for information that's
  genuinely static configuration, not applicaton data.
- **No webhooks.** Accepting a webhook means exposing an inbound HTTP
  endpoint on the TeamFork instance and verifying a signature on every
  delivery. The instance running this feature may not be reachable from the
  internet at all. Polling trades sync latency for zero inbound surface.
- **No install/OAuth callback.** Same reasoning — even a browser-mediated
  redirect still requires TeamFork to host a reachable endpoint. Instead, an
  operator performs the GitHub-side steps (install the App on the org, note
  the installation id) entirely on github.com and puts the resulting id into
  the instance's env config directly.

## 6. Data model

### 6.1 Instance config (env vars — this is the entire "data model" for the connection itself)

| var | notes |
|---|---|
| `TEAMFORK_GITHUB_APP_ID` | the App's numeric ID |
| `TEAMFORK_GITHUB_APP_PRIVATE_KEY` | PEM-encoded private key content, generated on the App's GitHub settings page |
| `TEAMFORK_GITHUB_INSTALLATION_ID` | the numeric installation id from installing the App on the org (visible in the URL on the org's "Installed GitHub Apps" settings page) |

Read the same way other instance config already is in this codebase (plain
`os.Getenv`, see `hooks/githubApp.go`, pattern matching
`hooks/gitOverHTTP.go:31,36`). Nothing GitHub-related is stored in the
database. `githubMirroringConfigured()` is true only once all three are set;
until then the feature's startup check, cron jobs, and API routes all no-op
or return a clear "not configured" error rather than doing anything partial.

### 6.2 Runtime status — in-memory cache, not persisted

Whether the org connection is currently working (`connected`/`error`),
its account login, and the last error/reconciliation time are **not**
stored in the database either — there's nothing to create or delete, so
there's nothing to keep consistent across restarts. Instead
`hooks/githubMirror.go` keeps a small mutex-guarded in-memory struct
(`githubInstallationStatus`), refreshed by:

- once, automatically, at server startup (`app.OnServe()`) if
  `githubMirroringConfigured()`, so the status isn't blank until the first
  cron tick;
- the hourly reconciliation cron (§7.3);
- the on-demand `POST /api/github/installation/validate` endpoint (§7.3).

`GET /api/github/installation` reads the current cached value (or
`{"status": "unconfigured"}` if the env vars aren't set). A restart simply
means the cache is empty until the next startup reconciliation run — no
migration, no stale row to clean up.

### 6.3 New fields on `repositories`

| field | type | notes |
|---|---|---|
| `githubFullName` | text | `{org}/{repo}` as it exists on GitHub; non-empty is what marks a repo as a GitHub import |
| `githubDefaultBranch` | text | the branch TeamFork's HEAD points at; every branch is mirrored regardless (see §7.3), this just marks which one is "the" default for display/HEAD purposes |
| `importStatus` | select (`importing`, `synced`, `syncing`, `failed`, `access_revoked`) | empty/unset for non-imported repos |
| `lastSyncedSha` | text | SHA last successfully fetched from GitHub's default branch |
| `lastSyncedAt` | date | |
| `lastSyncError` | text | |
| `consecutiveSyncFailures` | number | incremented on each failed content-sync attempt, reset to 0 on success; drives the alerting in §7.3 |
| `readOnlyMirror` | bool | true for all imported repos; enforced at the git-transport layer (§7.4), permanent for the lifetime of the import |

Import fields are maintainer-writable only, same rule as the rest of
`repositories`' `updateRule`. The existing unique index on (`project`,
`name`) already prevents two repos of the same name in one project, so a
GitHub repo name colliding with an existing TeamFork repo surfaces as a
normal create-time validation error.

### 6.4 New collection: `githubSyncNotifications`

Plugs into the existing per-type notification pattern (`releaseNotifications`,
`discussionNotifications`, `commentNotifications` — see
`hooks/notificationsCreate.go`, `hooks/notificationsProcess.go`), so repeated
sync failures surface the same way other alerts already do (in-app +
batched email).

| field | type | notes |
|---|---|---|
| `id` | text (system) | |
| `user` | relation → `users` | a maintainer being alerted |
| `repository` | relation → `repositories`, `cascadeDelete: true` | the failing import |
| `message` | text | human-readable failure summary |
| `read` | bool | |
| `processed` | bool | consumed by the same batch-email cron as the other notification types |
| `created` / `updated` | autodate | |

`listRule`/`viewRule`: `user = @request.auth.id`. `updateRule`: same pattern
as `releaseNotifications` — a user may only toggle `read` on their own
notification. `createRule`/`deleteRule`: unset (server-only).

## 7. Flows

### 7.1 Setting up the App and the org installation

1. An operator creates the GitHub App directly on github.com (once, for the
   whole instance): Webhook **inactive**, no callback URL, "Request user
   authorization (OAuth) during installation" unchecked, permissions
   `Contents: Read-only` + `Metadata: Read-only`, no event subscriptions.
2. An operator installs the App on the org themselves, entirely on
   github.com, choosing which repos to grant access to.
3. The App ID, a generated private key, and the resulting installation id
   are set as `TEAMFORK_GITHUB_APP_ID` / `TEAMFORK_GITHUB_APP_PRIVATE_KEY` /
   `TEAMFORK_GITHUB_INSTALLATION_ID` in the instance's environment, and the
   process is (re)started — same deploy workflow as any other TeamFork env
   var.
4. On startup, TeamFork automatically validates the connection (§6.2):
   mints an installation token, calls `GET /app/installations/{id}` for
   account info, and caches `status: connected` + `accountLogin`. On
   failure (bad id, App not installed there, etc.) it caches `status: error`
   with a clear message instead.
5. A maintainer can re-check anytime via **`POST /api/github/installation/validate`**
   without restarting the process, or just read the cached result via
   **`GET /api/github/installation`**.

### 7.2 Importing a repository into a project

1. Once the installation is `connected`, a maintainer opens a repo picker
   from within **any** project — the picker lists repos from the org via
   `GET /installation/repositories` using a freshly minted installation
   token.
2. Picking a repo creates a `repositories` record (under that project) with
   `githubFullName`, `githubDefaultBranch` set, `importStatus: importing`,
   `readOnlyMirror: true`.
3. `hooks/syncRepositoryOnDisk.go`'s `OnRecordAfterCreateSuccess("repositories")`
   handler (previously always `git.PlainInit`s a fresh repo) branches: if
   `githubFullName` is set, it initializes an empty repo with HEAD pointed at
   `githubDefaultBranch`, then fetches **every branch** from
   `https://x-access-token:{token}@github.com/{githubFullName}.git` using
   `go-git` (already a dependency) — see §7.3's `fetchAllGithubBranches` for
   the actual refspec. Done asynchronously (`routine.FireAndForget`) so a
   slow/large upstream fetch doesn't block the create request.
4. On success: `importStatus: synced`, `lastSyncedSha`/`lastSyncedAt` set
   (the default branch's SHA — see §6.3). On failure (fetch error, repo too
   large, timeout): `importStatus: failed`, `lastSyncError` set; the
   maintainer can retry.
5. The same GitHub repo can be imported into more than one project
   independently (two separate `repositories` records, each syncing on its
   own) — nothing in this design prevents it.

### 7.3 Ongoing sync — two cron jobs, no webhooks

Both registered the same way existing cron jobs already are in this codebase
(`app.Cron().Add(...)`, see `hooks/notificationsProcess.go:23`,
`hooks/bans.go:27`, `hooks/gitWebApis.go:38`), in `hooks/githubMirror.go`.
Both no-op immediately if `githubMirroringConfigured()` is false.

**Content sync** (every 5 minutes, fixed, no batching for now):
- Checks the cached installation status (§6.2); no-ops if it isn't
  `connected` (reconciliation owns fixing that).
- Mints **one** installation token for the whole tick, reused across every
  imported repo.
- For each `repositories` record with `githubFullName != ''` and
  `importStatus` not `access_revoked`/`importing`, mirrors **every branch**,
  not just the default one: `fetchAllGithubBranches` (`hooks/githubMirror.go`)
  fetches with refspec `+refs/heads/*:refs/heads/*` against an anonymous
  (unconfigured, never persisted) remote built fresh from the current
  installation token, with `Force: true` and `Prune: true` — so a branch
  deleted upstream is deleted locally too, and this one fetch call is reused
  verbatim for both the initial import (§7.2) and every sync tick.
- An upstream force-push is expected and normal here: if the fetch is
  non-fast-forward, force-update rather than failing — GitHub is the source
  of truth for an import.
- `lastSyncedSha` still tracks specifically the default branch's tip (not
  all branches) - it's a single-value "did the headline branch change"
  signal for the UI, not a full mirror manifest.
- On success: `importStatus: synced`, update `lastSyncedSha`/`lastSyncedAt`,
  reset `consecutiveSyncFailures` to 0.
- On failure: `importStatus: failed`, `lastSyncError` set,
  `consecutiveSyncFailures` incremented; retried next tick. Once
  `consecutiveSyncFailures` reaches 3 (~15 minutes of sustained failure at
  the 5-minute interval), create a `githubSyncNotifications` row for every
  maintainer, once per failure streak — not re-sent on every tick past the
  threshold. The streak resets (and re-arms the alert) the next time a sync
  for that repo succeeds.

**Reconciliation** (less frequent, e.g. hourly, plus once at startup — §6.2):
- Attempts a token mint + call `GET /installation/repositories`.
- A failed mint (404/410/suspended) caches `status: error` and flips every
  imported repo instance-wide to `importStatus: access_revoked`, since every
  import depends on this one installation.
- A repo that disappears from the org's accessible list but still has a
  `repositories` record flips that repo to `access_revoked` individually
  (access to one repo can be revoked independently of the whole
  installation).
- This is the polling replacement for the `installation` /
  `installation_repositories` webhook events this spec deliberately avoids.

**On-demand equivalents** (no waiting for the next tick):
- `GET /api/github/installation` — reads the cached status.
- `POST /api/github/installation/validate` — runs the reconciliation logic
  once, immediately, and returns the refreshed status.
- `POST /api/github/repositories/{id}/sync` — runs the content-sync logic
  for one repo, immediately.

All three are maintainer-only (`hooks/githubMirror.go`'s
`requireMaintainerAuthMiddleware`, which also allows superuser auth).

### 7.4 Imported repos are read-only in TeamFork

Since content flows one way (GitHub → TeamFork), a local push to an imported
repo would silently diverge from the upstream the next time content sync
runs and force-updates the ref. `readOnlyMirror: true` is checked before
accepting a push. TeamFork's only write-capable git transport is
`git-receive-pack` over SSH (`hooks/gitOverSSH.go`) — the smart HTTP
transport (`hooks/gitOverHTTP.go`) already only serves `git-upload-pack`
(read), so no push path exists there to begin with. `serveGitCommand` in
`hooks/gitOverSSH.go` looks up the target repo (via the shared
`findRepositoryByPath` helper) before dispatching a `git-receive-pack`
command and rejects it outright if `readOnlyMirror` is true.

## 8. UI surfaces (not yet built — backend only so far)

- **Instance-level "GitHub connection" admin view**: reads
  `GET /api/github/installation` (org login, status, last error) with a
  "Validate now" button. Purely informational/diagnostic — there's nothing
  to create or edit here since the connection itself is env-var config, not
  a record.
- **Project settings → Integrations tab**: a repo picker sourced from the
  org, plus the list of repos already imported into this project.
- **Repository manage modal**: for imported repos, a read-only "Mirrored
  from GitHub" section — upstream URL, import/sync status badge, last
  synced commit + timestamp, last error (if any), manual "Sync now" button
  (calls the endpoint in §7.3).

## 9. Permissions

Repo-import actions on `repositories`, and all `/api/github/*` routes, are
maintainer-only, consistent with every other maintainer-gated collection in
this codebase (`@request.auth.maintainer = true`). Regular/anonymous users
can at most view import status + upstream URL on non-private repos, same
visibility rule already used for `repositories.viewRule`.
`githubSyncNotifications` follow the same per-user visibility rule as the
other notification collections.

## 10. Security considerations

- The App private key and the installation id never enter the database —
  both are process-env secrets/config only.
- Installation tokens are never persisted — minted on demand, held in memory
  for the duration of one cron run (or one on-demand request), then
  discarded.
- No inbound HTTP endpoints are introduced by this feature — no webhook
  route, no callback route — which removes an entire class of signature-
  verification and CSRF concerns an inbound flow would carry.
- Installation tokens are minted with the minimum permission set
  (`Contents: Read-only`, `Metadata: Read-only`) — TeamFork never requests
  write access to anything on GitHub for this feature.
- Rotating/removing the org connection is purely an env-var + restart
  operation — it never calls out to GitHub to uninstall/revoke anything
  remotely.

## 11. Edge cases

- **Installation id misconfigured, or for a different App:** caught at the
  startup/reconciliation check, cached as `status: error` with a specific
  message; never silently treated as connected.
- **Repo removed from the org's grant, or the installation
  suspended/deleted on GitHub:** caught by the reconciliation cron (§7.3),
  not instantly — there is a window (bounded by the reconciliation interval,
  or closed early via the on-demand validate endpoint) where TeamFork
  doesn't yet know access was revoked. Acceptable trade-off for avoiding
  webhooks.
- **Env vars changed/removed while repos still import:** there's no delete
  hook to fire (nothing in the database to delete), but the next content
  sync or reconciliation tick will see `githubMirroringConfigured() ==
  false` or a failed token mint and flip affected repos to
  `access_revoked` accordingly.
- **Name collision on import** (GitHub repo name already used by another
  repo in the same TeamFork project): rejected by the existing
  `(project, name)` unique index at create time; maintainer must rename
  during import.
- **Same GitHub repo imported into two different projects:** allowed by
  design (§7.2) — each import is an independent `repositories` record with
  its own sync status.
- **Repo too large / fetch timeout:** `importStatus: failed` with a
  descriptive `lastSyncError`; both the clone and the content-sync fetch run
  under a 5-minute context timeout (`hooks/githubMirror.go`).
- **Upstream default branch renamed:** next sync tick fails against the old
  `githubDefaultBranch`; reconciliation (or a manual re-check) should detect
  the new default branch and update the field rather than requiring the
  maintainer to re-import. *(Not yet implemented — currently requires a
  manual field update.)*
- **Project deleted:** imported repos' on-disk git directories are cleaned
  up by the existing `OnRecordAfterDeleteSuccess("repositories")` handler in
  `hooks/syncRepositoryOnDisk.go`, unchanged.

## 12. Rollout

- Fully opt-in — existing instances/projects are unaffected until all three
  env vars are configured.
- Instance-level-feature-flagged by construction: leaving any of
  `TEAMFORK_GITHUB_APP_ID`/`TEAMFORK_GITHUB_APP_PRIVATE_KEY`/`TEAMFORK_GITHUB_INSTALLATION_ID`
  unset keeps the feature fully dormant (cron jobs and startup check no-op).

## 13. Decisions log

- **Single instance-wide GitHub App + org installation, entirely via env
  vars** (§5, §6.1). Supersedes two earlier drafts: a per-project App model,
  and (more recently) a global App with the installation modeled as a
  database singleton row. The installation id is deploy-time configuration,
  not application data with a lifecycle — there's nothing to create,
  validate-and-store, or delete via the API.
- **Runtime connection status is an in-memory cache, not persisted**
  (§6.2). Refreshed at startup, hourly, and on-demand; a restart just means
  an empty cache until the next refresh, not a stale database row.
- **Content-sync interval: 5 minutes, fixed, no batching for now** (§7.3).
  Simple starting point; revisit interval and batching/round-robin once real
  installation sizes are known.
- **Mirrors stay read-only permanently** (§7.4, §6.3). No "detach and make
  writable" action — if that's ever needed it's a separate, explicit future
  feature, not a toggle on the existing import.
- **Repeated sync failures alert maintainers** (§7.3, §6.4). After 3
  consecutive failed content-sync ticks for a repo, raise a notification via
  a new `githubSyncNotifications` collection wired into the existing
  notification batching system, once per failure streak.
- **No webhooks, no hosted callbacks** (§5). All status detection is via
  polling, with on-demand "validate now" / "sync now" endpoints for
  immediate checks instead of waiting on cron.
- **Every branch is mirrored, not just the default** (§7.2, §7.3).
  `fetchAllGithubBranches` fetches `+refs/heads/*:refs/heads/*` with
  `Prune: true`, so a branch deleted upstream disappears locally too. This
  replaced the original single-branch `PlainCloneContext`
  `ReferenceName`/`SingleBranch` approach, which was incompatible with
  mirroring more than one branch - imports and ongoing syncs now share one
  fetch implementation instead of cloning differently from how they sync.
  Verified in isolation against a local multi-branch repo (the real test
  org's repos only had one branch each, which couldn't have distinguished
  old vs. new behavior): both branches appear after the first fetch, and a
  branch deleted upstream is removed locally on the next fetch.
- **Backend manually verified end-to-end**, twice (once per data-model
  iteration), against a real GitHub App and a real test org/repo: env-var
  config, automatic startup validation, JWT signing, installation token
  minting, async clone, content re-sync, and read-only push rejection over
  SSH all confirmed working.

No open questions at this time — revisit this section if new ones surface
during implementation, including when UI work starts (§8).
