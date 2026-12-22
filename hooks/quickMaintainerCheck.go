package hooks

import (
	"errors"
	"net/http"
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

// QuickMaintainerCheck prematurely short-circuit some expensive routes to minimize unnecesery access checks
// (acts also as another level of protection in case users decide to modify the default rules)
func QuickMaintainerCheck(app core.App) {
	maintainersOnly := map[string][]string{
		// method -> collection names
		http.MethodPost:   {"releases"},
		http.MethodPatch:  {"releases"},
		http.MethodDelete: {"releases"},
	}

	app.OnServe().Bind(&hook.Handler[*core.ServeEvent]{
		Func: func(se *core.ServeEvent) error {
			se.Router.BindFunc(func(e *core.RequestEvent) error {
				if e.HasSuperuserAuth() {
					return e.Next()
				}

				toCheck, ok := maintainersOnly[e.Request.Method]
				if !ok || e.Request.PathValue("collection") == "" {
					return e.Next()
				}

				collection, _ := e.App.FindCachedCollectionByNameOrId(e.Request.PathValue("collection"))
				if collection == nil || !slices.Contains(toCheck, collection.Name) {
					return e.Next()
				}

				if e.Auth == nil {
					return e.NotFoundError("", errors.New("[quickMaintainerCheck] no auth"))
				}

				if !e.Auth.GetBool("maintainer") {
					return e.NotFoundError("", errors.New("[quickMaintainerCheck] not a maintainer"))
				}

				return e.Next()
			})

			return se.Next()
		},
	})
}
