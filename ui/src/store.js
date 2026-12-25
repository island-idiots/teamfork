import { getTokenPayload } from "pocketbase";

const notifyChannel = new BroadcastChannel("teamforkTabsSync");

const SETTINGS_STORAGE_KEY = "teamforkSettings";
const COLOR_SCHEME_STORAGE_KEY = "teamforkColorScheme";
const FILE_TOKEN_STORAGE_KEY = "teamforkLastFileToken";

window.app = window.app || {};
window.app.store = store({
    // flag used to track when the internal bootstrap process is done
    _ready: false,

    // whether this instance has TEAMFORK_OPEN enabled (GET /api/teamfork-open,
    // loaded once at boot - see main.js) - lets a logged-out visitor browse
    // the project list, discussions, and other plain-membership-gated
    // content with baseline Member-equivalent visibility on every project
    teamforkOpen: false,

    // whether TEAMFORK_OPEN_REPOS is additionally enabled - lets a
    // logged-out visitor read repository content (code, non-draft
    // releases) too, which plain TEAMFORK_OPEN alone doesn't grant (Member
    // itself doesn't hold readRepositories either)
    teamforkOpenRepos: false,

    // whether this instance has TEAMFORK_OPEN_REGISTRATION enabled (GET
    // /api/teamfork-open-registration, loaded once at boot - see main.js) -
    // unlike teamforkOpen/teamforkOpenRepos, this is closed by default:
    // self-service "Register" is hidden unless explicitly opted into
    teamforkOpenRegistration: false,

    // the current authenticated user
    user: null,

    // the signed-in user's own projectRoles rows (both per-project and
    // project-less/global ones), expanded with their role's permissions -
    // see utils.defaultUserExpand
    get userProjectRoles() {
        return app.store.user?.expand?.projectRoles_via_user || [];
    },

    // returns whether the signed-in user holds a project-less/instance-wide
    // role granting `permission` (one of the hooks.Perm* names, e.g.
    // "manageProjects", "assignProjectManagers", "grantGlobalRoles")
    hasGlobalPermission(permission) {
        return app.store.userProjectRoles.some((pr) => {
            return !pr.project && pr.expand?.role?.[permission];
        });
    },

    // returns whether the signed-in user holds any role at all on the
    // specified project (defaults to the active project) - i.e. counts as
    // a plain member and can see membership-gated content
    isProjectMember(projectId) {
        projectId = projectId || app.store.activeProject?.id;
        if (!projectId) {
            return false;
        }

        return app.store.activeProjectRoles(projectId).length > 0;
    },

    // returns whether the signed-in user holds a role on the specified
    // project (defaults to the active project) granting `permission`
    hasProjectPermission(permission, projectId) {
        projectId = projectId || app.store.activeProject?.id;
        if (!projectId) {
            return false;
        }

        return app.store.activeProjectRoles(projectId).some((pr) => {
            return pr.expand?.role?.[permission];
        });
    },

    // returns the signed-in user's own projectRoles rows for the specified
    // project (defaults to the active project), preferring the roster
    // already expanded onto activeProject (see utils.defaultProjectExpand)
    // since it's kept fresh via realtime, falling back to the user's own
    // expanded projectRoles otherwise (e.g. before activeProject is loaded)
    activeProjectRoles(projectId) {
        projectId = projectId || app.store.activeProject?.id;
        if (!projectId) {
            return [];
        }

        const myId = app.store.user?.id;
        if (!myId) {
            return [];
        }

        if (projectId == app.store.activeProject?.id) {
            const roster = app.store.activeProject?.expand?.projectRoles_via_project;
            if (roster) {
                return roster.filter((pr) => pr.user == myId);
            }
        }

        return app.store.userProjectRoles.filter((pr) => pr.project == projectId);
    },

    // returns the store user in case it is the same as the provided one
    // (this is to ensure that reactive updates to the store user instance will be reflected everywhere else)
    userIf(anotherUser) {
        if (anotherUser && app.store.user && anotherUser.id == app.store.user.id) {
            return app.store.user;
        }
        return anotherUser;
    },

    // api response errors
    errors: null,

    // meta data of the last mfa attempt
    mfa: {
        id: "",
        method: "",
    },

    // autoincremental counter that could be used as part of relative date reactive statements to force reload
    // (usually updated once per minute)
    tick: 0,

    page: t.div({ className: "page" }, () => {
        if (!app.store._ready) {
            return t.span({ className: "loader lg m-auto", title: "Loading plugins..." });
        }
    }),

    title: "",
    suffixTitle: "",
    favicon: "/@static/images/teamfork_favicon.png",
    faviconNotification: "/@static/images/teamfork_favicon_notification.png",

    _mediaColorScheme: "",
    userColorScheme: window.localStorage.getItem(COLOR_SCHEME_STORAGE_KEY) || "",
    get activeColorScheme() {
        return app.store.userColorScheme || "light";

        // don't fallback to the system color scheme for now
        // return app.store.userColorScheme || app.store._mediaColorScheme || "light";
    },

    creditLinks: [
        // see appFooter.js
        // {
        //   icon: "",
        //   tooltip: "",
        //   href: "",
        //   label: "",
        //   isActive: null, // (el, href) => {}
        // }
        {
            href: import.meta.env.TEAMFORK_RELEASES,
            label: `TeamFork ${import.meta.env.TEAMFORK_VERSION}`,
        },
    ],

    isLoadingFileToken: false,
    fileToken: window.localStorage.getItem(FILE_TOKEN_STORAGE_KEY) || "",
    async loadFileToken() {
        if (!app.store.user?.id) {
            window.localStorage.removeItem(FILE_TOKEN_STORAGE_KEY);
            return
        }

        app.store.isLoadingFileToken = true;

        try {
            app.store.fileToken = await app.pb.files.getToken();

            window.localStorage.setItem(FILE_TOKEN_STORAGE_KEY, app.store.fileToken);

            app.store.isLoadingFileToken = false;
        } catch (err) {
            if (!err.isAbort) {
                console.warn("failed to load file token:", err);
                app.store.isLoadingFileToken = false;
            }
        }
    },

    // notifications
    isLoadingNotifications: false,
    discussionNotifications: [],
    commentNotifications: [],
    releaseNotifications: [],
    get totalNotifications() {
        return (
            app.store.discussionNotifications.length
            + app.store.commentNotifications.length
            + app.store.releaseNotifications.length
        );
    },
    async loadNotifications() {
        if (!app.store.user?.id) {
            console.warn("[loadNotifications] not authenticated");
            return;
        }

        app.store.isLoadingNotifications = true;

        try {
            const filter = "read=false";

            const [
                discussionNotifications,
                commentNotifications,
                releaseNotifications,
            ] = await Promise.all([
                app.pb.collection("discussionNotifications").getFullList({
                    requestKey: "loadNotifications:discussions",
                    filter: filter,
                    expand: app.utils.defaultDiscussionNotificationsExpand,
                }),
                app.pb.collection("commentNotifications").getFullList({
                    requestKey: "loadNotifications:comments",
                    filter: filter,
                    expand: app.utils.defaultCommentNotificationsExpand,
                }),
                app.pb.collection("releaseNotifications").getFullList({
                    requestKey: "loadNotifications:releases",
                    filter: filter,
                    expand: app.utils.defaultReleaseNotificationsExpand,
                }),
            ]);

            app.store.discussionNotifications = discussionNotifications;
            app.store.commentNotifications = commentNotifications;
            app.store.releaseNotifications = releaseNotifications;

            app.store.isLoadingNotifications = false;
        } catch (err) {
            if (!err?.isAbort) {
                console.warn("[loadNotifications] error:", err);
                app.store.isLoadingNotifications = false;
            }
        }
    },

    // active project
    activeProject: {},
    isLoadingActiveProject: false,
    async loadActiveProject(projectName, silently = false) {
        if (!silently) {
            app.store.isLoadingActiveProject = true;
        }

        try {
            const project = await app.pb.collection("projects").getFirstListItem(
                app.pb.filter("name={:name}", { name: projectName }),
                {
                    requestKey: "loadActiveProject",
                    expand: app.utils.defaultProjectExpand,
                },
            );

            // merge if the same to avoid triggering unnecessery change events
            if (project.id == app.store.activeProject?.id) {
                Object.assign(app.store.activeProject, project);
            } else {
                app.store.activeProject = project;
            }

            app.store.isLoadingActiveProject = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err, !silently);
                app.store.activeProject = {};
                app.store.isLoadingActiveProject = false;
            }
        }
    },
    get activeProjectLinks() {
        return app.store.activeProject?.expand?.links_via_project?.sort((a, b) => {
            return a.order - b.order;
        }) || [];
    },
    get activeProjectCategories() {
        return app.store.activeProject?.expand?.categories_via_project?.sort((a, b) => {
            return a.order - b.order;
        }) || [];
    },
    get activeProjectLabels() {
        return app.store.activeProject?.expand?.labels_via_project?.sort((a, b) => {
            return a.order - b.order;
        }) || [];
    },
    get activeProjectRepositories() {
        return app.store.activeProject?.expand?.repositories_via_project?.sort((a, b) => {
            return a.order - b.order;
        }) || [];
    },

    // common addresses
    get sshCloneBaseURL() {
        // for now use fixed port to avoid unnecessery server requests
        return `ssh://${window.location.hostname}:8022`;
    },
    get httpCloneBaseURL() {
        let base = window.location.origin;
        if (base.endsWith("/")) {
            base = base.substring(0, base.length - 1);
        }
        return base + "/git";
    },
    get activeProjectCodeURL() {
        if (!app.store.activeProject?.name) {
            return "";
        }
        return `/${encodeURIComponent(app.store.activeProject.name)}`;
    },
    get activeProjectDiscussionsURL() {
        if (!app.store.activeProject?.name) {
            return "";
        }
        return `/${encodeURIComponent(app.store.activeProject.name)}/discussions`;
    },
    get activeProjectNewDiscussionURL() {
        if (!app.store.activeProject?.name) {
            return "";
        }
        return `/${encodeURIComponent(app.store.activeProject.name)}/discussions/new`;
    },
});

