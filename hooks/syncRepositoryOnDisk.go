package hooks

import (
	"os"
	"path/filepath"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/routine"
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

		fullName := e.Record.GetString("githubFullName")
		if fullName == "" {
			repo, err := git.PlainInit(path, false, git.WithDefaultBranch(plumbing.Main))
			if err != nil {
				return err
			}
			_ = repo.Close()

			return e.Next()
		}

		// imported repo: clone from GitHub asynchronously so a slow/large
		// upstream clone doesn't block the create request - importStatus
		// tracks progress and is updated once the clone finishes.
		repoId := e.Record.Id
		defaultBranch := e.Record.GetString("githubDefaultBranch")

		routine.FireAndForget(func() {
			if err := cloneGithubImport(e.App, repoId, fullName, defaultBranch, path); err != nil {
				e.App.Logger().Error(
					"Failed to clone imported GitHub repository",
					"repository", repoId,
					"fullName", fullName,
					"error", err,
				)
			}
		})

		return e.Next()
	})
}
