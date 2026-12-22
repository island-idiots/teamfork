package hooks

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const DefaultChannelName = "default"

// DefaultAndFallbackChannel creates the "default" release channel for each new repository.
//
// In case a non-default release channel is being deleted it will also
// attempt to reassign its record to the "default" one.
func DefaultAndFallbackChannel(app core.App) {
	app.OnRecordAfterCreateSuccess("repositories").BindFunc(func(e *core.RecordEvent) error {
		channels, err := e.App.FindCollectionByNameOrId("channels")
		if err != nil {
			return err
		}

		channel := core.NewRecord(channels)
		channel.Set("repository", e.Record.Id)
		channel.Set("name", DefaultChannelName)

		err = e.App.Save(channel)
		if err != nil {
			return fmt.Errorf("failed to create default repository channel: %w", err)
		}

		return e.Next()
	})

	app.OnRecordUpdate("channels").BindFunc(func(e *core.RecordEvent) error {
		oldName := e.Record.Original().GetString("name")
		newName := e.Record.GetString("name")
		if oldName == DefaultChannelName && oldName != newName {
			return validation.Errors{
				"name": validation.NewError("default_channel_rename", "The default channel cannot be renamed."),
			}
		}

		return e.Next()
	})

	app.OnRecordDelete("channels").BindFunc(func(e *core.RecordEvent) error {
		// determine if the channel delete is from a cascade delete
		var isRepoDeleted bool
		_, err := e.App.FindRecordById("repositories", e.Record.GetString("repository"))
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			isRepoDeleted = true
		}

		// no need for further checks or reassignments and allow normal deletion
		if isRepoDeleted {
			return e.Next()
		}

		if e.Record.GetString("name") == DefaultChannelName {
			return apis.NewBadRequestError("Default channel cannot be deleted", nil)
		}

		releases, err := e.App.FindAllRecords("releases", dbx.HashExp{"channel": e.Record.Id})
		if err != nil {
			return fmt.Errorf("failed to find all related channel releases: %w", err)
		}

		// eagerly reassign all channel's releases to the default channel
		if len(releases) > 0 {
			defaultChannel, err := e.App.FindFirstRecordByFilter("channels", "repository={:repository} && name={:default}", dbx.Params{
				"repository": e.Record.GetString("repository"),
				"default":    DefaultChannelName,
			})
			if err != nil {
				return fmt.Errorf("failed to find default channel to reassign existing releases to: %w", err)
			}

			for _, release := range releases {
				release.Set("channel", defaultChannel.Id)
				err = e.App.Save(release)
				if err != nil {
					return err
				}
			}
		}

		return e.Next()
	})
}
