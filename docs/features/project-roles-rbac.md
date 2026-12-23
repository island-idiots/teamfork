# Spec: Project-Scoped Role-Based Access Control (RBAC)

Status: Implemented (backend + UI, including project members and global roles management)
Date: 2026-12-22, revised 2026-12-23 (one role per project + cumulative permission ladder)

## 1. Summary

Replace the single global `users.maintainer` boolean with real per-project membership: a global, superuser-curated catalog of **roles** (each a named checklist of permission flags), and a join table assigning **at most one role per user per project** (and, independently, at most one project-less/global role per user). A project becomes invisible to anyone without an assigned role on it (superusers excepted). Holding any role on a project grants full read access to everything inside it, **except repository content**, which needs its own explicit `readRepositories` permission (§4.1) — the one place this spec treats read access as a real, gated permission rather than an automatic side effect of membership. The old per-record `private` flags on `repositories` and `discussions` are retired entirely either way — nothing is toggled per-record anymore, visibility is purely a function of which permission the project's one role grants.

Per-project roles form a small ladder (§6): **Member** < **Maintainer** < **Project Manager**, where each tier's permission flags are set to already include everything the tier(s) below it grant, baked directly into the seeded data — there's no dynamic/computed inheritance (§3). Assigning a user a new role on a project **replaces** whatever role they had there before (single row, upserted) rather than adding to a set. **Admin** sits outside this ladder entirely — it's purely a project-less/global concept (§6), orthogonal to the per-project one.

## 2. Goals

