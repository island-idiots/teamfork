export function discussionCard(discussion, short = false) {
    return t.a(
        {
            rid: discussion.__raw?.id + discussion.__raw?.updated,
            className: "post-card discussion-card handle",
            ariaLabel: () => `View discussion ${discussion.title}`,
            href: (el) => {
                const numberId = app.utils.partialId(discussion.id);
                return `/${encodeURIComponent(app.store.activeProject.name)}/discussions/${encodeURIComponent(numberId)}`;
            },
        },
        () => {
            if (short) {
                return;
            }

            const category = app.store.activeProjectCategories.find((c) => c.id == discussion.category);
            if (!category) {
                return;
            }

            return t.div(
                { className: "icon", title: category.name },
                t.i({
                    className: category.icon || "ri-puzzle-line",
                    ariaHidden: true,
                }),
            );
        },
        t.div(
            { className: "content" },
            t.h6(
                { className: "title" },
                () => {
                    const category = !short && app.store.activeProjectCategories.find((c) => c.id == discussion.category);
                    if (!category) {
                        return;
                    }

                    return t.span({ className: "txt-hint category-name", textContent: category.name + ":" });
                },
                t.span({ className: "discussion-title", textContent: () => discussion.title }),
                () => {
                    if (short) {
                        return
                    }

                    const labels = [];

                    if (discussion.closed) {
                        labels.push(t.span({ className: "label sm danger", textContent: "Closed" }))
                    }

                    if (discussion.private) {
                        labels.push(t.span({ className: "label sm info", textContent: "Private" }))
                    }

                    return labels
                },
            ),
            t.div(
                { className: "meta" },
                t.div(
                    { className: "meta-item" },
                    () => {
                        const author = app.store.userIf(discussion.expand?.author);

                        return t.div(
                            {
                                className: "inline-flex gap-5",
                                title: () => author?.name || author?.username,
                            },
                            t.figure(
                                { className: "thumb circle xs" },
                                () => {
                                    if (author?.avatar) {
                                        return t.img({
                                            alt: "User avatar",
                                            src: app.pb.files.getURL(
                                                author,
                                                author.avatar,
                                                { thumb: "100x100" },
                                            ),
                                        });
                                    }

                                    return t.span({
                                        className: "txt",
                                        textContent: app.utils.getUserInitials(author),
                                    });
                                },
                            ),
                            t.strong(null, () => author?.username || discussion.author),
                        );
                    },
                    " posted ",
                    t.span({
                        className: "date-created",
                        title: () => app.utils.toLocalDatetime(discussion.created),
                        textContent: app.utils.sinceNow(discussion.created),
                    }),
                ),
                () => {
                    if (short) {
                        return;
                    }

                    const labels = app.store.activeProjectLabels.filter((label) => discussion.labels?.includes(label.id));
                    if (!labels.length) {
                        return;
                    }

                    return t.div(
                        { className: "meta-item" },
                        () => {
                            return labels.map((label) => {
                                return t.a({
                                    onclick: (e) => e.stopPropagation(),
                                    href: () => `${app.store.activeProjectDiscussionsURL}?labels=${encodeURIComponent(label.name)}`,
                                    className: () => `label sm handle ${app.utils.isDark(label.color) ? "dark" : "light"}`,
                                    style: () => `--color:${label.color}`,
                                    textContent: () => label.name,
                                });
                            });
                        },
                    );
                },
            ),
        ),
        t.div(
            {
                hidden: () => short || !discussion.expand?.discussionStats_via_discussion,
                className: "meta",
            },
            t.div(
                { className: "meta-item total-comments", title: "Total comments" },
                t.i({ className: "ri-discuss-line", ariaHidden: true }),
                t.span(
                    { className: "txt" },
                    () => discussion.expand?.discussionStats_via_discussion?.[0]?.totalComments || 0,
                ),
            ),
        ),
    );
}
