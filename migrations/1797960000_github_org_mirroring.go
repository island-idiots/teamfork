package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// adds what's needed to mirror repositories from a single GitHub org into
// TeamFork projects via a single, instance-wide GitHub App. The App itself
// and the org installation it connects to are plain instance env vars (see
// hooks/githubApp.go) - nothing about the connection lives in the database,
// only the resulting per-repo import state:
//   - repositories gains the fields needed to track an import's origin and
//     sync status
//   - githubSyncNotifications: alerts maintainers after repeated sync
//     failures, following the same shape as the existing notification
//     collections (see hooks/notificationsCreate.go)
func init() {
	m.Register(func(app core.App) error {
		repositories, err := app.FindCollectionByNameOrId("repositories")
		if err != nil {
			return err
		}

		repositories.Fields.Add(
			&core.TextField{
				Name: "githubFullName",
				Max:  300,
			},
			&core.TextField{
				Name: "githubDefaultBranch",
				Max:  250,
			},
			&core.SelectField{
				Name:   "importStatus",
				Values: []string{"importing", "synced", "syncing", "failed", "access_revoked"},
			},
			&core.TextField{
				Name: "lastSyncedSha",
				Max:  64,
			},
			&core.DateField{
				Name: "lastSyncedAt",
			},
			&core.TextField{
				Name: "lastSyncError",
				Max:  2000,
			},
			&core.NumberField{
				Name:    "consecutiveSyncFailures",
				OnlyInt: true,
			},
			&core.BoolField{
				Name: "readOnlyMirror",
			},
		)

		if err := app.Save(repositories); err != nil {
			return err
		}

		syncNotifications := core.NewBaseCollection("githubSyncNotifications")
		syncNotifications.ListRule = types.Pointer(`user = @request.auth.id`)
		syncNotifications.ViewRule = types.Pointer(`user = @request.auth.id`)
		syncNotifications.UpdateRule = types.Pointer(`user = @request.auth.id &&
@request.body.user:changed = false &&
@request.body.repository:changed = false &&
@request.body.processed:changed = false`)

		syncNotifications.Fields.Add(
			&core.RelationField{
				Name:          "user",
				CollectionId:  "_pb_users_auth_",
				CascadeDelete: true,
				Required:      true,
			},
			&core.RelationField{
				Name:          "repository",
				CollectionId:  repositories.Id,
				CascadeDelete: true,
				Required:      true,
			},
			&core.TextField{
				Name:     "message",
				Required: true,
				Max:      2000,
			},
			&core.BoolField{
				Name: "read",
			},
			&core.BoolField{
				Name: "processed",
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

		syncNotifications.AddIndex("idx_githubSyncNotifications_created", false, "created", "")

		return app.Save(syncNotifications)
	}, func(app core.App) error {
		syncNotifications, err := app.FindCollectionByNameOrId("githubSyncNotifications")
		if err != nil {
			return err
		}

		if err := app.Delete(syncNotifications); err != nil {
			return err
		}

		repositories, err := app.FindCollectionByNameOrId("repositories")
		if err != nil {
			return err
		}

		for _, name := range []string{
			"githubFullName",
			"githubDefaultBranch",
			"importStatus",
			"lastSyncedSha",
			"lastSyncedAt",
			"lastSyncError",
			"consecutiveSyncFailures",
			"readOnlyMirror",
		} {
			repositories.Fields.RemoveByName(name)
		}

		return app.Save(repositories)
	})
}
