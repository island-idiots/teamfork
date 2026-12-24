package hooks

import (
	"net/http"
	"os"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// authOnlyRule is the generic anti-scraping gate
// migrations/1797880159_require_auth.go set on several collections (just
// "is logged in", nothing project-specific). home and users are reconciled
// under TEAMFORK_OPEN the same way as the member-gated collections below:
//   - home is the landing page shown alongside the project list, not
//     "nested project content" - without this, pageHome's title/intro
//     would silently 403 for a guest and fall back to a generic title.
//   - users is needed to resolve author names/avatars on anything
//     TEAMFORK_OPEN already makes visible (discussions, comments, ...) -
//     without it, those expands just silently fail to resolve for a
//     guest, same as they would for any missing/inaccessible expand.
//     Opening it is no more exposed than today's existing behavior for
//     any two logged-in users who aren't each other: the require_auth
//     migration's rule was only ever "must be logged in", not "must be
//     your own profile" - any authenticated user can already list/view
//     any other user. The actual privacy boundary is field-level
//     (hooks/filterUserFields.go hides verified/created/updated for
//     anyone who isn't the owner or a superuser, authenticated or not;
//     PocketBase's own emailVisibility handles email the same way
//     regardless of auth state) - that boundary is unaffected by this
//     collection-level rule change.
const authOnlyRule = `@request.auth.id != ""`

var authOnlyOpenCollections = []string{"home", "users"}

// gatedRule pairs a collection with the rule it's restored to once its
// corresponding "open" setting is disabled.
type gatedRule struct {
	collection string
	rule       string
}

// memberGatedCollections are collections whose normal list/view rule is
// exactly "is the requester a member of the relevant project" - no
// additional permission flag beyond that. These are exactly the
// collections a baseline Member role (docs/features/project-roles-rbac.md
// §6) can already see on every project they belong to, so enabling
// TEAMFORK_OPEN extends that same baseline visibility to every project, for
// anonymous requests too.
//
// Deliberately NOT included here: repositories/channels/releases (see
// repoGatedCollections below - a separate, more permissive setting, since
// Member itself doesn't hold readRepositories either). Also not included:
// anything gated by `user = @request.auth.id` (personal notifications,
// settings, etc.) - those have no "project member" concept to extend in
// the first place, and must never open to anonymous requests.
var memberGatedCollections = []gatedRule{
	{"categories", `@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`},
	{"labels", `@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`},
	{"links", `@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`},
	{"discussions", `@request.auth.id != "" && category.project.projectRoles_via_project.user ?= @request.auth.id`},
	{"comments", `@request.auth.id != "" && discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`},
	{"discussionStats", `@request.auth.id != "" && discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`},
	{"discussionHistory", `@request.auth.id != "" && discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`},
	{"commentHistory", `@request.auth.id != "" && comment.discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`},
	{"projectStats", `@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`},
	{"projectRoles", `project = "" || project.projectRoles_via_project.user ?= @request.auth.id`},
	{"projects", `projectRoles_via_project.user ?= @request.auth.id`},
}

// repoGatedCollections are the collections gated by the specific
// readRepositories/manageRepositories permission flag, which a baseline
// Member doesn't hold - TEAMFORK_OPEN alone doesn't grant these.
// TEAMFORK_OPEN_REPOS is a separate, more permissive opt-in on top of it
// (see teamforkOpenRepos) for instances that want to publish their code
// (and non-draft releases) too.
//
// releases keeps its own draft = false restriction even when open - a
// draft is unpublished content, not a permissions question, and must never
// become visible to anyone who couldn't already see it.
var repoGatedCollections = []gatedRule{
	{"repositories", `@request.auth.id != "" &&
project.projectRoles_via_project.user ?= @request.auth.id &&
project.projectRoles_via_project.role.readRepositories ?= true`},
	{"channels", `@request.auth.id != "" &&
repository.project.projectRoles_via_project.user ?= @request.auth.id &&
repository.project.projectRoles_via_project.role.readRepositories ?= true`},
	{"releases", `@request.auth.id != "" &&
(
	(
		draft = false &&
		channel.repository.project.projectRoles_via_project.user ?= @request.auth.id &&
		channel.repository.project.projectRoles_via_project.role.readRepositories ?= true
	) ||
	(
		channel.repository.project.projectRoles_via_project.user ?= @request.auth.id &&
		channel.repository.project.projectRoles_via_project.role.manageRepositories ?= true
	)
)`},
}

// releasesOpenRule is releases' rule while TEAMFORK_OPEN_REPOS is enabled -
// drops the membership/permission requirement entirely, but still hides
// drafts (see repoGatedCollections's comment above).
const releasesOpenRule = `draft = false`

// teamforkOpen reports whether TEAMFORK_OPEN is enabled. Disabled (the
// zero value of a missing/unparseable env var) by default, matching every
// instance's behavior before this setting existed.
func teamforkOpen() bool {
	enabled, _ := strconv.ParseBool(os.Getenv("TEAMFORK_OPEN"))
	return enabled
}

// teamforkOpenRepos reports whether TEAMFORK_OPEN_REPOS is enabled - it
// only takes effect alongside TEAMFORK_OPEN, since repository content
// belongs to a project; an anonymous visitor who can't see a project at
// all shouldn't be able to read its repos either just by guessing a
// project/repo name.
func teamforkOpenRepos() bool {
	enabled, _ := strconv.ParseBool(os.Getenv("TEAMFORK_OPEN_REPOS"))
	return teamforkOpen() && enabled
}

// OpenProjects reconciles every member-gated collection's listRule/viewRule
// (see memberGatedCollections) plus home's, with the current TEAMFORK_OPEN
// setting, and the repo-gated collections (see repoGatedCollections) with
// TEAMFORK_OPEN_REPOS, on every app start: wide open (empty rule - no
// restriction, or draft = false for releases) when enabled, back to the
// normal per-project gate (docs/features/project-roles-rbac.md §5, §6) when
// disabled.
//
// TEAMFORK_OPEN alone is effectively "every anonymous request is treated as
// a baseline Member on every project" - repository content needs the
// separate TEAMFORK_OPEN_REPOS, since Member doesn't hold
// readRepositories/manageRepositories either.
//
// Also exposes both settings at GET /api/teamfork-open so the frontend
// router knows whether to let a guest through to the project list/repo
// content pages at all (see ui/src/router.js) - a backend rule change alone
// doesn't help if the UI never attempts the request, and reconciles the
// actual repository-content API/transport layer (see
// requireReadRepositoriesMiddleware in hooks/gitWebApis.go), which has its
// own separate, hardcoded "must have a real auth record" check that a
// PocketBase collection rule change alone doesn't touch.
func OpenProjects(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		for _, collection := range authOnlyOpenCollections {
			if err := reconcileOpenRule(app, collection, authOnlyRule, teamforkOpen); err != nil {
				return err
			}
		}

		for _, gated := range memberGatedCollections {
			if err := reconcileOpenRule(app, gated.collection, gated.rule, teamforkOpen); err != nil {
				return err
			}
		}

		for _, gated := range repoGatedCollections {
			wantOpenRule := ""
			if gated.collection == "releases" {
				wantOpenRule = releasesOpenRule
			}
			if err := reconcileOpenRuleWith(app, gated.collection, gated.rule, wantOpenRule, teamforkOpenRepos); err != nil {
				return err
			}
		}

		se.Router.GET("/api/teamfork-open", func(e *core.RequestEvent) error {
			return e.JSON(http.StatusOK, map[string]bool{
				"enabled":      teamforkOpen(),
				"reposEnabled": teamforkOpenRepos(),
			})
		})

		return se.Next()
	})
}

// reconcileOpenRule is reconcileOpenRuleWith with "" as the open-state rule
// (the common case - every collection except releases is either fully
// open or fully gated, no in-between).
func reconcileOpenRule(app core.App, collectionName, restrictedRule string, enabledFn func() bool) error {
	return reconcileOpenRuleWith(app, collectionName, restrictedRule, "", enabledFn)
}

// reconcileOpenRuleWith sets collectionName's listRule/viewRule to openRule
// when enabledFn() is true, or restores restrictedRule when it isn't - a
// no-op if the rule already matches the wanted state.
func reconcileOpenRuleWith(app core.App, collectionName, restrictedRule, openRule string, enabledFn func() bool) error {
	collection, err := app.FindCollectionByNameOrId(collectionName)
	if err != nil {
		return err
	}

	wantRule := restrictedRule
	if enabledFn() {
		wantRule = openRule
	}

	if collection.ListRule != nil && *collection.ListRule == wantRule {
		return nil
	}

	collection.ListRule = types.Pointer(wantRule)
	collection.ViewRule = collection.ListRule

	return app.Save(collection)
}
