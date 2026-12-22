package hooks

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// UniqueReleaseTagPerRepo an extra check to require the tag to be unique per repo,
// not just channel since it could be ambigious with the assets download redirect.
func UniqueReleaseTagPerRepo(app core.App) {
	uniqueReleaseTag := func(e *core.RecordEvent) error {
		channel, err := e.App.FindRecordById("channels", e.Record.GetString("channel"))
		if err != nil {
			return fmt.Errorf("failed to fetch release channel: %w", err)
		}

		// (it is fine not being in transaction since it is maintainer only action)
		found, err := e.App.FindFirstRecordByFilter("releases", "id!={:excludeId} && tag={:tag} && channel.repository={:repository}", dbx.Params{
			"excludeId":  e.Record.Id,
			"tag":        e.Record.GetString("tag"),
			"repository": channel.GetString("repository"),
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to check for unique repo tag: %w", err)
		}
		if found != nil {
			return validation.Errors{
				"tag": validation.NewError("not_repo_unique_tag", "The tag is already in use in another release of the same repository."),
			}
		}

		return e.Next()
	}

	app.OnRecordUpdateExecute("releases").BindFunc(uniqueReleaseTag)
	app.OnRecordCreateExecute("releases").BindFunc(uniqueReleaseTag)
}
