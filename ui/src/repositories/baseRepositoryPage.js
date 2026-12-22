import { repositoriesSidebar } from "./repositoriesSidebar";

export function baseRepositoryPage(route, titleSuffix, pageContent) {
    const pageData = store({
        rev: route.query.rev?.[0],
        get activeRepository() {
            return app.store.activeProjectRepositories.find((r) => {
                return r.name == route.params.repoName;
            }) || app.store.activeProjectRepositories[0] || {};
        }
    })

    // redirect regular users to discussions if there are no repositories
    if (
        !app.store.hasMaintainerAuth &&
        !app.store.activeProjectRepositories.length &&
        app.store.activeProjectCategories.length > 0
    ) {
        window.location.replace(app.store.activeProjectDiscussionsURL);
        return;
    }

    const watchers = [
        watch(() => pageData.activeRepository.name, (newName) => {
            app.store.title = (`${newName || ""} ${titleSuffix || ""}`).trim();

            if (!newName || route.params.repoName == newName) {
                return;
            }

            route.params.repoName = newName;

            app.utils.replacePath(`/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(newName)}`);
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
                // no repos placeholder
                if (!pageData.activeRepository.id) {
                    return t.div(
                        { className: "placeholder-card full-width" },
                        t.figure({ className: "icon" }, t.i({ className: "ri-git-repository-line", ariaHidden: true })),
                        t.div({ className: "content" }, "The project doesn't have repositories to show yet."),
                        () => {
                            if (!app.store.hasMaintainerAuth) {
                                return;
                            }

                            return t.button(
                                {
                                    type: "button",
                                    className: "btn expanded-lg",
                                    onclick: () => {
                                        app.modals.openRepositoriesManage(app.store.activeProject);
                                    },
                                },
                                t.span({ className: "txt" }, "Manage repositories"),
                            );
                        },
                    );
                }

                return [
                    repositoriesSidebar({
                        repository: () => pageData.activeRepository,
                        rev: () => pageData.rev,
                    }),
                    pageContent?.(pageData),
                ];
            },
        ),
    );
}
