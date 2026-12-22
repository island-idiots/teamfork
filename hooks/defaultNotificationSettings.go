package hooks

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// CreateDefaultNofificationSetting inits the default user notification
// settings when a new user or project is being created.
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

			var implicitWatch bool
			var subscribedProjects []string

			// if maintainer then subscribe automatically to all projects
			if e.Record.GetBool("maintainer") {
				implicitWatch = true

				projects, err := e.App.FindAllRecords("projects")
				if err != nil {
					return err
				}

				subscribedProjects = make([]string, len(projects))
				for i, p := range projects {
					subscribedProjects[i] = p.Id
				}
			}

			settings := core.NewRecord(notificationSettings)
			settings.Set("user", e.Record.Id)
			settings.Set("emailNotifications", true)
			settings.Set("implicitWatch", implicitWatch)
			settings.Set("projects", subscribedProjects)
			err = e.App.Save(settings)
			if err != nil {
				return fmt.Errorf("failed to save default notificationSettings for user %q: %w", e.Record.GetString("username"), err)
			}

			return nil
		})
	})

	// try to subscribe all maintainers automatically to the new created project
	app.OnRecordCreate("projects").BindFunc(func(e *core.RecordEvent) error {
		err := e.Next()
		if err != nil {
			return err
		}

		notificationSettings, err := e.App.FindCachedCollectionByNameOrId("notificationSettings")
		if err != nil {
			e.App.Logger().Warn("Failed to fetch notificationSettings collection", "projectId", e.Record.Id, "error", err)
			return nil
		}

		maintainers, _ := e.App.FindAllRecords("users", dbx.HashExp{"maintainer": true})
		for _, m := range maintainers {
			userId := m.Id

			settings, err := e.App.FindFirstRecordByData(notificationSettings, "user", userId)
			if err != nil {
				if !errors.Is(err, sql.ErrNoRows) {
					e.App.Logger().Warn("Failed to fetch maintainer notificationSettings", "userId", userId, "error", err)
					continue
				}

				settings = core.NewRecord(notificationSettings)
				settings.Set("user", userId)
				settings.Set("emailNotifications", true)
				settings.Set("implicitWatch", true)
			}

			settings.Set("projects+", e.Record.Id)

			if err := e.App.Save(settings); err != nil {
				e.App.Logger().Warn("Failed to auto watch as maintainer the new created project", "userId", userId, "projectId", e.Record.Id, "error", err)
			}
		}

		return nil
	})
}
