package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// Replaces the single global users.maintainer boolean with real per-project
// membership: a global "roles" catalog (a fixed checklist of permission
// bools) and a "projectRoles" join table assigning zero or more roles per
// user per project (project optional, for the few instance-wide
// permissions). See docs/features/project-roles-rbac.md for the full design.
func init() {
	m.Register(func(app core.App) error {
		// 1. roles (global catalog)
		// -----------------------------------------------------------------
		roles := core.NewBaseCollection("roles")
		roles.ListRule = types.Pointer(`@request.auth.id != ""`)
		roles.ViewRule = types.Pointer(`@request.auth.id != ""`)
		roles.CreateRule = nil
		roles.UpdateRule = nil
		roles.DeleteRule = nil

		roles.Fields.Add(
			&core.TextField{
				Name:     "name",
				Required: true,
				Max:      100,
			},
			&core.BoolField{Name: "readRepositories"},
			&core.BoolField{Name: "writeRepositories"},
			&core.BoolField{Name: "manageRepositories"},
			&core.BoolField{Name: "manageDiscussions"},
			&core.BoolField{Name: "manageMembers"},
			&core.BoolField{Name: "manageProjectSettings"},
			&core.BoolField{Name: "manageProjects"},
			&core.BoolField{Name: "assignProjectManagers"},
			&core.BoolField{Name: "grantGlobalRoles"},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)

		roles.AddIndex("idx_roles_name", true, "name", "")

		if err := app.Save(roles); err != nil {
			return err
		}

		// 2. projectRoles (assignment join table)
		// -----------------------------------------------------------------
		projectRoles := core.NewBaseCollection("projectRoles")
		projectRoles.ListRule = types.Pointer(`project = "" || project.projectRoles_via_project.user ?= @request.auth.id`)
		projectRoles.ViewRule = projectRoles.ListRule
		// real authorization is enforced in a Go hook (hooks/projectRoles.go)
		// since it depends on which role is being assigned - the declarative
		// rule is just a cheap "must be authenticated" pre-check
		projectRoles.CreateRule = types.Pointer(`@request.auth.id != ""`)
		projectRoles.UpdateRule = projectRoles.CreateRule
		projectRoles.DeleteRule = projectRoles.CreateRule

		projectRoles.Fields.Add(
			&core.RelationField{
				Name:          "project",
				CollectionId:  "pbc_484305853", // projects
				CascadeDelete: true,
			},
			&core.RelationField{
				Name:          "user",
				CollectionId:  "_pb_users_auth_",
				CascadeDelete: true,
				Required:      true,
			},
			&core.RelationField{
				Name:         "role",
				CollectionId: roles.Id,
				Required:     true,
			},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)

		// at most one role per user per project (and, independently, at
		// most one project-less/global role per user) - see
		// docs/features/project-roles-rbac.md §2/§4.2
		projectRoles.AddIndex("idx_projectRoles_unique", true, "project, user", "")

		if err := app.Save(projectRoles); err != nil {
			return err
		}

		// 3. seed the four default roles
		// -----------------------------------------------------------------
		seed := func(name string, perms ...string) (*core.Record, error) {
			r := core.NewRecord(roles)
			r.Set("name", name)
			for _, p := range perms {
				r.Set(p, true)
			}
			return r, app.Save(r)
		}

		memberRole, err := seed("Member")
		if err != nil {
			return err
		}

		maintainerRole, err := seed("Maintainer", "readRepositories", "writeRepositories")
		if err != nil {
			return err
		}

		// the top of the per-project ladder: includes everything Maintainer
		// grants plus its own management permissions (see
		// docs/features/project-roles-rbac.md §3/§6 - permissions are baked
		// in by hand, not dynamically inherited)
		projectManagerRole, err := seed(
			"Project Manager",
			"readRepositories", "writeRepositories",
			"manageRepositories", "manageDiscussions", "manageMembers", "manageProjectSettings",
		)
		if err != nil {
			return err
		}

		adminRole, err := seed("Admin", "manageProjects", "assignProjectManagers", "grantGlobalRoles")
		if err != nil {
			return err
		}
		_ = memberRole     // seeded for catalog completeness, not assigned by this migration
		_ = maintainerRole // seeded for catalog completeness, not assigned by this migration (Project Manager now includes its permissions)

		// 4. carry over existing maintainer=true users so nobody loses access
		// -----------------------------------------------------------------
		maintainers, err := app.FindAllRecords("users", dbx.HashExp{"maintainer": true})
		if err != nil {
			return err
		}

		projects, err := app.FindAllRecords("projects")
		if err != nil {
			return err
		}

		grant := func(projectId, userId, roleId string) error {
			pr := core.NewRecord(projectRoles)
			pr.Set("project", projectId)
			pr.Set("user", userId)
			pr.Set("role", roleId)
			return app.Save(pr)
		}

		for _, user := range maintainers {
			// global Admin grant (project-less row)
			if err := grant("", user.Id, adminRole.Id); err != nil {
				return fmt.Errorf("failed to grant Admin to user %q: %w", user.Id, err)
			}

			for _, project := range projects {
				// Project Manager now includes full repository read/write
				// (the top of the per-project ladder, see §6), so a single
				// grant preserves everything maintainer=true used to cover -
				// and the one-role-per-project unique index wouldn't allow
				// also granting Maintainer here anyway
				if err := grant(project.Id, user.Id, projectManagerRole.Id); err != nil {
					return fmt.Errorf("failed to grant Project Manager to user %q on project %q: %w", user.Id, project.Id, err)
				}
			}
		}

		// 5. remove the old per-record privacy/role fields
		// -----------------------------------------------------------------
		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		usersCollection.Fields.RemoveByName("maintainer")
		if err := app.Save(usersCollection); err != nil {
			return err
		}

		// the projectStats view counts only "public" repos today via a raw
		// SQL filter on repositories.private - drop that filter before the
		// column itself goes away, otherwise dropping the column breaks the
		// view's underlying SQL
		projectStatsViewCollection, err := app.FindCollectionByNameOrId("projectStats")
		if err != nil {
			return err
		}
		projectStatsViewCollection.ViewQuery = `SELECT
	projects.id,
	projects.id as project,
	count(repositories.id) as totalRepositories
FROM projects
LEFT JOIN repositories on repositories.project = projects.id
GROUP BY projects.id`
		if err := app.Save(projectStatsViewCollection); err != nil {
			return err
		}

		repositoriesCollection, err := app.FindCollectionByNameOrId("repositories")
		if err != nil {
			return err
		}
		repositoriesCollection.Fields.RemoveByName("private")

		discussionsCollection, err := app.FindCollectionByNameOrId("discussions")
		if err != nil {
			return err
		}
		discussionsCollection.Fields.RemoveByName("private")

		// 6. rewrite every affected collection's rules
		// -----------------------------------------------------------------

		// repositories: read gated on readRepositories (the one exception to
		// plain-membership read), write gated on manageRepositories
		repositoriesCollection.ListRule = types.Pointer(`@request.auth.id != "" &&
project.projectRoles_via_project.user ?= @request.auth.id &&
project.projectRoles_via_project.role.readRepositories ?= true`)
		repositoriesCollection.ViewRule = repositoriesCollection.ListRule
		repositoriesCollection.CreateRule = types.Pointer(`project.projectRoles_via_project.user ?= @request.auth.id &&
project.projectRoles_via_project.role.manageRepositories ?= true`)
		repositoriesCollection.UpdateRule = repositoriesCollection.CreateRule
		repositoriesCollection.DeleteRule = repositoriesCollection.CreateRule
		if err := app.Save(repositoriesCollection); err != nil {
			return err
		}

		channelsCollection, err := app.FindCollectionByNameOrId("channels")
		if err != nil {
			return err
		}
		channelsCollection.ListRule = types.Pointer(`@request.auth.id != "" &&
repository.project.projectRoles_via_project.user ?= @request.auth.id &&
repository.project.projectRoles_via_project.role.readRepositories ?= true`)
		channelsCollection.ViewRule = channelsCollection.ListRule
		channelsCollection.CreateRule = types.Pointer(`repository.project.projectRoles_via_project.user ?= @request.auth.id &&
repository.project.projectRoles_via_project.role.manageRepositories ?= true`)
		channelsCollection.UpdateRule = channelsCollection.CreateRule
		channelsCollection.DeleteRule = channelsCollection.CreateRule
		if err := app.Save(channelsCollection); err != nil {
			return err
		}

		releasesCollection, err := app.FindCollectionByNameOrId("releases")
		if err != nil {
			return err
		}
		releasesCollection.ListRule = types.Pointer(`@request.auth.id != "" &&
(
	(
		draft = false &&
		channel.repository.project.projectRoles_via_project.user ?= @request.auth.id &&
		channel.repository.project.projectRoles_via_project.role.readRepositories ?= true
	) ||
	(
		channel.repository.project.projectRoles_via_project.user ?= @request.auth.id &&
		channel.repository.project.projectRoles_via_project.role.manageRepositories ?= true
	)
)`)
		releasesCollection.ViewRule = releasesCollection.ListRule
		releasesCollection.CreateRule = types.Pointer(`channel.repository.project.projectRoles_via_project.user ?= @request.auth.id &&
channel.repository.project.projectRoles_via_project.role.manageRepositories ?= true`)
		releasesCollection.UpdateRule = releasesCollection.CreateRule
		releasesCollection.DeleteRule = releasesCollection.CreateRule
		if err := app.Save(releasesCollection); err != nil {
			return err
		}

		categoriesCollection, err := app.FindCollectionByNameOrId("categories")
		if err != nil {
			return err
		}
		categoriesCollection.ListRule = types.Pointer(`@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`)
		categoriesCollection.ViewRule = categoriesCollection.ListRule
		categoriesCollection.CreateRule = types.Pointer(`project.projectRoles_via_project.user ?= @request.auth.id &&
project.projectRoles_via_project.role.manageDiscussions ?= true`)
		categoriesCollection.UpdateRule = types.Pointer(`@request.body.project:changed = false &&
project.projectRoles_via_project.user ?= @request.auth.id &&
project.projectRoles_via_project.role.manageDiscussions ?= true`)
		categoriesCollection.DeleteRule = categoriesCollection.CreateRule
		if err := app.Save(categoriesCollection); err != nil {
			return err
		}

		labelsCollection, err := app.FindCollectionByNameOrId("labels")
		if err != nil {
			return err
		}
		labelsCollection.ListRule = categoriesCollection.ListRule
		labelsCollection.ViewRule = categoriesCollection.ViewRule
		labelsCollection.CreateRule = categoriesCollection.CreateRule
		labelsCollection.UpdateRule = categoriesCollection.UpdateRule
		labelsCollection.DeleteRule = categoriesCollection.DeleteRule
		if err := app.Save(labelsCollection); err != nil {
			return err
		}

		linksCollection, err := app.FindCollectionByNameOrId("links")
		if err != nil {
			return err
		}
		linksCollection.ListRule = types.Pointer(`@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`)
		linksCollection.ViewRule = linksCollection.ListRule
		linksCollection.CreateRule = types.Pointer(`project.projectRoles_via_project.user ?= @request.auth.id &&
project.projectRoles_via_project.role.manageProjectSettings ?= true`)
		linksCollection.UpdateRule = linksCollection.CreateRule
		linksCollection.DeleteRule = linksCollection.CreateRule
		if err := app.Save(linksCollection); err != nil {
			return err
		}

		discussionsCollection.ListRule = types.Pointer(`@request.auth.id != "" && category.project.projectRoles_via_project.user ?= @request.auth.id`)
		discussionsCollection.ViewRule = discussionsCollection.ListRule
		discussionsCollection.CreateRule = types.Pointer(`@request.auth.id != "" &&
category.project.projectRoles_via_project.user ?= @request.auth.id &&
(
	@request.auth.bans_via_user.id ?= "" ||
	(
		@request.auth.bans_via_user.until ?!= "" &&
		@request.auth.bans_via_user.until ?<= @now
	)
) &&
@request.body.author = @request.auth.id &&
@request.body.locked:isset = false &&
@request.body.lastActivity:isset = false &&
(
	(
		category.project.projectRoles_via_project.user ?= @request.auth.id &&
		category.project.projectRoles_via_project.role.manageDiscussions ?= true
	) ||
	(
		@request.body.category.locked = false &&
		@request.body.labels:isset = false &&
		@request.body.pinColor:isset = false &&
		@request.body.pinnedComment:isset = false
	)
) &&
(
	@request.body.labels:isset = false ||
	@request.body.labels.project = @request.body.category.project
)`)
		discussionsCollection.UpdateRule = types.Pointer(`@request.auth.id != "" &&
category.project.projectRoles_via_project.user ?= @request.auth.id &&
(
	@request.auth.bans_via_user.id ?= "" ||
	(
		@request.auth.bans_via_user.until ?!= "" &&
		@request.auth.bans_via_user.until ?<= @now
	)
) &&
@request.body.author:changed = false &&
@request.body.lastActivity:changed = false &&
(
	(
		category.project.projectRoles_via_project.user ?= @request.auth.id &&
		category.project.projectRoles_via_project.role.manageDiscussions ?= true
	) ||
	(
		author = @request.auth.id &&
		locked = false &&
		@request.body.pinColor:changed = false &&
		@request.body.locked:changed = false &&
		@request.body.category:changed = false &&
		@request.body.labels:changed = false
	)
) &&
(
	@request.body.pinnedComment = "" ||
	@request.body.pinnedComment.discussion = id
)`)
		discussionsCollection.DeleteRule = types.Pointer(`category.project.projectRoles_via_project.user ?= @request.auth.id &&
category.project.projectRoles_via_project.role.manageDiscussions ?= true`)
		if err := app.Save(discussionsCollection); err != nil {
			return err
		}

		commentsCollection, err := app.FindCollectionByNameOrId("comments")
		if err != nil {
			return err
		}
		commentsCollection.ListRule = types.Pointer(`@request.auth.id != "" && discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`)
		commentsCollection.ViewRule = commentsCollection.ListRule
		commentsCollection.CreateRule = types.Pointer(`@request.auth.id != "" &&
discussion.category.project.projectRoles_via_project.user ?= @request.auth.id &&
(
	@request.auth.bans_via_user.id ?= "" ||
	(
		@request.auth.bans_via_user.until ?!= "" &&
		@request.auth.bans_via_user.until ?<= @now
	)
) &&
@request.body.author = @request.auth.id &&
(
	@request.body.replyTo:isset = false ||
	(
		@request.body.replyTo.discussion = @request.body.discussion &&
		@request.body.replyTo.replyTo = ""
	)
) &&
(
	(
		discussion.category.project.projectRoles_via_project.user ?= @request.auth.id &&
		discussion.category.project.projectRoles_via_project.role.manageDiscussions ?= true
	) ||
	(
		@request.body.minimized:isset = false &&
		@request.body.discussion.locked = false
	)
)`)
		commentsCollection.UpdateRule = types.Pointer(`@request.auth.id != "" &&
discussion.category.project.projectRoles_via_project.user ?= @request.auth.id &&
(
	@request.auth.bans_via_user.id ?= "" ||
	(
		@request.auth.bans_via_user.until ?!= "" &&
		@request.auth.bans_via_user.until ?<= @now
	)
) &&
@request.body.author:changed = false &&
@request.body.discussion:changed = false &&
@request.body.replyTo:changed = false &&
(
	(
		discussion.category.project.projectRoles_via_project.user ?= @request.auth.id &&
		discussion.category.project.projectRoles_via_project.role.manageDiscussions ?= true
	) ||
	(
		author = @request.auth.id &&
		@request.body.minimized:changed = false &&
		discussion.locked = false
	)
)`)
		commentsCollection.DeleteRule = types.Pointer(`discussion.category.project.projectRoles_via_project.user ?= @request.auth.id &&
discussion.category.project.projectRoles_via_project.role.manageDiscussions ?= true`)
		if err := app.Save(commentsCollection); err != nil {
			return err
		}

		discussionWatchersCollection, err := app.FindCollectionByNameOrId("discussionWatchers")
		if err != nil {
			return err
		}
		discussionWatchersCollection.CreateRule = types.Pointer(`@request.auth.id != "" &&
@request.body.user = @request.auth.id &&
@request.body.discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`)
		if err := app.Save(discussionWatchersCollection); err != nil {
			return err
		}

		discussionStatsCollection, err := app.FindCollectionByNameOrId("discussionStats")
		if err != nil {
			return err
		}
		discussionStatsCollection.ListRule = types.Pointer(`@request.auth.id != "" && discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`)
		discussionStatsCollection.ViewRule = discussionStatsCollection.ListRule
		if err := app.Save(discussionStatsCollection); err != nil {
			return err
		}

		discussionHistoryCollection, err := app.FindCollectionByNameOrId("discussionHistory")
		if err != nil {
			return err
		}
		discussionHistoryCollection.ListRule = discussionStatsCollection.ListRule
		discussionHistoryCollection.ViewRule = discussionStatsCollection.ViewRule
		if err := app.Save(discussionHistoryCollection); err != nil {
			return err
		}

		commentHistoryCollection, err := app.FindCollectionByNameOrId("commentHistory")
		if err != nil {
			return err
		}
		commentHistoryCollection.ListRule = types.Pointer(`@request.auth.id != "" && comment.discussion.category.project.projectRoles_via_project.user ?= @request.auth.id`)
		commentHistoryCollection.ViewRule = commentHistoryCollection.ListRule
		if err := app.Save(commentHistoryCollection); err != nil {
			return err
		}

		projectsCollection, err := app.FindCollectionByNameOrId("projects")
		if err != nil {
			return err
		}
		projectsCollection.ListRule = types.Pointer(`projectRoles_via_project.user ?= @request.auth.id`)
		projectsCollection.ViewRule = projectsCollection.ListRule
		projectsCollection.CreateRule = types.Pointer(`@request.auth.projectRoles_via_user.project ?= "" &&
@request.auth.projectRoles_via_user.role.manageProjects ?= true &&
@request.body.pinnedDiscussions:isset = false`)
		projectsCollection.UpdateRule = types.Pointer(`projectRoles_via_project.user ?= @request.auth.id &&
projectRoles_via_project.role.manageProjectSettings ?= true &&
(
	@request.body.pinnedDiscussions:length = 0 ||
	@request.body.pinnedDiscussions:changed = false ||
	@request.body.pinnedDiscussions.category.project = id
)`)
		projectsCollection.DeleteRule = types.Pointer(`(
	projectRoles_via_project.user ?= @request.auth.id &&
	projectRoles_via_project.role.manageProjectSettings ?= true
) || (
	@request.auth.projectRoles_via_user.project ?= "" &&
	@request.auth.projectRoles_via_user.role.manageProjects ?= true
)`)
		if err := app.Save(projectsCollection); err != nil {
			return err
		}

		projectStatsCollection, err := app.FindCollectionByNameOrId("projectStats")
		if err != nil {
			return err
		}
		projectStatsCollection.ListRule = types.Pointer(`@request.auth.id != "" && project.projectRoles_via_project.user ?= @request.auth.id`)
		projectStatsCollection.ViewRule = projectStatsCollection.ListRule
		if err := app.Save(projectStatsCollection); err != nil {
			return err
		}

		bansCollection, err := app.FindCollectionByNameOrId("bans")
		if err != nil {
			return err
		}
		bansCollection.ListRule = nil
		bansCollection.ViewRule = nil
		bansCollection.CreateRule = nil
		bansCollection.UpdateRule = nil
		bansCollection.DeleteRule = nil
		if err := app.Save(bansCollection); err != nil {
			return err
		}

		homeCollection, err := app.FindCollectionByNameOrId("home")
		if err != nil {
			return err
		}
		homeCollection.UpdateRule = nil
		if err := app.Save(homeCollection); err != nil {
			return err
		}

		sshKeysCollection, err := app.FindCollectionByNameOrId("sshKeys")
		if err != nil {
			return err
		}
		sshKeysCollection.CreateRule = types.Pointer(`user = @request.auth.id`)
		if err := app.Save(sshKeysCollection); err != nil {
			return err
		}

		return nil
	}, func(app core.App) error {
		// down migration intentionally left minimal: this is a substantial,
		// one-way data model change (private flags and the maintainer flag
		// are gone, replaced by role assignments). Reversing it fully would
		// need to reconstruct per-record private flags from role data,
		// which isn't a lossless operation. Down just removes the new
		// collections/fields so `migrate down` doesn't error out; it does
		// not attempt to restore the old rules or fields.
		projectRoles, err := app.FindCollectionByNameOrId("projectRoles")
		if err != nil {
			return err
		}
		if err := app.Delete(projectRoles); err != nil {
			return err
		}

		roles, err := app.FindCollectionByNameOrId("roles")
		if err != nil {
			return err
		}
		return app.Delete(roles)
	})
}
