# Spec: Two-Way GitHub Mirroring (Outbound Push and Export on Top of the Existing Import)

Status: Draft — not yet implemented
Date: 2026-12-23

## 1. Summary

Extends `docs/features/github-org-repo-mirroring.md` (the existing one-way,
pull-only GitHub import) in two ways:

1. A maintainer can opt a specific imported `repositories` record into
   **two-way** sync: local pushes to that repo are accepted (instead of
   always rejected as a read-only mirror) and, once accepted, pushed onward
   to the same GitHub repo the import came from (§7.1–§7.5).
2. A maintainer can **export** a TeamFork-native repo (one that didn't come
   from a GitHub import at all) by having TeamFork create a brand-new repo
   on GitHub and push the existing content into it — establishing a
   two-way mirror in one step, the same way the import flow establishes a
   one-way mirror in one step (§7.6).

The GitHub App, installation, env-var-only config, and cron-polling model
are all unchanged — this spec adds an *outbound* push path on top of the
existing *inbound* fetch path, using the same installation token mechanism.
It assumes the GitHub App has already been given `Contents: Read & write`
(done — see the org-mirroring spec's §9, now superseded for two-way repos).
Export additionally requires a new App permission not yet configured — see
§6.3.

Repos that are neither imported nor exported keep exactly their current
behavior; nothing here changes them. Two-way and export are both explicit,
per-repo, maintainer-initiated actions.

## 2. Goals

- A maintainer can convert an existing (or new) GitHub import from
  read-only to two-way, per repo, without re-importing it.
- A two-way repo accepts local pushes under the same `writeRepositories`
  permission check every non-imported repo already uses (§9) — no new
  permission concept.
- A successful local push is mirrored to GitHub automatically, without the
  pusher doing anything GitHub-specific.
- Continue requiring zero inbound HTTP surface: outbound push is, like
  every other GitHub call in this codebase, an outbound request TeamFork
  initiates. No webhook, no callback — inbound sync (GitHub → TeamFork)
  stays exactly as polling-only as it already is (§5).
- When local and upstream history have diverged, detect it and stop —
  never silently drop commits on either side, and never auto-merge.
  Surface it the same way a repeated sync failure already is
  (`githubSyncNotifications`, §6.4 of the org-mirroring spec).
- A maintainer can take a TeamFork-native repo and export it to GitHub —
  TeamFork creates the new repo on GitHub and pushes the existing content
  into it — without the maintainer ever touching github.com or hand-running
  `git remote add`/`git push` themselves (§7.6). This should feel like the
  mirror image of the existing import repo-picker flow, not a separate,
  differently-shaped feature.
- An exported repo comes out the other end as an ordinary two-way repo
  (§7.1–§7.5 apply to it identically from that point on) — export is just
  a different way of *arriving* at a two-way repo, not a third sync mode.

## 3. Non-goals (out of scope for this spec)

- Automatic conflict resolution / merging of any kind. Divergence always
  means "stop and alert a human," never a server-side merge or
  force-pick-a-winner (see §5, Decision confirmed with the user before
  writing this spec).
- GitHub webhooks for inbound sync, or any other new inbound HTTP surface.
  Inbound stays on the existing 5-minute/hourly cron cadence (see §5,
  Decision confirmed with the user before writing this spec).
- Branch creation/deletion propagation in either direction for two-way
  repos. A branch deleted on one side is simply left alone on the other
  until a human reconciles it — see §7.3 and §11. (One-way imports are
  unaffected: they keep today's prune-on-fetch behavior, since there's no
  local push path to conflict with.)
- Syncing tags or releases (inherited from the org-mirroring spec, still
  out of scope).
- Mirroring issues/PRs/discussions (still out of scope, separate concern).
- Any new instance-level config. No new env vars — two-way sync reuses the
  exact same `TEAMFORK_GITHUB_APP_ID`/`_APP_PRIVATE_KEY`/`_INSTALLATION_ID`
  and the same installation-token minting as the existing import.
- GitLab support (unchanged non-goal).
- Converting a two-way repo back to a plain, non-GitHub-linked repo, or
  detaching it entirely. Downgrading two-way back to one-way read-only is
  in scope (§7.1); fully detaching from GitHub is not.
- A destination picker for export. Export always targets the one org the
  App is installed on (same as import always sources from it) — there is
  still only one GitHub org per instance (unchanged non-goal from the
  org-mirroring spec).
- Copying any GitHub-side repo settings on export beyond the repo's
  existence and content — branch protection rules, webhooks, team access,
  issue templates, etc. are not created or synced. The exported repo is a
  bare, empty-then-pushed-into repo, same as if a human had clicked
  "New repository" on github.com themselves.
- Transferring ownership of an existing GitHub repo into the org, or
  renaming/re-pointing an export after creation. Export creates exactly one
  new repo, once; fixing a typo'd name means deleting it on github.com and
  exporting again.

## 4. Terminology

(Extends the org-mirroring spec's §4.)

- **Two-way repo**: a `repositories` record with `githubFullName` set (an
  import, per the existing spec) and `mirrorDirection: twoWay`. Accepts
  local pushes and mirrors them to GitHub.
- **One-way repo**: the existing, unchanged import behavior —
  `mirrorDirection: oneWay` (the default for every existing and new
  import unless explicitly upgraded), permanently read-only.
- **Outbound push**: TeamFork, acting as a git client, pushing local
  branches to `https://x-access-token:{token}@github.com/{githubFullName}.git`
  using a freshly minted installation token — the mirror image of the
  existing inbound `fetchAllGithubBranches`.
- **Divergence / conflict**: a branch where both sides have commits the
  other doesn't have, since the last point both sides agreed on. Detected
  per-branch (§6.2, §7.3), never resolved automatically.
- **Export**: the mirror image of **Import** (org-mirroring spec §4) — a
  `repositories` record that did *not* come from GitHub (no
  `githubFullName`) gets a brand-new GitHub repo created for it, and its
  existing content pushed in, by a single maintainer action (§7.6). Lands
  as a two-way repo once it completes, same `githubFullName`/
  `mirrorDirection`/`readOnlyMirror` fields as any other two-way repo —
  there is no separate "exported" flag or status after creation.

## 5. Why fast-forward-only with no auto-merge, and why inbound stays polling-only

Both confirmed as explicit decisions before writing this spec, since each
materially changes its shape:

- **No auto-merge, ever.** A server-side process silently merging two
  histories (or picking a "winner" on force) can discard a commit a human
  never agreed to discard, with no review step. The existing one-way
  import already force-overwrites on every sync tick (§7.3 of the
  org-mirroring spec) — but that's safe *only* because one-way repos have
  no local push path, so there is never a second author to lose work from.
  Two-way repos have two legitimate authors (whoever pushes to TeamFork,
  and whatever lands on GitHub directly), so the force-always-wins model
  from one-way mode cannot carry over unmodified — see §7.3.
- **Inbound stays polling-only.** The existing org-mirroring spec's
  entire premise (§5 there) is that the instance may not be reachable from
  the public internet at all, so TeamFork never hosts an inbound endpoint
  for anything GitHub-related. Adding a webhook receiver just for faster
  two-way sync would reverse that for every instance running this feature,
  not just ones that opt into two-way. Outbound push doesn't need it: it's
  triggered by a local event TeamFork already observes directly (a
  completed `git-receive-pack`), not by anything happening on GitHub's
  side. Inbound change detection keeps the existing 5-minute cron cadence.
- **Export creates the GitHub repo itself, rather than asking the
  maintainer to create one on github.com first and link it.** Confirmed as
  an explicit decision before writing this part of the spec, over a
  cheaper alternative (maintainer creates an empty repo on github.com,
  then picks it from a list — reusing the import picker's
  `GET /installation/repositories` call and no new App permission). The
  whole point of the import flow is that a maintainer never leaves
  TeamFork or hand-runs git commands to get a GitHub repo mirrored in;
  export should feel the same in reverse. That symmetry is worth the one
  new App permission it costs (§6.3) — a maintainer typing a repo name
  into a TeamFork form, not a context switch to github.com.

## 6. Data model

Branches are tracked individually in a new collection rather than as a
single JSON blob on `repositories` — see §6.2. This is what lets each
branch sync, conflict, and recover independently of the others on the same
repo (§7.2, §7.3), instead of one status describing the whole repo.

### 6.1 New field on `repositories`

| field | type | notes |
|---|---|---|
| `mirrorDirection` | select (`oneWay`, `twoWay`) | defaults to `oneWay` for every existing and newly-created import — see §7.1 for how a maintainer upgrades a repo to `twoWay`. Meaningless (empty) for non-imported repos. |
| `readOnlyMirror` | bool (existing) | unchanged field, unchanged enforcement in `hooks/gitOverSSH.go` (§7.4 of the org-mirroring spec, untouched by this spec). Two-way upgrade (§7.1) is implemented as simply setting this to `false` — the existing push-rejection check in `serveGitCommand` needs no code change at all for this half of the feature. |
| `importStatus` | select (existing, unchanged) | no new values needed — `importing`/`synced`/`syncing`/`failed`/`access_revoked` still describe the repo-level import lifecycle exactly as in the org-mirroring spec. Re-used verbatim for export (§7.6): `importing` while the GitHub repo is being created and the initial content pushed, `synced` once done, `failed` on error — same meanings, same field, just reached from the opposite direction. Per-branch divergence is tracked separately (§6.2) rather than folded into this field, since a single two-way repo can have one branch conflicted while the rest sync normally. |
| `githubSource` | select (`imported`, `exported`) | set once at creation time — `imported` by the existing import flow (org-mirroring spec §7.2), `exported` by §7.6 — and never changed afterwards. Display-only: nothing in this spec branches behavior on it, it exists purely so the UI (§8) can say "Mirrored from GitHub" vs. "Exported to GitHub" instead of showing identical, origin-less repos. Empty for repos that are neither. |

`mirrorDirection` and `githubSource` are maintainer-writable only, same
`updateRule` as the rest of `repositories` (unchanged from the org-mirroring
spec).

### 6.2 New collection: `githubMirrorBranches`

One row per branch, but only for `twoWay` repos — rows are created when a
repo is upgraded to two-way (§7.1, seeded from its current branches) and
deleted when it's downgraded back to one-way (§7.1) or when the repo itself
is deleted (`cascadeDelete`). One-way repos never have rows here at all —
there's nothing to track per-branch when the whole repo is force-fetch
read-only.

| field | type | notes |
|---|---|---|
| `id` | text (system) | |
| `repository` | relation → `repositories`, `cascadeDelete: true` | |
| `name` | text | the branch name (e.g. `main`); unique together with `repository` |
| `lastSyncedSha` | text | the last SHA both TeamFork and GitHub are known to agree on for this branch — the divergence-detection baseline (§7.3). Updated after every successful inbound fetch *and* every successful outbound push for this branch. Supersedes relying on the existing repo-level `lastSyncedSha` (which only ever tracked the default branch) for two-way repos. |
| `status` | select (`synced`, `conflict`) | per-branch — see §7.2/§7.3 for what flips it to `conflict` and §7.4 for how it flips back |
| `lastSyncError` | text | set when `status` is `conflict`, or on the most recent push/fetch failure for this branch |
| `created` / `updated` | autodate | |

Maintainer-writable only (same visibility and write gating as
`repositories` itself — see §9): `listRule`/`viewRule` follow the same
project-`readRepositories` check as `repositories.viewRule`, so anyone who
can see the repo can see its per-branch sync state; `createRule`/
`updateRule`/`deleteRule` are unset (server-only — rows are only ever
written by the sync code in §7.1–§7.3, never directly by a client).

### 6.3 GitHub App permissions

| permission | level | scope | needed for |
|---|---|---|---|
| `Contents` | repository | Read & write | already configured (done, per the user, before this spec was written) — inbound fetch (existing) and outbound push (§7.2) on repos the App already has access to |
| `Metadata` | repository | Read-only | already configured, unchanged — sufficient for everything this feature needs |
| `Administration` | **organization** | Read & write | **not yet configured — new requirement, for export only (§7.6).** GitHub's repo-creation endpoint (`POST /orgs/{org}/repos`) requires this org-level permission; it is not covered by the repo-scoped `Contents` permission at all, since there is no existing repo to scope it to until after creation. |

The same installation token minting (`mintGithubInstallationToken`,
`hooks/githubApp.go`) is reused for all three — no new token-minting code
path, just a token that, once this permission is added on github.com, also
carries org-level repo-creation rights. Two-way sync on already-imported
repos (§7.1–§7.5) needs nothing beyond what's already configured; only
export (§7.6) needs this new permission. Until the operator adds it (same
one-time, github.com-side App-settings change as the earlier `Contents`
upgrade — see org-mirroring spec §7.1 step 1), the export action should
fail fast with a clear "Administration permission not granted" error
rather than attempting the API call and surfacing GitHub's own 403.

## 7. Flows

### 7.1 Upgrading an import to two-way (or back to one-way)

1. From the repository's manage view, a maintainer with `manageRepositories`
   on the project toggles "Allow pushing to GitHub" on an existing import
   (or on a brand-new one immediately after §7.2 of the org-mirroring
   spec's import flow completes).
2. Turning it **on**: sets `mirrorDirection: twoWay`, `readOnlyMirror: false`,
   and creates one `githubMirrorBranches` row per current local branch,
   `status: synced`, `lastSyncedSha` set to that branch's current tip (since
   by construction every branch is currently in sync with GitHub — the
   import/sync machinery already guarantees that for a repo that isn't
   already `failed`/`access_revoked`). From this point, local pushes are
   accepted (§7.2) and outbound sync runs.
3. Turning it **off**: sets `mirrorDirection: oneWay`, `readOnlyMirror: true`,
   and deletes all of this repo's `githubMirrorBranches` rows (nothing left
   to track per-branch once it's a plain force-fetch read-only mirror
   again). Local pushes are rejected again immediately (existing, unchanged
   check). Inbound sync reverts to the existing force-always-wins behavior
   (§7.3's "one-way" branch of the logic). This is a one-way (pun intended)
   safety valve — if two-way sync is causing problems for a repo, a
   maintainer can always fall back to the original, simpler read-only
   import without detaching it from GitHub entirely.

### 7.2 Outbound sync — local push triggers a push to GitHub

1. A local `git push` over SSH reaches `serveGitCommand` in
   `hooks/gitOverSSH.go` exactly as today. For a `twoWay` repo,
   `readOnlyMirror` is `false` (§7.1), so the existing `writeRepositories`
   permission check (unchanged) is what gates it — not a new check.
2. Once `gitbackend.Serve(...)` returns successfully for a
   `transport.ReceivePackService` command against a `twoWay` repo, fire an
   async job (`routine.FireAndForget`, the same pattern already used for
   the initial clone — §7.2 of the org-mirroring spec) that pushes every
   local branch to GitHub. Pushing every branch rather than tracking
   exactly which refs the client updated mirrors the existing inbound
   design choice to fetch every branch rather than just the one that
   changed (org-mirroring spec §13's decision log) — one push
   implementation, reused for every outbound sync, same as the one fetch
   implementation already reused for import + inbound sync.
3. For each local branch, look up (or create, if a new branch was pushed
   that has no row yet — `status: synced`, seeded from this push) its
   `githubMirrorBranches` row and compare the branch's current tip to that
   row's `lastSyncedSha`:
   - Unchanged (tip == `lastSyncedSha`): nothing to push, skip.
   - Local tip descends from `lastSyncedSha` (a normal forward push): push
     it, `Force: false`, no `Prune` — a plain, non-force push, so a
     non-fast-forward is rejected by construction rather than by an extra
     check. On success, update that row's `lastSyncedSha` to the new tip
     (`status` stays/returns to `synced`).
   - Local tip does **not** descend from `lastSyncedSha` (the local history
     for that branch was rewritten, e.g. a force-push from a client with
     `writeRepositories` access): this is caught the same way as
     GitHub-side divergence below, since from TeamFork's perspective it
     can't yet tell whether GitHub's side also moved — the push attempt
     itself will reveal that (non-fast-forward rejection from GitHub if
     GitHub's tip isn't an ancestor of the new local tip either).
4. A rejected (non-fast-forward) push means GitHub's branch has commits
   TeamFork doesn't have locally — i.e., inbound sync for that specific
   branch hasn't caught up yet, or someone pushed directly to GitHub in the
   interim. Set that branch's row to `status: conflict` with a
   `lastSyncError`, leaving its `lastSyncedSha` untouched, until the next
   inbound fetch (§7.3) picks up GitHub's new tip and either resolves it
   cleanly or confirms the conflict stands. Every other branch's row on the
   same repo is untouched by this — each branch pushes, succeeds, or
   conflicts independently. Never retried with `Force: true` automatically.
5. On any outbound push failure (network, auth, non-fast-forward), raise it
   through the exact same `githubSyncNotifications` machinery the existing
   inbound content-sync already uses (org-mirroring spec §7.3), naming the
   specific branch in the alert message. The existing
   `consecutiveSyncFailures` counter stays repo-level (unchanged from the
   org-mirroring spec) for the non-conflict failure modes (network/auth);
   a `conflict` status, by contrast, alerts once immediately rather than
   waiting for a streak, since it's a different and more actionable kind of
   failure — see §7.3.

### 7.3 Inbound sync adjustments for two-way repos

The existing content-sync cron (org-mirroring spec §7.3) is unchanged for
**one-way** repos — force-fetch, always wins, no change at all.

For **two-way** repos, force-always-wins is no longer safe, since a local
push may have added commits GitHub doesn't have yet. The fetch step
changes to:

1. Fetch GitHub's branches into a separate ref namespace first
   (`refs/remotes/github/*`, not directly onto `refs/heads/*`) — a plain
   fetch, not a force-fetch onto the live branch.
2. For each branch with a `githubMirrorBranches` row, compare the local
   branch tip to that row's `lastSyncedSha`:
   - Local tip == `lastSyncedSha` (no un-pushed local commits on this
     branch): fast-forward `refs/heads/{branch}` to match
     `refs/remotes/github/{branch}` if GitHub moved, and update that row's
     `lastSyncedSha` to the new tip (`status` stays/returns to `synced`).
     This is the common case — most ticks, nothing changed on either side.
   - Local tip != `lastSyncedSha`, but GitHub's tip is unchanged since
     `lastSyncedSha`: nothing to do here — the local branch has
     outbound-pending commits; the *next* outbound attempt (§7.2, or the
     one still in flight) is what reconciles this, not inbound sync. The
     row is left untouched.
   - Local tip != `lastSyncedSha` **and** GitHub's tip also moved past
     `lastSyncedSha` (true divergence — both sides have commits the other
     doesn't): set that row's `status: conflict` with a `lastSyncError`,
     leave both `refs/heads/{branch}` and `lastSyncedSha` untouched, and
     alert via `githubSyncNotifications` immediately (not gated behind the
     `consecutiveSyncFailures` streak threshold the org-mirroring spec uses
     for ordinary fetch failures — a conflict needs a human regardless of
     how many ticks it's been seen on). Every other branch's row on the
     same repo is evaluated and updated independently in the same tick —
     a conflict on one branch never blocks or skips the others.

### 7.4 Resolving a conflict

There is no in-app merge tool — this is explicitly a non-goal (§3). A
maintainer resolves it the same way any two diverged git remotes are
reconciled outside TeamFork entirely:

1. Fetch both sides directly (TeamFork's SSH remote, and GitHub directly)
   from a local clone.
2. Merge or rebase as appropriate, using ordinary `git` tooling.
3. Push the result to TeamFork. This is accepted immediately — a branch's
   row being `status: conflict` does not itself block pushes to TeamFork,
   only describes that branch's sync state for display purposes.
4. The next outbound sync attempt (§7.2) pushes the resolved history to
   GitHub; since it now correctly descends from GitHub's current tip, it
   succeeds as a normal fast-forward, that branch's row updates
   `lastSyncedSha` and flips back to `status: synced` automatically — no
   separate "resolved" action needed, and no effect on any other branch's
   row on the same repo.

### 7.5 One-way repos are completely unaffected

Every behavior in the org-mirroring spec — force-fetch-always-wins,
permanent `readOnlyMirror: true`, branch pruning on fetch — continues to
apply verbatim to any repo that hasn't been explicitly upgraded via §7.1.
This spec adds a path, not a replacement.

### 7.6 Exporting a TeamFork-native repo to GitHub

The mirror image of the org-mirroring spec's §7.2 import flow: instead of
picking an existing GitHub repo to pull from, a maintainer names a
brand-new one for TeamFork to create and push into.

1. From a repo that has no `githubFullName` set (i.e. not already an
   import or a prior export), a maintainer with `manageRepositories` on the
   project opens an "Export to GitHub" action from the repository manage
   view (§8).
2. The export form asks for a repo name (prefilled with the TeamFork
   repo's own name, editable — GitHub's own name-validity rules apply) and
   visibility (private/public, defaulting to private). The destination org
   is shown read-only (the single org the App is installed on, from the
   cached `accountLogin` — org-mirroring spec §6.2) — there is nothing else
   to pick (§3).
3. On submit, the request is validated synchronously (name non-empty,
   repo doesn't already have a `githubFullName`) and the record is updated
   to `importStatus: importing` immediately so the UI reflects
   in-progress state without waiting on the async job below — same pattern
   the import flow already uses.
4. The actual work runs async (`routine.FireAndForget`, same as import):
   mint an installation token, call GitHub's org repo-creation endpoint
   with the requested name/visibility. On failure (name already taken in
   the org, permission not granted — §6.3, rate limit, etc.): `importStatus: failed`,
   `lastSyncError` set to GitHub's reported reason, nothing else changed —
   the TeamFork repo is untouched and can be retried with a different name.
5. On successful creation: push every local branch into the new, empty
   GitHub repo (the same "push every branch" logic as ordinary outbound
   sync, §7.2 — against an empty remote, every branch's push is trivially
   a fast-forward from nothing, so no divergence handling is needed on this
   first push).
6. On success: set `githubFullName` (the new `{org}/{name}`),
   `githubDefaultBranch` (the TeamFork repo's current HEAD branch),
   `githubSource: exported`, `mirrorDirection: twoWay`,
   `readOnlyMirror: false`, `importStatus: synced`, and create one
   `githubMirrorBranches` row per pushed branch (`status: synced`,
   `lastSyncedSha` = that branch's tip) — exactly the end state §7.1's
   "turning two-way on" flow produces, just arrived at by creating the
   GitHub side instead of assuming it already existed. From this point the
   repo is an ordinary two-way repo; §7.1–§7.5 apply to it with no special
   casing for how it got there.
7. On a push failure *after* the GitHub repo was already created (step 5
   failing partway, e.g. network drop mid-push): `importStatus: failed`,
   `lastSyncError` set, but the now-existing (empty or partially-pushed)
   GitHub repo is left as-is — see §11 for why this isn't auto-cleaned-up.
   A maintainer can retry the export (idempotent: skips repo creation if
   `githubFullName` somehow got set, otherwise re-push covers a partial
   push) or delete the orphaned GitHub repo by hand and retry from scratch.

## 8. UI surfaces (not yet built — this is a backend-first spec, same as the org-mirroring feature)

- **Repository manage modal** (extends the existing "Mirrored from GitHub"
  section from the org-mirroring spec's §8): an "Allow pushing to GitHub"
  toggle (§7.1), and when two-way, a per-branch table reading
  `githubMirrorBranches` directly — one row per branch with its `status`
  badge (synced / conflict), `lastSyncedSha`, and `lastSyncError` — instead
  of a single repo-wide status badge.
- A branch row with `status: conflict` surfaces the resolution steps from
  §7.4 directly inline (not just a generic error string), since the fix
  requires action outside TeamFork entirely.
- **"Export to GitHub" action** (§7.6), on any repo with no
  `githubFullName` yet: a small form (name, visibility) in the same manage
  modal shell the import repo-picker already uses, reusing its layout
  rather than introducing a differently-shaped modal for what is
  conceptually the same kind of action pointed the other direction. Once
  export succeeds, that same modal section switches to showing the
  standard two-way "Mirrored from GitHub"/branch-table view (§8, previous
  bullet) — there's no separate ongoing "export" view, since after
  creation an exported repo is indistinguishable in the UI from a two-way
  import (aside from the `githubSource` label, §6.1).
- While an export is in flight (`importStatus: importing`), the modal
  shows the same "importing…" state the import flow already renders for a
  fresh import — no new loading-state UI needed.

## 9. Permissions

Unchanged from the org-mirroring spec, with one addition: toggling
`mirrorDirection` (§7.1) requires `manageRepositories` on the project
(the same permission that already gates import actions, per
`requireManageRepositoriesMiddleware` in `hooks/githubMirror.go`). Pushing
to a two-way repo requires `writeRepositories`, exactly like pushing to any
non-imported repo — two-way does not grant or require any new permission
of its own. Viewing `githubMirrorBranches` rows for a repo requires
`readRepositories` on that repo's project — the same visibility anyone
already needs to see the repo at all (§6.2). Exporting (§7.6) requires
`manageRepositories` on the project the repo belongs to — the same
permission as every other GitHub-affecting action in this spec, not a new
one.

## 10. Security considerations

- The App now holding `Contents: Read & write` means a leaked installation
  token could write to the org's repos, not just read them — same token
  lifecycle as before (minted on demand, held in memory for one job, never
  persisted — org-mirroring spec §10), so the exposure window is unchanged,
  only the blast radius if a token were ever captured mid-flight.
  Installation tokens remain scoped to exactly the repos the App was
  installed against — not org-wide write access beyond that.
- Outbound push introduces no new inbound surface (§5) — it's an outbound
  call TeamFork initiates, triggered by a local event (a completed local
  push) it already observes directly.
- A `writeRepositories` grant on a two-way repo is now effectively also a
  grant to write to the linked GitHub repo (once pushed, outbound sync
  mirrors it there automatically, non-fast-forward pushes aside). This is
  worth calling out explicitly to anyone auditing project permissions after
  this feature ships — `writeRepositories` on a two-way-mirrored project
  carries more real-world reach than it did when every import was
  read-only.
- **The `Administration` permission export needs (§6.3) is broad and
  org-level, not scoped to a single repo.** GitHub doesn't offer a
  narrower grain that covers "create repos" without also covering other
  org-administration actions the token's scope nominally permits. This is
  a real increase in what a leaked installation token could do, beyond
  what §10's first bullet already covers for `Contents`. Worth documenting
  plainly for whoever manages the App on github.com as a known tradeoff
  of enabling export, not something this spec can narrow further — a
  future, more scoped alternative (if GitHub ever offers one) would be a
  welcome follow-up, not a blocker to shipping this version.
- `manageRepositories` gating export (§9) matters more than it does for
  most other actions this permission already gates: it is now also,
  transitively, the permission to make GitHub API calls that create
  publicly-reachable (if visibility is set to public) resources under the
  org, using the instance's own App credentials. Worth keeping in mind
  when deciding who holds `manageRepositories` on a project, same caution
  as any other action that reaches out to a third-party service on a
  user's behalf.

## 11. Edge cases

- **A branch is deleted locally on a two-way repo:** left alone on GitHub
  (§3) — not pushed as a deletion, not reported as a conflict either, since
  deleting a ref isn't itself divergent history. Deferred to a future spec
  if this turns out to matter in practice.
- **A branch is deleted on GitHub for a two-way repo:** the existing
  one-way fetch would prune it locally (org-mirroring spec §7.3); for
  two-way repos that prune is suppressed (§7.3 here) to avoid deleting a
  local branch that might have unpushed commits — its
  `githubMirrorBranches` row is simply left as-is until a human decides
  what to do with it.
- **Toggling two-way on a repo that's currently `failed`/`access_revoked`:**
  rejected at the API level — two-way only makes sense once a repo is
  cleanly `synced`, since §7.1's row-seeding assumes every branch is
  currently caught up.
- **Two outbound pushes racing** (two local `git push`s to different
  branches landing in quick succession): each fires its own
  `routine.FireAndForget` job; since §7.2 operates per-branch and GitHub's
  own ref-update is atomic per-branch, this is safe without additional
  locking — worst case is two jobs redundantly re-checking branches that
  didn't change.
- **The installation's write access to a specific repo is revoked on
  GitHub** (even though read access remains): outbound push fails with a
  permission error from GitHub; surfaces through the same failure-alerting
  path as any other outbound push failure (§7.2) — no special-cased
  detection needed, since it's indistinguishable in effect from any other
  auth failure the existing reconciliation/alerting already handles.
- **Reverting a two-way repo back to one-way (§7.1) while a conflict is
  active:** allowed — this is the intended escape hatch. The repo falls
  back to `readOnlyMirror: true`, local pushes are rejected again, and
  inbound sync reverts to force-always-wins, discarding whatever local-only
  commits existed on the conflicted branch(es). This is a deliberate,
  maintainer-initiated choice to give up on reconciling two-way sync for
  that repo, not a silent data-loss path — worth surfacing a confirmation
  step in the UI (§8) rather than a plain toggle-off when a conflict is
  currently active.
- **Export name collides with an existing repo in the org:** GitHub's
  creation call rejects it; surfaced as `importStatus: failed` with
  GitHub's message (§7.6 step 4) — the maintainer picks a different name
  and retries. No TeamFork-side uniqueness check needed beyond that, since
  GitHub is the authority on names within its own org.
- **Export partially succeeds** (GitHub repo created, but the initial
  push of one or more branches fails mid-way, e.g. a very large repo
  timing out): left exactly as described in §7.6 step 7 — `importStatus: failed`,
  the GitHub repo exists (possibly with only some branches pushed), and a
  retry re-pushes everything (safe — a push of a branch already at the
  right tip on GitHub is a no-op). No automatic deletion of the
  partially-created GitHub repo on failure, since deleting a GitHub
  repository is itself a destructive, one-way action this spec isn't
  willing to trigger automatically on TeamFork's own retry logic.
- **The `Administration` permission isn't granted yet when export is
  attempted:** caught before making any GitHub call (§6.3) — fails fast
  with a clear message rather than surfacing GitHub's raw 403, since this
  is the one new prerequisite this spec introduces that an operator could
  easily have missed when upgrading `Contents` earlier.
- **Exporting a repo that's empty** (no commits on any branch yet — e.g. a
  brand-new TeamFork repo with nothing pushed, see
  `ui/src/repositories/repositoryExplorer.js`'s "push your local
  repository" empty state): the GitHub repo is still created, just with
  nothing pushed into it (step 5 is a no-op on zero branches) — the repo
  lands as a two-way repo with zero `githubMirrorBranches` rows, same as
  any other repo before its first branch exists.

## 12. Rollout

- Fully opt-in, per repo. Every existing import defaults to
  `mirrorDirection: oneWay` and is completely unaffected until a maintainer
  explicitly upgrades it (§7.1). Export (§7.6) only ever applies to a repo
  a maintainer explicitly chooses to export — no existing repo is affected
  by this feature shipping until someone clicks "Export to GitHub."
- No new env vars, no new cron jobs — outbound push reuses the existing
  installation-token minting and fires from the existing SSH push path
  rather than its own cron, and inbound sync's cron cadence is unchanged
  (only its per-repo logic branches on `mirrorDirection`).
- Export specifically also requires one new one-time operator action
  before it can be used at all: adding the `Administration` (organization,
  Read & write) permission to the GitHub App on github.com (§6.3). Until
  that's done, export should be hidden or disabled in the UI rather than
  offered and failing — the two-way-on-existing-imports half of this spec
  (§7.1–§7.5) needs no such gate and can ship independently.

## 13. Decisions log

- **No auto-merge, ever — fast-forward-only in both directions, reject and
  alert on divergence** (§5, §7.2, §7.3). Confirmed explicitly with the
  user before writing this spec, over a last-writer-wins alternative.
- **Inbound sync stays polling-only; no GitHub webhook is introduced**
  (§5). Confirmed explicitly with the user before writing this spec, over
  adding a webhook receiver for faster inbound updates — preserves the
  org-mirroring spec's "no inbound HTTP surface at all" property for every
  instance, not just ones that skip two-way.
- **Two-way is a per-repo opt-in (`mirrorDirection`), not a per-project or
  instance-wide switch** (§6.1, §7.1), and reuses the existing
  `readOnlyMirror` enforcement field verbatim rather than adding a second
  push-rejection check — turning two-way on/off is just flipping two
  fields together.
- **Branches are tracked individually in a new `githubMirrorBranches`
  collection, not as a single JSON blob or a repo-level status field**
  (§6.2). Decided explicitly, overriding this spec's own earlier draft
  (which had proposed a `mirrorBranchShas` JSON field on `repositories`
  plus a repo-level `conflict` import status). A dedicated row per branch
  is what makes "one branch conflicts, the rest keep syncing normally"
  (§7.2, §7.3) a direct consequence of the data model rather than an
  internal distinction hidden inside one JSON object and one repo-wide
  status — each branch has its own queryable, alertable, independently
  resolvable record. This also removes what had been an explicit open
  question in this spec's first draft (whether non-conflicted branches
  should keep syncing independently) — with per-branch rows that's simply
  what naturally happens, not a separate design decision to make.
- **Outbound push reuses the installation token and App from the existing
  one-way import — no new instance config** (§6.3). The only prerequisite
  was the App's `Contents` permission moving to Read & write, already done
  before this spec was written.
- **Branch deletion propagation is explicitly out of scope for two-way
  repos in both directions** (§3, §11) — simpler and safer to leave deleted
  branches alone on both sides for now than to get prune semantics right
  under divergence on the first pass of this feature.
- **Export creates a brand-new GitHub repo via the API, rather than having
  the maintainer create an empty one on github.com and pick it from the
  existing import picker** (§5, §7.6). Confirmed explicitly with the user
  over the cheaper, no-new-permission alternative — chosen for ergonomic
  symmetry with the import flow (a maintainer never leaves TeamFork for
  either direction), at the cost of requiring a new, broad, org-level
  `Administration` permission (§6.3, §10) that the lower-friction
  alternative would not have needed.
- **Export reuses every existing two-way field and flow rather than
  introducing its own status/data model** (§6.1, §7.6) — `githubFullName`/
  `mirrorDirection`/`readOnlyMirror`/`importStatus`/`githubMirrorBranches`
  are all set to exactly the values the "upgrade an import to two-way"
  flow (§7.1) would produce. The only new field is `githubSource`
  (`imported` vs. `exported`), and it's display-only — nothing in this
  spec's sync logic branches on how a two-way repo came to exist.
- **A failed or partial export does not delete the GitHub-side repo it
  may have already created** (§7.6, §11) — automatically deleting a
  GitHub repository as a side effect of TeamFork's own retry/failure
  handling was judged riskier than leaving an orphaned empty repo for a
  human to clean up by hand.

No open questions at this time for either half of this spec — revisit if
new ones surface during implementation, same as the org-mirroring spec's
own closing note.
