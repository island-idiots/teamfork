package hooks

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// CreateDefaultNofificationSetting inits the default user notification
// settings for a new user. Auto-watching a project happens separately,
// the moment a user is actually granted a role on it - see
// hooks/projectRoles.go.
func CreateDefaultNofificationSetting(app core.App) {
	app.OnRecordCreate("users").BindFunc(func(e *core.RecordEvent) error {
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

			notificationSettings, err := e.App.FindCachedCollectionByNameOrId("notificationSettings")
			if err != nil {
				return err
			}

			settings := core.NewRecord(notificationSettings)
			settings.Set("user", e.Record.Id)
			settings.Set("emailNotifications", true)
			err = e.App.Save(settings)
			if err != nil {
				return fmt.Errorf("failed to save default notificationSettings for user %q: %w", e.Record.GetString("username"), err)
			}

			return nil
		})
	})
}
