package hooks

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// AutoupdateDiscussionLastActivity updates the discussion lastActivity
// field when a new comment is added.
func AutoupdateDiscussionLastActivity(app core.App) {
	// bump discussion activity
	app.OnRecordCreate("comments").BindFunc(func(e *core.RecordEvent) error {
		err := e.Next()
		if err != nil {
			return err
		}

		discussion, err := e.App.FindRecordById("discussions", e.Record.GetString("discussion"))
		if err != nil {
			e.App.Logger().Warn("Failed to fetch related comment discussion", "error", err, "commentId", e.Record.Id)
		} else {
			// to avoid transaction and to prevent accidental overwrite
			// in case someone is updating the discussion
			discussion.IgnoreUnchangedFields(true)

			discussion.Set("lastActivity", types.NowDateTime())

			err = e.App.Save(discussion)
			if err != nil {
				e.App.Logger().Warn("Failed to bump discussion activity date", "error", err, "discussionId", discussion.Id)
			}
		}

		return nil
	})

	// init activity date
	app.OnRecordCreate("discussions").BindFunc(func(e *core.RecordEvent) error {
		e.Record.Set("lastActivity", types.NowDateTime())
		return e.Next()
	})

	// prevent direct change over the API
	app.OnRecordUpdateRequest("discussions").BindFunc(func(e *core.RecordRequestEvent) error {
		e.Record.Set("lastActivity", e.Record.Original().Get("lastActivity"))
		return e.Next()
	})
}
