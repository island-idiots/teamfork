export function pageDiscussionCreateStep1(route) {
    if (
        // no user
        !app.store.user?.id ||
        // no categories for regular user
        (!app.store.hasProjectPermission("manageDiscussions") && !app.store.activeProjectCategories.find((c) => !c.locked))
    ) {
        window.location.replace(app.store.activeProjectDiscussionsURL);
        return;
    }

    return t.div(
        {
            className: "app-body",
        },
        app.components.activeProjectHeader(),
        t.div(
            { className: "page" },
            t.aside(
                { className: "page-sidebar discussion-sidebar" },
                t.nav(
                    { className: "sidebar-menu" },
                    t.div(
                        { className: "menu-content" },
                        t.a(
                            {
                                href: () => app.store.activeProjectDiscussionsURL,
                                className: "menu-item link-prev",
                            },
                            t.i({ className: "ri-arrow-left-line", ariaHidden: true }),
                            t.span({ className: "txt", textContent: "All discussions" }),
                        ),
                    ),
                ),
            ),
            t.div(
                { className: "page-content" },
                t.header(
                    { className: "page-heading flex-nowrap" },
                    t.h5({ className: "title" }, "New discussion - Pick category"),
                ),
                t.div(
                    { className: "list" },
                    () => {
                        const result = [];

                        for (const category of app.store.activeProjectCategories) {
                            if (category.locked && !app.store.hasProjectPermission("manageDiscussions")) {
                                continue;
                            }

                            result.push(
                                t.a(
                                    {
                                        className: "list-item handle next",
                                        href: () => `${app.store.activeProjectNewDiscussionURL}/${encodeURIComponent(category.name)}`,
                                    },
                                    t.div(
                                        { className: "thumb category-icon" },
                                        t.i({ className: () => category.icon || "ri-puzzle-line", ariaHidden: true }),
                                    ),
                                    t.div(
                                        { className: "content" },
                                        t.strong({ className: "txt-lg", textContent: () => category.name }),
                                        () => {
                                            if (category.description?.length) {
                                                return app.components.markdownPreview({
                                                    className: "category-description",
                                                    content: () => category.description,
                                                });
                                            }
                                        },
                                    ),
                                ),
                            );
                        }

                        return result;
                    },
                ),
            ),
        ),
    );
}
