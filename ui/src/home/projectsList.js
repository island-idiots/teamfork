export function projectsList(propsArg = {}) {
    const props = store({
        id: undefined,
        hidden: undefined,
        inert: undefined,
        className: "",
        preferredOrder: [],
        onreorder: (orderedProjectIds) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        isLoading: false,
        isSavingOrder: false,
        projects: [],
        search: "",
        get filteredProjects() {
            if (!data.search?.length) {
                return data.projects;
            }

            const search = normalizeSearchTerm(data.search);

            return data.projects.filter((p) => {
                return normalizeSearchTerm(p.title + p.name).includes(search);
            });
        },
        get canReorderProjects() {
            // reordering writes home.orderedProjects, and home.UpdateRule is
            // now superuser-only (see docs/features/project-roles-rbac.md
            // §8) - no role permission covers it anymore, so this is
            // unreachable for every regular app user until/unless that gets
            // a dedicated UI story.
            return false;
        },
    });

    function normalizeSearchTerm(str) {
        return str?.toLowerCase()?.replaceAll(" ", "") || "";
    }

    loadProjects();

    async function loadProjects() {
        data.isLoading = true;

        try {
            const projects = await app.pb.collection("projects").getFullList({
                sort: "@rowid",
                expand: "projectStats_via_project," + app.utils.defaultProjectExpand,
                requestKey: "loadProjects",
            });

            data.projects = [];

            // add the explicitly ordered projects first
            for (let id of props.preferredOrder) {
                const index = projects.findIndex((p) => p.id == id);
                if (index == -1) {
                    continue;
                }

                data.projects.push(projects[index]);
                projects.splice(index, 1);
            }

            // append the rest
            data.projects = data.projects.concat(projects);

            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isLoading = false;
                app.checkApiError(err);
            }
        }
    }

    async function saveProjectsOrder() {
        data.isSavingOrder = true;

        try {
            const orderedProjectIds = data.projects.map((p) => p.id);

            await app.pb.collection("home").update("1", {
                orderedProjects: orderedProjectIds,
            }, { requestKey: "saveProjectsOrder" });

            props.onreorder?.(orderedProjectIds);

            data.isSavingOrder = false;
        } catch (err) {
            if (!err.isAbort) {
                console.warn("failed to save projects order", err);
                data.isSavingOrder = false;
            }
        }
    }

    function clearSearch() {
        data.search = "";
    }

    return t.div(
        {
            id: () => props.id,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () => `animate-fadeIn projects-list-wrapper ${props.className}`,
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        // searchbar
        t.div(
            { className: "searchbar projects-searchbar" },
            t.div(
                { className: "fields" },
                t.div(
                    { className: "field addon p-l-xs" },
                    t.i({ className: "ri-search-line", ariaHidden: true }),
                ),
                t.div(
                    { className: "field" },
                    t.input({
                        type: "text",
                        className: "p-l-10",
                        placeholder: "Search projects...",
                        value: () => data.search || "",
                        oninput: (e) => data.search = e.target.value,
                    }),
                ),
                t.div(
                    {
                        hidden: () => !data.search?.length,
                        className: "field addon",
                    },
                    t.button({
                        type: "button",
                        className: "btn secondary transparent sm",
                        textContent: "Clear",
                        onclick: () => clearSearch(),
                    }),
                ),
            ),
            () => {
                if (!app.store.hasGlobalPermission("manageProjects")) {
                    return;
                }

                return t.button(
                    {
                        type: "button",
                        className: "btn new-project-btn expanded",
                        onclick: () => {
                            app.modals.openProjectUpsert({}, {
                                onsave: (project, isNew) => {
                                    if (isNew) {
                                        window.navigation.navigate("/" + encodeURIComponent(project.name))
                                    } else {
                                        loadProjects();
                                    }
                                },
                            });
                        },
                    },
                    t.i({ className: "ri-add-line", ariaHidden: true }),
                    t.span({ className: "txt", textContent: "New project" }),
                );
            },
        ),
        // loader
        () => {
            if (!data.isLoading) {
                return;
            }

            const skeletons = [];

            for (let i = 0; i < 6; i++) {
                skeletons.push(
                    t.div(
                        { className: "project-card" },
                        t.figure({ className: "logo" }),
                        t.div(
                            { className: "content" },
                            t.h6({ className: "title" }, t.span({ className: "skeleton-loader" })),
                            t.div({ className: "description" }, t.span({ className: "skeleton-loader" })),
                            t.div({ className: "meta" }, t.span({ className: "skeleton-loader" })),
                        ),
                    ),
                );
            }

            return t.div({ className: "projects-list" }, skeletons);
        },
        // empty placeholder
        () => {
            if (data.isLoading || data.filteredProjects.length) {
                return;
            }

            return t.div(
                { className: "placeholder-card" },
                t.div({ className: "icon" }, t.i({ className: "ri-stack-line", ariaHidden: true })),
                t.div({ className: "content txt-center txt-hint" }, t.h6(null, "No projects found.")),
                () => {
                    if (!data.search?.length) {
                        return;
                    }

                    return t.button({
                        type: "button",
                        className: "btn secondary expanded-lg",
                        textContent: "Clear search",
                        onclick: () => clearSearch(),
                    });
                },
            );
        },
        // projects
        app.components.sortable({
            className: "projects-list",
            hidden: () => !data.filteredProjects.length,
            disabled: () => !data.canReorderProjects,
            data: () => data.filteredProjects,
            onchange: function(sortedList, fromIndex, toIndex) {
                if (!!data.search) {
                    return;
                }

                data.projects = sortedList;
                saveProjectsOrder();
            },
            dataItem: (project) => {
                return t.a(
                    {
                        rid: project.id + project.updated,
                        className: "project-card",
                        "html-data-accent": () => app.utils.isDark(project.accentColor) ? "dark" : "light",
                        style: () => project.accentColor ? `--accentColor:${project.accentColor}` : "",
                        href: () => "/" + encodeURIComponent(project.name),
                    },
                    t.figure(
                        { className: "logo" },
                        () => {
                            if (!project.logo) {
                                return t.i({ className: "ri-code-s-slash-line" });
                            }

                            return t.img({
                                alt: () => `${project.title} logo`,
                                src: () => app.pb.files.getURL(project, project.logo, { thumb: "100x100" }),
                            });
                        },
                    ),
                    t.div(
                        { className: "content" },
                        t.h6({ className: "title" }, () => project.title),
                        t.div(
                            { className: "description" },
                            t.p(null, () => app.utils.truncate(project.description)),
                        ),
                        t.div(
                            { className: "meta" },
                            () => {
                                const total = project.expand?.projectStats_via_project?.[0]?.totalRepositories << 0;
                                if (total <= 0) {
                                    return;
                                }

                                return t.div(
                                    { className: "meta-item meta-repositories" },
                                    t.i({ className: "ri-git-repository-line", ariaHidden: true }),
                                    t.span({
                                        className: "txt",
                                        textContent: `${total} public ${total == 1 ? " repository" : " repositories"}`,
                                    }),
                                );
                            },
                        ),
                    ),
                );
            },
        }),
    );
}
