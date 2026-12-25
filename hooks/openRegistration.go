package hooks

import (
	"net/http"
	"os"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// teamforkOpenRegistration reports whether TEAMFORK_OPEN_REGISTRATION is
// enabled. Disabled (closed) by default - unlike TEAMFORK_OPEN, this guards
// against the behavior PocketBase ships with out of the box (the users
// collection's createRule is open to anyone by default), so an
// unset/unparseable env var means self-registration stays closed rather
// than matching PocketBase's own default.
func teamforkOpenRegistration() bool {
	enabled, _ := strconv.ParseBool(os.Getenv("TEAMFORK_OPEN_REGISTRATION"))
	return enabled
}

// OpenRegistration reconciles the users collection's createRule with the
// current TEAMFORK_OPEN_REGISTRATION setting on every app start: wide open
// (empty rule - anyone, including guests, can self-register) when enabled,
// or locked to superusers only (nil rule) when disabled - the default.
//
// This only gates the self-service registration API
// (POST /api/collections/users/records, i.e. the "Register" button/modal
// and first-time OAuth2 sign-up). It has no effect on:
//   - project membership, which is managed by adding an *existing* account
//     to a project rather than creating a new one (see
//     ui/src/projects/projectMembersModal.js)
//   - account creation from the PocketBase Dashboard, which always
//     bypasses collection rules for the actual superuser regardless of
//     this setting
//
// Also exposes the setting at GET /api/teamfork-open-registration so the
// login screen/modal know whether to show the "Register" link at all (see
// ui/src/auth/loginModal.js) - hiding it is just UX, the createRule above
// is the actual enforcement.
func OpenRegistration(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		collection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		var wantRule *string
		if teamforkOpenRegistration() {
			wantRule = types.Pointer("")
		}

		if !ruleEqual(collection.CreateRule, wantRule) {
			collection.CreateRule = wantRule

			if err := app.Save(collection); err != nil {
				return err
			}
		}

		se.Router.GET("/api/teamfork-open-registration", func(e *core.RequestEvent) error {
			return e.JSON(http.StatusOK, map[string]bool{
				"enabled": teamforkOpenRegistration(),
			})
		})

		return se.Next()
	})
}

// ruleEqual reports whether two nilable collection rule pointers represent
// the same rule (both nil, or both non-nil with equal content).
func ruleEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
