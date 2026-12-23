package hooks

import (
	"fmt"
	"html/template"
	"regexp"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
)

const goVanityImportHTML = `<!DOCTYPE html>
<html>
<head>
    <meta name="go-import" content="{{.GoModule}} git {{.GitURL}}">
    <meta http-equiv="refresh" content="3; url={{.TrackerURL}}">
</head>
<body>You'll be redirected shortly to <a href="{{.TrackerURL}}">{{.TrackerURL}}</a>.</body>
</html>`

var goVanityImportTemplate = template.Must(template.New("goVanityImport").Parse(goVanityImportHTML))

var versionedModuleRegex = regexp.MustCompile(`v\d+`)

func GoVanityImportHandler() *hook.Handler[*core.RequestEvent] {
	return &hook.Handler[*core.RequestEvent]{
		Priority: -1,
		Func: func(e *core.RequestEvent) error {
			if e.Request.URL.Query().Get("go-get") != "1" {
				return e.Next() // not a go module proxy request
			}

			// expects {path...} to be one of:
			// - projectName/repoName
			// - projectName/repoName/v2
			// - projectName    (when repository has the same name as the project)
			// - projectName/v2 (when repository has the same name as the project)
			path := e.Request.PathValue("path")

			segments := strings.Split(path, "/")
			totalSegments := len(segments)

			if path == "" || totalSegments <= 0 || totalSegments > 3 {
				return e.NotFoundError("", fmt.Errorf("unsupported go-get request path %q", path))
			}

			// validate version segment (if any)
			isVersionedModule := versionedModuleRegex.MatchString(segments[totalSegments-1])
			if !isVersionedModule && totalSegments > 2 {
				return e.NotFoundError("", fmt.Errorf("the 3rd go-get path segment in %q is not in the expected version format", path))
			}

			// subtract the version from the parsed segments
			// (treat single "v..." as valid project/repo name)
			if isVersionedModule && totalSegments > 1 {
				segments = segments[:totalSegments-1]
				totalSegments--
			}

			project, err := e.App.FindFirstRecordByData("projects", "name", segments[0])
			if err != nil {
				return e.NotFoundError("", err)
			}

			var repository *core.Record
			if totalSegments == 1 {
				repository, err = e.App.FindFirstRecordByFilter(
					"repositories",
					"project={:project} && name={:repoName}",
					dbx.Params{"project": project.Id, "repoName": project.GetString("name")},
				)
			} else {
				repository, err = e.App.FindFirstRecordByFilter(
					"repositories",
					"project={:project} && name={:repoName}",
					dbx.Params{"project": project.Id, "repoName": segments[1]},
				)
			}
			if err != nil || repository == nil {
				return e.NotFoundError("", err)
			}

			// repositories.private is gone - visibility is now purely a
			// function of the readRepositories permission (see
			// docs/features/project-roles-rbac.md §5), so this anonymous-
			// friendly go-get endpoint needs the same check every other
			// repository content route enforces.
			if !e.HasSuperuserAuth() {
				if e.Auth == nil {
					return e.NotFoundError("", nil)
				}

				hasAccess, err := userHasProjectPermission(e.App, e.Auth.Id, project.Id, PermReadRepositories)
				if err != nil {
					return e.InternalServerError("Failed to check repository read permission", err)
				}
				if !hasAccess {
					return e.NotFoundError("", nil)
				}
			}

			baseURL := strings.TrimRight(e.App.Settings().Meta.AppURL, "/")
			host := strings.TrimPrefix(strings.TrimPrefix(baseURL, "https://"), "http://")

			tplData := struct {
				GoModule   string
				GitURL     string
				TrackerURL string
			}{
				GoModule:   fmt.Sprintf("%s/%s", host, path),
				GitURL:     fmt.Sprintf("%s/git/%s/%s", baseURL, project.GetString("name"), repository.GetString("name")),
				TrackerURL: fmt.Sprintf("%s/%s/%s", baseURL, project.GetString("name"), repository.GetString("name")),
			}

			e.App.Logger().Debug("Go vanity import request", "tplData", tplData, "remoteIP", e.RemoteIP())

			e.Response.Header().Set("Content-Type", "text/html; charset=utf-8")
			err = goVanityImportTemplate.Execute(e.Response, tplData)
			if err != nil {
				// very unlikely as the template is static
				return e.InternalServerError("", err)
			}

			return nil
		},
	}
}
