# Spec: TEAMFORK_OPEN_REGISTRATION (self-service account registration)

Status: Implemented
Date: 2026-12-25

## 1. Summary

A single instance-wide env var controls whether visitors without a TeamFork
account can create one themselves via the "Register" button/modal (or a
first-time OAuth2 sign-up, if that's configured):

- `TEAMFORK_OPEN_REGISTRATION` - when enabled, anyone can self-register.

**Disabled by default** - unlike the `TEAMFORK_OPEN`/`TEAMFORK_OPEN_REPOS`
settings (docs/features/teamfork-open.md), which are additive opt-ins on top
of TeamFork's own existing defaults, this one guards against the behavior
PocketBase ships with out of the box: the `users` collection's `createRule`
is open to anyone by default. Leaving it unset keeps registration closed
rather than silently matching PocketBase's default.

## 2. Behavior

- Parsed with `strconv.ParseBool` (`"1"`, `"true"`, `"TRUE"`, etc.); anything
  else, including unset, is disabled (closed).
- Enabled: `users.createRule` is set to empty (no restriction) - anyone,
  authenticated or not, can create a new account.
- Disabled (default): `users.createRule` is set to `nil` (locked) - only the
  actual PocketBase superuser (e.g. from the Dashboard) can create a `users`
  record; a regular request, authenticated or not, gets
  `403 Only superusers can perform this action.`
- Reconciled on every app start (`hooks.OpenRegistration`, bound on
  `OnServe`), so flipping the env var and restarting the instance is enough
  to toggle it - no migration or manual DB edit needed.
- `GET /api/teamfork-open-registration` (unauthenticated) returns
  `{"enabled": bool}` - lets the frontend know whether to show the
  "Register" link at all (see §4).

## 3. Non-goals

- Gating project membership. Members are added to a project by attaching an
  *existing* account (`ui/src/projects/projectMembersModal.js` searches
  existing users), never by creating a new one - this setting has no effect
  on that flow either way.
- Gating account creation from the PocketBase Dashboard. That always
  bypasses collection rules for the actual superuser, regardless of this
  setting - it's not a path a regular visitor can reach.
- A per-provider carve-out (e.g. "block password self-registration but
  still allow first-time OAuth2 sign-up"). Both go through the same
  `users.createRule` today, and this setting closes both together.

## 4. Frontend

- `ui/src/store.js`: `app.store.teamforkOpenRegistration`, loaded once at
  boot alongside the other `teamforkOpen*` flags.
- `ui/src/main.js`: fetches `GET /api/teamfork-open-registration` in
  parallel with the existing boot-time requests, gating `app.store._ready`
  on it too (so the "Register" link can't flash in the wrong state before
  the flag loads).
- `ui/src/auth/loginModal.js`: the "Register" button/text (shared between
  the login modal and the full-page login screen via `loginFormBody`) only
  renders when `app.store.teamforkOpenRegistration` is true. This is purely
  UX - hiding a dead end before the user tries it - the `createRule` above
  is the actual enforcement; `registerModal.js`'s create call would 403
  regardless of whether the button was reachable.

## 5. Decisions log

- **Closed by default, not open by default.** Every other
  `TEAMFORK_OPEN*` setting defaults to matching TeamFork's existing
  behavior and only adds visibility on top. This one instead flips
  PocketBase's own out-of-the-box default (open registration) to closed,
  per explicit request - an instance that doesn't set the env var at all
  should not unknowingly accept public sign-ups.
- **Locked (`nil`) rather than a false-evaluating filter expression for the
  closed state.** `nil` is PocketBase's own "superuser only" semantics for a
  rule, so the actual Dashboard-driven account creation path (superuser
  auth, used when first bootstrapping an instance or adding accounts
  manually) is unaffected either way - a filter expression would have
  needed to specifically special-case superuser auth instead of getting it
  for free.
- **OAuth2 first-time sign-up is gated by the same switch, not exempted.**
  PocketBase's OAuth2 auto-provisioning for a new user goes through the same
  internal record-create request as regular self-registration (with a
  `oauth2` request context, not a rule bypass), so it's closed by the same
  default rather than carving out an exception.
