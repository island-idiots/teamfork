package hooks

import (
	"errors"
	"fmt"
	"log/slog"
	"regexp"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// UpdateMentionsOnUsernameChange loosely replaces all old username occurrences
// with the new one in the content of all app discussions, comments, releases, etc.
func UpdateMentionsOnUsernameChange(app core.App) {
	app.OnRecordAfterUpdateSuccess("users").BindFunc(func(e *core.RecordEvent) error {
		oldUsername := e.Record.Original().GetString("username")
		newUsername := e.Record.GetString("username")
		if oldUsername == "" || newUsername == "" || oldUsername == newUsername {
			return e.Next() // invalid fields or no change
		}

		err := looseReplaceMentions(e.App, oldUsername, newUsername)
		if err != nil {
			e.App.Logger().Warn(
				"Failed to replace all renamed username mentions",
				slog.String("user", e.Record.Id),
				slog.String("oldUsername", oldUsername),
				slog.String("newUsername", newUsername),
				slog.String("error", err.Error()),
			)
		} else {
			e.App.Logger().Info(
				"Replaced all renamed username mentions",
				slog.String("user", e.Record.Id),
				slog.String("oldUsername", oldUsername),
				slog.String("newUsername", newUsername),
			)
		}

		return e.Next()
	})
}

func looseReplaceMentions(app core.App, oldUsername, newUsername string) error {
	expr := dbx.Or(
		dbx.Like("content", "@"+oldUsername+" ").Match(true, true),
		dbx.Like("content", "@"+oldUsername+"\n").Match(true, true),
		dbx.Like("content", "@"+oldUsername+",").Match(true, true),
		dbx.Like("content", "@"+oldUsername+"?").Match(true, true),
		dbx.Like("content", "@"+oldUsername+"!").Match(true, true),
		dbx.Like("content", "@"+oldUsername).Match(true, false),
	)

	reReplacement := `@` + newUsername + `${2}`

	var re = regexp.MustCompile(`\@(` + regexp.QuoteMeta(oldUsername) + `)(\s|\,|\?|\!|$)`)

	var txErrs []error

	err := app.RunInTransaction(func(txApp core.App) error {
		discussions, err := txApp.FindAllRecords("discussions", expr)
		if err != nil {
			return err
		}

		for _, discussion := range discussions {
			discussion.Set(NoNotificationsKey, true)
			discussion.Set("content", re.ReplaceAllString(discussion.GetString("content"), reReplacement))
			err = txApp.Save(discussion)
			if err != nil {
				return fmt.Errorf("failed to update discussion %q: %w", discussion.Id, err)
			}
		}

		return nil
	})
	if err != nil {
		txErrs = append(txErrs, fmt.Errorf("failed to replace mentions in all discussions: %w", err))
	}

	err = app.RunInTransaction(func(txApp core.App) error {
		comments, err := txApp.FindAllRecords("comments", expr)
		if err != nil {
			return err
		}

		for _, comment := range comments {
			comment.Set(NoNotificationsKey, true)
			comment.Set("content", re.ReplaceAllString(comment.GetString("content"), reReplacement))
			err = txApp.Save(comment)
			if err != nil {
				return fmt.Errorf("failed to update comment %q: %w", comment.Id, err)
			}
		}

		return nil
	})
	if err != nil {
		txErrs = append(txErrs, fmt.Errorf("failed to replace mentions in all comments: %w", err))
	}

	err = app.RunInTransaction(func(txApp core.App) error {
		releases, err := txApp.FindAllRecords("releases", expr)
		if err != nil {
			return err
		}

		for _, release := range releases {
			release.Set(NoNotificationsKey, true)
			release.Set("content", re.ReplaceAllString(release.GetString("content"), reReplacement))
			err = txApp.Save(release)
			if err != nil {
				return fmt.Errorf("failed to update comment %q: %w", release.Id, err)
			}
		}

		return nil
	})
	if err != nil {
		txErrs = append(txErrs, fmt.Errorf("failed to replace mentions in all releases: %w", err))
	}

	return errors.Join(txErrs...)
}
