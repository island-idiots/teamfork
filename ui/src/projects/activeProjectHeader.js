import { discussionCard } from "@/discussions/discussionCard";

window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Returns the page header element for the current active project.
 *
 * @example
 * ```js
 * app.modals.activeProjectHeader()
 * ```
 *
 * @return {Element}
 */
window.app.components.activeProjectHeader = function() {
    if (!app.store.activeProject?.id) {
        console.warn("[activeProjectHeader] activeProject is not loaded")
        return
    }

    return t.header(
        { className: "project-header" },
        t.div(
            { className: "top-bar" },
            t.a(
                {
                    href: "/",
                    className: "header-btn secondary all-projects-btn",
                    ariaDescription: app.attrs.tooltip("All projects", "left"),
                },
                t.i({ className: "ri-gallery-view-2", ariaHidden: true }),
            ),
            t.div(
                { className: "top-bar-content" },
                t.a(
                    {
                        href: () => "/" + encodeURIComponent(app.store.activeProject.name),
                        className: "header-title",
                    },
                    () => {
                        if (!app.store.activeProject.logo) {
                            return;
                        }

                        return t.img({
                            alt: () => app.store.activeProject.title + " logo",
                            src: () => {
                                return app.pb.files.getURL(app.store.activeProject, app.store.activeProject.logo, {
                                    thumb: "100x100",
                                });
                            },
                            onload: () => {
                                // the image doesn't have fixed with so manually
                                // trigger resize to ensure that the menu
                                // and other responsive listeners are notified
                                window.dispatchEvent(new Event("resize"));
                            },
                        });
                    },
                    t.span({ className: "txt", textContent: () => app.store.activeProject.title }),
                ),
                () => {
                    if (!app.store.hasProjectPermission("manageProjectSettings")) {
                        return t.button(
                            {
                                type: "button",
                                className: "header-btn secondary info-btn",
                                ariaLabel: app.attrs.tooltip(() => app.store.activeProject.description, "bottom"),
                            },
                            t.i({ className: "ri-information-2-line", ariaHidden: true }),
                        );
                    }

                    return t.button(
                        {
                            type: "button",
                            className: "header-btn secondary project-settings-btn",
                            ariaLabel: app.attrs.tooltip("Project settings", "right"),
                            onclick: () => {
                                app.modals.openProjectUpsert(app.store.activeProject);
                            },
                        },
                        t.i({ className: "ri-settings-4-line", ariaHidden: true }),
                    );
                },
                () => {
                    // independent of manageProjectSettings since a global
                    // assignProjectManagers-only grant can manage members
                    // without otherwise managing this project's settings
                    if (
                        !app.store.hasProjectPermission("manageMembers")
                        && !app.store.hasGlobalPermission("assignProjectManagers")
                    ) {
                        return;
                    }

                    return t.button(
                        {
                            type: "button",
                            className: "header-btn secondary project-members-btn",
                            ariaLabel: app.attrs.tooltip("Manage members", "right"),
                            onclick: () => {
                                app.modals.openProjectMembers(app.store.activeProject);
                            },
                        },
                        t.i({ className: "ri-group-line", ariaHidden: true }),
                    );
                },
                t.div({ className: "flex-fill" }),
                () => projectMenu(),
                () => window.app.components.authButton(),
            ),
        ),
        () => {
            if (
                !app.store.activeProject.pinnedDiscussions?.length
                || !app.store.activeProject.expand?.pinnedDiscussions?.length
            ) {
                return;
            }

            return app.components.sortable({
                className: "pinned-posts",
                disabled: () => !app.store.hasProjectPermission("manageProjectSettings"),
                data: () => app.store.activeProject.pinnedDiscussions,
                onchange: async function(sortedList, fromIndex, toIndex) {
                    app.store.activeProject.pinnedDiscussions = sortedList;
                    try {
                        await app.pb.collection("projects").update(app.store.activeProject.id, {
                            pinnedDiscussions: sortedList,
                        }, { requestKey: "pinnedReorder" });
                    } catch (err) {
                        if (!err?.isAbort) {
                            console.warn("failed to update pinned discussions order:", err);
                        }
                    }
                },
                dataItem: (pinnedId) => {
                    const discussion = app.store.activeProject.expand?.pinnedDiscussions?.find((d) => d.id == pinnedId);
                    if (!discussion) {
                        return;
                    }

                    const category = app.store.activeProjectCategories.find((c) => c.id == discussion.category);

                    return t.div(
                        { className: "stripe-wrapper" },
                        () => discussionStripe(discussion),
                        () => discussionCard(discussion, true),
                    );
                },
            });
        },
    );
};

function discussionStripe(discussion) {
    return t.label(
        {
            "html-className": "stripe", // minimize flickering
            className: () => `stripe ${app.store.hasProjectPermission("manageDiscussions") ? "handle" : ""}`,
            ariaLabel: app.attrs.tooltip(() => app.store.hasProjectPermission("manageDiscussions") ? "Change color" : null, "bottom"),
            htmlFor: () => "colorInput" + discussion.id,
            style: () => `--stripeColor: ${discussion.pinColor || "#000000"}`,
            onclick: (e) => {
                e.stopPropagation();
            },
        },
        t.input({
            type: "color",
            tabIndex: -1,
            id: () => "colorInput" + discussion.id,
            disabled: () => !app.store.hasProjectPermission("manageDiscussions"),
            value: () => discussion.pinColor,
            oninput: (e) => {
                if (!app.store.hasProjectPermission("manageDiscussions")) {
                    return
                }

                discussion.pinColor = e.target.value;

                clearTimeout(discussion._pinUpdateTimeoutId);
                discussion._pinUpdateTimeoutId = setTimeout(async () => {
                    try {
                        await app.pb.collection("discussions").update(discussion.id, {
                            pinColor: discussion.pinColor,
                        }, { requestKey: "pinColorUpdate" });
                    } catch (err) {
                        if (!err?.isAbort) {
                            console.warn("failed to update pin color:", err);
                        }
                    }

                    delete discussion._pinUpdateTimeoutId;
                }, 200);
            },
        }),
    );
}

