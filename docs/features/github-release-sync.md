# Spec: Syncing Releases Between GitHub and TeamFork

Status: Draft — not yet implemented
Date: 2026-12-24

## 1. Summary

Extends the GitHub mirroring work (`docs/features/github-org-repo-mirroring.md`,
`docs/features/github-two-way-mirroring.md` — both of which explicitly deferred
this) to also sync **releases**, two-way, for any repo linked to GitHub
(imported, exported, one-way, or two-way — release sync does not depend on
`mirrorDirection`, since the GitHub Releases API is a separate HTTP surface
from git push/fetch). A release published on GitHub appears in TeamFork; a
release published in TeamFork appears on GitHub. Release assets (binary
files) sync as well, matched by filename, added on each side but never
overwritten.

Since a TeamFork release can only be created against an **existing git tag**
(§7.2 of this spec explains why), this also extends the existing inbound/
outbound git sync to include tag refs, not just branches — every
GitHub-linked repo now mirrors its tags too, independent of whether it's
two-way for branches.

## 2. Goals

- A release published on GitHub (non-draft) appears as a release in
  TeamFork, and vice versa, for any repo with `githubFullName` set.
- Release metadata syncs both ways: title, tag, body/notes, prerelease
  flag. Draft releases never sync in either direction until published.
- Release assets (binary files) sync both ways, matched by filename.
  Missing-on-one-side assets get added; an asset already present on both
  sides is left alone (never re-uploaded/overwritten).
- Git tags sync both ways as a prerequisite for the above — a release's
  tag has to actually resolve to a commit on both sides for either
  platform to accept it.
- When a release's metadata has been edited on both sides since the last
  sync (a genuine conflict), detect it and alert instead of silently
  picking a winner — consistent with this project's existing
  no-auto-merge stance for two-way branch sync.
- Reuse the existing GitHub App, installation token minting, and cron
  infrastructure — no new instance-level config.

## 3. Non-goals (out of scope for this spec)

- Branch sync changes of any kind — this spec only adds **tag** sync on
  top of the existing branch sync (one-way force-fetch, or two-way
  per-branch reconciliation); `docs/features/github-two-way-mirroring.md`
  is otherwise unaffected.
- Syncing draft releases. A draft stays wherever it was created until
  published; only the publish action triggers the first sync for that
  release.
- Deleting a release on one side because it was deleted on the other, or
  deleting/overwriting an asset because it was deleted on the other side.
  Both are left alone — matches the existing branch-deletion non-goal in
  the two-way mirroring spec.
- Editing an asset in place (replacing file content under the same
  filename). An asset is either missing (gets added) or present (left
  alone) — there's no update path for an existing asset's bytes.
- Automatic conflict resolution for a release's metadata. Divergence is
  detected and alerted, never auto-merged — same policy as branches.
- A general-purpose "sync all tags regardless of releases" feature. Tags
  sync as a release-sync prerequisite, but nothing in this spec surfaces
  tags that don't have an associated release in the TeamFork UI beyond
  what the existing tag dropdown (`releaseUpsertModal.js`) already shows.
- Syncing anything beyond what GitHub's Releases API models: no
  discussion/comments-on-a-release, no release-triggered workflows, no
  CHANGELOG generation.
- GitLab support (unchanged non-goal, inherited from the mirroring specs).

## 4. Terminology

