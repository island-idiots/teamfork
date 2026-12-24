package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// adds two-way GitHub mirroring (outbound push on an existing import) and
// exporting a TeamFork-native repository to a brand-new GitHub repo - see
// docs/features/github-two-way-mirroring.md.
//
//   - repositories gains mirrorDirection (oneWay/twoWay) and githubSource
//     (imported/exported, display-only)
//   - githubMirrorBranches: one row per branch of a twoWay repo, tracking
//     the last SHA both sides are known to agree on and whether that
//     branch has diverged (§6.2 of the spec) - rows only exist for twoWay
//     repos, never for oneWay ones
func init() {
	m.Register(func(app core.App) error {
		repositories, err := app.FindCollectionByNameOrId("repositories")
		if err != nil {
			return err
		}

		repositories.Fields.Add(
			&core.SelectField{
				Name:      "mirrorDirection",
				Values:    []string{"oneWay", "twoWay"},
				MaxSelect: 1,
			},
			&core.SelectField{
				Name:      "githubSource",
				Values:    []string{"imported", "exported"},
				MaxSelect: 1,
			},
		)

		if err := app.Save(repositories); err != nil {
			return err
		}

		mirrorBranches := core.NewBaseCollection("githubMirrorBranches")

		// same visibility as repositories.ViewRule (readRepositories on the
		// owning project) - see docs/features/github-two-way-mirroring.md
		// §6.2 and the equivalent "channels" rule in
		// migrations/1797980000_project_roles_rbac.go
		mirrorBranches.ListRule = types.Pointer(`@request.auth.id != "" &&
repository.project.projectRoles_via_project.user ?= @request.auth.id &&
repository.project.projectRoles_via_project.role.readRepositories ?= true`)
		mirrorBranches.ViewRule = mirrorBranches.ListRule
		// createRule/updateRule/deleteRule intentionally left unset - rows
		// are only ever written by the sync code (server-only)

		mirrorBranches.Fields.Add(
			&core.RelationField{
				Name:          "repository",
				CollectionId:  repositories.Id,
				CascadeDelete: true,
				Required:      true,
			},
			&core.TextField{
				Name:     "name",
				Required: true,
				Max:      250,
			},
			&core.TextField{
				Name: "lastSyncedSha",
				Max:  64,
			},
			&core.SelectField{
				Name:      "status",
				Values:    []string{"synced", "conflict"},
				MaxSelect: 1,
			},
			&core.TextField{
				Name: "lastSyncError",
				Max:  2000,
			},
			&core.AutodateField{
				Name:     "created",
				OnCreate: true,
			},
			&core.AutodateField{
				Name:     "updated",
				OnCreate: true,
				OnUpdate: true,
			},
		)

		mirrorBranches.AddIndex("idx_githubMirrorBranches_unique", true, "repository, name", "")

		return app.Save(mirrorBranches)
	}, func(app core.App) error {
		mirrorBranches, err := app.FindCollectionByNameOrId("githubMirrorBranches")
		if err != nil {
			return err
		}

		if err := app.Delete(mirrorBranches); err != nil {
			return err
		}

		repositories, err := app.FindCollectionByNameOrId("repositories")
		if err != nil {
			return err
		}

		repositories.Fields.RemoveByName("mirrorDirection")
		repositories.Fields.RemoveByName("githubSource")

		return app.Save(repositories)
	})
}
