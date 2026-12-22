package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// collections that were fully open to anonymous requests (listRule/viewRule == "")
// and from now on require the request to be authenticated
var authOnlyCollections = []string{
	"users",
	"projects",
	"categories",
	"labels",
	"home",
	"projectStats",
	"links",
	"maintainers",
}

// collections whose existing list/view rule conditionally allowed anonymous
// access (e.g. "private = false || ..."); the condition is kept as-is but an
// additional auth requirement is layered on top of it
type gatedCollectionRule struct {
	name string
	rule string
}

var gatedCollections = []gatedCollectionRule{
	{
		name: "discussions",
		rule: "private = false ||\nauthor = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "comments",
		rule: "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "repositories",
		rule: "private = false ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "channels",
		rule: "repository.private = false ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "discussionStats",
		rule: "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "discussionHistory",
		rule: "discussion.private = false ||\ndiscussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "commentHistory",
		rule: "comment.discussion.private = false ||\ncomment.discussion.author = @request.auth.id ||\n@request.auth.maintainers_via_user.id ?!= \"\"",
	},
	{
		name: "releases",
		rule: "@request.auth.maintainers_via_user.id ?!= \"\" ||\n(\n\tdraft = false &&\n\tchannel.repository.private = false\n)",
	},
}

func init() {
	m.Register(func(app core.App) error {
		for _, name := range authOnlyCollections {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}

			collection.ListRule = types.Pointer(`@request.auth.id != ""`)
			collection.ViewRule = types.Pointer(`@request.auth.id != ""`)

			if err := app.Save(collection); err != nil {
				return err
			}
		}

		for _, g := range gatedCollections {
			collection, err := app.FindCollectionByNameOrId(g.name)
			if err != nil {
				return err
			}

			rule := "@request.auth.id != \"\" &&\n(\n" + g.rule + "\n)"
			collection.ListRule = types.Pointer(rule)
			collection.ViewRule = types.Pointer(rule)

			if err := app.Save(collection); err != nil {
				return err
			}
		}

		return nil
	}, func(app core.App) error {
		for _, name := range authOnlyCollections {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}

			collection.ListRule = types.Pointer("")
			collection.ViewRule = types.Pointer("")

			if err := app.Save(collection); err != nil {
				return err
			}
		}

		for _, g := range gatedCollections {
			collection, err := app.FindCollectionByNameOrId(g.name)
			if err != nil {
				return err
			}

			collection.ListRule = types.Pointer(g.rule)
			collection.ViewRule = types.Pointer(g.rule)

			if err := app.Save(collection); err != nil {
				return err
			}
		}

		return nil
	})
}
