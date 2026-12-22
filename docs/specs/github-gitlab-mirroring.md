# Spec: Per-Project GitHub/GitLab Mirroring via OAuth

Status: Draft
Date: 2026-12-21

## 1. Summary

Let a maintainer connect a project in BugStage to a GitHub or GitLab account via
OAuth. Once connected, BugStage provisions an organization/group on the remote
provider dedicated to that project. Individual repositories within the project
can then opt in to "mirroring": once opted in, BugStage creates the
corresponding repo in the remote org/group, and every merge to the repo's main
branch is pushed to it. This is one-way (BugStage → remote), push-only
mirroring — not two-way sync.

## 2. Goals

- A project can hold one or more OAuth connections to GitHub and/or GitLab.
- Connecting OAuth automatically provisions a remote org/group for the
  project (capability caveats below — see §7).
- Mirroring is opt-in **per repository**, off by default.
- Turning mirroring on for a repo is what causes the remote repo to be
  created — never before.
- Every push that lands on a mirrored repo's main branch in BugStage is
  propagated to the matching remote repo's main branch.
- Maintainers can see mirror status (synced / pending / failed) and the
  remote URL from the BugStage UI.

## 3. Non-goals (out of scope for this spec)

- Two-way sync (PRs/issues opened on GitHub/GitLab are not reflected back
  into BugStage discussions).
- Mirroring branches other than main, tags, or releases.
- Mirroring on every push to every branch — only merges that land on main.
- Importing an existing GitHub/GitLab repo's history *into* BugStage.
- Per-user OAuth (this is a maintainer/project-level integration, distinct
  from BugStage's existing end-user OAuth2 login support, which uses
  PocketBase's built-in `_externalAuths` for authentication only).

## 4. Terminology

- **Connection**: a stored OAuth grant from a project to a GitHub or GitLab
  account/installation, plus the remote org/group it owns.
- **Provider**: `github` or `gitlab`.
- **Remote namespace**: a GitHub Organization or GitLab Group that acts as
  the home for all mirrored repos belonging to one BugStage project.
- **Mirroring**: the act of pushing main-branch merges from a BugStage repo
  to a remote repo inside the project's remote namespace.

## 5. Provider capability differences (important constraint)

This directly affects whether "organizations are created automatically" is
achievable as literally stated:

| Capability | GitHub | GitLab |
|---|---|---|
| Create a new group/org via API using an OAuth token | **Not supported.** GitHub has no public API to create an Organization; orgs are created through the billing/signup web flow only (Enterprise SCIM APIs are a separate, unrelated capability). | Supported — `POST /groups` works with an OAuth token that has the `api` scope. |
| Create a repo inside an existing org/group via API | Supported, if the token/App installation has admin rights on that org. | Supported. |
| App-level installation scoped to one org (least privilege) | Supported via a **GitHub App** (installed into an org by an org owner). Plain OAuth Apps act as the authorizing *user*, not an org, and can't be scoped to just one org. | N/A — GitLab OAuth Apps can request group-scoped tokens directly. |

**Recommendation:** Use a **GitHub App** (not a plain GitHub OAuth App) for
the GitHub integration, and treat "automatic org creation" as:
- **GitLab:** fully automatic — BugStage creates a new group named after the
  project the moment the OAuth connection completes.
- **GitHub:** BugStage cannot create the Organization itself. The connect
  flow must have the maintainer either (a) pick an existing org they
  administer during the GitHub App install flow, or (b) BugStage creates the
  org-equivalent by using the authorizing user's personal account namespace
  as a fallback if no org is selected. The spec below assumes (a) as the
  primary path and flags (b) as a fallback decision for the user to confirm
  before implementation (see §13, open question OQ-1).

## 6. Data model

### 6.1 New collection: `gitConnections`

Mirrors the existing per-project pattern (`categories`, `labels`,
`repositories`), all scoped to a `project` relation, write-gated to
maintainers the same way those collections are
(`@request.auth.maintainers_via_user.id ?!= ""`).

| field | type | notes |
|---|---|---|
| `id` | text (system) | same 15-char pattern as other collections |
| `project` | relation → `projects` | `cascadeDelete: true`, required |
| `provider` | select (`github`, `gitlab`) | required, immutable after create |
| `status` | select (`pending`, `connected`, `revoked`, `error`) | |
| `remoteNamespaceId` | text | org id (GitHub) or group id (GitLab) |
| `remoteNamespaceSlug` | text | org/group slug, used for display + URL building |
| `remoteNamespaceUrl` | text | convenience link for the UI |
| `installationId` | text | GitHub App installation id (GitHub only, empty for GitLab) |
| `accessToken` | text, **secret/hidden**, encrypted at rest | short-lived for GitHub App (installation token, refreshed per-use); long-lived OAuth token for GitLab |
| `refreshToken` | text, **secret/hidden**, encrypted at rest | GitLab OAuth refresh token; unused for GitHub App flow |
| `tokenExpiresAt` | date | used to decide when to refresh |
| `connectedBy` | relation → `users` | which maintainer performed the OAuth flow |
| `lastError` | text | human-readable, surfaced in UI |
| `created` / `updated` | autodate | |

Index: unique on (`project`, `provider`) — one connection per provider per
project to start (see OQ-3 on whether multiple connections per provider
should be allowed later).

`accessToken`/`refreshToken` must never be exposed via the API — field-level
`hidden`/write-only, readable only by server-side hooks, and encrypted at
rest using the app's existing encryption key material (the same mechanism
PocketBase already uses for its own sensitive settings fields).