// reset title and errors on route change
window.navigation?.addEventListener("navigate", () => {
    app.store.errors = null;

    // don't auto reset the title to avoid races with page setters
    // app.store.title = "";
});

// append the app settings name to document.title.
watch(() => {
    const parts = app.utils.toArray(app.store.title);

    // append the project title only if we are in a project's sub route
    if (
        app.store.activeProject?.title &&
        window.location.pathname.startsWith(`/${encodeURIComponent(app.store.activeProject.name)}`)
    ) {
        parts.push(app.store.activeProject?.title);
    }

    if (app.store.suffixTitle) {
        parts.push(app.store.suffixTitle);
    }

    document.title = parts.join(" | ");
});

// sync <meta="theme-color"> with the project accent color
let metaThemeColor;
watch(() => app.store.page && app.store.activeProject?.accentColor, (newColor) => {
    if (!metaThemeColor) {
        metaThemeColor = t.meta({ name: "theme-color" });
        document.head.appendChild(metaThemeColor);
    }

    const isProjectPage = window.location.pathname.startsWith("/" + encodeURIComponent(app.store.activeProject?.name));

    if (isProjectPage && newColor) {
        metaThemeColor?.setAttribute("content", newColor);
        document.documentElement.style.setProperty("--accentColor", newColor);
        document.documentElement.dataset.accent = app.utils.isDark(newColor) ? "dark" : "light";
    } else {
        metaThemeColor?.removeAttribute("content");
        document.documentElement.style.removeProperty("--accentColor");
        delete document.documentElement.dataset.accent;
    }
});

