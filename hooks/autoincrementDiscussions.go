package hooks

import (
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"github.com/spf13/cast"
)

const NoAutoincrementKey = "@noAutoincrement"

// AutoincrementDiscussionId sets an autoincremented id for newly created
// discussion records.
//
// The counter is based on project.discussionsCounter field (it is updated too).
//
// Optionally, you can set record.Set(hooks.NoAutoincrementKey, true)
// to skip the autoincrement behavior.
func AutoincrementDiscussionId(app core.App) {
	app.OnRecordCreate("discussions").Bind(&hook.Handler[*core.RecordEvent]{
		Priority: 999,
		Func: func(e *core.RecordEvent) error {
			// explicitly disabled (for the cases when doing manual imports)
			if e.Record.GetBool(NoAutoincrementKey) {
				return e.Next()
			}

			return e.App.RunInTransaction(func(txApp core.App) error {
				originalApp := e.App
				e.App = txApp
				defer func() {
					e.App = originalApp
				}()

				project, err := txApp.FindFirstRecordByFilter("projects", "categories_via_project.id ?= {:categoryId}", dbx.Params{
					"categoryId": e.Record.GetString("category"),
				})
				if err != nil {
					return errors.New("missing or invalid category")
				}

				// fetch counter and increment
				nextCounter := project.GetInt64("discussionsCounter") + 1
				project.Set("discussionsCounter", nextCounter)
				if err := txApp.Save(project); err != nil {
					return fmt.Errorf("failed to increment project's discussionsCounter: %w", err)
				}

				nextId := project.Id + "-" + cast.ToString(nextCounter)

				e.Record.Set("id", nextId)

				return e.Next()
			})
		},
	})
}
