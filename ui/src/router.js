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

// re-dispatch the current route as soon as the user authenticates so that
// the normally guarded route handlers (see below) can load their data
watch(() => !!app.store.user?.id, (isAuthed, wasAuthed) => {
    if (isAuthed && isAuthed != wasAuthed && app.store._ready) {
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
        // no data is fetched (and the login screen is shown instead) while logged out
        if (!app.store.user?.id) {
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
 */
app.routes.project = function (subpath, handler) {
    if (app.store._ready) {
        throw new Error("the router is already initialized");
    }

    if (subpath && !subpath.startsWith("/")) {
        subpath = "/" + subpath;
    }

    routeDefs["/{projectName}" + subpath] = async (route) => {
        // no data is fetched (and the login screen is shown instead) while logged out
        if (!app.store.user?.id) {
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

app.routes.project("", (route) => {
    return pageRepositoryFiles(route);
});

app.routes.project("/discussions", (route) => {
    return pageDiscussions(route);
});

app.routes.project("/discussions/new", (route) => {
    return pageDiscussionCreateStep1(route);
});

app.routes.project("/discussions/new/{category}", (route) => {
    return pageDiscussionCreateStep2(route);
});

app.routes.project("/discussions/{numberId}", (route) => {
    return pageDiscussionView(route);
});

app.routes.project("/{repoName}", (route) => {
    return pageRepositoryFiles(route);
});

app.routes.project("/{repoName}/files/{path...}", (route) => {
    return pageRepositoryFiles(route);
});

app.routes.project("/{repoName}/commits", (route) => {
    return pageCommits(route);
});

app.routes.project("/{repoName}/releases", (route) => {
    return pageReleases(route);
});

app.routes.project("/{repoName}/releases/{tag}", (route) => {
    return pageReleases(route);
});