function projectMenu() {
    const uniqueId = "projectMenu" + app.utils.randomString();

    const data = store({
        responsive: false,
    });

    function hasMultipleRows(el) {
        // not using el.firstChild and el.lastChild because they target also the comments
        return el?.children?.[0]?.offsetTop != el?.children?.[el?.children?.length - 1]?.offsetTop;
    }

    function refreshMenuStyle(el) {
        // unset eagerly to execute in the batched microtask before requestAnimationFrame
        data.responsive = false;

        requestAnimationFrame(() => {
            if (!el) {
                return;
            }

            // reset
            el.classList.remove("dropdown");
            el.removeAttribute("popover");

            if (hasMultipleRows(el)) {
                data.responsive = true;
                el.classList.add("dropdown");
                el.setAttribute("popover", "auto");
            }
        });
    }

    return t.div(
        { className: "project-menu-wrapper" },
        t.nav(
            {
                id: uniqueId,
                className: "project-menu",
                onmount: (el) => {
                    el._watchers = [
                        watch(() => JSON.stringify(app.store.activeProjectLinks), () => {
                            refreshMenuStyle(el);
                        }),
                    ];

                    el._resizeListener = function() {
                        refreshMenuStyle(el);
                    };
                    window.addEventListener("resize", el._resizeListener);
                },
                onunmount: (el) => {
                    window.removeEventListener("resize", el._resizeListener);
                    el._watchers?.forEach((w) => w.unwatch());
                },
            },
            // code link
            () => {
                if (
                    !app.store.hasProjectPermission("manageRepositories") &&
                    !app.store.activeProjectRepositories.length
                ) {
                    return;
                }

                return t.a(
                    {
                        href: () => app.store.activeProjectCodeURL,
                        className: () => {
                            const classes = [
                                "dropdown-item",
                                "header-btn",
                            ];

                            if (!app.store.activeProjectRepositories.length) {
                                classes.push("secondary");
                            }

                            function isActive() {
                                const normalizedPath = window.location.pathname.endsWith("/") ? window.location.pathname : window.location.pathname + "/";
                                if (!normalizedPath.includes(app.store.activeProjectCodeURL)) {
                                    return false
                                }

                                const excludedSegments = ["discussions", "reviews", "meta"];
                                for (const segment of excludedSegments) {
                                    if (normalizedPath.includes(`${app.store.activeProjectCodeURL}/${segment}/`)) {
                                        return false
                                    }
                                }

                                return true
                            }
                            if (isActive()) {
                                classes.push("active")
                            }

                            return classes.join(" ");
                        },
                    },
                    t.i({ className: "ri-code-s-slash-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Code"),
                );
            },
            // discussions link
            () => {
                if (
                    !app.store.hasProjectPermission("manageDiscussions") &&
                    !app.store.activeProjectCategories.length
                ) {
                    return;
                }

                return t.a(
                    {
                        href: () => app.store.activeProjectDiscussionsURL,
                        className: () => {
                            const classes = [
                                "dropdown-item",
                                "header-btn",
                            ];

                            if (!app.store.activeProjectCategories.length) {
                                classes.push("secondary");
                            }

                            if (app.utils.isActivePath(app.store.activeProjectDiscussionsURL, true)) {
                                classes.push("active");
                            }

                            return classes.join(" ");
                        },
                    },
                    t.i({ className: "ri-question-answer-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Discussions"),
                );
            },
            // header links
            () => {
                const result = [];

                for (const link of app.store.activeProjectLinks) {
                    result.push(
                        t.a(
                            {
                                href: () => link.href,
                                target: (el) => !link.href.startsWith("/") ? "_blank" : undefined,
                                rel: (el) => !link.href.startsWith("/") ? "noopener noreferrer" : undefined,
                                ariaLabel: app.attrs.tooltip(() => {
                                    if (link.compact && !data.responsive) {
                                        return link.title;
                                    }
                                }, "bottom"),
                                className: () => {
                                    const classes = [
                                        "dropdown-item",
                                        "header-btn",
                                    ];

                                    if (app.utils.isActivePath(link.href, true)) {
                                        classes.push("active");
                                    }

                                    return classes.join(" ");
                                },
                            },
                            t.i({ className: () => link.icon || "ri-puzzle-line", ariaHidden: true }),
                            () => {
                                if (data.responsive || !link.compact) {
                                    return t.span({ className: "txt", textContent: link.title });
                                }
                            },
                        ),
                    );
                }

                return result;
            },
        ),
        t.button(
            {
                type: "button",
                className: "header-btn secondary project-menu-toggle",
                title: "Menu",
                "html-popovertarget": uniqueId,
            },
            t.i({ className: "ri-menu-3-line", ariaHidden: true }),
        ),
    );
}
