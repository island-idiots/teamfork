package hooks

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// CreateFirstMaintainer creates the first maintainer when "installing" BugStage.
// The maintainer will have the same email and password as the created superuser.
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
			// and assign them as maintainer
			// ---
			usersCollection, err := txApp.FindCachedCollectionByNameOrId("users")
			if err != nil {
				return err
			}

			user := core.NewRecord(usersCollection)
			user.SetEmail(e.Record.Email())
			user.SetVerified(e.Record.Verified())
			user.SetRaw("password", e.Record.GetRaw("password"))
			user.Set("maintainer", true)
			return txApp.Save(user)
		})
	})
}
