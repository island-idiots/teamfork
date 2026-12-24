# Spec: TEAMFORK_OPEN / TEAMFORK_OPEN_REPOS (public project browsing)

Status: Implemented
Date: 2026-12-24

## 1. Summary

Two instance-wide env vars let visitors without a TeamFork account browse
projects without an account:

- `TEAMFORK_OPEN` - browse every project as if holding a baseline
  **Member** role on it (docs/features/project-roles-rbac.md §6): the
  project list, discussions/categories/links, and the project roster.
- `TEAMFORK_OPEN_REPOS` - additionally makes repository content (code,
  non-draft releases) readable, on top of `TEAMFORK_OPEN` - something even
  a real Member role doesn't get, so it's a separate, more permissive
  opt-in rather than part of the baseline.

Both **disabled by default**, matching how every instance behaved before
these settings existed.

## 2. Behavior

- Both are parsed with `strconv.ParseBool` (`"1"`, `"true"`, `"TRUE"`,
  etc.); anything else, including unset, is disabled.
- `TEAMFORK_OPEN_REPOS` only takes effect alongside `TEAMFORK_OPEN` - repo
  content belongs to a project, so a visitor who can't see the project
  shouldn't be able to read its repos by guessing a project/repo name
  (`hooks.teamforkOpenRepos`).
- Enabled (`TEAMFORK_OPEN`): every collection in
  `hooks.memberGatedCollections` (plus `home`) has its `listRule`/
  `viewRule` set to empty (no restriction) - any visitor, authenticated or
  not, can list/view them. In effect, every anonymous request is treated
  as a baseline Member on every project.
  - Covered: `projects`, `home`, `users`, `categories`, `labels`, `links`,
    `discussions`, `comments`, `discussionStats`, `discussionHistory`,
    `commentHistory`, `projectStats`, `projectRoles` (the member roster).
    `users` is needed to resolve author names/avatars on discussions/
    comments - its normal rule (`hooks.authOnlyRule`) is only ever "must be
    logged in" (an anti-scraping gate, not "must be your own profile" - any
    authenticated user can already view any other user's profile today),
    so opening it to guests exposes nothing a random logged-in user
    couldn't already see; sensitive fields stay redacted regardless by
    `hooks/filterUserFields.go` and PocketBase's own email-visibility
    handling, both already applied uniformly whether the viewer is
    authenticated or not.
  - Not covered: `repositories`/`channels`/`releases` (see
    `TEAMFORK_OPEN_REPOS` below), and anything gated by
    `user = @request.auth.id` (personal notifications, settings) - no
    project-membership concept to extend there, must never open up.
- Enabled (`TEAMFORK_OPEN_REPOS`, with `TEAMFORK_OPEN` also on): the
  collections in `hooks.repoGatedCollections` - `repositories`, `channels`,
  `releases` - become readable too. `releases` keeps `draft = false` even
  when open: a draft is unpublished content, not a permissions question,
  and must never become visible regardless of this setting.
  - Also reconciles the *actual content-serving layer*, which has its own
    separate, hardcoded "must have a real auth record" check that a
    PocketBase collection rule alone doesn't touch:
    `requireReadRepositoriesMiddleware` in `hooks/gitWebApis.go` bypasses
    that check entirely when `teamforkOpenRepos()` is true. This single
    middleware gates both the JSON tree/content/commits/archive APIs
    (`hooks/gitWebApis.go`) and the git-clone-over-HTTP smart transport
    (`hooks/gitOverHTTP.go`), so both become usable anonymously together.
- Disabled (either one, default): the relevant collections' `listRule`/
  `viewRule` (and the content middleware) are restored to their normal
  gates (docs/features/project-roles-rbac.md §5, §6).
- Creating, updating, or deleting anything, on any covered collection,
  still needs its own role/permission regardless of either setting - this
  is read-only visibility, not a role grant that shows up anywhere (no
  `projectRoles` row is materialized for "anonymous").
- Both settings are reconciled on every app start (`hooks.OpenProjects`,
  bound on `OnServe`), so flipping either env var and restarting the
  instance is enough to toggle it - no migration or manual DB edit needed.
- `GET /api/teamfork-open` (unauthenticated) returns
  `{"enabled": bool, "reposEnabled": bool}` - the frontend's only way to
  learn either setting is on, since a rule change alone doesn't help if
  the UI never attempts the request (see §4).

## 3. Non-goals

- A per-project toggle for either setting. Both are single instance-wide
  switches.
- Granting anything beyond read-only visibility - anonymous requests can't
  create/update/delete anything on any covered collection, and no
  `projectRoles` row is materialized for them.
- Opening up anything gated by `user = @request.auth.id` (notifications,
  per-user settings) - there's no project-membership concept to extend
  there in the first place.
- `TEAMFORK_OPEN_REPOS` working independently of `TEAMFORK_OPEN` - it's
  deliberately a strict addition on top, not a standalone switch.

## 4. Frontend

Backend rule changes alone don't produce a visible effect - the router has
its own, independent auth gate that short-circuits before ever calling the
API. Covered by:

- `ui/src/store.js`: `app.store.teamforkOpen` / `app.store.teamforkOpenRepos`,
  both loaded once at boot.
- `ui/src/main.js`: fetches `GET /api/teamfork-open` in parallel with the
  existing extensions-script load, gating `app.store._ready` on both (so
  neither can race ahead and briefly show the wrong state). The top-level
  render check shows the login wall based on whether the *active route*
  explicitly gated itself out (`app.store.page === null`, set by a gated
  route handler - see `ui/src/router.js`), not a blanket "logged out"
  check - a guest IS let through to specific routes when the relevant
  setting is enabled.
