package migrations

import (
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// cleans up leftovers from earlier iterations of the GitHub org mirroring
// feature, which went through a few data-model revisions while
// 1797960000_github_org_mirroring.go was still unreleased:
//   - a "githubInstallations" (plural) collection, with a corresponding
//     relation field on repositories
//   - a "githubInstallation" (singular) singleton collection, no relation
//     field
//
// The final design has no database representation of the org connection at
// all - it's plain env var config (see hooks/githubApp.go) - so any
// instance that happened to apply one of those earlier shapes needs this
// to reconcile down to the final schema. A no-op on any instance that only
// ever saw the final migration content.
func init() {
	m.Register(func(app core.App) error {
		repositories, err := app.FindCollectionByNameOrId("repositories")
		if err != nil {
			return err
		}

		repositories.Fields.RemoveByName("githubInstallation")

		if err := app.Save(repositories); err != nil {
			return err
		}

		for _, name := range []string{"githubInstallations", "githubInstallation"} {
			collection, err := app.FindCollectionByNameOrId(name)
			if errors.Is(err, sql.ErrNoRows) {
				continue // never existed on this instance, nothing to clean up
			} else if err != nil {
				return err
			}

			if err := app.Delete(collection); err != nil {
				return err
			}
		}

		return nil
	}, func(app core.App) error {
		// nothing meaningful to revert to - the removed collections were
		// leftovers of in-development iterations, not a real prior state
		return nil
	})
}
