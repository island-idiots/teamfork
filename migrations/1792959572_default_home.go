package migrations

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		homeCollection, err := app.FindCollectionByNameOrId("home")
		if err != nil {
			return err
		}

		_, err = app.FindRecordById(homeCollection, "1")
		if err == nil {
			return nil // already created by the user
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to retrieve default home record: %w", err)
		}

		record := core.NewRecord(homeCollection)
		record.Id = "1"
		record.Set("title", "Hello world!")
		return app.Save(record)
	}, nil)
}