(Extends the two-way mirroring spec's §4.)

- **Linked release**: a `releases` record whose `githubReleaseId` is set —
  it has been matched to (and will keep syncing with) a specific GitHub
  release, identified by that numeric id.
- **Join key**: a release's **tag** is what matches a TeamFork release to
  a GitHub one — GitHub itself enforces at most one release per tag per
  repo, and TeamFork already enforces unique tags per repository
  (`hooks/uniqueReleaseTagPerRepo.go`), so the tag is already a safe,
  pre-existing unique key between the two systems. No separate mapping
  table is needed.
- **Tag sync**: fetching/pushing `refs/tags/*` the same way branches are
  fetched/pushed today, so a release's tag resolves to a real commit on
  both sides before either platform will accept the release itself.

## 5. Why release sync doesn't depend on `mirrorDirection`

Branches needed the one-way/two-way distinction because branch content
flows through git's push/fetch transport, which is permission- and
read-only-mirror-gated (`hooks/gitOverSSH.go`). Releases are different:
GitHub's Releases API (`/repos/{owner}/{repo}/releases`) and asset-upload
API (`uploads.github.com`) are plain authenticated HTTP calls using the
same installation token already minted for everything else in this
feature family — they have nothing to do with git transport or the
`readOnlyMirror`/`writeRepositories` checks at all. A maintainer can
publish release notes for an existing tag in TeamFork and have them
appear on GitHub even for a repo whose *code* is still a strictly
read-only one-way mirror. The only place `mirrorDirection` still matters
is indirectly: a **brand-new tag** can only be pushed from TeamFork on a
`twoWay` repo (§7.2), since tag pushes go through the same
`readOnlyMirror`-gated SSH path as branch pushes. A one-way repo can still
receive *inbound* tags (via the tag-fetch cron, same as it already
force-fetches branches) and sync releases for tags that already exist.

## 6. Data model

### 6.1 New fields on `releases`

| field | type | notes |
|---|---|---|
| `name` | text | the release title, separate from `tag` — GitHub releases have always had this distinction (`tag_name` vs `name`); TeamFork's `releases` collection never has. Optional; falls back to the tag itself for display if empty, same as GitHub's own UI does. |
| `prerelease` | bool | mirrors GitHub's `prerelease` flag — an orthogonal concept to the existing `draft` field (a prerelease is published and visible, just flagged as not production-ready). |
| `githubReleaseId` | number | GitHub's numeric release id once linked (§4). Empty for a release that hasn't synced yet (or is a draft, or belongs to a repo with no GitHub link). |
| `githubSyncedAt` | date | last successful sync timestamp (either direction). |
| `githubSyncStatus` | select (`synced`, `conflict`, `failed`) | empty/unset for a release that's never attempted to sync. `conflict`/`failed` behave like the per-branch `status` in `githubMirrorBranches` — see §7.4. |
| `githubSyncError` | text | set when `githubSyncStatus` is `conflict` or `failed`. |
| `githubLastSyncedHash` | text | a hash of the last-synced title+body+prerelease+tag, used to detect "changed since last sync" on either side without needing GitHub's `updated_at` to line up exactly with TeamFork's `updated` (see §7.4). |

All new fields are maintainer-writable only, same `updateRule` as the rest
of `releases` (unchanged — `manageRepositories` on the project, per the
existing RBAC rules in `migrations/1797980000_project_roles_rbac.go`).

### 6.2 Why fields on `releases` directly, not a sidecar collection

Unlike branches (`githubMirrorBranches`, a brand-new concept with no
existing per-branch record to extend), every release already *is* a
single TeamFork record — there's no multiplicity problem to solve with a
separate collection. Extending `releases` directly keeps the join trivial
(no new relation, no extra query) and matches how `repositories` itself
already carries its GitHub fields inline (`githubFullName`,
`importStatus`, etc. — org-mirroring spec §6.3).

### 6.3 No new fields needed on `repositories` or `channels`

Release sync is scoped entirely by `repositories.githubFullName` being
set — the same field every other part of this feature family already
checks. No new per-repo toggle is needed (§5): release sync is always on
for any GitHub-linked repo, the same way outbound branch push already
depends only on `mirrorDirection` without a separate "releases: on/off"
switch.

## 7. Flows

### 7.1 Which channel do synced-in releases land in?

GitHub has no concept of channels; TeamFork releases are always scoped to
one. A release synced in from GitHub is attached to the repo's existing
`"default"` channel (`hooks/defaultChannel.go`) — the same channel every
repo already gets automatically, with no new UI step required. A
maintainer can move it to a different channel afterwards like any other
release; moving it doesn't affect its GitHub link.

### 7.2 Tag sync (prerequisite for releases)

Both directions reuse the exact fetch/push plumbing already built for
branches, just with a `refs/tags/*` refspec instead of `refs/heads/*`:

- **Inbound**, for every GitHub-linked repo regardless of
  `mirrorDirection`: the existing content-sync cron (org-mirroring spec
  §7.3, two-way mirroring spec §7.3) additionally force-fetches
  `+refs/tags/*:refs/tags/*`. Unlike branches, there's no per-tag
  conflict/reconciliation needed — tags are conventionally immutable
  once pushed, so a plain force-fetch (same as one-way branches already
  do) is safe for every repo, one-way or two-way alike. A tag is simply
  a ref pointing at a commit; nothing about "two people pushed different
  commits to the same tag since last sync" needs the per-branch
  machinery §7.3 of the two-way spec built for actual divergent history.
- **Outbound**, only possible for `twoWay` repos (§5): a local `git push
  --tags` (or a push that includes a new tag ref) reaches
  `serveGitCommand` exactly like a branch push already does — tag refs
  were never special-cased there, so this already works today without
  any code change. The existing outbound-push trigger
  (`pushAllBranchesToGithub`, triggered after a successful local push to
  a `twoWay` repo) is renamed in spirit to "push all branches and tags"
  and additionally iterates `gitRepo.Tags()` the same way it iterates
  `gitRepo.Branches()`, reusing the exact same per-ref push/row-tracking
  logic. Tags get their own `githubMirrorBranches`-style rows (same
  collection, since the row shape — name, lastSyncedSha, status,
  lastSyncError — is identical for a tag ref as for a branch ref; a `kind`
  discriminator or just the ref's own `refs/tags/`// `refs/heads/` prefix
  stored in `name` distinguishes them if ever needed for display).

### 7.3 Inbound: a GitHub release appears in TeamFork

Runs as part of the same per-repo content-sync tick (every 5 minutes, or
on-demand via "Sync now" — org-mirroring spec §7.3) for any repo with
`githubFullName` set, after the tag-fetch in §7.2:

1. List the repo's releases via `GET /repos/{owner}/{repo}/releases`
   (paginated, same 100-per-page pattern as
   `listGithubInstallationRepositories`).
2. Skip any GitHub release with `draft: true` entirely (§3).
3. For each remaining release, look up a TeamFork `releases` row by
   `(channel.repository = this repo) && tag = {github tag_name}`
   (§4's join key).
4. **No matching row**: the tag must already exist locally (§7.2 fetched
   it) — create a new `releases` row on the repo's default channel
   (§7.1): `tag`, `name`, `content` (from GitHub's body), `prerelease`,
   `draft: false`, `githubReleaseId`, `githubSyncedAt: now`,
   `githubSyncStatus: synced`, `githubLastSyncedHash` computed from the
   incoming fields.
5. **Matching row exists**: compare a freshly computed hash of GitHub's
   current title+body+prerelease against `githubLastSyncedHash`:
   - Unchanged: nothing to do.
   - Changed on GitHub only (TeamFork's own fields still hash-match
     `githubLastSyncedHash`): update the TeamFork row's `name`/`content`/
     `prerelease` from GitHub, refresh `githubSyncedAt`/
     `githubLastSyncedHash`.
   - Changed on **both** sides (TeamFork's current content no longer
     hashes to `githubLastSyncedHash`, and GitHub's doesn't either): set
     `githubSyncStatus: conflict` with a `githubSyncError` describing it,
     leave both sides' content untouched, alert via
     `githubSyncNotifications` (reusing the existing collection — org
     mirroring spec §6.4) immediately, same as a branch conflict (two-way
     mirroring spec §7.3). Resolution is manual: an edit on either side
     that then matches the other (or a maintainer deliberately picks one
     side's wording) clears the conflict on the next sync.
6. Assets: for each GitHub asset not yet present (by filename) in the
   TeamFork row's `files`, download it (`GET` the asset's `url` with
   `Accept: application/octet-stream`, authenticated with the
   installation token) and attach it to the release's `files` field.
   Never touch a file that's already there under the same name (§3).

### 7.4 Outbound: a TeamFork release appears on GitHub

Triggered two ways, both calling the same underlying sync function:

- **On publish**: `OnRecordAfterCreateSuccess`/`AfterUpdateSuccess("releases")`
  (new hook, same shape as the existing notification hook in
  `hooks/notificationsCreate.go:142-198,277-335`) fires an async job
  (`routine.FireAndForget`) whenever a non-draft release's repository has
  `githubFullName` set — covering both "created directly as published"
  and "edited from draft to published."
- **On the periodic cron**: the same content-sync tick that handles tag
  fetching (§7.2) and inbound releases (§7.3) also re-attempts any
  release still in `failed`/`conflict` status, so a transient failure
  (network blip, rate limit) doesn't require a manual retry.

The sync function itself:

1. Skip entirely if `draft: true` or the repository has no
   `githubFullName`.
2. Compute the release's current title+body+prerelease hash; if it
   matches `githubLastSyncedHash`, nothing changed since the last sync —
   skip (this is what makes the inbound/outbound paths safe to both run
   on every cron tick without constantly re-pushing unchanged releases).
3. If `githubReleaseId` is unset, create a new GitHub release
   (`POST /repos/{owner}/{repo}/releases` with `tag_name`, `name`, `body`,
   `prerelease`) and store the returned id. If set, check whether GitHub's
   copy has *also* changed since `githubLastSyncedHash` (one extra GET) —
   if so, this is the same conflict case as §7.3 step 5, handled
   identically (whichever direction's cron tick notices first "wins" the
   detection, the outcome is the same either way: flagged, not merged).
   Otherwise, update it (`PATCH /repos/{owner}/{repo}/releases/{id}`).
4. Assets: for each file in the TeamFork release's `files` not yet
   present (by filename) on the GitHub release, upload it via
   `POST https://uploads.github.com/repos/{owner}/{repo}/releases/{id}/assets?name={filename}`
   with the file's bytes as the body and its content type. Same
   never-overwrite rule as inbound (§3).
5. On full success: `githubSyncStatus: synced`, `githubSyncedAt: now`,
   refresh `githubLastSyncedHash`, clear `githubSyncError`.
6. On failure: `githubSyncStatus: failed`, `githubSyncError` set; picked
   back up by the next cron tick (step above) without any manual action,
   unless it's specifically a conflict (step 3), which needs a human.

## 8. UI surfaces (not yet built — backend-first, same as the rest of this feature family)

- **Release view/edit** (`ui/src/repositories/releases/releaseUpsertModal.js`):
  a read-only "Synced with GitHub" section once `githubReleaseId` is set —
  sync status badge, last synced time, link to the GitHub release, and
  (for `conflict`/`failed`) the error text plus a "Sync now" action.
- **Release list** (`ui/src/repositories/releases/releasesList.js`): a
  small GitHub icon badge next to any release that's linked, consistent
  with the existing GitHub status badge already shown per-repo in
  `repositoriesManageModal.js`.
- No new standalone modal needed — unlike export (which creates something
  that didn't exist), release sync always operates on a release/tag that
  already exists on at least one side, so it rides along with the
  existing create/edit flow rather than introducing a new entry point.

## 9. Permissions

Unchanged from the rest of this feature family: everything gating
`releases` today (`manageRepositories` on `channel.repository.project` to
create/update, per `migrations/1797980000_project_roles_rbac.go`) governs
the new GitHub-related fields too, since they're just additional fields on
the same record — no new permission is introduced. Reading a linked
release's sync status requires nothing beyond the existing
`readRepositories`/`manageRepositories` visibility split already on
`releases.ListRule`/`ViewRule`.

## 10. Security considerations

- No new instance-level config, no new permission on the GitHub App beyond
  what's already configured for the rest of this feature family — the
  Releases API and the asset-upload API are both covered by the
  repo-scoped `Contents: Read & write` permission already required for
  two-way sync and export (two-way mirroring spec §6.3), so there is
  nothing new to grant.
- Asset downloads/uploads both go through the same installation-token
  auth already used everywhere else in this feature family — tokens stay
  short-lived and in-memory only (org-mirroring spec §10), unchanged.
- A large release asset is still bounded by TeamFork's existing 500MB/file
  limit on the `files` field — an oversized GitHub asset simply fails to
  sync inbound (treated as an ordinary per-asset failure, §11) rather than
  being accepted and causing problems elsewhere.

## 11. Edge cases

- **A repo's tag already exists locally before this feature ships, with
  no corresponding release on either side:** nothing happens until a
  release is actually published referencing that tag on one side — tag
  sync alone doesn't create release rows.
- **The same release is edited on both sides in between two sync ticks,
  but ends up with identical content anyway** (e.g. both edits happened
  to produce the same final text): the hash comparison in §7.3/§7.4
  treats this as "unchanged," not a conflict — there's nothing to
  reconcile since both sides already agree, even though the detection
  logic can't tell *why* they agree.
- **One asset fails to upload/download (network error, name collision
  with a different file than expected) while others in the same release
  succeed:** handled per-asset, independently — a single failed asset
  doesn't block the others or the release metadata sync itself, and sets
  `githubSyncStatus: failed` with the specific asset named in
  `githubSyncError` so the next cron tick retries just the missing ones
  (the never-overwrite rule means already-synced assets are naturally
  skipped on retry).
- **A release's tag is deleted on GitHub after already syncing:** left
  alone on the TeamFork side entirely (§3's deletion non-goal) — the next
  sync tick simply stops seeing that GitHub release in the list, but
  nothing reaches back to touch the already-synced TeamFork row.
- **A repo is a one-way, `readOnlyMirror: true` import, and a maintainer
  tries to publish a brand-new TeamFork release against a tag that
  doesn't exist yet anywhere:** rejected the same way release creation
  already fails today without a matching tag (`releaseUpsertModal.js`'s
  existing tag-dropdown validation, org-mirroring spec's read-only
  enforcement) — this spec doesn't change that; a new tag can only
  originate from GitHub (then gets pulled in, §7.2) or from a `twoWay`
  repo's local push.
- **Converting a repo from `twoWay` back to `oneWay`
  (two-way mirroring spec §7.1) while it has linked, synced releases:**
  unaffected — release sync doesn't depend on `mirrorDirection` (§5), so
  existing linked releases keep syncing exactly as before; only future
  *new* tags would need to come from GitHub instead of a local push.

## 12. Rollout

- Fully opt-in in effect, though not through an explicit toggle: it
  activates automatically for any repo that already has `githubFullName`
  set, the moment this ships. The first sync tick after deploy treats
  every existing non-draft release on both sides as new-to-sync (§7.3/
  §7.4's "no matching row" branch) — this is the expected backfill
  behavior, not a special migration step.
- No new env vars, no new cron jobs — release and tag sync both ride the
  existing 5-minute content-sync tick and the existing on-demand "Sync
  now" endpoint, just doing more work per tick for GitHub-linked repos.

## 13. Decisions log

- **Full two-way sync, not pull-only or push-only.** Confirmed explicitly
  with the user before writing this spec, matching the project's existing
  two-way branch sync rather than introducing an asymmetric model just
  for releases.
- **Applies to any GitHub-linked repo regardless of `mirrorDirection`, not
  gated behind the existing two-way-for-branches toggle.** Confirmed
  explicitly with the user — the Releases API doesn't go through git
  transport at all (§5), so tying it to the branch-push toggle would be
  an arbitrary restriction, not a technical necessity.
- **Release assets sync too, not just metadata.** Confirmed explicitly
  with the user over a metadata-only v1 — accepted the added complexity
  of GitHub's separate upload-asset host and binary transfer in both
  directions (§7.3 step 6, §7.4 step 4) rather than deferring it.
- **A release's tag is the join key between the two systems — no new
  mapping collection.** Both GitHub and TeamFork already enforce a
  unique tag per repo independently (`hooks/uniqueReleaseTagPerRepo.go`
  on TeamFork's side), so reusing it avoids inventing a second identity
  for the same underlying concept.
- **New fields live directly on `releases`, not a sidecar collection** —
  unlike branches, every release is already a single TeamFork record with
  nothing to multiply, so there's no structural reason to split it out
  the way `githubMirrorBranches` was needed for per-branch state.
- **Tags sync via plain force-fetch/force-push, not the per-branch
  fast-forward-only/conflict machinery.** Tags are conventionally
  immutable once pushed; treating them like branches (which need
  divergence detection because two independent authors can each add
  commits) would be solving a problem tags don't really have in practice.
- **Draft releases never sync, in either direction.** Matches the
  existing behavior of `hooks/notificationsCreate.go`, which already
  skips drafts for notifications — extending that same boundary to
  GitHub sync avoids ever leaking a work-in-progress release prematurely.
- **An asset present on both sides (by filename) is never overwritten,
  and a release/asset deleted on one side is left alone on the other.**
  Consistent with the two-way mirroring spec's branch-deletion
  non-goal (§3 there) — this project's established default for every
  "something disappeared on one side" case is to leave the other side
  alone rather than propagate a deletion automatically.

No open questions at this time — revisit if new ones surface during
implementation, same as the prior two specs in this feature family.
