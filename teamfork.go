package teamfork

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"

	"github.com/TrenholmeC/teamfork/hooks"
	_ "github.com/TrenholmeC/teamfork/migrations"
	"github.com/TrenholmeC/teamfork/ui"
)

// New creates a new TeamFork app instace with the default configur (see [pocketbase.New()]).
func New() *pocketbase.PocketBase {
	app := pocketbase.New()

	bindAppHooks(app)

	return app
}

// NewWithConfig creates a new TeamFork app instace with the provided config (see [pocketbase.NewWithConfig()]).
func NewWithConfig(config pocketbase.Config) *pocketbase.PocketBase {
	app := pocketbase.NewWithConfig(config)

	bindAppHooks(app)

	return app
}

const defaultCSP = "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src * data: blob:; media-src *; connect-src 'self'; script-src 'self'; frame-ancestors 'none'"

func bindAppHooks(app core.App) {
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		se.Router.GET("/{path...}", apis.Static(ui.DistDirFS, true)).
			Bind(hooks.GoVanityImportHandler()).
			Bind(apis.Gzip()).
			Bind(&hook.Handler[*core.RequestEvent]{
				Priority: 99,
				Func: func(e *core.RequestEvent) error {
					// cache only the static assets for now
					if e.Response.Header().Get("Cache-Control") == "" {
						if strings.HasPrefix(e.Request.URL.Path, "/@static/") {
							e.Response.Header().Set("Cache-Control", "max-age=604800, stale-while-revalidate=86400")
						} else {
							// force no-store for the index fallback to prevent browser's cache heuristics
							e.Response.Header().Set("Cache-Control", "no-store")
						}
					}

					if e.Response.Header().Get("Content-Security-Policy") == "" {
						e.Response.Header().Set("Content-Security-Policy", defaultCSP)
					}

					return e.Next()
				},
			})

		return se.Next()
	})

	// ---------------------------------------------------------------

	hooks.CreateFirstMaintainer(app)
	hooks.UIExtensions(app)
	hooks.FilterUserFields(app)
	hooks.SingleHomepage(app)
	hooks.ProjectRoles(app)
	hooks.OpenProjects(app)
	hooks.OpenRegistration(app)
	hooks.NormalizeBlobReferences(app)
	hooks.AnonymizeDeletedUser(app)
	hooks.AutoincrementDiscussionId(app)
	hooks.AutoupdateDiscussionLastActivity(app)
	hooks.BansCleanup(app)
	hooks.DefaultAndFallbackChannel(app)
	hooks.DiscussionSameProjectConstraints(app)
	hooks.DiscussionHistory(app)
	hooks.CommentHistory(app)
	hooks.GeneratePublicKeyFingerprint(app)
	hooks.NotificationsCreate(app)
	hooks.NotificationsProcess(app)
	hooks.KeepReleaseAssetsOriginalName(app)
	hooks.ReleaseTagSemver(app)
	hooks.UpdateMentionsOnUsernameChange(app)
	hooks.ValidateReservedProjectNames(app)
	hooks.ValidateReservedRepositoryNames(app)
	hooks.UniqueReleaseTagPerRepo(app)
	hooks.SyncRepositoryOnDisk(app)
	hooks.CreateDefaultNofificationSetting(app)
	hooks.CreateDefaultProjectCategoriesAndLabels(app)
	hooks.ReleaseDownloadRedirect(app)
	hooks.AtomFeed(app)
	hooks.GitOverHTTP(app)
	hooks.GitOverSSH(app)
	hooks.GitWebApis(app)
	hooks.GithubMirrorSync(app)
	hooks.GithubReleaseSync(app)
}
