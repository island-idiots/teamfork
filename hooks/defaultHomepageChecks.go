package hooks

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// SingleHomepage ensures that only home record "1" exist to avoid ambiguity.
//
// @todo replace with "single" collection type once implemented
func SingleHomepage(app core.App) {
	app.OnRecordCreateRequest("home").BindFunc(func(e *core.RecordRequestEvent) error {
		return e.BadRequestError("Home records can be created only programmatically", nil)
	})

	app.OnRecordDelete("home").BindFunc(func(e *core.RecordEvent) error {
		if e.Record.Id == "1" {
			return errors.New("cannot delete the reserved home record")
		}
		return e.Next()
	})
}
