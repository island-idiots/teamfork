import { pageData } from "./pageDiscussionViewStore";

function closeEditAndReplyForms() {
    const activeCancelBtns = document.querySelectorAll(".comment .cancel-comment-edit-form-btn, .comment .cancel-comment-reply-form-btn");
    activeCancelBtns.forEach((btn) => btn?.click());
}

export function commentPost(comment) {
    if (!comment.minimized) {
        return commentElem(comment);
    }

    return t.div(
        {
            className: () => `minimized-post-wrapper ${comment._show ? "active" : ""}`,
        },
        app.components.slide(
            () => comment._show,
            commentElem(comment),
        ),
        t.button(
            {
                type: "button",
                className: "minimized-header",
                onclick: () => comment._show = !comment._show,
            },
            t.span(
                { className: "title" },
                () => comment._show ? "Hide comment" : "Show comment",
                () => {
                    const author = app.store.userIf(comment.expand?.author);
                    if (!author) {
                        return;
                    }

                    return [" by ", author.name || author.username];
                },
            ),
            t.i({
                ariaHidden: true,
                className: () => `m-l-auto ${comment._show ? "ri-arrow-up-s-line" : "ri-arrow-down-s-line"}`,
            }),
        ),
    );
}

async function markCommentAsRead(comment) {
    const notification = app.store.commentNotifications.find((n) => n.comment == comment.id);
    if (!notification) {
        return;
    }

    return app.pb.collection("commentNotifications")
        .update(notification.id, { read: true })
        .catch((err) => {
            if (!err.isAbort) {
                console.warn("[markCommentAsRead] error:", err);
            }
        });
}