- Every project requires a role to view (or superuser) — no public-by-default browsing.
- A user holds **at most one role per project** — assigning a new one replaces the old.
- Higher-tier per-project roles include everything the tiers below them grant (§6's ladder), so a single role assignment is always enough for whatever that tier is meant to cover — no need to also hold a lower role for baseline capability.
- What a role can actually *do* is a fixed checklist of permission booleans, defined once in a global catalog and reused by name across every project.
- Project creation/deletion is an instance-wide capability (the **Admin** role, see §6), not something that can be scoped to a project that doesn't exist yet — handled without needing a third table (see §4.2).
- Existing `maintainer=true` users keep their access across the upgrade (carried over into a single per-project **Project Manager** grant, which now also includes full repository read/write per the ladder).

## 3. Non-goals (explicitly deferred)

- Finer-grained read permissions *beyond repositories* (e.g. "can see privileged/internal discussions within a project you already belong to"). Membership is all-or-nothing for reads everywhere except repository content (§1, §4.1); revisit further splits later if needed.
- Per-role custom permission sets created ad hoc by project managers — the permission catalog is a fixed, code-defined list (§4.1); only superusers curate the `roles` table itself (§6).
- **Dynamic/computed** role inheritance (e.g. a numeric `level` field where a role's effective permissions are derived at check-time from every role below it). Kept deliberately simple: each seeded role's own boolean flags are manually set to already include everything the tier(s) below it grant (§6). Editing a lower role's permissions later does **not** automatically cascade to higher tiers — operators maintain the ladder by hand, same as any other `roles` edit.
- Holding more than one role on the same project (or more than one global role) simultaneously — superseded by §2's single-role-per-project rule. A project assignment is a single row; changing it is an update to that row's `role` field, not an additional grant.

## 4. Data model

### 4.1 New collection: `roles` (global catalog, not project-scoped)

| field | type | notes |
|---|---|---|
| `name` | text, required, unique | e.g. "Maintainer", "Project Manager", "Admin" |
| `readRepositories` | bool | view/browse `repositories`/`channels`/`releases` content within a project this role is held on — file tree, commits, releases, and read-only git clone/fetch. This is the one place read access is *not* implied by plain project membership (§5) — everything else (discussions, project metadata) still is |
| `writeRepositories` | bool | git push access (write code) to any repository in a project this role is held on |
| `manageRepositories` | bool | create/rename/delete `repositories`/`channels`/`releases` *records themselves* and their settings (including GitHub-mirror import/sync configuration) within a project this role is held on — the BugStage-metadata layer, distinct from actually reading or pushing content |
| `manageDiscussions` | bool | create/update/delete `categories`, `labels`; moderate (lock/pin/delete-others/edit-others) `discussions`/`comments`, within a project this role is held on |
| `manageMembers` | bool | create/update/delete `projectRoles` rows for a project this role is held on (grant/revoke access) |
| `manageProjectSettings` | bool | update/delete *that specific* `projects` record, and manage its `links`, when this role is held on that project |
| `manageProjects` | bool | **instance-wide**: create new projects, and delete *any* project regardless of whether the holder has a separate per-project role on it |
| `assignProjectManagers` | bool | **instance-wide**: assign/revoke the **Project Manager** role on *any* project, regardless of whether the holder has `manageMembers` there — lets an Admin staff a project it just created without needing its own per-project membership |
| `grantGlobalRoles` | bool | **instance-wide**: create/update/delete project-less (global) `projectRoles` rows — i.e. control who holds any instance-wide role, including Admin itself |
| `created`/`updated` | autodate | |

`manageProjects`, `assignProjectManagers`, and `grantGlobalRoles` are only ever evaluated against the assigner's own **project-less** `projectRoles` row(s) — they have no meaning scoped to a specific project and are ignored if set on a per-project row (shouldn't happen in practice since only superusers edit `roles`, but the authorization logic (§4.2) doesn't rely on that assumption).

Rules: `listRule`/`viewRule`: `@request.auth.id != ""` (everyone needs to read role names/permissions to render UI — e.g. showing "Alice — Maintainer" in a members list). `createRule`/`updateRule`/`deleteRule`: `null` (superuser-only — editing a role's permissions retroactively changes every project using it, so defining what a role *means* is instance-wide and rare).

### 4.2 New collection: `projectRoles` (assignment join table)

| field | type | notes |
|---|---|---|
| `project` | relation → `projects`, **optional**, `cascadeDelete: true` | left empty, a row is an **instance-wide** grant (used only for `manageProjects`, see below); set, it's a normal per-project grant |
| `user` | relation → `users`, required, `cascadeDelete: true` | |
| `role` | relation → `roles`, required, **not** cascade-delete | prevents deleting a role that's still assigned anywhere (PocketBase blocks deleting a required, non-cascade relation target while references exist) |
| `created`/`updated` | autodate | |

Unique index on (`project`, `user`) — **at most one row per user per project** (including the project-empty/global case counted as its own "project" value), per §2. A user *can* still hold a per-project role **and**, independently, a global row (different `project` values, so no conflict) — just not two different roles on the *same* project. Assigning someone a different role they don't yet have on a project is a `create`; changing an existing assignment to a different role is an `update` of that row's `role` field; removing them entirely is a `delete`.

Keeping this as one table (rather than splitting instance-wide grants into their own) is a deliberate choice to stay at two tables total: a row's meaning (per-project vs. instance-wide) is entirely determined by whether `project` is set. Only `manageProjects` is ever consulted on a project-less row — the other four permissions are meaningless without a project context and are simply never checked on one.

Rules:
- `listRule`/`viewRule`: `project = "" || project.projectRoles_via_project.user ?= @request.auth.id` — you can see the full roster of a project you're any kind of member of (knowing your teammates isn't sensitive; only *managing* the roster is gated), and global/instance-wide rows are visible to everyone (needed to render "who are the Admins" somewhere, and harmless to expose).
- `createRule`/`updateRule`/`deleteRule`: which permission is required now depends on **which role the row assigns**, not just a single flat check, so this is implemented as a Go hook (`OnRecordCreate`/`OnRecordUpdate`/`OnRecordDelete` on `projectRoles`) rather than one declarative filter string — the declarative rule itself is left at a cheap `@request.auth.id != ""` (authenticated) pre-check, with the hook doing the real authorization and returning an error to block anything it doesn't allow. The hook's logic, using the helpers from §8:
  - Row is per-project and the assigned role's `name != "Project Manager"` → caller needs `manageMembers` on that project.
  - Row is per-project and the assigned role's `name == "Project Manager"` → caller needs `manageMembers` on that project **or** the global `assignProjectManagers` permission.
  - Row is project-less (global) → caller needs the global `grantGlobalRoles` permission.
  - Superusers always bypass (PocketBase's standard behavior — API rules, including the cheap pre-check above, don't even apply to superuser requests).

This mirrors how `hooks/quickMaintainerCheck.go` already supplements a declarative rule with extra Go-side logic today, just promoted to be the primary authorization mechanism here instead of a secondary short-circuit, because the role-conditional branching above isn't safely expressible as a single filter string. **Needs explicit manual testing during implementation**: a `manageMembers`-only user can assign non-PM roles but not Project Manager; a global `assignProjectManagers` holder (no per-project role at all) *can* assign Project Manager on an arbitrary project; a global `grantGlobalRoles` holder can create project-less rows and no one else can.

## 5. Rule pattern for every existing project-scoped collection

Two shapes replace every current `@request.auth.maintainer = true` occurrence, depending on whether the action is read or a permission-gated write. The relation path to "this record's project" differs per collection (direct `project` field on some, `channel.repository.project` on releases, `category.project` on discussions, etc. — same paths already used today for the `private` checks being removed), but the shape is constant:

- **Read** (`listRule`/`viewRule`), e.g. `discussions`: `@request.auth.id != "" && <path-to-project>.projectRoles_via_project.user ?= @request.auth.id` — any role at all. This fully replaces the old `private = false || maintainer` term — no more OR-branch, just membership. **Exception: `repositories`/`channels`/`releases`** use `readRepositories` specifically instead of plain membership (see below) — repositories are the one place this spec splits read access out as its own gated permission rather than granting it to every project member.
- **Permission-gated write** (`createRule`/`updateRule`/`deleteRule`), e.g. `categories`/`labels` (needs `manageDiscussions`): `<path-to-project>.projectRoles_via_project.user ?= @request.auth.id && <path-to-project>.projectRoles_via_project.role.manageDiscussions ?= true`.

Representative permission mapping: `repositories`/`channels`/`releases` → read: `readRepositories`; metadata create/update/delete: `manageRepositories` (git push access itself is enforced separately in Go via `writeRepositories` — see §8, not a PocketBase collection rule); `categories`/`labels` + discussion/comment *moderation* → `manageDiscussions`; `links` + `projects` update → `manageProjectSettings`; `projectRoles` itself (per-project rows) → `manageMembers`. Every other collection with a `maintainer`-gated or `private`-gated rule today (`discussions`, `comments`, `discussionStats`, `discussionHistory`, `commentHistory`) gets the plain membership-read substitution for listing/viewing — not enumerated line-by-line here since it's the same shape repeated.

**`discussions`/`comments` createRule is the one case that's neither pure membership-read nor `manageDiscussions`-gated.** Today's rule already separates ordinary posting (any authenticated, non-banned user, posting as themselves) from maintainer-only *extras* (bypassing a locked category/discussion, etc.) — that baseline posting clause carries over unchanged except for adding the membership check, so it continues to require **no specific permission at all**, just holding any role on the project. `manageDiscussions` only gates the maintainer-equivalent extras in that same rule (locking/pinning bypass) and the separate moderation actions (deleting/editing someone *else's* post, category/label CRUD). This is what makes a role with every permission `false` (§6's **Member**) still able to start discussions and comment — "can view and participate" falls out of membership alone, same as it's never been gated behind a specific flag even today.

**`projects` collection itself:**
- `listRule`/`viewRule`: `projectRoles_via_project.user ?= @request.auth.id` directly on `id` (no indirection needed, it *is* the project).
- `updateRule`: `manageProjectSettings` on that project (same shape as above).
- `deleteRule`: `manageProjectSettings` on that project **or** a global `manageProjects` grant — `(projectRoles_via_project.user ?= @request.auth.id && projectRoles_via_project.role.manageProjectSettings ?= true) || @request.auth.projectRoles_via_user.role.manageProjects ?= true` (the second branch only matches project-less rows, since those are the only ones reachable via the plain `users`→`projectRoles_via_user` back-relation without a project filter — needs verification during implementation that this doesn't also accidentally match a per-project row with `manageProjects` happening to be true on some other role).
- `createRule`: `@request.auth.projectRoles_via_user.project ?= "" && @request.auth.projectRoles_via_user.role.manageProjects ?= true` — only Admins (global grant) can create new projects. This **replaces** the earlier self-service-creation idea from the first planning pass; introducing the Admin role resolves that open question.

## 6. Default seeded roles

Seeded once by the migration (§7). Operators can define additional custom roles afterward via direct DB/superuser access to the `roles` collection — including inserting one at a custom point in the ladder, by manually copying forward whichever flags should carry over (§3 — there's no automatic inheritance to lean on).

The three per-project roles form a strict ladder — each one's flags are a superset of the one before it — plus **Admin**, which sits outside the ladder entirely as a project-less/global-only role (§1):

| Role | readRepositories | writeRepositories | manageRepositories | manageDiscussions | manageMembers | manageProjectSettings | manageProjects | assignProjectManagers | grantGlobalRoles |
|---|---|---|---|---|---|---|---|---|---|
| **Member** | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Maintainer** | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ |
| **Project Manager** | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ |
| **Admin** (global-only, outside the ladder) | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ | ✅ |

- **Member** — every permission `false`. Exists purely to grant project visibility and baseline discussion participation (view the project, read/start discussions, comment — see §5's note on why that doesn't need any permission flag) without any management/content power. The floor role: anyone who should see a project at all but shouldn't touch its repos, moderate anything, or manage anyone.
- **Maintainer** — repository *content* access: can read and push to every repository in the project. Nothing beyond Member otherwise — no repo-record/GitHub-mirror administration, no discussion moderation, no membership or project-settings power.
- **Project Manager** — the top of the per-project ladder: everything Maintainer has (`readRepositories`, `writeRepositories`) *plus* the "administers the project" powers — create/configure repositories (including GitHub-mirror setup), moderate discussions, and manage membership and project settings. A single Project Manager assignment is enough on its own for full day-to-day project operation; it doesn't need to be paired with a separate Maintainer grant (and, since a user can only hold one role per project at all, it couldn't be anyway).
- **Admin** — purely instance-wide, outside the per-project ladder: can create new projects, delete any project, appoint a Project Manager to any project (so a freshly created project isn't stuck with no one able to manage it), and grant/revoke global roles (including appointing further Admins). No automatic power *within* any project's content (repos/discussions/membership) unless separately given a per-project role there too — Admin and a per-project role are independent, non-conflicting grants (§4.2).

## 7. Migration plan

New migration (after `1797970000_github_org_mirroring_cleanup.go`):

1. Create `roles` and `projectRoles`.
2. Seed the four roles from §6.
3. For every existing `projects` row, create **one** `projectRoles` row for every `users` record where `maintainer = true`, granting **Project Manager** — now the top of the per-project ladder (§6), so it alone covers everything today's `maintainer=true` flag does (repo content read/write *and* repo/discussion/member/settings administration), preserving existing maintainers' full access across the upgrade per the goal in §2 without needing a second row (which the new one-role-per-project unique index wouldn't allow anyway).
4. Grant the **Admin** role (as a project-less/global `projectRoles` row) to every user who currently has `maintainer = true` as well, so the upgrade doesn't leave an instance with zero users able to create new projects.
5. Remove `users.maintainer`, `repositories.private`, `discussions.private`.
6. Rewrite every affected collection's rules per §5.

Mirrors the structure already used in `migrations/1797883116_maintainer_bool_field.go` (one-time data carry-over + global rule rewrite) and `migrations/1797960000_github_org_mirroring.go` (new-collection creation) — both good templates to follow directly.

## 8. Go-side changes

- **New `hooks/projectRoles.go`**: a shared helper, e.g. `userHasProjectPermission(app core.App, userId, projectId, permission string) (bool, error)` (checking a per-project row), plus `userHasGlobalPermission(app core.App, userId, permission string) (bool, error)` (checking a project-less row, for `manageProjects`/`assignProjectManagers`/`grantGlobalRoles`). Queries `projectRoles` filtered appropriately, expanded `role`, OR-ing the requested flag across matches. Used both for the same kind of supplementary checks `hooks/quickMaintainerCheck.go` does today, and as the primary authorization for `projectRoles`' own create/update/delete hooks (§4.2), which also need the target role's `name` (to special-case "Project Manager").
- Hooks currently keying off `user.GetBool("maintainer")` need individual review, now split by which of the three repository permissions actually applies:
  - `gitOverSSH.go`'s push-time check (`initSSHConnection`, today: `!user.GetBool("maintainer")` → reject) becomes `userHasProjectPermission(..., "writeRepositories")` scoped to the target repo's project — this is pure git-write authorization, not repo-metadata management.
  - `gitOverHTTP.go`'s smart-HTTP clone/fetch route (`git-upload-pack`) currently has **no permission check of its own** — it relies on `repositories.private` to decide (via `gitWebApis.go`'s `requireMaintainerAuthForPrivateRepoMiddleware`) whether anonymous clones are allowed. Since `private` is being removed entirely, this route needs an explicit new check: `userHasProjectPermission(..., "readRepositories")` scoped to the target repo's project, replacing the private-vs-public branch rather than just substituting a term in it.
  - `gitWebApis.go`'s own routes (commits/tree/content/archive — today gated by `requireMaintainerAuthForPrivateRepoMiddleware`) switch the same way, to `readRepositories`.
  - `githubMirror.go`'s `requireMaintainerAuthMiddleware`, which gates the per-repo "Sync now" action, switches to `userHasProjectPermission(..., "manageRepositories")` scoped to that repo's project (syncing/importing is metadata-layer, not content read/write).
  - `bans.go` and the moderation-adjacent instance-wide hooks switch to `e.HasSuperuserAuth()`, since user moderation and the home-page intro have no project to scope to and aren't covered by any role in §6.
- `hooks/githubMirror.go`'s *instance-level* endpoints (`/api/github/installation`, `.../validate`, `.../repositories/available`) were initially gated on the global `manageProjects` permission (Admin-only), on the grounds that the GitHub org connection itself is instance-global. Revised afterward to `manageRepositories` **on the project being imported into** instead (the caller passes a `project` query param) — these routes are only ever invoked as part of importing into one specific project, and gating them on Admin meant a Project Manager (who already holds `manageRepositories`, the top of the per-project ladder) couldn't actually use the "Import from GitHub" feature.
- `sshKeys.createRule` drops its maintainer gate entirely (`user = @request.auth.id` — any authenticated user registers their own key; actual push authorization is still enforced per-repo at push time via `writeRepositories`).

## 9. UI-side changes

- Replace `app.store.hasMaintainerAuth` (`ui/src/store.js`, ~20 call sites) with `app.store.hasProjectPermission(permission)`, computed from `activeProject.expand.projectRoles_via_project` filtered to the signed-in user — but the single flat flag no longer maps onto one permission, so each call site needs re-pointing to whichever of the now-six project-scoped permissions actually applies: `repositoriesSidebar.js`/`repositoriesManageModal.js`'s "Manage repositories"/"Import from GitHub" buttons and `githubImportModal.js`'s guard → `manageRepositories`; `cloneButton.js`'s SSH-vs-HTTP clone-URL choice → `writeRepositories` (whether they can actually push, not whether they manage repo settings); `discussionsList.js`/`pageDiscussionViewSidebar.js`/`commentPost.js`'s lock/pin/moderation controls and `activeProjectHeader.js`'s discussion-related bits → `manageDiscussions`; `releasesList.js`'s edit controls → `manageRepositories` (releases are part of repo metadata management, not content read/write — download still only needs `readRepositories`, same as viewing the repo at all). Most call sites are already inside project-scoped pages, so this is a mechanical swap once each is mapped to the right permission; the mapping itself needs a careful pass, not a blanket find/replace. Two exceptions needing a small data-shape change: `discussionPost.js`/`commentPost.js`'s "Maintainer" author badge reads `.maintainer` off an *other* user's expanded record — becomes "does that author hold a role on this project" (and which one, if the badge should name it), needing role info expanded onto author records.
- A separate `app.store.hasGlobalPermission(permission)`-style check (backed by the user's project-less `projectRoles` rows) gates: the "New project" button (`manageProjects`), a project's delete action (`manageProjectSettings` on that project **or** `manageProjects`), and — within the new members modal below — whether the Project Manager role option is selectable at all when the signed-in user doesn't otherwise hold `manageMembers` on that project (i.e. they're only there because of a global `assignProjectManagers` grant, so every *other* role option should be hidden/disabled for them).
- New "Manage project members" modal, gated on holding `manageMembers` on that project **or** a global `assignProjectManagers`/`grantGlobalRoles` grant (the latter two limited to assigning Project Manager / global rows respectively, per §4.2 — the modal's role picker needs to reflect this instead of presenting every role as assignable to everyone who can open it at all). Closest existing pattern to copy: `ui/src/auth/moderationModal.js` + `banUpsertModal.js` (searchable user list, per-row action opening a small upsert modal scoped to `user={:id}` — generalizes to `project={:id} && user={:id}`). Since a user holds **at most one role per project** (§2), the per-user editor is a single-select (radio buttons, not a checklist) plus a "no role / remove from project" option, backed by a single create/update/delete rather than a diffed list.
- Router/error-path behavior needs no change — `router.js`'s project route already treats "not found" and "not visible" identically (generic toast + redirect home, since PocketBase list/view rules filter rows rather than 403ing), which is exactly the right behavior for "can't view this project."

## 10. Verification plan

1. Migration dry run against a copy of real data: confirm every existing maintainer ends up with exactly **one** `projectRoles` row (granting Project Manager) on every existing project, plus an Admin global row, and the instance isn't left with zero holders of `manageMembers` anywhere or zero Admins.
2. API-level permission matrix test: for `repositories`, confirm (a) a user with no role on the project gets an empty list / 404 on view; (b) a user holding a custom role with only `readRepositories` can browse/clone but not push or edit repo settings; (c) a user holding a custom role with only `writeRepositories` can push but not browse via the UI/API and not edit repo settings; (d) a user holding a custom role with only `manageRepositories` can create/rename/delete repository records and configure GitHub-mirror settings, but cannot view the resulting repo's contents or push to it; (e) a bare **Project Manager** (the seeded, non-custom role) can do *all* of the above at once — read, write, *and* manage — since the ladder (§6) now bakes `readRepositories`/`writeRepositories` into it; (f) project creation is denied without a global `manageProjects` grant and allowed with one. For `projectRoles` specifically (now hook-authorized, §4.2, and upserted as a single row per §4.2): a `manageMembers`-only user can assign a non-PM role but is rejected assigning Project Manager; a user with only a global `assignProjectManagers` grant (no per-project role at all) can assign Project Manager on an arbitrary project but nothing else, including *replacing* whatever role that user already had there; a user with only `grantGlobalRoles` can create a project-less row (e.g. appoint another Admin) and no one lacking it can.
3. Full `go build`/`go vet`/existing test suite pass, watching for any *new* failures beyond the known pre-existing baseline.
4. Browser smoke test: log in as a non-member, confirm a project is invisible; add a role, confirm it appears; open the members modal and grant/revoke a role; confirm content previously gated by the old `private` flag is now visible to any project member; confirm only an Admin sees "New project."

## 11. Open questions

- Whether `manageProjects` holders should also be able to edit *any* project's settings/links (not just create/delete), or whether that remains strictly `manageProjectSettings`-only (current assumption, per §5).
- Whether an `assignProjectManagers`-only Admin (no per-project role) should be able to *remove* a Project Manager they didn't personally appoint, or only ever add one — current assumption (§4.2) is any holder of the permission can create/update/delete any Project-Manager-role row on any project, not just ones they created themselves.