### 6.2 New fields on `repositories`

| field | type | notes |
|---|---|---|
| `mirrorConnection` | relation → `gitConnections` | optional; which connection to mirror through |
| `mirrorEnabled` | bool | the toggle; default `false` |
| `mirrorRemoteId` | text | id of the created remote repo, empty until created |
| `mirrorRemoteUrl` | text | clone/web URL of the remote repo, for display |
| `mirrorStatus` | select (`disabled`, `creating`, `synced`, `syncing`, `failed`) | drives the UI badge |
| `mirrorLastSyncedCommit` | text | SHA last successfully pushed to the remote main |
| `mirrorLastSyncedAt` | date | |
| `mirrorLastError` | text | |

`mirrorConnection` + `mirrorEnabled` are maintainer-writable only, same rule
as the rest of `repositories`' `updateRule`.

## 7. Flows

### 7.1 Connecting a provider to a project

1. Maintainer opens **Project settings → Integrations** (new tab, sits
   alongside the existing project upsert modal).
2. Maintainer clicks "Connect GitHub" or "Connect GitLab".
3. BugStage redirects to the provider's OAuth/App-install consent screen,
   with `state` bound to the project id (CSRF-safe, short-lived, signed).
4. Provider redirects back to a new callback endpoint, e.g.
   `/api/integrations/{provider}/callback`.
5. BugStage exchanges the code for a token (GitLab) or records the
   installation id (GitHub App), creates a `gitConnections` record with
   `status: pending`.
6. **Org/group provisioning:**
   - GitLab: BugStage calls `POST /groups` with a name/slug derived from the
     project's `name` field (already unique + slug-safe per the existing
     `projects.name` pattern `^[a-z0-9\_\-]+$`), falling back to
     `{name}-1`, `{name}-2`... on slug collision. On success, sets
     `remoteNamespaceId/Slug/Url` and `status: connected`.
   - GitHub: the org was selected during the App-install step in (3); no
     further create call is made. BugStage reads the selected org from the
     installation callback payload and sets `status: connected`.
7. Any failure here (including the GitHub "no org available" case) sets
   `status: error` with `lastError` and is surfaced inline in the
   Integrations tab — it does not silently succeed.

### 7.2 Enabling mirroring on a repository

1. In the repo's manage modal (`repositoriesManageModal.js`), a new
   "Mirroring" section appears only if the project has at least one
   `connected` `gitConnections` record.
2. Maintainer picks a connection (if more than one) and flips "Mirror to
   {provider}" on.
3. On save, a server hook (`OnRecordAfterUpdateSuccess("repositories")`,
   mirroring the existing `SyncRepositoryOnDisk` pattern) sees
   `mirrorEnabled` transition `false → true` and:
   - Sets `mirrorStatus: creating`.
   - Calls the provider API to create a repo named after the BugStage repo's
     `name` inside the connection's remote namespace.
   - Stores `mirrorRemoteId`/`mirrorRemoteUrl`, sets `mirrorStatus: synced`
     once the current state of main has been pushed (full history push,
     see §7.3).
4. Toggling mirroring **off** stops future pushes but, by default, does not
   delete the remote repo (destructive remote deletes should require an
   explicit separate confirmation — see OQ-4).

### 7.3 Mirroring a merge to main

Trigger point: wherever BugStage currently finalizes a push that updates a
repo's main branch ref. This is inside the existing git transport handling
(`hooks/gitOverSSH.go`, `hooks/gitOverHTTP.go`, `hooks/gitWebApis.go`), which
already has access to the `core.App`, the repository record, and the
on-disk `go-git` repo at `RepositoriesDir(app)/{repo.Id}`.

1. After a push updates `refs/heads/main` (or the project/repo's configured
   default branch) on a repo with `mirrorEnabled: true` and
   `mirrorStatus != disabled`:
   - Enqueue an async mirror job (don't block the pusher's `git push` on
     network calls to GitHub/GitLab) — reuse whatever background job
     mechanism exists for the `notificationsProcess.go`-style deferred work,
     or a simple in-process queue if none exists yet.
   - Job sets `mirrorStatus: syncing`, pushes the updated `main` ref to the
     remote repo over HTTPS using the connection's current token as the
     Basic/Bearer credential (`go-git`'s remote push, matching the
     dependency already in `go.mod`).
   - On success: `mirrorStatus: synced`, `mirrorLastSyncedCommit` set to the
     new main SHA, `mirrorLastSyncedAt: now`.
   - On failure: `mirrorStatus: failed`, `mirrorLastError` set, retry with
     backoff (e.g. 3 attempts), then surface as a maintainer-visible
     notification (piggybacking on the existing notifications system) if
     all retries fail.
