package hooks

import (
	"slices"
	"strings"

	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

var ReservedProjectNames = []string{"_", "api", "git", "meta", "@extensions", "@assets", "@static", "index", "index.html"}

// ValidateReservedProjectNames register extra projects validator to
// prevent assigning reserved project names.
func ValidateReservedProjectNames(app core.App) {
	checkReservedProjectNames := func(e *core.RecordEvent) error {
		name := e.Record.GetString("name")
		if slices.Contains(ReservedProjectNames, name) {
			return validation.Errors{
				"name": validation.NewError("reserved_name", `"{{.name}}" is reserved and can't be used.`).
					SetParams(map[string]any{"name": name}),
			}
		}

		return e.Next()
	}
	app.OnRecordValidate("projects").BindFunc(checkReservedProjectNames)
}

// -------------------------------------------------------------------

var ReservedRepositoryNames = []string{"git", "meta", "discussions", "reviews", "index", "index.html"}

// ValidateReservedRepositoryNames register extra repositories validator
// to prevent assigning reserved repository names.
func ValidateReservedRepositoryNames(app core.App) {
	checkReservedRepositoryNames := func(e *core.RecordEvent) error {
		name := e.Record.GetString("name")
		if slices.Contains(ReservedRepositoryNames, name) {
			return validation.Errors{
				"name": validation.NewError("reserved_name", `"{{.name}}" is reserved and can't be used.`).
					SetParams(map[string]any{"name": name}),
			}
		}

		if strings.HasSuffix(name, ".git") {
			return validation.Errors{
				"name": validation.NewError("reserved_name_suffix", ".git is a reserved suffix and can't be used."),
			}
		}

		return e.Next()
	}
	app.OnRecordValidate("repositories").BindFunc(checkReservedRepositoryNames)
}
