package hooks

import (
	"fmt"
	"net/http"
	"net/url"
	"path"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// ReleaseDownloadRedirect registers an alias route with predictable path
// for downloading release files.
func ReleaseDownloadRedirect(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/meta/{projectName}/{repoName}/download/{releaseTag}/{filename}", func(e *core.RequestEvent) error {
			release, err := e.App.FindFirstRecordByFilter(
				"releases",
				"tag={:releaseTag} && channel.repository.name={:repoName} && channel.repository.project.name={:projectName}",
				dbx.Params{
					"projectName": e.Request.PathValue("projectName"),
					"repoName":    e.Request.PathValue("repoName"),
					"releaseTag":  e.Request.PathValue("releaseTag"),
				},
			)
			if err != nil {
				return e.NotFoundError("Release file is missing or invalid.", err)
			}

			filename := e.Request.PathValue("filename")
			if release.FindFileFieldByFile(filename) == nil {
				return e.NotFoundError(
					"Release file is missing or invalid.",
					fmt.Errorf("the release %q doesn't have file named %q", release.Id, filename),
				)
			}

			url := path.Join(
				"/api/files/",
				release.Collection().Id,
				release.Id,
				url.PathEscape(filename),
			)

			if e.Request.URL.RawQuery != "" {
				url += "?" + e.Request.URL.RawQuery
			}

			return e.Redirect(http.StatusTemporaryRedirect, url)
		})

		return se.Next()
	})
}
