package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		settings := app.Settings()

		settings.Meta.AppName = "BugStage"
		settings.Meta.HideControls = true
		settings.Meta.AccentColor = "#cc3d00"

		return app.Save(settings)
	}, nil)
}
