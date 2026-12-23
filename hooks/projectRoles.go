package hooks

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Permission flag names on the "roles" collection - see
// docs/features/project-roles-rbac.md §4.1.
const (
	PermReadRepositories      = "readRepositories"
	PermWriteRepositories     = "writeRepositories"
	PermManageRepositories    = "manageRepositories"
	PermManageDiscussions     = "manageDiscussions"
	PermManageMembers         = "manageMembers"
	PermManageProjectSettings = "manageProjectSettings"
	PermManageProjects        = "manageProjects"
	PermAssignProjectManagers = "assignProjectManagers"
	PermGrantGlobalRoles      = "grantGlobalRoles"
)

// Seeded default role names - see docs/features/project-roles-rbac.md §6.
const (
	RoleMember         = "Member"
	RoleMaintainer     = "Maintainer"
	RoleProjectManager = "Project Manager"
	RoleAdmin          = "Admin"
)

// userHasProjectPermission reports whether userId holds any role on
// projectId that grants permission.
func userHasProjectPermission(app core.App, userId, projectId, permission string) (bool, error) {
	if userId == "" || projectId == "" {
		return false, nil
	}

	assignments, err := app.FindRecordsByFilter(
		"projectRoles",
		"project={:project} && user={:user}",
		"",
		0,
		0,
		dbx.Params{"project": projectId, "user": userId},
	)
	if err != nil {
		return false, err
	}

	for _, a := range assignments {
		role, err := app.FindRecordById("roles", a.GetString("role"))
		if err != nil {
			continue
		}
		if role.GetBool(permission) {
			return true, nil
		}
	}

	return false, nil
}

// userHasGlobalPermission reports whether userId holds any project-less
// (instance-wide) role granting permission.
func userHasGlobalPermission(app core.App, userId, permission string) (bool, error) {
	if userId == "" {
		return false, nil
	}

	assignments, err := app.FindRecordsByFilter(
		"projectRoles",
		"project='' && user={:user}",
		"",
		0,
		0,
		dbx.Params{"user": userId},
	)
	if err != nil {
		return false, err
	}

	for _, a := range assignments {
		role, err := app.FindRecordById("roles", a.GetString("role"))
		if err != nil {
			continue
		}
		if role.GetBool(permission) {
			return true, nil
		}
	}

	return false, nil
}

// usersWithProjectPermission returns the distinct user ids holding any role
// on projectId that grants permission.
func usersWithProjectPermission(app core.App, projectId, permission string) ([]string, error) {
	if projectId == "" {
		return nil, nil
	}

	assignments, err := app.FindRecordsByFilter(
		"projectRoles",
		"project={:project}",
		"",
		0,
		0,
		dbx.Params{"project": projectId},
	)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	var userIds []string

	for _, a := range assignments {
		userId := a.GetString("user")
		if seen[userId] {
			continue
		}

		role, err := app.FindRecordById("roles", a.GetString("role"))
		if err != nil {
			continue
		}

		if role.GetBool(permission) {
			seen[userId] = true
			userIds = append(userIds, userId)
		}
	}

	return userIds, nil
}

// usersWithAnyProjectRole returns the distinct user ids holding any role at
// all on projectId - i.e. who count as a member and can therefore see
// content gated by plain project membership (see
// docs/features/project-roles-rbac.md §5).
func usersWithAnyProjectRole(app core.App, projectId string) ([]string, error) {
	if projectId == "" {
		return nil, nil
	}

	assignments, err := app.FindRecordsByFilter(
		"projectRoles",
		"project={:project}",
		"",
		0,
		0,
		dbx.Params{"project": projectId},
	)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool)
	var userIds []string

	for _, a := range assignments {
		userId := a.GetString("user")
		if !seen[userId] {
			seen[userId] = true
			userIds = append(userIds, userId)
		}
	}

	return userIds, nil
}

// userIsProjectMember reports whether userId holds any role at all on
// projectId.
func userIsProjectMember(app core.App, userId, projectId string) (bool, error) {
	if userId == "" || projectId == "" {
		return false, nil
	}

	count, err := app.CountRecords("projectRoles", dbx.HashExp{"project": projectId, "user": userId})
	return count > 0, err
}

// userHasAnyGlobalRole reports whether userId holds at least one
// project-less (instance-wide) role, regardless of which permissions it
// grants. Used to protect global-role holders from being banned/deleted.
func userHasAnyGlobalRole(app core.App, userId string) (bool, error) {
	if userId == "" {
		return false, nil
	}

	count, err := app.CountRecords("projectRoles", dbx.HashExp{"project": "", "user": userId})
	return count > 0, err
}

// findRoleByName looks up one of the seeded roles by name.
func findRoleByName(app core.App, name string) (*core.Record, error) {
	return app.FindFirstRecordByFilter("roles", "name={:name}", dbx.Params{"name": name})
}

