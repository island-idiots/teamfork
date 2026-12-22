package hooks

import (
	"regexp"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// NormalizeBlobReferences replaces in discussions and comments all content
// blob string references with their uploaded file url.
//
// This is useful for the case when the user drags a newly uploaded file chip into the markdown editor.
func NormalizeBlobReferences(app core.App) {
	app.OnRecordCreateExecute("discussions").BindFunc(normalizeBlobReferencesInContent)
	app.OnRecordUpdateExecute("discussions").BindFunc(normalizeBlobReferencesInContent)

	app.OnRecordCreateExecute("comments").BindFunc(normalizeBlobReferencesInContent)
	app.OnRecordUpdateExecute("comments").BindFunc(normalizeBlobReferencesInContent)
}

var blobRegex = regexp.MustCompile(`\!\[(.+)\]\((blob\:.+)\)`)

func normalizeBlobReferencesInContent(e *core.RecordEvent) error {
	content := e.Record.GetString("content")

	matches := blobRegex.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return e.Next() // no blob strings to replace
	}

	newFiles := e.Record.GetUnsavedFiles("files")

	for _, match := range matches {
		var newFile *filesystem.File
		for _, f := range newFiles {
			if f.OriginalName == match[1] {
				newFile = f
				break
			}
		}

		// no matching uploaded file
		if newFile == nil {
			continue
		}

		newURL := "/api/files/" + e.Record.BaseFilesPath() + "/" + newFile.Name

		replacement := strings.Replace(match[0], match[2], newURL, 1)

		content = strings.Replace(content, match[0], replacement, 1)
	}
	e.Record.Set("content", content)

	return e.Next()
}
