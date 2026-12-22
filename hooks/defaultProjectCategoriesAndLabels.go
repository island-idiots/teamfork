package hooks

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// CreateDefaultProjectCategoriesAndLabels inits the default project's
// discussion categories and labels.
func CreateDefaultProjectCategoriesAndLabels(app core.App) {
	app.OnRecordCreate("projects").BindFunc(func(e *core.RecordEvent) error {
		return e.App.RunInTransaction(func(txApp core.App) error {
			originalApp := e.App
			defer func() {
				e.App = originalApp
			}()
			e.App = txApp

			err := e.Next()
			if err != nil {
				return err
			}

			// create default categories
			// ---
			categoriesCollection, err := txApp.FindCachedCollectionByNameOrId("categories")
			if err != nil {
				return err
			}

			categoriesData := []map[string]any{
				{
					"icon":        "ri-questionnaire-line",
					"name":        "Q&A",
					"description": `Ask any questions related to the project, such as "How to do X"`,
				},
				{
					"icon":        "ri-bug-line",
					"name":        "Bugs",
					"description": "Report bug or security issue",
					"createNote":  `If you want to report a **security issue**, please mark the discussion "Private".`,
				},
				{
					"icon":        "ri-add-box-line",
					"name":        "Feature requests",
					"description": "Share your idea for a new feature",
					"createNote":  "Please try to elaborate more on your actual use case to understand the need of the requested feature.",
				},
				{
					"icon":        "ri-hearts-line",
					"name":        "Show and tell",
					"description": "Share something you've made",
					"createNote":  "Please try to keep the self-promotion to a minimum and focus on how you used the project, what were the good and bad parts, and anything else you think other users may find useful.",
				},
				{
					"icon":        "ri-alarm-warning-line",
					"name":        "Announcements",
					"description": "Updates from maintainers",
					"locked":      true,
				},
			}

			for i, data := range categoriesData {
				category := core.NewRecord(categoriesCollection)
				category.Load(data)
				category.Set("order", i)
				category.Set("project", e.Record.Id)
				err = txApp.Save(category)
				if err != nil {
					return fmt.Errorf("failed to create default category %q: %w", category.GetString("name"), err)
				}
			}

			// create default labels
			// ---
			labelsCollection, err := txApp.FindCachedCollectionByNameOrId("labels")
			if err != nil {
				return err
			}

			labelsData := []map[string]any{
				{
					"color": "#bc1a60",
					"name":  "security",
				},
			}

			for i, data := range labelsData {
				label := core.NewRecord(labelsCollection)
				label.Load(data)
				label.Set("order", i)
				label.Set("project", e.Record.Id)
				err = txApp.Save(label)
				if err != nil {
					return fmt.Errorf("failed to create default label %q: %w", label.GetString("name"), err)
				}
			}

			return nil
		})
	})
}