// grantGlobalRole creates a project-less projectRoles row granting roleName
// to userId, used for instance bootstrap (see hooks/createFirstMaintainer.go).
func grantGlobalRole(app core.App, userId, roleName string) error {
	role, err := findRoleByName(app, roleName)
	if err != nil {
		return fmt.Errorf("failed to find role %q: %w", roleName, err)
	}

	collection, err := app.FindCachedCollectionByNameOrId("projectRoles")
	if err != nil {
		return err
	}

	pr := core.NewRecord(collection)
	pr.Set("user", userId)
	pr.Set("role", role.Id)

	return app.Save(pr)
}

// ProjectRoles registers the authorization hook for the projectRoles
// collection itself (see docs/features/project-roles-rbac.md §4.2 - the
// declarative API rule is just a cheap "authenticated" pre-check, since
// which permission is actually required depends on which role is being
// (un)assigned, which isn't safely expressible as a single filter string),
// and an auto-watch convenience hook so a user gets notified about a
// project the moment they're given a role on it.
func ProjectRoles(app core.App) {
	authorize := func(e *core.RecordRequestEvent) error {
		if e.HasSuperuserAuth() {
			return e.Next()
		}

		if e.Auth == nil {
			return errors.New("authentication required")
		}

		projectId := e.Record.GetString("project")

		role, err := app.FindRecordById("roles", e.Record.GetString("role"))
		if err != nil {
			return fmt.Errorf("invalid role: %w", err)
		}

		if projectId == "" {
			ok, err := userHasGlobalPermission(app, e.Auth.Id, PermGrantGlobalRoles)
			if err != nil {
				return err
			}
			if !ok {
				return errors.New("only holders of grantGlobalRoles can assign instance-wide roles")
			}
			return e.Next()
		}

		if role.GetString("name") == RoleProjectManager {
			if ok, err := userHasProjectPermission(app, e.Auth.Id, projectId, PermManageMembers); err != nil {
				return err
			} else if ok {
				return e.Next()
			}

			if ok, err := userHasGlobalPermission(app, e.Auth.Id, PermAssignProjectManagers); err != nil {
				return err
			} else if ok {
				return e.Next()
			}

			return errors.New("assigning Project Manager requires manageMembers on this project or a global assignProjectManagers grant")
		}

		if ok, err := userHasProjectPermission(app, e.Auth.Id, projectId, PermManageMembers); err != nil {
			return err
		} else if !ok {
			return errors.New("requires manageMembers on this project")
		}

		return e.Next()
	}

	app.OnRecordCreateRequest("projectRoles").BindFunc(authorize)
	app.OnRecordUpdateRequest("projectRoles").BindFunc(authorize)
	app.OnRecordDeleteRequest("projectRoles").BindFunc(authorize)

	// a brand new project starts with zero projectRoles rows, and granting
	// a role requires manageMembers on that very project - a dead end
	// nobody but a superuser could ever get out of. Bootstrap it by
	// granting the creator Project Manager, the top of the per-project
	// ladder (see docs/features/project-roles-rbac.md §6) and therefore
	// sufficient on its own for full capability on the project they just
	// made - a single row, since a user holds at most one role per project.
	app.OnRecordCreateRequest("projects").BindFunc(func(e *core.RecordRequestEvent) error {
		if err := e.Next(); err != nil {
			return err
		}

		if e.Auth == nil || e.HasSuperuserAuth() {
			return nil
		}

		role, err := findRoleByName(e.App, RoleProjectManager)
		if err != nil {
			return fmt.Errorf("failed to find role %q: %w", RoleProjectManager, err)
		}

		collection, err := e.App.FindCachedCollectionByNameOrId("projectRoles")
		if err != nil {
			return err
		}

		pr := core.NewRecord(collection)
		pr.Set("project", e.Record.Id)
		pr.Set("user", e.Auth.Id)
		pr.Set("role", role.Id)

		if err := e.App.Save(pr); err != nil {
			return fmt.Errorf("failed to auto-grant %q to project creator: %w", RoleProjectManager, err)
		}

		return nil
	})

	app.OnRecordAfterCreateSuccess("projectRoles").BindFunc(func(e *core.RecordEvent) error {
		projectId := e.Record.GetString("project")
		if projectId == "" {
			return e.Next() // global grant, nothing to auto-watch
		}

		userId := e.Record.GetString("user")

		settings, err := e.App.FindFirstRecordByFilter("notificationSettings", "user={:user}", dbx.Params{"user": userId})
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				e.App.Logger().Warn("Failed to fetch notificationSettings for new project role", "user", userId, "error", err)
				return e.Next()
			}

			collection, cErr := e.App.FindCachedCollectionByNameOrId("notificationSettings")
			if cErr != nil {
				e.App.Logger().Warn("Failed to fetch notificationSettings collection", "error", cErr)
				return e.Next()
			}

			settings = core.NewRecord(collection)
			settings.Set("user", userId)
			settings.Set("emailNotifications", true)
			settings.Set("implicitWatch", true)
		}

		settings.Set("projects+", projectId)
		if err := e.App.Save(settings); err != nil {
			e.App.Logger().Warn("Failed to auto-watch project for new role assignment", "user", userId, "project", projectId, "error", err)
		}

		return e.Next()
	})
}
