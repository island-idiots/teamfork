package hooks

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// KeepReleaseAssetsOriginalName preserves the original filenames of the
// uploaded release files to so that it can have a stable predictable path
// (duplicated files are "collapsed" on save).
//
// It is considered safe because releases are upserted only by maintainers.
func KeepReleaseAssetsOriginalName(app core.App) {
	preserveReleaseFilesName := func(e *core.RecordEvent) error {
		files := e.Record.GetUnsavedFiles("files")

		for _, file := range files {
			file.Name = file.OriginalName
		}

		return e.Next()
	}
	app.OnRecordUpdate("releases").BindFunc(preserveReleaseFilesName)
	app.OnRecordCreate("releases").BindFunc(preserveReleaseFilesName)
}
