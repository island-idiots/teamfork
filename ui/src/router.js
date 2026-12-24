import { pageDiscussionCreateStep1 } from "@/discussions/pageDiscussionCreateStep1";
import { pageDiscussionCreateStep2 } from "@/discussions/pageDiscussionCreateStep2";
import { pageDiscussions } from "@/discussions/pageDiscussions";
import { pageDiscussionView } from "@/discussions/pageDiscussionView";
import { pageHome } from "@/home/pageHome";
import { pageRepositoryFiles } from "@/repositories/pageRepositoryFiles";
import { pageReleases } from "@/repositories/releases/pageReleases";
import { pageCommits } from "@/repositories/commits/pageCommits";

window.app = window.app || {};
window.app.routes = window.app.routes || {};

const routeDefs = {};

let destroyRouter;
export function initRouter() {
    if (destroyRouter) {
        destroyRouter();
    }

    destroyRouter = router(routeDefs, {
        pretty: true,
        fallbackPath: "/",
    });
}

// re-dispatch the current route on every auth transition - login, so the
// normally guarded route handlers can load their data, and logout too, so
// a route that's still accessible to a guest (TEAMFORK_OPEN) correctly
// recovers its guest-visible content rather than getting stuck on the
// login wall that pb.js's synchronous app.store.page reset shows in the
// meantime (see main.js)
watch(() => !!app.store.user?.id, (isAuthed, wasAuthed) => {
    if (isAuthed != wasAuthed && app.store._ready) {
        initRouter();
    }
});

/**
 * Registers a new route with a blank layout.
 * This route layout doesn't perform any access check.
 *
 * Example:
 *
 * ```js
 * // registers "/example" route
 * app.routes.blank("/example", (route) => {
 *     return t.div(
 *          { className: "app-body" },
 *          t.div({ className: "page" }, "Your content..."),
 *     )
 * })
 * ```
 *
 * @param {string} path
 * @param {RouteHandler} handler
 */
app.routes.blank = function (path, handler) {
    if (app.store._ready) {
        throw new Error("the router is already initialized");
    }

    routeDefs[path] = async (route) => {
        // no data is fetched (and the login screen is shown instead) while
        // logged out, unless this instance allows guest browsing (see
        // hooks/openProjects.go) - note this only applies to blank routes
        // (currently just "/", the project list); app.routes.project below
        // stays fully gated regardless, since nested project content isn't
        // part of TEAMFORK_OPEN's scope
        if (!app.store.user?.id && !app.store.teamforkOpen) {
            app.store.page = null;
            return;
        }

        app.store.page = await handler(route);
    };
};

/**
 * Registers a new project specific sub route.
 *
 * app.store.activeProject is loaded and can be accessed directly from
 * within the registered route.
 *
 * Example:
 *
 * ```js
 * // registers "/projectName/meta/custom" route
 * app.routes.project("/meta/custom", (route) => {
 *     return t.div(
 *          { className: "app-body" },
 *          app.components.activeProjectHeader(),
 *          t.div({ className: "page" }, () => "A page for " + app.store.activeProject.name),
 *     )
 * })
 * ```
 *
 * @param {string} subpath
 * @param {RouteHandler} handler
 * @param {Object} [opts]
 * @param {function(): boolean} [opts.guestAllowed] returns whether a
 *   logged-out visitor should be let through to this specific route's
 *   handler at all (e.g. () => app.store.teamforkOpen) - omit for routes
 *   that should always require an account (e.g. anything that creates/
 *   edits something). This only controls whether the route *runs*; actual
 *   data visibility (e.g. repo content needing teamforkOpenRepos too) is
 *   still enforced server-side regardless - letting a route run doesn't by
 *   itself expose anything the backend wouldn't already return to a guest.
 */
app.routes.project = function (subpath, handler, opts = {}) {
    if (app.store._ready) {
        throw new Error("the router is already initialized");
    }

    if (subpath && !subpath.startsWith("/")) {
        subpath = "/" + subpath;
    }

    routeDefs["/{projectName}" + subpath] = async (route) => {
        // no data is fetched (and the login screen is shown instead) while
        // logged out, unless this specific route opted into guest access
        // and this instance allows it (see hooks/openProjects.go)
        if (!app.store.user?.id && !opts.guestAllowed?.()) {
            app.store.page = null;
            return;
        }

        if (app.store.activeProject?.name != route.params.projectName) {
            app.store.page = t.div({ className: "txt-center" }, t.span({ className: "loader lg" }));

            await app.store.loadActiveProject(route.params.projectName, true);

            if (!app.store.activeProject?.id) {
                app.toasts.error("Missing or invalid project " + route.params.projectName);
                navigation.navigate("/");
                return;
            }
        }

        // update url path on project rename
        const watcher = watch(() => app.store.activeProject?.name, (newVal, oldVal) => {
            if (oldVal && newVal != oldVal) {
                watcher.unwatch();

                const updatedPath = route.path.replace(
                    "/" + encodeURIComponent(oldVal),
                    "/" + encodeURIComponent(newVal),
                );
                window.location.replace(updatedPath);
            }
        });

        app.store.page = await handler(route);

        // manually scroll to the top because some project pages has fixed height (aka. initially it is non-zero)
        // and browsers seem to preserve the scroll if the new page height is >= the old one
        document.querySelector(".app")?.scrollTo({
            top: 0,
            behavior: "instant",
        });

        return () => {
            watcher.unwatch();
        };
    };
};

// -------------------------------------------------------------------

app.routes.blank("/", (route) => {
    return pageHome(route);
});

// guestAllowed on teamforkOpen (not teamforkOpenRepos) for the project's
// default landing page - baseRepositoryPage already degrades gracefully
// when there are no visible repos (redirects to discussions, or shows a
// placeholder), the same way it already does for a real logged-in Member
// without readRepositories. The actual repo *content* stays gated by
// teamforkOpenRepos at the data layer regardless (hooks/openProjects.go,
// hooks/gitWebApis.go).
app.routes.project("", (route) => {
    return pageRepositoryFiles(route);
}, { guestAllowed: () => app.store.teamforkOpen });

app.routes.project("/discussions", (route) => {
    return pageDiscussions(route);
}, { guestAllowed: () => app.store.teamforkOpen });

app.routes.project("/discussions/new", (route) => {
    return pageDiscussionCreateStep1(route);
});

app.routes.project("/discussions/new/{category}", (route) => {
    return pageDiscussionCreateStep2(route);
});

app.routes.project("/discussions/{numberId}", (route) => {
    return pageDiscussionView(route);
}, { guestAllowed: () => app.store.teamforkOpen });

// same reasoning as the default "" route above - guestAllowed on
// teamforkOpen, not teamforkOpenRepos; baseRepositoryPage resolves
// activeRepository to {} and degrades gracefully regardless of which
// repo name was requested when none are actually visible to the guest
app.routes.project("/{repoName}", (route) => {
    return pageRepositoryFiles(route);
}, { guestAllowed: () => app.store.teamforkOpen });

app.routes.project("/{repoName}/files/{path...}", (route) => {
    return pageRepositoryFiles(route);
}, { guestAllowed: () => app.store.teamforkOpen });

app.routes.project("/{repoName}/commits", (route) => {
    return pageCommits(route);
}, { guestAllowed: () => app.store.teamforkOpen });

app.routes.project("/{repoName}/releases", (route) => {
    return pageReleases(route);
}, { guestAllowed: () => app.store.teamforkOpen });

app.routes.project("/{repoName}/releases/{tag}", (route) => {
    return pageReleases(route);
}, { guestAllowed: () => app.store.teamforkOpen });
