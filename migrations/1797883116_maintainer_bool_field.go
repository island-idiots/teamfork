package migrations

import (
	"fmt"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// the relation-based maintainer check used throughout the collections rules,
// replaced in favor of a plain boolean field directly on the user record so
// that it can be conveniently toggled from the Superuser UI
const (
	oldMaintainerRuleExpr = `@request.auth.maintainers_via_user.id ?!= ""`
	newMaintainerRuleExpr = `@request.auth.maintainer = true`
)

func init() {
	m.Register(func(app core.App) error {
		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		// insert right after "verified" to keep the account status flags together
		usersCollection.Fields.AddAt(6, &core.BoolField{
			Name: "maintainer",
		})

		if err := app.Save(usersCollection); err != nil {
			return err
		}

		// carry over the existing maintainers to the new boolean field
		// (must happen before the "maintainers" collection is removed below)
		oldMaintainers, err := app.FindAllRecords("maintainers")
		if err != nil {
			return err
		}

		for _, old := range oldMaintainers {
			user, err := app.FindRecordById("users", old.GetString("user"))
			if err != nil {
				return fmt.Errorf("failed to find user for maintainer %q: %w", old.Id, err)
			}

			user.Set("maintainer", true)
			if err := app.Save(user); err != nil {
				return fmt.Errorf("failed to migrate maintainer flag for user %q: %w", user.Id, err)
			}
		}

		if err := replaceMaintainerRuleExpr(app, oldMaintainerRuleExpr, newMaintainerRuleExpr); err != nil {
			return err
		}

		maintainersCollection, err := app.FindCollectionByNameOrId("maintainers")
		if err != nil {
			return err
		}

		return app.Delete(maintainersCollection)
	}, func(app core.App) error {
		col := core.NewBaseCollection("maintainers")
		col.ListRule = types.Pointer(`@request.auth.id != ""`)
		col.ViewRule = types.Pointer(`@request.auth.id != ""`)

		col.Fields.Add(&core.RelationField{
			Name:          "user",
			CollectionId:  "_pb_users_auth_",
			CascadeDelete: true,
			Required:      true,
			Presentable:   true,
		})
		col.Fields.Add(&core.AutodateField{
			Name:     "created",
			OnCreate: true,
		})
		col.Fields.Add(&core.AutodateField{
			Name:     "updated",
			OnCreate: true,
			OnUpdate: true,
		})
		col.AddIndex("idx_0jahxd4ags", true, "user", "")

		if err := app.Save(col); err != nil {
			return err
		}

		maintainerUsers, err := app.FindAllRecords("users", dbx.HashExp{"maintainer": true})
		if err != nil {
			return err
		}

		for _, user := range maintainerUsers {
			rec := core.NewRecord(col)
			rec.Set("user", user.Id)
			if err := app.Save(rec); err != nil {
				return fmt.Errorf("failed to recreate maintainer relation for user %q: %w", user.Id, err)
			}
		}

		if err := replaceMaintainerRuleExpr(app, newMaintainerRuleExpr, oldMaintainerRuleExpr); err != nil {
			return err
		}

		usersCollection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		usersCollection.Fields.RemoveByName("maintainer")

		return app.Save(usersCollection)
	})
}

// replaceMaintainerRuleExpr replaces every occurrence of "from" with "to" in
// all the API rules (list/view/create/update/delete) across all collections.
func replaceMaintainerRuleExpr(app core.App, from, to string) error {
	collections, err := app.FindAllCollections()
	if err != nil {
		return err
	}

	for _, collection := range collections {
		changed := false

		replace := func(rule *string) *string {
			if rule == nil || !strings.Contains(*rule, from) {
				return rule
			}
			changed = true
			replaced := strings.ReplaceAll(*rule, from, to)
			return &replaced
		}

		collection.ListRule = replace(collection.ListRule)
		collection.ViewRule = replace(collection.ViewRule)
		collection.CreateRule = replace(collection.CreateRule)
		collection.UpdateRule = replace(collection.UpdateRule)
		collection.DeleteRule = replace(collection.DeleteRule)

		if !changed {
			continue
		}

		if err := app.Save(collection); err != nil {
			return fmt.Errorf("failed to update rules for collection %q: %w", collection.Name, err)
		}
	}

	return nil
}
