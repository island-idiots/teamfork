package hooks

import (
	"os"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// projectsMemberOnlyRule is the normal RBAC-gated list/view rule for the
// projects collection - see docs/features/project-roles-rbac.md §5. Kept
// here so OpenProjects can restore it once TEAMFORK_OPEN is turned back off.
const projectsMemberOnlyRule = `projectRoles_via_project.user ?= @request.auth.id`

// teamforkOpen reports whether TEAMFORK_OPEN is enabled. Disabled (the
// zero value of a missing/unparseable env var) by default, matching every
// instance's behavior before this setting existed.
func teamforkOpen() bool {
	enabled, _ := strconv.ParseBool(os.Getenv("TEAMFORK_OPEN"))
	return enabled
}

// OpenProjects reconciles the projects collection's listRule/viewRule with
// the current TEAMFORK_OPEN setting on every app start: wide open (empty
// rule - no restriction, so visitors without an account can list/view
// projects too) when enabled, back to the normal per-project-role gate
// (docs/features/project-roles-rbac.md §5) when disabled.
//
// Only list/view is affected. Creating, updating or deleting a project, and
// everything nested inside one (repositories, discussions, releases, ...),
// still needs its own role/permission regardless of this setting - an
// anonymous visitor can open a project and look around, not act on it.
func OpenProjects(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		collection, err := app.FindCollectionByNameOrId("projects")
		if err != nil {
			return err
		}

		wantRule := projectsMemberOnlyRule
		if teamforkOpen() {
			wantRule = ""
		}

		if collection.ListRule == nil || *collection.ListRule != wantRule {
			collection.ListRule = types.Pointer(wantRule)
			collection.ViewRule = collection.ListRule

			if err := app.Save(collection); err != nil {
				return err
			}
		}

		return se.Next()
	})
}