// sync favicon
let linkFavicon;
watch(() => {
    linkFavicon = linkFavicon || document.head.querySelector("#teamfork-favicon");
    if (!linkFavicon) {
        console.warn("missing favicon link element")
        return
    }

    let favicon;
    if (app.store.totalNotifications > 0 && app.store.faviconNotification) {
        favicon = app.store.faviconNotification;
    } else {
        favicon = app.store.favicon;
    }

    linkFavicon.href = favicon || "";
});

// sync color scheme
const colorSchemeMedia = window.matchMedia("(prefers-color-scheme: dark)");
app.store._mediaColorScheme = colorSchemeMedia.matches ? "dark" : "light";
colorSchemeMedia.addEventListener("change", ({ matches }) => {
    app.store._mediaColorScheme = matches ? "dark" : "light";
});
watch(() => app.store.userColorScheme, (colorScheme) => {
    if (!colorScheme) {
        window.localStorage.removeItem(COLOR_SCHEME_STORAGE_KEY);
    } else {
        window.localStorage.setItem(COLOR_SCHEME_STORAGE_KEY, colorScheme);
    }

    notifyChannel?.postMessage({ colorScheme });
});

// temporary disable animations on color scheme change to minimize flickering
let tempNoAnimationTimeoutId;
watch(() => app.store.activeColorScheme, (colorScheme) => {
    clearTimeout(tempNoAnimationTimeoutId);
    document.documentElement.style.setProperty("--animationSpeed", "0");

    document.documentElement.setAttribute("data-color-scheme", colorScheme);

    // restore animation
    tempNoAnimationTimeoutId = setTimeout(() => {
        document.documentElement.style.removeProperty("--animationSpeed");
    }, 200);
});

