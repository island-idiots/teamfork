package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Reconciles an instance that already applied 1792959778_default_settings.go
// before the BugStage -> TeamFork rebrand, so its app name picks up the new
// default too. Only touches the name if it's still exactly the old default -
// an instance that was given a custom name keeps it.
func init() {
	m.Register(func(app core.App) error {
		settings := app.Settings()

		if settings.Meta.AppName == "BugStage" {
			settings.Meta.AppName = "TeamFork"
			return app.Save(settings)
		}

		return nil
	}, func(app core.App) error {
		settings := app.Settings()

		if settings.Meta.AppName == "TeamFork" {
			settings.Meta.AppName = "BugStage"
			return app.Save(settings)
		}

		return nil
	})
}
