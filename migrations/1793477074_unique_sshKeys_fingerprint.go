package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("sshKeys")
		if err != nil {
			return err
		}

		collection.AddIndex("idx_48c7cqtumj", true, "fingerprint", "")

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("sshKeys")
		if err != nil {
			return err
		}

		collection.AddIndex("idx_48c7cqtumj", false, "fingerprint", "")

		return app.Save(collection)
	})
}