function commentElem(comment) {
    let highlightTimeoutId;
    function toggleHighlight() {
        comment._highlighting = window.location.hash?.startsWith(`#comment-${comment.id}`);
        if (!comment._highlighting) {
            return;
        }

        clearTimeout(highlightTimeoutId);
        highlightTimeoutId = setTimeout(() => {
            comment._highlighting = false;
        }, 1000);
    }

    const local = store({
        get author() {
            return app.store.userIf(comment.expand?.author);
        },
    });

    return t.div(
        {
            rid: comment,
            id: () => `comment-${comment.id}`,
            className: () => [
                "post comment",
                comment._deleting ? "danger deleting" : null,
                comment._editing ? "editing" : null,
                comment._warn ? "warning" : null,
                comment._highlighting ? "warning" : null,
                pageData.discussion?.pinnedComment == comment.id ? "accent pinned" : null,
            ].filter(Boolean).join(" "),
            onmount: (el) => {
                toggleHighlight();
                window.addEventListener("hashchange", toggleHighlight);

                el._reachedObserver?.disconnect();
                el._reachedObserver = new IntersectionObserver((entries) => {
                    entries.forEach((entry) => {
                        if (entry.isIntersecting) {
                            el?.setAttribute("data-scroll-reached", "1");

                            // don't disconnect yet to allow retriggering in case of login
                            if (app.store.user?.id) {
                                el._reachedObserver?.disconnect();
                                el._reachedObserver = null;
                                markCommentAsRead(comment);
                            }
                        }
                    });
                }, { threshold: 0.25 });
                el._reachedObserver.observe(el);
            },
            onunmount: (el) => {
                el._reachedObserver?.disconnect();

                clearTimeout(highlightTimeoutId);
                window.removeEventListener("hashchange", toggleHighlight);
            },
        },
        t.header(
            { className: "meta post-header" },
            // author
            t.div(
                {
                    className: "meta-item author",
                    title: () => local.author?.name || local.author?.username,
                },
                app.components.userAvatar({
                    user: () => local.author,
                }),
                t.span(
                    { className: "txt" },
                    () => local.author?.username || comment.author,
                ),
                () => {
                    const roleLabel = app.utils.authorRoleLabel(local.author);
                    if (!roleLabel) {
                        return;
                    }

                    return t.span({ className: "label sm", textContent: roleLabel });
                },
            ),
            // date
            t.span({
                className: "meta-item date",
                title: () => app.utils.toLocalDatetime(comment.created),
                textContent: () => {
                    app.store.tick; // force refresh
                    return app.utils.sinceNow(comment.created);
                },
            }),
            // edit marker
            () => {
                if (!comment.expand?.commentHistory_via_comment?.length) {
                    return;
                }

                const lastHistory = comment.expand.commentHistory_via_comment.toSorted((a, b) => {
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
                    title: () => `Edited at ${app.utils.toLocalDatetime(lastHistory.created)}`,
                    textContent: "(edited)",
                });
            },
            t.div({ className: "flex-fill" }),
            // pin
            t.div(
                { className: "meta-item pin" },
                () => {
                    const canPin = !comment.minimized &&
                        app.store.user?.id &&
                        (app.store.hasProjectPermission("manageDiscussions") || (!pageData.discussion?.locked && pageData.discussion?.author == app.store.user.id)) &&
                        (!pageData.discussion?.pinnedComment || pageData.discussion.pinnedComment == comment.id);
                    if (canPin) {
                        return pinCommentBtn(comment);
                    }

                    if (pageData.discussion?.pinnedComment == comment.id) {
                        return t.i({
                            ariaLabel: app.attrs.tooltip("Pinned comment"),
                            className: "ri-pushpin-fill m-5",
                        });
                    }
                },
            ),
            // options
            t.div(
                { className: "meta-item options" },
                t.button(
                    {
                        type: "button",
                        title: "Comment options",
                        className: "btn sm circle secondary transparent",
                        "html-popovertarget": "comment-options-dropdown" + comment.id,
                    },
                    t.i({ className: "ri-more-line", ariaHidden: true }),
                ),
                t.div(
                    {
                        id: "comment-options-dropdown" + comment.id,
                        className: "dropdown comment-options-dropdown",
                        popover: "auto",
                    },
                    t.button(
                        {
                            type: "button",
                            className: "dropdown-item",
                            onclick: (e) => {
                                e.target.closest(".dropdown")?.hidePopover();

                                const link = [
                                    window.location.origin,
                                    encodeURIComponent(app.store.activeProject.name),
                                    "discussions",
                                    app.utils.partialId(comment.discussion),
                                ].join("/") + "#comment-" + comment.id;

                                app.utils.copyToClipboard(link);
                                app.toasts.success("Comment link coppied to clipboard.");
                            },
                        },
                        t.span({ className: "txt" }, "Copy link"),
                    ),
                    () => {
                        if (
                            !app.store.hasProjectPermission("manageDiscussions") &&
                            (pageData.discussion?.locked || app.store.user?.id != comment.author)
                        ) {
                            return;
                        }

                        return t.button(
                            {
                                type: "button",
                                className: "dropdown-item",
                                disabled: () => comment._editing,
                                onclick: (e) => {
                                    e.target.closest(".dropdown")?.hidePopover();
                                    closeEditAndReplyForms();
                                    comment._editing = true;
                                },
                            },
                            t.span({ className: "txt" }, "Edit comment"),
                        );
                    },
                    () => {
                        if (!app.store.hasProjectPermission("manageDiscussions")) {
                            return;
                        }

                        return [
                            minimizeCommentBtn(comment),
                            t.hr(),
                            deleteCommentBtn(comment),
                        ];
                    },
                ),
            ),
        ),
        // content
        t.div(
            { className: "post-content" },
            () => {
                if (comment._editing) {
                    return app.components.commentForm({
                        autofocus: true,
                        comment: () => comment,
                        onsave: (updated) => {
                            Object.assign(comment, updated);
                            delete comment._editing;
                        },
                        onreset: () => {
                            delete comment._editing;
                        },
                    });
                }

                return [
                    app.components.markdownPreview({
                        content: () => comment.content,
                    }),
                    t.footer(
                        {
                            hidden: () => !comment.files?.length,
                            className: "meta m-t-xs comment-files-list",
                        },
                        () => {
                            return comment.files.map((filename) => {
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
                                                return app.pb.files.getURL(comment, filename, {
                                                    token: app.store.fileToken,
                                                })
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
        // replies
        () => {
            if (comment.replyTo && !comment._replies?.length) {
                return;
            }

            return t.div(
                { className: "post-replies" },
                () => {
                    if (!comment._replies?.length) {
                        return;
                    }

                    return t.div(
                        { className: "replies-list" },
                        () => comment._replies.map(commentPost),
                    );
                },
                () => {
                    if (
                        // for now show the reply form only for top-level comment
                        comment.replyTo ||
                        // hide for locked discussions
                        (!app.store.hasProjectPermission("manageDiscussions") && pageData.discussion?.locked)
                    ) {
                        return;
                    }

                    return replyForm(comment);
                },
            );
        },
    );
}

function pinCommentBtn(comment) {
    async function toggleCommentPin() {
        comment._pinning = true;

        try {
            if (pageData.discussion?.pinnedComment == comment.id) {
                // unpin
                await app.pb.collection("discussions").update(pageData.discussion.id, {
                    pinnedComment: "",
                });
            } else {
                // pin
                await app.pb.collection("discussions").update(comment.discussion, {
                    pinnedComment: comment.id,
                });
            }

            delete comment._pinning;
        } catch (err) {
            if (!err.isAbort) {
                delete comment._pinning;
                app.checkApiError(err);
            }
        }
    }

    return t.button(
        {
            type: "button",
            className: () => `btn sm transparent ${pageData.discussion?.pinnedComment == comment?.id ? "accent" : "secondary"}`,
            ariaLabel: app.attrs.tooltip(() => pageData.discussion?.pinnedComment == comment?.id ? "Unpin comment" : "Pin comment"),
            disabled: () => comment._pinning,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();
                toggleCommentPin();
            },
        },
        t.i({
            ariaHidden: true,
            className: () => pageData.discussion?.pinnedComment == comment?.id ? "ri-unpin-fill" : "ri-pushpin-line",
        }),
    );
}

function minimizeCommentBtn(comment) {
    async function toggleMinimizeComment() {
        comment._minimizing = true;

        try {
            // optimistic update
            comment.minimized = !comment.minimized;

            await app.pb.collection("comments").update(comment.id, {
                minimized: comment.minimized,
            });

            delete comment._minimizing;
        } catch (err) {
            if (!err.isAbort) {
                delete comment._minimizing;
                app.checkApiError(err);
            }
        }
    }

    async function toggleMinimizeCommentConfirm() {
        if (comment.minimized) {
            return toggleMinimizeComment();
        }

        comment._warn = true;

        app.modals.confirm(
            "Do you really want to hide the selected comment?",
            () => {
                delete comment._warn;
                toggleMinimizeComment();
            },
            () => {
                delete comment._warn;
            },
            { yesButton: "Yes, hide comment" },
        );
    }

    return t.button(
        {
            type: "button",
            className: "dropdown-item",
            disabled: () => comment._minimizing,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();
                toggleMinimizeCommentConfirm();
            },
        },
        t.span({ className: "txt" }, () => comment.minimized ? "Unhide comment" : "Hide comment"),
    );
}

function deleteCommentBtn(comment) {
    async function deleteComment() {
        comment._deleting = true;

        try {
            await app.pb.collection("comments").delete(comment.id);

            delete comment._deleting;

            app.toasts.success("Successfully deleted comment.");
        } catch (err) {
            if (!err.isAbort) {
                delete comment._deleting;
                app.checkApiError(err);
            }
        }
    }

    async function deleteCommentConfirm() {
        comment._deleting = true;

        app.modals.confirm(
            "Do you really want to delete the selected comment?",
            () => deleteComment(),
            () => {
                delete comment._deleting;
            },
            { yesButton: "Yes, delete" },
        );
    }

    return t.button(
        {
            type: "button",
            className: "dropdown-item txt-danger",
            disabled: () => comment._deleting,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();
                deleteCommentConfirm();
            },
        },
        t.span({ className: "txt" }, "Delete comment"),
    );
}

function replyForm(comment) {
    const data = store({
        showForm: false,
        isSaving: false,
        newReplyComment: {},
    });

    function resetForm() {
        data.newReplyComment = {
            discussion: comment.discussion,
            replyTo: comment.id,
        };
    }

    return t.div(
        {
            className: () => `new-reply ${data.showForm ? "active" : ""}`,
            onmount: () => {
                resetForm();
            },
        },
        () => {
            if (!app.store.user?.id) {
                return t.buton(
                    {
                        hidden: () => data.showForm,
                        type: "button",
                        className: "btn block transparent secondary show-reply-form-btn",
                        onclick: () => {
                            app.modals.openLogin({
                                onafterclose: () => {
                                    // authenticated
                                    if (app.store.user?.id) {
                                        closeEditAndReplyForms();
                                        data.showForm = true;
                                    }
                                },
                            });
                        },
                    },
                    t.i({ className: "ri-user-shared-line", ariaHidden: true }),
                    t.span({ className: "txt m-r-auto" }, "Sign in to reply..."),
                );
            }

            return t.buton(
                {
                    hidden: () => data.showForm,
                    type: "button",
                    className: "btn block transparent secondary show-reply-form-btn",
                    onclick: () => {
                        closeEditAndReplyForms();
                        data.showForm = true;
                    },
                },
                t.i({ className: "ri-reply-line", ariaHidden: true }),
                t.span({ className: "txt m-r-auto" }, "Write a reply..."),
            );
        },
        () => {
            if (!data.showForm) {
                return;
            }

            return app.components.commentForm({
                className: "reply-form",
                autofocus: true,
                comment: () => data.newReplyComment,
                onsave: (reply) => {
                    app.utils.replaceOrInsertComment(comment?._replies || [], reply);
                    data.showForm = false;
                    resetForm();
                },
                onreset: () => {
                    data.showForm = false;
                    resetForm();
                },
            });
        },
    );
}