// reload current active project on auth change
// (project/repository visibility and permissions depend on the signed-in user's roles)
watch(() => app.store.user?.id, (newUserId, oldUserId) => {
    if (
        newUserId != oldUserId &&
        !app.store.isLoadingActiveProject &&
        app.store.activeProject?.name
    ) {
        app.store.loadActiveProject(app.store.activeProject.name, true)
    }
});

// Errors handler
// -------------------------------------------------------------------

function removeErrorState(input, container) {
    if (input.__errListener) {
        input.removeEventListener("input", input.__errListener);
        input.removeEventListener("change", input.__errListener);
        input.__errListener = null;
    }

    if (input.setCustomValidity) {
        input.setCustomValidity("");
        if (input._oldTitle) {
            input.setAttribute("title", input._oldTitle);
        } else {
            input.removeAttribute("title");
        }
    }

    input.removeAttribute("data-error");

    const helpElem = container.nextSibling;
    if (
        helpElem
        && helpElem.classList?.contains("generated-error")
        // remove only the error help text related to the input
        && helpElem.getAttribute("data-input-name") == input.getAttribute("name")
    ) {
        helpElem.remove();
    }

    // no other error inputs
    if (!container.querySelector("[data-error]")) {
        container.classList.remove("error");
    }
}

watch(
    () => JSON.stringify(app.store.errors) && app.store.errors,
    (errs) => {
        // search for input or other elements with "name" attribute
        const inputs = document.querySelectorAll(`[name]`);

        for (let input of inputs) {
            if (input.classList.contains("no-error")) {
                continue;
            }

            // find the top-most wrapper field element
            const container = input.closest(".fields") || input.closest(".field") || input.closest(".plain-field");
            if (!container) {
                continue;
            }

            const name = input.getAttribute("name");

            removeErrorState(input, container);

            const errData = app.utils.getByPath(errs, name);
            let errMsg = errData?.message || "";

            // merge one level nested errors into a single message
            if (!errMsg && !app.utils.isEmpty(errData)) {
                const combinedErrs = [];
                for (let key in errData) {
                    if (errData[key]?.message) {
                        combinedErrs.push(`${key}: ${errData[key]?.message}`);
                    }
                }
                errMsg = combinedErrs.join("\n");
            }

            if (!errMsg) {
                continue;
            }

            container.classList.add("error");

            input.__errListener = function () {
                removeErrorState(input, container);
                app.utils.deleteByPath(app.store.errors, name);
            };
            input.addEventListener("input", input.__errListener);
            input.addEventListener("change", input.__errListener);
            input.setAttribute("data-error", true);

            if (input.classList.contains("inline-error")) {
                if (input.setCustomValidity && input.reportValidity) {
                    input.setCustomValidity(errMsg);
                    input.reportValidity();
                }

                input._oldTitle = input.title;
                input.title = errMsg;
            } else {
                container.after(
                    t.div({
                        "html-data-input-name": name,
                        "className": "field-help error generated-error",
                        "textContent": errMsg,
                    }),
                );
            }
        }
    },
);

// Tabs sync
notifyChannel.onmessage = (e) => {
    if (e.data?.colorScheme) {
        app.store.userColorScheme = e.data.colorScheme;
    }
};