2. Token refresh: if the GitLab token is expired/near-expiry, refresh before
   pushing. For GitHub, mint a fresh short-lived installation token for the
   push (GitHub App installation tokens are ~1hr-lived by design).

## 8. UI surfaces

- **Project settings → Integrations tab** (new): list of connections
  (provider, remote namespace, status, "Reconnect"/"Disconnect" actions).
- **Repository manage modal**: "Mirroring" section — toggle, connection
  picker (if multiple), status badge, remote URL link, last synced commit +
  timestamp, last error (if any).
- **Repository page header** (optional, nice-to-have): small badge/icon
  linking to the mirrored remote, consistent with how `cloneButton.js`
  currently surfaces clone URLs.

## 9. Permissions

All connection and mirroring-toggle writes are maintainer-only, consistent
with every other project-scoped collection's `createRule`/`updateRule`
(`@request.auth.maintainers_via_user.id ?!= ""`). Regular/anonymous users
can at most *view* mirror status + remote URL on non-private repos, same
visibility rule already used for `repositories.viewRule`.

## 10. Security considerations

- OAuth tokens and GitHub App installation tokens are stored encrypted at
  rest and never returned by any list/view API response (hidden/secret
  field semantics).
- OAuth `state` parameter is signed and single-use, bound to project id +
  maintainer id, short expiry.
- Mirroring is push-only and outbound; BugStage does not need to accept
  inbound webhooks from GitHub/GitLab for this feature, which avoids needing
  a public webhook secret/signature-verification surface. (If a future spec
  adds reflecting PR/issue activity back into BugStage, that would need one.)
- Scope minimization: GitHub App permissions limited to `contents: write`,
  `administration: write` (needed to create repos) on the installed org
  only; GitLab OAuth scope limited to `api` (currently the minimum GitLab
  offers for group+repo creation — note this is broader than ideal and
  worth re-checking against GitLab's scope list at implementation time).
- Disconnecting a connection must invalidate/revoke the stored token
  remotely where the provider supports it, not just delete the local
  record.

## 11. Edge cases

- **Repo renamed in BugStage after mirroring is on:** remote repo name is
  not automatically renamed (avoids surprising/destructive remote renames).
  `mirrorRemoteUrl` keeps pointing at the original remote name; a banner
  notes the drift. Manual re-sync of the name is a maintainer action, not
  automatic.
- **Remote repo deleted out-of-band:** next mirror push fails with 404;
  `mirrorStatus: failed` + `lastError` surfaced; maintainer can "recreate
  remote" from the UI, which re-runs the create-then-push flow.
- **Project deleted:** `gitConnections` cascade-deletes with the project
  (consistent with `cascadeDelete: true` used elsewhere); remote org/repos
  are **not** deleted remotely by default — only the local record/credential
  is removed.
- **Connection revoked on the provider side** (maintainer revokes BugStage's
  access from GitHub/GitLab's own settings): next token use fails auth;
  connection flips to `status: error`, mirroring pauses for all repos using
  it, surfaced in the Integrations tab.
- **Name collision on remote repo create** (something with that name already
  exists in the org/group, created outside BugStage): surface as a mirror
  creation failure, require manual resolution rather than silently reusing
  the existing remote repo (avoids pushing BugStage history over an
  unrelated repo).
- **Force-pushes / history rewrites on main:** mirror push should be a
  normal fast-forward push; if BugStage's own main was rewritten (if that's
  even possible given BugStage's push model), mirroring should fail loudly
  rather than silently force-pushing the mirror.

## 12. Rollout

- Ship fully opt-in and project-scoped — existing projects are unaffected
  until a maintainer visits the new Integrations tab.
- Feature-flaggable at the instance level (one global setting to hide the
  Integrations tab entirely) to let self-hosters who don't want to configure
  a GitHub App / GitLab OAuth App client id+secret keep it off.

## 13. Open questions (need a decision before implementation)

- **OQ-1:** For GitHub, confirm the fallback when no existing org is
  available/selected during App install — require the maintainer to create
  an org on GitHub first (recommended), or fall back to mirroring into the
  authorizing user's personal namespace?
- **OQ-2:** Should mirroring also cover already-existing tags/releases at
  the moment it's first enabled, or only commits going forward?
- **OQ-3:** Is more than one connection per provider per project ever
  needed (e.g. mirroring different repos to different GitHub orgs)? Spec
  above assumes one-per-provider for v1.
- **OQ-4:** Should disabling mirroring, or deleting a `gitConnections`
  record, ever offer to delete the remote repo/org? Spec above defaults to
  "never, local-only" to avoid accidental destructive remote actions.
- **OQ-5:** Instance-wide GitHub App / GitLab OAuth App credentials
  (client id/secret) need to live somewhere — new PocketBase instance
  settings fields, or env vars read at startup like other BugStage config?
