package hooks

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// FilterUserFields hides some user fields that are commonly used
// in OSINT scraping to reduce the risk of abuse.
func FilterUserFields(app core.App) {
	app.OnRecordEnrich("users").BindFunc(func(e *core.RecordEnrichEvent) error {
		if e.RequestInfo.HasSuperuserAuth() {
			return e.Next()
		}

		if e.RequestInfo.Auth != nil {
			// owner
			if e.RequestInfo.Auth.Id == e.Record.Id {
				return e.Next()
			}

			// maintainer
			if e.RequestInfo.Auth.GetBool("maintainer") {
				return e.Next()
			}
		}

		// can't be hidden as it is needed in expand and searches
		// e.Record.Hide("username")
		e.Record.Hide("verified")
		e.Record.Hide("created")
		e.Record.Hide("updated")

		return e.Next()
	})
}
