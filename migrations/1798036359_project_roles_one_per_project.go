package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Reconciles any instance that already applied an earlier in-development
// iteration of 1797980000_project_roles_rbac.go (multiple roles allowed per
// user per project, Project Manager without readRepositories/
// writeRepositories baked in) to the final shape described in
// docs/features/project-roles-rbac.md: at most one role per user per
// project, with Project Manager as the top of a Member < Maintainer <
// Project Manager permission ladder.
//
// A fresh install that only ever saw 1797980000's current (already final)
// version has nothing to reconcile - every step below is a no-op for it.
func init() {
	m.Register(func(app core.App) error {
		// 1. bake readRepositories/writeRepositories into the existing
		// "Project Manager" role record (same id, so nothing referencing it
		// by id needs to change)
		// -----------------------------------------------------------------
		projectManagerRole, err := app.FindFirstRecordByFilter("roles", "name={:name}", dbx.Params{"name": "Project Manager"})
		if err != nil {
			return fmt.Errorf("failed to find Project Manager role: %w", err)
		}

		if !projectManagerRole.GetBool("readRepositories") || !projectManagerRole.GetBool("writeRepositories") {
			projectManagerRole.Set("readRepositories", true)
			projectManagerRole.Set("writeRepositories", true)
			if err := app.Save(projectManagerRole); err != nil {
				return fmt.Errorf("failed to update Project Manager role: %w", err)
			}
		}

		// 2. collapse any (project, user) pair currently holding more than
		// one role down to a single row - keeping whichever held role grants
		// the most permissions (in practice: a legacy Maintainer+Project
		// Manager pair collapses to just Project Manager, which as of step 1
		// now covers everything Maintainer did)
		// -----------------------------------------------------------------
		allRows, err := app.FindAllRecords("projectRoles")
		if err != nil {
			return err
		}

		type groupKey struct{ project, user string }
		grouped := map[groupKey][]*core.Record{}
		for _, row := range allRows {
			k := groupKey{row.GetString("project"), row.GetString("user")}
			grouped[k] = append(grouped[k], row)
		}

		permFields := []string{
			"readRepositories", "writeRepositories", "manageRepositories",
			"manageDiscussions", "manageMembers", "manageProjectSettings",
			"manageProjects", "assignProjectManagers", "grantGlobalRoles",
		}

		roleCache := map[string]*core.Record{}
		getRole := func(id string) (*core.Record, error) {
			if r, ok := roleCache[id]; ok {
				return r, nil
			}
			r, err := app.FindRecordById("roles", id)
			if err != nil {
				return nil, err
			}
			roleCache[id] = r
			return r, nil
		}

		permCount := func(role *core.Record) int {
			n := 0
			for _, p := range permFields {
				if role.GetBool(p) {
					n++
				}
			}
			return n
		}

		for key, rows := range grouped {
			if len(rows) < 2 {
				continue
			}

			type scored struct {
				row   *core.Record
				count int
			}

			items := make([]scored, 0, len(rows))
			for _, row := range rows {
				role, err := getRole(row.GetString("role"))
				if err != nil {
					return fmt.Errorf("failed to load role for projectRoles %q: %w", row.Id, err)
				}
				items = append(items, scored{row, permCount(role)})
			}

			// keep the row whose role grants the most permissions; ties
			// broken deterministically by record id
			best := items[0]
			for _, it := range items[1:] {
				if it.count > best.count || (it.count == best.count && it.row.Id < best.row.Id) {
					best = it
				}
			}

			for _, it := range items {
				if it.row.Id == best.row.Id {
					continue
				}
				if err := app.Delete(it.row); err != nil {
					return fmt.Errorf("failed to remove redundant projectRoles %q (project=%q user=%q): %w", it.row.Id, key.project, key.user, err)
				}
			}
		}

		// 3. replace the (project, user, role) unique index with
		// (project, user) - at most one role per user per project
		// -----------------------------------------------------------------
		projectRolesCollection, err := app.FindCollectionByNameOrId("projectRoles")
		if err != nil {
			return err
		}
		projectRolesCollection.AddIndex("idx_projectRoles_unique", true, "project, user", "")
		if err := app.Save(projectRolesCollection); err != nil {
			return fmt.Errorf("failed to update projectRoles unique index: %w", err)
		}

		return nil
	}, func(app core.App) error {
		// down migration intentionally left minimal - collapsing duplicate
		// roles is lossy (the removed rows' identities aren't recoverable);
		// this only reverts the index and role permission bake-in.
		projectManagerRole, err := app.FindFirstRecordByFilter("roles", "name={:name}", dbx.Params{"name": "Project Manager"})
		if err == nil {
			projectManagerRole.Set("readRepositories", false)
			projectManagerRole.Set("writeRepositories", false)
			_ = app.Save(projectManagerRole)
		}

		projectRolesCollection, err := app.FindCollectionByNameOrId("projectRoles")
		if err != nil {
			return err
		}
		projectRolesCollection.AddIndex("idx_projectRoles_unique", true, "project, user, role", "")
		return app.Save(projectRolesCollection)
	})
}