- `ui/src/router.js`: `app.routes.blank` (currently just `/`, the project
  list) lets a guest's route handler run whenever `app.store.teamforkOpen`
  is true. `app.routes.project` (everything nested under
  `/{projectName}/...`) now accepts a per-route `opts.guestAllowed`
  predicate:
  - every viewing route - repo files/commits/releases (`""`,
    `/{repoName}`, `/{repoName}/files/{path...}`, `/{repoName}/commits`,
    `/{repoName}/releases(/{tag})`) and discussions (`/discussions`,
    `/discussions/{numberId}`) - uses `() => app.store.teamforkOpen`, **not**
    `teamforkOpenRepos`. Letting a route *run* when repos aren't actually
    open is still safe: `baseRepositoryPage` (`ui/src/repositories/
    baseRepositoryPage.js`) already degrades gracefully when there are no
    visible repos - the same fallback a real logged-in Member without
    `readRepositories` already hits today - redirecting to discussions, or
    showing a placeholder, rather than exposing anything. Actual repo
    *content* visibility is still fully enforced server-side by
    `TEAMFORK_OPEN_REPOS` regardless of which routes the frontend lets
    render.
  - discussion-creation routes (`/discussions/new(/{category})`): no
    `guestAllowed` - always requires an account, matching every other
    write action.

## 5. Decisions log

- **Scope widened from "projects list/view only" to "full baseline Member
  visibility on every project"** (`TEAMFORK_OPEN`), per explicit user
  request after the initial, narrower version shipped - covers every
  collection whose normal rule is plain project-membership.
- **`TEAMFORK_OPEN_REPOS` added as a separate, more permissive opt-in**, per
  explicit user request - repository content needs its own flag rather than
  being folded into `TEAMFORK_OPEN`, since Member itself doesn't hold
  `readRepositories`/`manageRepositories` either; granting it under plain
  `TEAMFORK_OPEN` would make "anonymous" a stronger role than Member.
- **`TEAMFORK_OPEN_REPOS` requires `TEAMFORK_OPEN`.** A project's own
  visibility is the natural prerequisite for its repos' visibility -
  otherwise repo content would be reachable by guessing a URL even though
  nothing points a guest at it.
- **The content-serving middleware needed its own fix, not just a
  collection-rule change** - `requireReadRepositoriesMiddleware` (shared by
  the JSON git APIs and the git-over-HTTP transport) hardcodes "must have a
  real auth record" independently of the `repositories`/`channels`/
  `releases` PocketBase rules, so TEAMFORK_OPEN_REPOS bypasses it directly
  rather than relying on the rule change alone to make content actually
  readable.
- **`releases` keeps hiding drafts even when fully open.** A draft is
  unpublished content, not a permissions question - no "open" setting
  should ever surface it.
- **Frontend route gating for repo-content pages was switched from
  `teamforkOpenRepos` to `teamforkOpen`**, after an initial version
  incorrectly blocked a project's main/default page entirely whenever
  `TEAMFORK_OPEN_REPOS` was off. `baseRepositoryPage` already had a
  graceful "no visible repos" fallback (redirect to discussions, or a
  placeholder) built for real logged-in Members without
  `readRepositories` - reusing it for guests means the route only needs to
  be allowed to *run* under the broader `teamforkOpen`, while
  `teamforkOpenRepos` still fully controls actual repo content visibility
  server-side.
- **`users` added to the TEAMFORK_OPEN-reconciled collections**, after a
  user report that author names/avatars on discussions/comments weren't
  resolving for a guest - PocketBase silently drops an expand the
  requester can't see rather than failing the whole request, so this had
  degraded invisibly (falling back to showing the raw author id) rather
  than erroring loudly. Confirmed safe to open by checking what the
  existing rule actually was (a login-only anti-scraping gate, not an
  ownership check) and what already redacts sensitive fields regardless of
  auth state (`hooks/filterUserFields.go`, PocketBase's own
  `emailVisibility`) before opening it up.
- **Login/logout left a blank page** after the route-level guest-access
  changes above - fixed at the root cause rather than patched around it.
  Two things were true independently and only became a problem together:
  (1) nothing ever reset `app.store.page` on logout, so the *previous*
  identity's page kept rendering with now-invalid data instead of showing
  the login wall (the original, pre-TEAMFORK_OPEN top-level check was
  `!user?.id` alone, unconditional on `page`'s value, so this never
  mattered before); (2) the router's re-dispatch watcher
  (`ui/src/router.js`) only fired on *becoming* authenticated, never on
  logout, so even a guest-allowed route (`TEAMFORK_OPEN`) had nothing to
  recover its guest content once the stale authenticated page was cleared.
  Fixed by: resetting `app.store.page` to `null` synchronously on every
  auth identity change (`ui/src/pb.js`'s `authStore.onChange`, before any
  async re-dispatch), re-dispatching the current route on *either*
  direction of an auth transition (not just login), and having the
  top-level render (`ui/src/main.js`) treat `page === null` as "nothing to
  show yet" - the login wall if logged out, a loader (never blank) if
  logged in and the re-dispatch just hasn't finished yet. Verified all
  three transitions live: plain login, plain logout, and logout while on a
  guest-accessible page (correctly recovers the guest view rather than
  getting stuck on the login wall).
