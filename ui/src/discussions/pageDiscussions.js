import { discussionsList, statusOptions } from "./discussionsList";

export function pageDiscussions(route) {
    // redirect for non-maintainers if there are no discussion categories
    if (
        !app.store.hasProjectPermission("manageDiscussions")
        && !app.store.activeProjectCategories.length
    ) {
        window.location.replace(app.store.activeProjectCodeURL);
        return;
    }

    const data = store({
        searchParams: {
            category: route.query.category?.[0] || "",
            status:   route.query.status?.[0] || statusOptions[0].value,
            labels:   route.query.labels || [],
            expr:     route.query.expr?.[0] || "",
        },
        get hasCategories() {
            return app.store.activeProjectCategories.length > 0;
        },
    });

    function normalizeSearchParams() {
        if (
            data.searchParams.status &&
            !statusOptions.find((opt) => opt.value == data.searchParams.status)
        ) {
            data.searchParams.status = statusOptions[0].value;
        }

        if (
            data.searchParams.category &&
            !app.store.activeProjectCategories.find((c) => c.name == data.searchParams.category)
        ) {
            data.searchParams.category = "";
        }

        const found = data.searchParams.labels?.filter((param) => {
            return !!app.store.activeProjectLabels.find((l) => l.name == param);
        });
        if (found.length != data.searchParams.labels?.length) {
            data.searchParams.labels = found;
        }
    }

    function changeCategory(category = null) {
        data.searchParams.category = category?.name;
        data.searchParams.status = statusOptions[0].value;
        data.searchParams.labels = [];
        data.searchParams.expr = "";
    }

    function openCategoryInNewTab(category = null) {
        let params = category?.name ? `?category=${encodeURIComponent(category.name)}` : "";
        window.open(`/${encodeURIComponent(app.store.activeProject.name)}/discussions${params}`, "_blank");
    }

    const watchers = [
        watch(() => JSON.stringify(data.searchParams), (newVal, oldVal) => {
            if (typeof oldVal == "undefined" || newVal == oldVal) {
                return;
            }

            app.utils.replaceQueryParams({
                category: data.searchParams?.category || undefined,
                status: data.searchParams?.status || undefined,
                labels: data.searchParams?.labels || undefined,
                expr: data.searchParams?.expr || undefined,
            });
        }),
        watch(() => JSON.stringify(app.store.activeProject), () => {
            normalizeSearchParams();
        }),
        watch(() => data.searchParams?.category, (newVal, oldVal) => {
            if (typeof oldVal != "undefined" && newVal == oldVal) {
                return
            }

            app.store.title = newVal || "All discussions";

            document.querySelector(".app")?.scrollTo({ top: 0 });
        }),
    ];

    return t.div(
        {
            className: "app-body",
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        app.components.activeProjectHeader(),
        t.div(
            { className: "page" },
            () => {
                if (!data.hasCategories) {
                    return t.div(
                        { className: "placeholder-card full-width" },
                        t.figure(
                            { className: "icon" },
                            t.i({ className: "ri-question-answer-line", ariaHidden: true }),
                        ),
                        t.div({ className: "content" }, "The project doesn't have any discussion categories yet."),
                        () => {
                            if (!app.store.hasProjectPermission("manageDiscussions")) {
                                return;
                            }

                            return t.button(
                                {
                                    type: "button",
                                    className: "btn expanded-lg",
                                    onclick: () => {
                                        app.modals.openDiscussionsManage(app.store.activeProject);
                                    },
                                },
                                t.span({ className: "txt" }, "Manage discussions"),
                            );
                        },
                    );
                }

                return [
                    t.aside(
                        {
                            className: "page-sidebar discussions-list-sidebar",
                            onmount: (el) => {
                                // mostly for the responsive view
                                requestAnimationFrame(() => {
                                    if (!el || el.scrollWidth <= el.clientWidth) {
                                        return; // no scroll
                                    }
                                    el?.querySelector(".menu-item.active")?.scrollIntoView(false);
                                });
                            },
                        },
                        t.nav(
                            { className: "sidebar-menu sidebar-menu-categories" },
                            t.div(
                                { className: "menu-content" },
                                t.button(
                                    {
                                        type: "button",
                                        className: () => `menu-item ${!data.searchParams.category ? "active" : ""}`,
                                        onclick: (e) => {
                                            if (e.shiftKey) {
                                                openCategoryInNewTab();
                                            } else {
                                                changeCategory();
                                            }
                                        },
                                        onauxclick: () => openCategoryInNewTab(),
                                    },
                                    t.i({
                                        className: () => `ri-question-answer-${!data.searchParams.category ? "fill" : "line"}`,
                                        ariaHidden: true,
                                    }),
                                    t.span({ className: "txt", textContent: "All discussions" }),
                                ),
                                () => {
                                    return app.store.activeProjectCategories.map((category) => {
                                        return t.button(
                                            {
                                                type: "button",
                                                className: () => `menu-item ${data.searchParams.category == category.name ? "active" : ""}`,
                                                onclick: (e) => {
                                                    if (e.shiftKey) {
                                                        openCategoryInNewTab(category);
                                                    } else {
                                                        changeCategory(category);
                                                    }
                                                },
                                                onauxclick: () => openCategoryInNewTab(category),
                                            },
                                            t.i({
                                                ariaHidden: true,
                                                className: () => {
                                                    const isActive = data.searchParams.category == category.name;
                                                    const icon = category.icon || "ri-puzzle-line";
                                                    return isActive ? icon.replace("-line", "-fill") : icon;
                                                },
                                            }),
                                            t.span({ className: "txt", textContent: () => category.name }),
                                            () => {
                                                if (category.locked) {
                                                    return t.i({
                                                        className: "ri-shield-user-line txt-sm txt-hint",
                                                        ariaLabel: app.attrs.tooltip("Only users who can manage discussions can create", "right"),
                                                    });
                                                }
                                            },
                                        );
                                    });
                                },
                                () => {
                                    if (!app.store.hasProjectPermission("manageDiscussions")) {
                                        return;
                                    }

                                    return t.button(
                                        {
                                            type: "button",
                                            className: "btn sm secondary outline block",
                                            onclick: () => {
                                                app.modals.openDiscussionsManage(app.store.activeProject);
                                            },
                                        },
                                        t.span({ className: "txt" }, "Manage discussions"),
                                    );
                                },
                            ),
                        ),
                    ),

                    // discussions list
                    t.div(
                        { className: "page-content flex-column gap-sm" },
                        () => discussionsList({
                            searchParams: () => data.searchParams,
                            onchange: (newSearchParams) => {
                                data.searchParams = newSearchParams;
                            },
                        }),
                    ),
                ];
            },
        ),
    );
}
