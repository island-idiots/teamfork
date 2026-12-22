package hooks

import (
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// AtomFeed registers the application Atom feed routes (currently only for releases).
func AtomFeed(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/meta/{projectName}/{repoName}/releases.atom", func(e *core.RequestEvent) error {
			project, err := e.App.FindFirstRecordByData("projects", "name", e.Request.PathValue("projectName"))
			if err != nil {
				return e.NotFoundError("", fmt.Errorf("failed to fetch project: %w", err))
			}

			repository, err := e.App.FindFirstRecordByFilter("repositories", "name={:name} && project={:project}", dbx.Params{
				"name":    e.Request.PathValue("repoName"),
				"project": project.Id,
			})
			if err != nil {
				return e.NotFoundError("", fmt.Errorf("failed to fetch repository: %w", err))
			}

			filter := "draft=false && channel.repository={:repository}"
			filterParams := dbx.Params{
				"repository": repository.Id,
			}

			var channel *core.Record
			if idOrName := e.Request.URL.Query().Get("channel"); idOrName != "" {
				channel, err = e.App.FindFirstRecordByFilter("channels", "id={:idOrName} || (name={:idOrName} && repository={:repository})", dbx.Params{
					"idOrName":   idOrName,
					"repository": repository.Id,
				})
				if err != nil {
					return e.NotFoundError("", fmt.Errorf("failed to fetch channel: %w", err))
				}

				filter += " && channel={:channel}"
				filterParams["channel"] = channel.Id
			}

			releases, err := e.App.FindRecordsByFilter("releases", filter, "-semver", 5, 0, filterParams)
			if err != nil {
				return e.InternalServerError("Failed to fetch latest releases", err)
			}

			// -------------------------------------------------------

			appURL := strings.TrimRight(e.App.Settings().Meta.AppURL, "/")

			// w3.org recommends the tag format from
			// https://web.archive.org/web/20110915110202/http://diveintomark.org/archives/2004/05/28/howto-atom-id
			plainHost, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(appURL, "http://"), "https://"), ":")
			baseId := fmt.Sprintf("tag:%s,%d:", plainHost, project.GetDateTime("created").Time().Year())

			var projectLogo string
			if filename := project.GetString("logo"); filename != "" {
				projectLogo = fmt.Sprintf(
					"%s/api/files/projects/%s/%s?thumb=100x100",
					appURL,
					project.Id,
					filename,
				)
			}

			combinedName := project.GetString("name") + "/" + repository.GetString("name")

			feedTitle := combinedName + " releases"
			if channel != nil {
				feedTitle += " (" + channel.GetString("name") + ")"
			}

			feed := atomFeed{
				Id:     baseId + "repository_" + repository.Id,
				Title:  feedTitle,
				Icon:   projectLogo,
				Author: &atomAuthor{Name: combinedName + " maintainers"},
				Links: []atomLink{
					{
						Type: "text/xtml",
						Rel:  "alternate",
						Href: appURL + "/" + combinedName + "/releases",
					},
					{
						Type: "application/atom+xml",
						Rel:  "self",
						Href: appURL + e.Request.RequestURI,
					},
				},
			}

			_ = e.App.ExpandRecords(releases, []string{"channel"}, nil)

			for _, release := range releases {
				releaseUpdated := release.GetDateTime("updated").Time().Format(time.RFC3339)
				if releaseUpdated > feed.Updated {
					feed.Updated = releaseUpdated
				}

				entry := atomEntry{
					Id:        feed.Id + "_release_" + release.Id,
					Title:     release.GetString("tag") + " release",
					Published: release.GetDateTime("created").Time().Format(time.RFC3339),
					Updated:   releaseUpdated,
					Content: atomContent{
						Type:    "html",
						Content: `<p>Release notes:</p><pre style="white-space:pre-wrap;overflow-wrap:break-word">` + html.EscapeString(release.GetString("content")) + "</pre>",
					},
					Link: &atomLink{
						Rel:  "alternate",
						Type: "text/html",
						Href: fmt.Sprintf(
							"%s/%s/releases?filter=%s",
							appURL,
							combinedName,
							url.QueryEscape("tag='"+release.GetString("tag")+"'"),
						),
					},
				}

				if rel := release.ExpandedOne("channel"); rel != nil {
					entry.Category = &atomCategory{Term: rel.GetString("name")}
				}

				feed.Entries = append(feed.Entries, entry)
			}

			// in case there were no releases
			if feed.Updated == "" {
				feed.Updated = time.Now().UTC().Format(time.RFC3339)
			}

			return e.XML(http.StatusOK, feed)
		}).Bind(requireMaintainerAuthForPrivateRepoMiddleware(false))

		return se.Next()
	})
}

// Atom Feed skeleton
// https://validator.w3.org/feed/docs/atom.html#sampleFeed
// -------------------------------------------------------------------

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Id      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Icon    string      `xml:"icon,omitempty"`
	Author  *atomAuthor `xml:"author,omitempty"`
	Links   []atomLink  `xml:"link,omitempty"`
	Entries []atomEntry `xml:"entry,omitempty"`
}

type atomAuthor struct {
	Name  string `xml:"name"`
	Email string `xml:"email,omitempty"`
	URI   string `xml:"uri,omitempty"`
}

type atomContent struct {
	Type    string `xml:"type,attr"`
	Content string `xml:",chardata"`
}

type atomCategory struct {
	Term   string `xml:"term,attr"`
	Scheme string `xml:"scheme,omitempty"`
	Label  string `xml:"label,omitempty"`
}

type atomLink struct {
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

type atomEntry struct {
	Id        string        `xml:"id"`
	Title     string        `xml:"title"`
	Published string        `xml:"published"`
	Updated   string        `xml:"updated"`
	Content   atomContent   `xml:"content"`
	Category  *atomCategory `xml:"category,omitempty"`
	Link      *atomLink     `xml:"link,omitempty"`
	Author    *atomAuthor   `xml:"author,omitempty"`
}
