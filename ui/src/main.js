import "./css/_main.css";

import "./utils";
import "./utils.highlight";
import "./utils.markdown";
import "./store";
import "./pb";
import "./base/autoAccordionOpenOnError";
import "./base/codeSelectAll";
import "./base/dropdownKeyboardNav";
import "./base/tooltip";
import "./base/confirm";
import "./base/modal";
import "./base/toast";
import "./base/sortable";
import "./base/copyButton";
import "./base/codeBlock";
import "./base/select";
import "./base/slide";
import "./base/iconSelect";
import "./base/colorPicker";
import "./base/codeEditor";
import "./base/markdownEditor";
import "./base/contentWithFilesEditor";
import "./base/markdownPreview";
import "./base/uploadedImagePreview";
import "./base/fileSize";
import "./base/diffPreview";
import "./base/filePreview";
import "./base/filePreviewModal";
import "./base/userAvatar";
import "./base/authButton";
import "./auth/loginModal";
import { pageLogin } from "./auth/pageLogin";
import "./auth/registerModal";
import "./auth/emailChangeModal";
import "./auth/userDeleteModal";
import "./auth/userSettingsModal";
import "./auth/moderationModal";
import "./auth/banUpsertModal";
import "./auth/forgottenPasswordModal";
import "./auth/globalRolesModal";
import "./home/homeSettingsModal";
import "./projects/projectUpsertModal";
import "./projects/projectDeleteModal";
import "./projects/activeProjectHeader";
import "./projects/memberRoleUpsertModal";
import "./projects/projectMembersModal";
import "./discussions/commentForm";
import "./discussions/discussionForm";
import "./discussions/discussionsManageModal";
import "./repositories/commits/commitDiffModal";
import "./repositories/releases/releaseUpsertModal";
import "./repositories/releases/latestReleaseLabel";
import "./repositories/repositoriesManageModal";
import "./repositories/githubImportModal";
import "./repositories/githubMirrorModal";
import { appFooter } from "./base/appFooter";
import { initRouter } from "./router";

// tag proxy wrapper to register the global pbEvent mount:/unmount: events
// (events are intentionally not propagated to minimize performance issues)
const originalT = t;
t = new Proxy(
    {},
    {
        get(_, prop) {
            return function() {
                const config = arguments?.[0];
                if (config && config.pbEvent) {
                    const originalOnmount = config.onmount;
                    config.onmount = (el) => {
                        originalOnmount?.(el);
                        el.dataset.pb = config.pbEvent;
                        document.dispatchEvent(new CustomEvent("mount:" + config.pbEvent, { detail: el }));
                    };

                    const originalOnunmount = config.onunmount;
                    config.onunmount = (el) => {
                        document.dispatchEvent(new CustomEvent("unmount:" + config.pbEvent, { detail: el }));
                        originalOnunmount?.(el);
                    };
                }
                return originalT[prop](...arguments);
            };
        },
    },
);

document.body.prepend(t.main(
    { className: "app" },
    // @todo remove after some time
    () => {
        if (!window.navigation || !RegExp.escape) {
            return t.div(null, "This web app relies on modern browser features to work correctly. Please update your browser!")
        }
    },
    (el) => {
        // app.store.page === null means "nothing to show yet": either a
        // route handler explicitly gated itself out because this visitor
        // isn't allowed through (see router.js - not a blanket "logged
        // out" check, since a guest IS let through to specific routes when
        // TEAMFORK_OPEN is enabled), or an auth transition (login/logout)
        // just reset it synchronously and the async re-dispatch hasn't
        // repopulated it yet (see pb.js's authStore.onChange). Which of
        // those it is depends on whether a user is currently signed in:
        // show the login wall if not, or a loader (never blank, and never
        // the *previous* identity's stale page) if so, while that
        // re-dispatch is in flight. Before any route has run at all, page
        // is still its default (non-null) loading placeholder, so this
        // branch doesn't apply yet and simply falls through to that.
        if (app.store.page === null) {
            if (!app.store.user?.id) {
                return pageLogin();
            }

            return t.div({ className: "txt-center" }, t.span({ className: "loader lg" }));
        }

        if (typeof app.store.page == "function") {
            app.store.page(el);
        }

        return app.store.page;
    },
    t.button(
        {
            type: "button",
            className: "scroll-to-top-btn",
            title: "Scroll to top",
            onclick: (e) => {
                e.target.closest(".app")?.scrollTo({
                    top: 0,
                    behavior: "smooth",
                });
            },
        },
        t.i({ className: "ri-arrow-up-line", ariaHidden: true }),
    ),
    appFooter(),
));

watch(
    () => app.store._ready,
    (isReady) => {
        if (isReady) {
            initRouter();
        }
    },
);

// app.store._ready gates the first router run (see the watcher above) and
// whether the login page flashes before we know it - wait for both the
// extensions script and the TEAMFORK_OPEN check so neither can race ahead
// of the other.
let extensionsLoaded = false;
let teamforkOpenLoaded = false;
let teamforkOpenRegistrationLoaded = false;
function maybeReady() {
    if (extensionsLoaded && teamforkOpenLoaded && teamforkOpenRegistrationLoaded) {
        app.store._ready = true;
    }
}

// load extensions
document.body.appendChild(t.script({
    type: "module", // allow top-level await
    src: app.pb.buildURL("/@extensions/extensions.js"),
    onload: () => {
        extensionsLoaded = true;
        maybeReady();
    },
    onerror: (err) => {
        console.warn("Failed to load extensions:", err);
        extensionsLoaded = true;
        maybeReady();
    },
}));

// check whether this instance allows guest project browsing (see
// hooks/openProjects.go) - a plain unauthenticated GET, safe to run before
// any auth state is known
app.pb.send("/api/teamfork-open", { method: "GET" })
    .then((res) => {
        app.store.teamforkOpen = !!res?.enabled;
        app.store.teamforkOpenRepos = !!res?.reposEnabled;
    })
    .catch((err) => {
        console.warn("Failed to load TEAMFORK_OPEN status:", err);
    })
    .finally(() => {
        teamforkOpenLoaded = true;
        maybeReady();
    });

// check whether this instance allows self-service registration (see
// hooks/openRegistration.go) - a plain unauthenticated GET, safe to run
// before any auth state is known
app.pb.send("/api/teamfork-open-registration", { method: "GET" })
    .then((res) => {
        app.store.teamforkOpenRegistration = !!res?.enabled;
    })
    .catch((err) => {
        console.warn("Failed to load TEAMFORK_OPEN_REGISTRATION status:", err);
    })
    .finally(() => {
        teamforkOpenRegistrationLoaded = true;
        maybeReady();
    });
