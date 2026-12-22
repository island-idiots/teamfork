package hooks

import (
	"slices"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// DiscussionHistory keeps discussionHistory records for edited discussions.
func DiscussionHistory(app core.App) {
	h := historyManager{
		max:               5,
		relFieldName:      "discussion",
		relCollection:     "discussions",
		historyCollection: "discussionHistory",
		trackedFields:     []string{"title", "content", "files"},
	}

	h.bind(app)
}

// CommentHistory keeps commentHistory records for edited comments.
func CommentHistory(app core.App) {
	h := historyManager{
		max:               5,
		relFieldName:      "comment",
		relCollection:     "comments",
		historyCollection: "commentHistory",
		trackedFields:     []string{"content", "files"},
	}

	h.bind(app)
}

// -------------------------------------------------------------------

type historyManager struct {
	max               int
	relFieldName      string
	relCollection     string
	historyCollection string
	trackedFields     []string
}

func (h historyManager) bind(app core.App) {
	// store the request user for later reference
	app.OnRecordUpdateRequest(h.relCollection).BindFunc(func(e *core.RecordRequestEvent) error {
		if e.Auth != nil && e.Auth.Collection().Name == "users" {
			e.Record.Set("@editor", e.Auth.Id)
		}

		return e.Next()
	})

	app.OnRecordAfterUpdateSuccess(h.relCollection).BindFunc(func(e *core.RecordEvent) error {
		// no editor usually indicates superuser or programmatically updated
		editorId := e.Record.GetString("@editor")

		err := h.createRecord(e.App, e.Record, editorId)
		if err != nil {
			e.App.Logger().Warn(
				"Failed to create history record",
				"collectionRef", e.Record.Collection().Name,
				"recordRef", e.Record.Id,
				"error", err,
			)
		}

		err = h.rotateRecords(e.App, e.Record)
		if err != nil {
			e.App.Logger().Warn(
				"Failed to rotate history records",
				"collectionRef", e.Record.Collection().Name,
				"recordRef", e.Record.Id,
				"error", err,
			)
		}

		return e.Next()
	})
}

func (h historyManager) createRecord(app core.App, sourceRecord *core.Record, editorId string) error {
	changes := types.JSONMap[any]{}

	for _, fieldName := range h.trackedFields {
		field := sourceRecord.Collection().Fields.GetByName(fieldName)

		if mf, ok := field.(core.MultiValuer); ok && mf.IsMultiple() {
			oldVal := sourceRecord.Original().GetStringSlice(fieldName)
			newVal := sourceRecord.GetStringSlice(fieldName)
			if slices.Compare(oldVal, newVal) != 0 {
				changes[fieldName] = oldVal
			}
		} else {
			oldVal := sourceRecord.Original().GetString(fieldName)
			newVal := sourceRecord.GetString(fieldName)
			if oldVal != newVal {
				changes[fieldName] = oldVal
			}
		}
	}

	// no changes
	if len(changes) == 0 {
		return nil
	}

	collection, err := app.FindCachedCollectionByNameOrId(h.historyCollection)
	if err != nil {
		return err
	}

	historyRecord := core.NewRecord(collection)
	historyRecord.Set(h.relFieldName, sourceRecord.Id)
	historyRecord.Set("editor", editorId)
	historyRecord.Set("changes", changes)

	return app.Save(historyRecord)
}

func (h historyManager) rotateRecords(app core.App, record *core.Record) error {
	var historyRecords []*core.Record

	err := app.RecordQuery(h.historyCollection).
		Where(dbx.HashExp{h.relFieldName: record.Id}).
		OrderBy("created asc").
		All(&historyRecords)
	if err != nil {
		return err
	}

	overshoot := len(historyRecords) - h.max
	if overshoot <= 0 {
		return nil
	}

	// delete the oldest
	for i := range overshoot {
		err = app.Delete(historyRecords[i])
		if err != nil {
			return err
		}
	}

	return nil
}
