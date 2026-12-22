package hooks

import (
	"fmt"
	"strconv"

	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// DiscussionSameProjectConstraints registers extra validator checks
// to prevent mismatching category and labels from different projects.
func DiscussionSameProjectConstraints(app core.App) {
	app.OnRecordValidate("discussions").BindFunc(func(e *core.RecordEvent) error {
		labelIds := e.Record.GetStringSlice("labels")
		if len(labelIds) == 0 {
			return e.Next() // nothing to check
		}

		category, err := e.App.FindRecordById("categories", e.Record.GetString("category"))
		if err != nil {
			return fmt.Errorf("failed to fetch discussion category: %w", err)
		}

		labels, err := e.App.FindRecordsByIds("labels", labelIds)
		if err != nil {
			return fmt.Errorf("failed to fetch discussion labels: %w", err)
		}

		for i, label := range labels {
			if label.GetString("project") != category.GetString("project") {
				return validation.Errors{
					"labels": validation.Errors{
						strconv.Itoa(i): validation.NewError("label_not_in_category_project", "The label must be from the same project as the category."),
					},
				}
			}
		}

		return e.Next()
	})
}
