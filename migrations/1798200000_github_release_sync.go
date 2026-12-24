package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// adds two-way sync of releases (metadata + assets) between GitHub and
// TeamFork, plus tag sync as a prerequisite - see
// docs/features/github-release-sync.md.
//
//   - releases gains the fields needed to track a release's link to a
//     GitHub release and its sync status (§6.1 of the spec)
//   - githubMirrorBranches gains a `kind` discriminator (branch/tag) since
//     tag refs now get rows in the same collection (§7.2 of the spec) -
//     the unique index is widened from (repository, name) to
//     (repository, kind, name) so a branch and a tag that happen to share
//     a name can't collide
func init() {
	m.Register(func(app core.App) error {
		releases, err := app.FindCollectionByNameOrId("releases")
		if err != nil {
			return err
		}

		releases.Fields.Add(
			&core.TextField{
				Name: "name",
				Max:  250,
			},
			&core.BoolField{
				Name: "prerelease",
			},
			&core.NumberField{
				Name:    "githubReleaseId",
				OnlyInt: true,
			},
			&core.DateField{
				Name: "githubSyncedAt",
			},
			&core.SelectField{
				Name:      "githubSyncStatus",
				Values:    []string{"synced", "conflict", "failed"},
				MaxSelect: 1,
			},
			&core.TextField{
				Name: "githubSyncError",
				Max:  2000,
			},
			&core.TextField{
				Name: "githubLastSyncedHash",
				Max:  64,
			},
		)

		if err := app.Save(releases); err != nil {
			return err
		}

		mirrorBranches, err := app.FindCollectionByNameOrId("githubMirrorBranches")
		if err != nil {
			return err
		}

		mirrorBranches.Fields.Add(
			&core.SelectField{
				Name:      "kind",
				Values:    []string{"branch", "tag"},
				MaxSelect: 1,
			},
		)

		if err := app.Save(mirrorBranches); err != nil {
			return err
		}

		// backfill every existing row (all branches, by construction -
		// tag rows don't exist yet since this migration is what introduces
		// them) before widening the unique index
		existing, err := app.FindAllRecords("githubMirrorBranches")
		if err != nil {
			return err
		}
		for _, row := range existing {
			if row.GetString("kind") != "" {
				continue
			}
			row.Set("kind", "branch")
			if err := app.Save(row); err != nil {
				return err
			}
		}

		// AddIndex replaces any existing index of the same name
		mirrorBranches.AddIndex("idx_githubMirrorBranches_unique", true, "repository, kind, name", "")

		return app.Save(mirrorBranches)
	}, func(app core.App) error {
		mirrorBranches, err := app.FindCollectionByNameOrId("githubMirrorBranches")
		if err != nil {
			return err
		}

		mirrorBranches.AddIndex("idx_githubMirrorBranches_unique", true, "repository, name", "")
		mirrorBranches.Fields.RemoveByName("kind")

		if err := app.Save(mirrorBranches); err != nil {
			return err
		}

		releases, err := app.FindCollectionByNameOrId("releases")
		if err != nil {
			return err
		}

		for _, name := range []string{
			"name",
			"prerelease",
			"githubReleaseId",
			"githubSyncedAt",
			"githubSyncStatus",
			"githubSyncError",
			"githubLastSyncedHash",
		} {
			releases.Fields.RemoveByName(name)
		}

		return app.Save(releases)
	})
}
