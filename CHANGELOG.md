## v0.2.3

- Updated to [PocketBase v0.43.3](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.43.3%22).


## v0.2.2

- Updated to [PocketBase v0.43.2](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.43.2%22) _(⚠️ Contains a security fix)_.

- Minor releases rendering optimization.


## v0.2.1

- Slightly better mobile support for the commits preview modal ([#19](https://ganigeorgiev.com/bugstage/discussions/19)).

- Show a more user friendly message on non-API file rendering errors.


## v0.2.0

- Updated to [PocketBase v0.43.1](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.43.1%22).

- Stream commit diffs and early return for `HEAD` requests.

- Improved rendering performance of large diffs _(up to 4x for 20MB diff text)_.

- Added option to retry file previews within the UI in case the file stream fails mid-transfer or due to rate limiting.

- Added a system cron to auto cleanup outdated cached git archives.


## v0.1.0

- Updated to [PocketBase v0.43.0](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.43.0%22).

- Use Go's `sha1` instead of the custom `sha1cd` since it is faster and we don't need collisions detection because repositories are trusted source _(only maintainers are allowed to `git push`)_.

- Adjusted the default value of `BUGSTAGE_SMART_HTTP_MAX_WORKERS` env to be `GOMAXPROCS - 1`.
    _This was done to ensure that by default there will be at least 1 thread free for non-git related tasks._

- Extend the default notifications trigger threshold when updating special discussion fields (e.g. when changing private to public).

- Fixed preview of private discussion attachments.

- Fixed the direct link to a single releases channel.

- Fixed minimized reply styles.

- Reduced unnecessary layout updates on auth refresh.

- Added `noscript` tag and help text in case of missing required JS browser features.


## v0.1.0-rc.11

- Enabled browser's spellcheck in the Markdown editor.

- Allowed `.txt` extension for the special quick preview files ([#15](https://ganigeorgiev.com/bugstage/discussions/15)).


## v0.1.0-rc.10

- Updated to [PocketBase v0.42.3](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.42.3%22).


## v0.1.0-rc.9

- Fixed notifications concurrent map write error.

- Updated the format of the commit preview modal label.

- Added text-wrapping styles for the releases Atom feed `<pre>` tag and encoded the release Markdown.


## v0.1.0-rc.8

- Implemented some basic Git over HTTP DoS prevention guards:
    - Added env `BUGSTAGE_SMART_HTTP_MAX_WORKERS` - the max number of concurrent Git Smart HTTP calls _(default to the value of `GOMAXPROCS`, usually total number of CPUs)_.
    - Added env `BUGSTAGE_SMART_HTTP_MAX_EXEC_TIME` - the max time in seconds a single Git Smart HTTP operation can run _(default to `150`)_.

- Added the full release date as `title` on hover.

- Fixed refs dropdown not properly grouping by ref type after first lazy load.

- Force close open modals after auth state change.


## v0.1.0-rc.7

- Updated to [PocketBase v0.42.2](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.42.2%22).

- Added `.webm` to the list of allowed video previews.


## v0.1.0-rc.6

- Updated to [PocketBase v0.42.1](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.42.1%22).

- Updated npm dependencies.


## v0.1.0-rc.5

- Updated to [PocketBase v0.42.0](https://ganigeorgiev.com/pocketbase/pocketbase/releases?expr=tag%3D%22v0.42.0%22).

- Fixed discussion and comment history rotation.

- Auto refresh the user auth token ~5s before expiration in case short tokens are configured and the user left the BugStage tab open for days.

- Don't unnecessery reload the discussions listing.

- Added support for tooltips in the footer credits links.

- Adjusted dynamic document title.

- Returns the ref commit hash in the refs list.

- Skip unnecessery body buffer write for `HEAD` git content requests.

- Other minor UI fixes (improved text and surface colors contrast, smaller breadcrumbs responsive threshold, added fallback styles for the scroll to top button for  browsers that don't support yet `scroll-state` queries, fixed discussion create/update toast message typo, etc.)


## v0.1.0-rc.4

- Fixed file token auto refresh.

- Added support to preview uploaded attachments while creating a discussion or comment ([#6](https://ganigeorgiev.com/bugstage/discussions/6)).

- Updated `Dompurify.ALLOWED_URI_REGEXP` to allow `blob:...` urls (for the dragged image attachments).

- Hide the comment edit and pin controls once a discussion is locked.

- Auto detect and set the default repo branch on first refs or tree request ([#10](https://ganigeorgiev.com/bugstage/discussions/10)).

- Don't force reload the file explorer list if the auth state didn't change.

- Added "Code source" button to the releases.

- Added unique constraint for the SSH key `fingerprint` field.

- Other minor UI fixes (fix breadcrumb long filename overflow, fixed accordion styles, etc.).


## v0.1.0-rc.3

- Forced plain text mime type for the raw non-binary files.

- Optimized preview of large text files.

- Disabled autocomplete for the user registration form.

- Reload the releases list after release modal save and show the saving loader on the related draft/publish buttons.

- Increased the batch notifications interval to 10 minutes.

- Updated the subject line of the batch notifications email to allow mail clients to better group and organize them.

- Added a different favicon when there are unread notifications.

- Excluded git archives from the backups.

- Fixed Atom feed channel filter.


## v0.1.0-rc.2

- Correctly invoke the verification request after registration.

- Fixed the batched email discussion links.

- Enabled OAuth2 username load by default.

- Added missing license info to the vendored fonts and downgraded RemixIcon to 4.8.0 ([pocketbase#8352](https://ganigeorgiev.com/pocketbase/discussions/8352)).

- Auto open the new discussion form with preselected category ([#1](https://ganigeorgiev.com/bugstage/discussions/1)).

- Added latest release label in the repositories sidebar ([#1](https://ganigeorgiev.com/bugstage/discussions/1)).

- Hide pinned discussion color controls for non-maintainers ([#2](https://ganigeorgiev.com/bugstage/discussions/2)).


## v0.1.0-rc.1

Hello world!

This is the first prerelease of [BugStage](https://bugstage.dev).

**There are probably a lot of bugs and I'd suggest to wait for at least v0.1.0 before considering to run it on your own server.**
