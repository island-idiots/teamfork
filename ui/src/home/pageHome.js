import { projectsList } from "./projectsList";

export function pageHome(route) {
    const data = store({
        isLoading: false,
        home: {},
    });

    load();

    async function load() {
        data.isLoading = true;

        try {
            data.home = await app.pb.collection("home").getOne("1");

            app.store.title = data.home?.title;

            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isLoading = false;
                console.log("failed to load home settings", err);
            }
        }
    }

    const watchers = [
        watch(() => data.home?.title, (newTitle) => {
            app.store.title = newTitle || "";
        })
    ]

    return t.div(
        {
            className: "app-body",
            onunmount: () => {
                watchers.forEach((w) => w.unwatch())
            }
        },
        t.div(
            {
                hidden: () => !data.isLoading,
                className: "intro-loader txt-center",
            },
            t.span({ className: "loader lg" }),
        ),
        t.section(
            {
                hidden: () => data.isLoading,
                className: "intro",
            },
            t.header(
                { className: "intro-header" },
                t.h1({ className: "intro-title" }, () => data.home?.title || "My projects"),
                () => {
                    if (!app.store.hasMaintainerAuth) {
                        return;
                    }

                    return t.button(
                        {
                            type: "button",
                            className: "btn sm circle secondary transparent",
                            ariaLabel: app.attrs.tooltip("Edit intro", "right"),
                            onclick: () => {
                                app.modals.openHomeSettings({
                                    onsave: (newSettings) => {
                                        Object.assign(data.home, newSettings);
                                    },
                                });
                            },
                        },
                        t.i({ className: "ri-pencil-line", ariaHidden: true }),
                    );
                },
                t.div({ className: "flex-fill" }),
                app.components.authButton(),
            ),
            () => {
                if (!data.home?.content) {
                    return;
                }

                return t.div(
                    { className: "intro-content" },
                    app.components.markdownPreview({
                        content: data.home.content,
                    }),
                );
            },
        ),
        () => projectsList({
            hidden: () => data.isLoading,
            preferredOrder: () => data.home?.orderedProjects || [],
            onreorder: (orderedProjectIds) => {
                if (data.home) {
                    data.home.orderedProjects = orderedProjectIds;
                }
            },
        }),
    );
}
