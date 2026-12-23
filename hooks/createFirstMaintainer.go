package hooks

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// CreateFirstMaintainer creates the first user and grants them the global
// Admin role when "installing" TeamFork, so the instance isn't left with no
// one able to create projects or assign roles. The user will have the same
// email and password as the created superuser.
func CreateFirstMaintainer(app core.App) {
	app.OnRecordCreate(core.CollectionNameSuperusers).BindFunc(func(e *core.RecordEvent) error {
		if e.Record.Email() == core.DefaultInstallerEmail {
			return e.Next()
		}

		return e.App.RunInTransaction(func(txApp core.App) error {
			originalApp := e.App
			defer func() {
				e.App = originalApp
			}()
			e.App = txApp

			err := e.Next()
			if err != nil {
				return err
			}

			total, err := txApp.CountRecords("users")
			if err != nil {
				return err
			}

			// already has at least one user
			if total > 0 {
				return nil
			}

			// auto create the first user with the superuser's credential
			// and grant them the global Admin role
			// ---
			usersCollection, err := txApp.FindCachedCollectionByNameOrId("users")
			if err != nil {
				return err
			}

			user := core.NewRecord(usersCollection)
			user.SetEmail(e.Record.Email())
			user.SetVerified(e.Record.Verified())
			user.SetRaw("password", e.Record.GetRaw("password"))
			if err := txApp.Save(user); err != nil {
				return err
			}

			return grantGlobalRole(txApp, user.Id, RoleAdmin)
		})
	})
}
