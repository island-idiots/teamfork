package hooks

import (
	"ganigeorgiev.com/pocketbase/dbx"
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// BansCleanup ensures that expired ban records are deleted.
func BansCleanup(app core.App) {
	noMaintainerBan := func(e *core.RecordEvent) error {
		userId := e.Record.GetString("user")
		user, err := e.App.FindRecordById("users", userId)
		if err == nil && user.GetBool("maintainer") {
			return validation.Errors{
				"user": validation.NewError("no_maintainer_ban", "Maintainers cannot be banned"),
			}
		}

		return e.Next()
	}
	app.OnRecordCreate("bans").BindFunc(noMaintainerBan)
	app.OnRecordUpdate("bans").BindFunc(noMaintainerBan)

	// slight offset to avoid running too many things at the same time
	app.Cron().Add("expiredBansCleanup", "3 * * * *", func() {
		bans, err := app.FindAllRecords("bans", dbx.NewExp("until != '' AND until <= {:date}", dbx.Params{
			"date": types.NowDateTime().String(),
		}))
		if err != nil {
			app.Logger().Error("Failed to fetch expired ban records", "error", err)
		}

		for _, ban := range bans {
			err = app.Delete(ban)
			if err != nil {
				app.Logger().Error("Failed to delete expired ban record", "ban", ban.Id, "error", err)
			}
		}
	})
}