// ticker increment
setInterval(() => {
    app.store.tick++;
}, 60000);

// realtime sync
const readyWatcher = watch(() => app.store._ready, (ready) => {
    if (!ready) {
        return;
    }
    readyWatcher?.unwatch();

    app.pb.collection("projects").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:projects", { detail: e }));

        if (!app.store.activeProject?.id || app.store.activeProject.id != e.record.id) {
            return;
        }

        if (e.action == "delete") {
            app.store.activeProject = {};
            if (window.location.pathname != "/") {
                navigation.navigate("/");
            }
            return;
        }

        Object.assign(app.store.activeProject, e.record);
    }, { expand: app.utils.defaultProjectExpand });

    // always listen to ensure that the pinned discussions are up-to-date
    app.pb.collection("discussions").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:discussions", { detail: e }));

        if (e.action != "delete") {
            const pinned = app.store.activeProject?.expand?.pinnedDiscussions?.find((d) => d.id == e.record.id);
            if (pinned) {
                Object.assign(pinned, e.record);
            }
        }
    }, { expand: app.utils.defaultDiscussionExpand });

    // always listen to allow refreshing the latest releases label
    app.pb.collection("releases").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:releases", { detail: e }));
    }, { expand: app.utils.defaultReleaseExpand });

    // always listen so repository content changes (e.g. a GitHub mirror
    // sync completing) can refresh what's currently on screen without
    // requiring a manual reload
    app.pb.collection("repositories").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:repositories", { detail: e }));

        const list = app.store.activeProject?.expand?.repositories_via_project;
        if (!list?.length) {
            return;
        }

        if (e.action == "delete") {
            app.utils.removeByKey(list, "id", e.record.id);
            return;
        }

        const match = list.find((r) => r.id == e.record.id);
        if (match) {
            Object.assign(match, e.record);
        } else if (e.record.project == app.store.activeProject.id) {
            list.push(e.record);
        }
    });

    // notifications
    // ---
    function updateStoreNotifications(storeArr, e) {
        if (e.action == "delete" || e.record.read) {
            app.utils.removeByKey(storeArr, "id", e.record.id);
        } else {
            app.utils.pushOrReplaceObject(storeArr, e.record);
        }
    }

    app.pb.collection("discussionNotifications").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:discussionNotifications", { detail: e }));
        updateStoreNotifications(app.store.discussionNotifications, e);
    }, { expand: app.utils.defaultDiscussionNotificationsExpand });

    app.pb.collection("commentNotifications").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:commentNotifications", { detail: e }));
        updateStoreNotifications(app.store.commentNotifications, e);
    }, { expand: app.utils.defaultCommentNotificationsExpand });

    app.pb.collection("releaseNotifications").subscribe("*", (e) => {
        document.dispatchEvent(new CustomEvent("realtime:releaseNotifications", { detail: e }));
        updateStoreNotifications(app.store.releaseNotifications, e);
    }, { expand: app.utils.defaultReleaseNotificationsExpand });
});

// (re)load notification on user sign in
watch(() => app.store.user?.id, (newId, oldId) => {
    if (!newId || oldId == newId) {
        return;
    }

    app.store.loadNotifications();
});

// file token watchers
// -------------------------------------------------------------------

let fileTokenReloadTimeoutId;

// auto reload file token <= 3s before expiration
watch(() => app.store.fileToken, (fileToken) => {
    clearTimeout(fileTokenReloadTimeoutId);

    if (!fileToken) {
        // this for just in case the store fileToken prop is directly modified
        if (!app.store.isLoadingFileToken && app.store.user?.id) {
            app.store.loadFileToken();
        }
        return;
    }

    const payload = getTokenPayload(fileToken);
    if (payload?.exp) {
        const remaining = (payload.exp * 1000) - Date.now()
        fileTokenReloadTimeoutId = setTimeout(() => {
            app.store.loadFileToken();
        }, remaining-3000);
    }
});

// init file token on auth state state change
watch(() => app.store.user?.id, (userId) => {
    if (!userId || app.store.isLoadingFileToken) {
        return;
    }

    clearTimeout(fileTokenReloadTimeoutId);
    app.store.loadFileToken();
});
