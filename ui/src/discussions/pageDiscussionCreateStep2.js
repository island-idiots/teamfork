export function pageDiscussionCreateStep2(route) {
    if (!app.store.user?.id) {
        window.location.replace(app.store.activeProjectDiscussionsURL);
        return;
    }

    const data = store({
        discussionTemplate: {},
        get category() {
            return app.store.activeProjectCategories.find((c) => c.name == route.params.category) || {};
        },
    });


    return t.div(
        {
            className: "app-body",
            onmount: () => {
                if (!data.category?.id) {
                    window.location.replace(app.store.activeProjectNewDiscussionURL);
                    return;
                }


                data.discussionTemplate.content  = data.category.template || "";
                data.discussionTemplate.category = data.category.id;
                data.discussionTemplate.author   = app.store.user.id;

                const privateQuery = route.query?.private?.[0]
                data.discussionTemplate.private = privateQuery == "true" || privateQuery == "1";
            },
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
                                className: "menu-item link-prev",
                                href: () => app.store.activeProjectNewDiscussionURL,
                            },
                            t.i({ className: "ri-arrow-left-line", ariaHidden: true }),
                            t.span({ className: "txt", textContent: "Pick another category" }),
                        ),
                    ),
                    () => {
                        if (data.category.createNote) {
                            return t.div(
                                { className: "alert warning m-t-sm" },
                                app.components.markdownPreview({
                                    content: data.category.createNote,
                                }),
                            );
                        }
                    },
                ),
            ),
            t.div(
                { className: "page-content" },
                t.header(
                    { className: "page-heading flex-nowrap" },
                    t.h5(
                        { className: "title" },
                        "New discussion - ",
                        () => data.category.name,
                    ),
                ),
                t.div(
                    { className: "post discussion-create" },
                    app.components.discussionForm({
                        discussion: () => data.discussionTemplate,
                        onsave: (createdDiscussion) => {
                            const numberId = app.utils.partialId(createdDiscussion.id);
                            window.location.href = app.store.activeProjectDiscussionsURL + "/" + numberId;
                        },
                    }),
                ),
            ),
        ),
    );
}
