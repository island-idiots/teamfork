package hooks

import (
	"os"
	"path/filepath"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/ganigeorgiev/go-git/v6"
	"github.com/ganigeorgiev/go-git/v6/plumbing"
)

// SyncRepositoryOnDisk registers the hooks that manages the .git on disk directory
// of the repository records.
func SyncRepositoryOnDisk(app core.App) {
	app.OnRecordAfterDeleteSuccess("repositories").BindFunc(func(e *core.RecordEvent) error {
		path := filepath.Join(RepositoriesDir(e.App), e.Record.Id)
		if err := os.RemoveAll(path); err != nil {
			e.App.Logger().Error("Failed to delete git repository", "id", e.Record.Id, "error", err)
		}
		return e.Next()
	})

	app.OnRecordAfterCreateSuccess("repositories").BindFunc(func(e *core.RecordEvent) error {
		path := filepath.Join(RepositoriesDir(e.App), e.Record.Id)

		repo, err := git.PlainInit(path, false, git.WithDefaultBranch(plumbing.Main))
		if err != nil {
			return err
		}
		_ = repo.Close()

		return e.Next()
	})
}
