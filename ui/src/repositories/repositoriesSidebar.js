export function repositoriesSidebar(propsArg = {}) {
    const props = store({
        repository: {},
        rev: "",
        // ---
        get revQuery() {
            return props.rev ? `?rev=${encodeURIComponent(props.rev)}` : ""
        },
    })

    const watchers = app.utils.extendStore(props, propsArg)

    return t.aside(
        {
            className: "page-sidebar repositories-sidebar",
            onmount: (el) => {
                // mostly for the responsive view
                requestAnimationFrame(() => {
                    if (
                        !el ||
                        // no scroll
                        el.scrollHeight <= el.clientHeight ||
                        // @todo
                        // enable for now only for the responsive view because Firefox
                        // doesn't support yet the `container` scrollIntoView option
                        window.innerWidth > 800
                    ) {
                        return;
                    }

                    el.querySelector(".menu-item.active")?.scrollIntoView({
                        container: "nearest",
                    });
                });
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch())
            },
        },
        t.nav(
            { className: "sidebar-menu repositories-menu" },
            t.div({ className: "menu-content" }, () => {
                return app.store.activeProjectRepositories.map((repo) => {
                    const isActive = repo.id == props.repository.id;
                    const baseURL = `/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(repo.name)}`;

                    return t.div(
                        { className: "menu-item-group" },
                        t.a(
                            {
                                href: baseURL,
                                className: `menu-item txt-lg ${isActive ? "active" : ""}`,
                            },
                            t.i({ className: `ri-git-repository-${isActive ? "fill" : "line"}`, ariaHidden: true }),
                            t.span({ className: "txt" }, () => repo.name),
                            () => {
                                if (repo.private) {
                                    return t.i({
                                        ariaHidden: true,
                                        className: "ri-git-repository-private-line txt-sm",
                                        ariaLabel: app.attrs.tooltip("Private repository", "right"),
                                    });
                                }
                            },
                        ),
                        () => {
                            if (!isActive) {
                                return;
                            }

                            const links = [
                                {
                                    href: () => baseURL + props.revQuery,
                                    label: "Files",
                                    isActive: (el) => {
                                        return (
                                            app.utils.isActivePath(baseURL, false)
                                            || app.utils.isActivePath(baseURL + "/files", true)
                                            // /files is optional and it is the default route
                                            || app.utils.isActivePath(app.store.activeProjectCodeURL, false)
                                        );
                                    },
                                },
                                {
                                    href: () => `${baseURL}/commits${props.revQuery}`,
                                    label: () => {
                                        return t.div(
                                            { className: "inline-flex gap-5" },
                                            t.span({ className: "txt", textContent: "Commits" }),
                                        );
                                    },
                                    isActive: (el) => {
                                        return app.utils.isActivePath(`${baseURL}/commits`, true);
                                    },
                                },
                                {
                                    href: `${baseURL}/releases`,
                                    label: () => {
                                        return t.div(
                                            { className: "inline-flex gap-5" },
                                            t.span({ className: "txt", textContent: "Releases" }),
                                            () => app.components.latestReleaseLabel({
                                                repository: props.repository,
                                            }),
                                        );
                                    },
                                    isActive: (el, linkHref) => {
                                        return app.utils.isActivePath(linkHref, true);
                                    },
                                },
                            ];

                            return t.nav(
                                { className: "sidebar-menu repositories-sub-menu" },
                                t.div({ className: "menu-content" }, () => {
                                    return links.map((link) => {
                                        return t.a(
                                            {
                                                href: link.href,
                                                className: (el) => {
                                                    return `menu-item ${link.isActive(el, link.href) ? "active" : ""}`;
                                                },
                                            },
                                            t.span({ className: "txt" }, link.label),
                                        );
                                    });
                                }),
                            );
                        },
                    );
                });
            }),
        ),
        () => {
            if (!app.store.hasMaintainerAuth) {
                return;
            }

            return t.div(
                { className: "flex-column gap-5" },
                t.button(
                    {
                        type: "button",
                        className: "btn sm secondary outline block",
                        onclick: () => {
                            app.modals.openRepositoriesManage(app.store.activeProject);
                        },
                    },
                    t.span({ className: "txt" }, "Manage repositories"),
                ),
                t.button(
                    {
                        type: "button",
                        className: "btn sm secondary outline block",
                        onclick: () => {
                            app.modals.openGithubImport(app.store.activeProject);
                        },
                    },
                    t.i({ className: "ri-github-fill", ariaHidden: true }),
                    t.span({ className: "txt" }, "Import from GitHub"),
                ),
            );
        },
    );
}
