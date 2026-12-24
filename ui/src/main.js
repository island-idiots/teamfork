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
        if (!app.store.user?.id) {
            return pageLogin();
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

// load extensions
document.body.appendChild(t.script({
    type: "module", // allow top-level await
    src: app.pb.buildURL("/@extensions/extensions.js"),
    onload: () => {
        app.store._ready = true;
    },
    onerror: (err) => {
        console.warn("Failed to load extensions:", err);
        app.store._ready = true;
    },
}));
