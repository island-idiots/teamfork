export function discussionPost(discussion) {
    return t.div(
        {
            className: () => [
                "post discussion",
                discussion._editing ? "editing" : null,
                discussion.expand?.pinnedComment ? "has-pinned-comment" : null,
            ].filter(Boolean).join(" "),
        },
        t.header(
            { className: "meta post-header" },
            // author
            () => {
                const author = app.store.userIf(discussion.expand?.author);

                return t.div(
                    {
                        className: "meta-item author",
                        title: () => author?.name || author?.username,
                    },
                    t.figure(
                        { className: "thumb sm circle" },
                        () => {
                            if (author?.avatar) {
                                return t.img({
                                    alt: "User avatar",
                                    src: app.pb.files.getURL(author, author.avatar, { thumb: "100x100" }),
                                });
                            }

                            return t.span({
                                className: "txt",
                                textContent: app.utils.getUserInitials(author),
                            });
                        },
                    ),
                    t.span(
                        { className: "txt" },
                        () => author?.username || discussion.author,
                    ),
                    () => {
                        const roleLabel = app.utils.authorRoleLabel(author);
                        if (!roleLabel) {
                            return;
                        }

                        return t.span({ className: "label sm", textContent: roleLabel });
                    },
                )
            },
            // date
            t.span({
                className: "meta-item date",
                title: () => app.utils.toLocalDatetime(discussion.created),
                textContent: () => {
                    app.store.tick; // force refresh
                    return app.utils.sinceNow(discussion.created);
                },
            }),
            // edit marker
            () => {
                if (!discussion.expand?.discussionHistory_via_discussion?.length) {
                    return;
                }

                const lastHistory = discussion.expand.discussionHistory_via_discussion.toSorted((a, b) => {
                    if (a.created < b.created) {
                        return -1;
                    }
                    if (a.created > b.created) {
                        return 1;
                    }
                    return 0;
                }).pop();

                return t.span({
                    className: "meta-item edit-marker",
                    title: () => "Edited at " + app.utils.toLocalDatetime(lastHistory.created),
                    textContent: "(edited)",
                });
            },
            // options
            () => {
                if (
                    !app.store.hasProjectPermission("manageDiscussions") &&
                    (discussion.locked || app.store.user?.id != discussion.author)
                ) {
                    return;
                }

                return t.div(
                    { className: "meta-item options m-l-auto" },
                    t.button(
                        {
                            type: "button",
                            title: "Discussion options",
                            className: "btn sm circle secondary transparent",
                            "html-popovertarget": "discussion-options-dropdown" + discussion.id,
                        },
                        t.i({ className: "ri-more-line", ariaHidden: true }),
                    ),
                    t.div(
                        {
                            id: "discussion-options-dropdown" + discussion.id,
                            className: "dropdown discussion-options-dropdown",
                            popover: "auto",
                        },
                        t.button(
                            {
                                type: "button",
                                className: "dropdown-item",
                                disabled: () => discussion._editing,
                                onclick: (e) => {
                                    e.target.closest(".dropdown")?.hidePopover();
                                    discussion._editing = true;
                                },
                            },
                            t.span({ className: "txt" }, "Edit discussion"),
                        ),
                    ),
                );
            },
        ),
        // content
        t.div(
            { className: "post-content" },
            () => {
                if (discussion._editing) {
                    return app.components.discussionForm({
                        discussion: discussion,
                        onsave: () => {
                            delete discussion._editing;
                        },
                        onreset: () => {
                            delete discussion._editing;
                        },
                    });
                }

                return [
                    app.components.markdownPreview({
                        content: () => discussion.content,
                    }),
                    t.div(
                        {
                            hidden: () => !discussion.files?.length,
                            className: "meta m-t-xs discussion-files-list",
                        },
                        () => {
                            return discussion.files.map((filename) => {
                                return t.button(
                                    {
                                        type: "button",
                                        className: "label handle",
                                        title: () => "Preview " + filename,
                                        onclick: () => {
                                            app.modals.openFilePreview(() => {
                                                // discussions no longer have a public/private
                                                // distinction - every discussion now requires
                                                // project membership to view at all (see
                                                // docs/features/project-roles-rbac.md §1), so a
                                                // file token is always needed here
                                                return app.pb.files.getURL(discussion, filename, {
                                                    token: app.store.fileToken,
                                                });
                                            });
                                        },
                                    },
                                    t.i({
                                        className: app.utils.fileTypeIcons[app.utils.getFileType(filename)],
                                        ariaHidden: true,
                                    }),
                                    t.span({ className: "filename", ariaHidden: true }, filename),
                                );
                            });
                        },
                    ),
                ];
            },
        ),
        // pinned comment shortcut
        () => {
            if (discussion._editing || !discussion.expand?.pinnedComment?.content) {
                return;
            }

            return t.div(
                null,
                t.a(
                    {
                        href: () => "#comment-" + discussion.pinnedComment,
                        className: "btn sm secondary transparent outline pinned-comment-shortcut",
                    },
                    t.i({ className: "ri-arrow-down-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "View pinned comment"),
                ),
            );
        },
    );
}
