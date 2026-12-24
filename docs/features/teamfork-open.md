# Spec: TEAMFORK_OPEN (public project browsing)

Status: Implemented
Date: 2026-12-24

## 1. Summary

A new instance-wide env var, `TEAMFORK_OPEN`, lets visitors without a
TeamFork account list/view `projects` - i.e. "open" a project and look
around - instead of every project being invisible to anyone without an
assigned role on it (the normal behavior established by
[project-roles-rbac.md](./project-roles-rbac.md) §5). **Disabled by
default**, matching how every instance behaves today.

## 2. Behavior

- `TEAMFORK_OPEN` is parsed with `strconv.ParseBool` (`"1"`, `"true"`, `"TRUE"`,
  etc.); anything else, including unset, is disabled.
- Enabled: the `projects` collection's `listRule`/`viewRule` are set to
  empty (no restriction) - any visitor, authenticated or not, can list and
  view every project.
- Disabled (default): `listRule`/`viewRule` are the normal
  `projectRoles_via_project.user ?= @request.auth.id` gate from
  project-roles-rbac.md §5 - a project is invisible to anyone without a
  role on it.
- Only `projects` list/view is affected. Creating, updating or deleting a
  project, and everything nested inside one (repositories, discussions,
  releases, members, ...), still needs its own role/permission regardless
  of this setting - an anonymous visitor can open a project, not act on it
  or necessarily see its gated contents.
- The setting is reconciled on every app start (`hooks.OpenProjects`,
  bound on `OnServe`), so flipping the env var and restarting the instance
  is enough to toggle it - no migration or manual DB edit needed.

## 3. Non-goals

- Opening up anything nested inside a project (repository content,
  discussions, releases, members) to anonymous visitors - those remain
  gated by the per-project role/permission checks from
  project-roles-rbac.md regardless of this setting.
- A per-project toggle. This is a single instance-wide switch.
