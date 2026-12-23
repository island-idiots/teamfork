package hooks

import (
	"fmt"
	"log/slog"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/security"
)

// AnonymizeDeletedUser anonymize the public fields of a deleted user,
// aka. converts a deleted user profile to "ghost".
//
// NB! This is not soft-delete and once anonymized the user data can't be restored.
func AnonymizeDeletedUser(app core.App) {
	app.OnRecordDeleteRequest("users").Bind(&hook.Handler[*core.RecordRequestEvent]{
		Priority: 999,
		Func: func(e *core.RecordRequestEvent) error {
			if e.HasSuperuserAuth() {
				return e.Next()
			}

			hasGlobalRole, err := userHasAnyGlobalRole(e.App, e.Record.Id)
			if err != nil {
				return e.InternalServerError("Failed to check user's global roles", err)
			}
			if hasGlobalRole {
				return e.BadRequestError("Users with a global role cannot be deleted directly. Revoke their global role first from the Superuser UI.", nil)
			}

			err = anonymizeUser(e.App, e.Record)
			if err != nil {
				return e.InternalServerError("Failed to delete user", err)
			}

			return e.NoContent(http.StatusNoContent)
		},
	})
}

func anonymizeUser(app core.App, user *core.Record) error {
	return app.RunInTransaction(func(txApp core.App) error {
		// delete notifications preference
		ns, _ := txApp.FindFirstRecordByData("notificationSettings", "user", user.Id)
		if ns != nil {
			err := txApp.Delete(ns)
			if err != nil {
				return fmt.Errorf("failed to delete related notificationSettings: %w", err)
			}
		}

		// delete all related external auths
		externalAuths, err := txApp.FindAllExternalAuthsByRecord(user)
		if err != nil {
			return err
		}

		for _, ea := range externalAuths {
			err = txApp.Delete(ea)
			if err != nil {
				return fmt.Errorf("failed to delete externalAuth %s: %w", ea.Id, err)
			}
		}

		oldUsername := user.GetString("username")
		oldEmail := user.GetString("email")

		// anonymize user record
		user.SetRandomPassword()
		user.Set("username", "ghost"+security.RandomStringWithAlphabet(6, "1234567890"))
		user.Set("verified", false)
		user.Set("email", "")
		user.Set("avatar", "")
		user.Set("name", "")
		err = txApp.SaveNoValidate(user)
		if err != nil {
			return err
		}

		// log original user data in case of an accident and a minimal user "restore" is needed
		// (logs are rotated so this data will usually exist for only couple days)
		txApp.Logger().Info(
			"Anonymized user "+oldUsername,
			slog.String("id", user.Id),
			slog.String("username", oldUsername),
			slog.String("email", oldEmail),
		)

		return nil
	})
}
