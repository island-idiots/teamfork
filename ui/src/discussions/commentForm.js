window.app = window.app || {};
window.app.components = window.app.components || {};

const unsavedReplyCacheKey = "teamforkUnsavedReply";
const unsavedCommentCacheKey = "teamforkUnsavedComment";

// note: expect a comment object populated with its minimal required props
/**
 * Renders a discussion comment form.
 *
 * @param  {Object} propsArg [description]
 * @return {[type]}          [description]
 */
window.app.components.commentForm = function(propsArg = {}) {
    const uniqueId = "commentForm" + app.utils.randomString();

    const props = store({
        rid:       undefined,
        id:        undefined,
        hidden:    undefined,
        inert:     undefined,
        autofocus: false,
        className: "",
        // ---
        comment: {},
        onsave:  (comment, isNew) => {},
        onreset: () => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const local = store({
        isSaving: false,
        comment: {},
        get canSave() {
            return !!local.comment.content?.trim();
        },
        get errorPrefixPath() {
            return ((local.comment?.id + local.comment?.replyTo) || "comment") + "/";
        },
    });

    async function save() {
        if (!local.canSave || local.isSaving) {
            return;
        }

        local.isSaving = true;

        try {
            const commentId = props.comment?.id;

            const payload = Object.assign({}, local.comment);

            payload.author = payload.author || app.store.user?.id || "";
            payload.content = payload.content.trim();

            delete payload.expand;
            delete payload._filesToDelete;

            // unset deleted files
            if (local.comment._filesToDelete?.length && local.comment.files?.length) {
                for (const filename of local.comment._filesToDelete) {
                    app.utils.removeByValue(payload.files, filename);
                }
            }

            let savedComment;
            if (!commentId) {
                savedComment = await app.pb.collection("comments").create(payload, {
                    expand: app.utils.defaultCommentExpand,
                });
            } else {
                savedComment = await app.pb.collection("comments").update(commentId, payload, {
                    expand: app.utils.defaultCommentExpand,
                });
            }
            const rawSavedComment = JSON.stringify(savedComment);

            resetCachedContent();

            props.comment = JSON.parse(rawSavedComment);
            local.comment = JSON.parse(rawSavedComment);

            app.store.errors = null;

            props.onsave?.(savedComment, !commentId);

            let toastMsg;
            if (commentId) {
                if (!savedComment.replyTo) {
                    toastMsg = "Successfully updated comment.";
                } else {
                    toastMsg = "Successfully updated reply.";
                }
            } else {
                if (!savedComment.replyTo) {
                    toastMsg = "Successfully added new comment.";
                } else {
                    toastMsg = "Successfully added new reply.";
                }
            }
            app.toasts.success(toastMsg);

            local.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                local.isSaving = false;
                app.checkApiError(app.utils.prefixErrorData(err, local.errorPrefixPath));
            }
        }
    }

    function getCachedContent() {
        return localStorage.getItem(local.comment.replyTo ? unsavedReplyCacheKey : unsavedCommentCacheKey) || "";
    }

    function cacheContent() {
        // cache only new records
        if (local.comment?.id) {
            return;
        }

        try {
            localStorage.setItem(
                local.comment.replyTo ? unsavedReplyCacheKey : unsavedCommentCacheKey,
                local.comment.content || "",
            );
        } catch (err) {
            console.warn("failed to cache comment:", err);
        }
    }

    function resetCachedContent() {
        // clear both options in case the user has decided to change the submitted
        // comment type or simply is not interested in the cached version
        localStorage.removeItem(unsavedCommentCacheKey);
        localStorage.removeItem(unsavedReplyCacheKey);
    }

    function resetForm() {
        resetCachedContent();
        local.comment = JSON.parse(JSON.stringify(props.comment));
        props.onreset?.();
    }

    watchers.push(
        // reload form
        watch(() => JSON.stringify(props.comment), (rawComment) => {
            try {
                local.comment = JSON.parse(rawComment);
            } catch {
                local.comment = {};
            }

            if (!local.comment.id && !local.comment.content) {
                local.comment.content = getCachedContent();
            }
        }),
        // cache unsaved comment
        watch(() => local.comment?.content, (_) => cacheContent()),
    );

    return t.form(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () => [
                "comment-form",
                props.comment.id ? "comment-form-edit" : "comment-form-create",
                props.comment.replyTo ? "comment-form-reply" : null,
                props.className,
            ].filter(Boolean).join(" "),
            onsubmit: (e) => {
                e.preventDefault();
                save();
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
                resetCachedContent();
            },
        },
        t.div(
            { className: "field-error-wrapper" },
            t.div(
                { className: "field" },
                app.components.contentWithFilesEditor({
                    required: true,
                    autofocus: () => props.autofocus,
                    namePrefix: () => local.errorPrefixPath,
                    record: () => local.comment,
                }),
            ),
        ),
        t.footer(
            { className: "flex gap-sm" },
            () => {
                const isNew = !props.comment?.id;
                const isReply = !!props.comment?.replyTo;
                const requiredMsg = "Comment message is required";

                if (!app.store.user?.id) {
                    return t.button(
                        {
                            type: "button",
                            className: "btn secondary expanded-lg sign-in-to-comment m-l-auto",
                            onclick: () => {
                                app.modals.openLogin({
                                    onafterclose: () => {
                                        // authenticated
                                        if (app.store.user?.id) {
                                            props.autofocus = true;
                                        }
                                    },
                                });
                            },
                        },
                        t.i({ className: "ri-user-shared-line", ariaHidden: true }),
                        t.span({ className: "txt" }, "Sign in to comment"),
                    );
                }

                // update
                if (!isNew) {
                    return [
                        t.button(
                            {
                                type: "button",
                                className: "btn sm secondary transparent m-l-auto cancel-comment-edit-form-btn",
                                disabled: () => local.isSaving,
                                onclick: () => resetForm(),
                            },
                            t.span({ className: "txt" }, "Cancel"),
                        ),
                        t.button(
                            {
                                type: "submit",
                                className: () => `btn sm expanded submit-comment-edit-form-btn ${local.isSaving ? "loading" : ""}`,
                                disabled: () => local.isSaving || !local.canSave,
                                ariaDescription: app.attrs.tooltip(() => !local.canSave ? requiredMsg : undefined),
                            },
                            t.span({ className: "txt" }, "Update"),
                        ),
                    ];
                }

                if (isReply) {
                    return [
                        t.button(
                            {
                                type: "button",
                                className: "btn sm secondary transparent m-l-auto cancel-comment-reply-form-btn",
                                disabled: () => local.isSaving,
                                onclick: () => resetForm(),
                            },
                            t.span({ className: "txt" }, "Cancel"),
                        ),
                        t.button(
                            {
                                type: "submit",
                                className: () => `btn sm expanded submit-comment-reply-form-btn ${local.isSaving ? "loading" : ""}`,
                                disabled: () => local.isSaving || !local.canSave,
                                ariaDescription: app.attrs.tooltip(() => !local.canSave ? requiredMsg : undefined),
                            },
                            t.span({ className: "txt" }, "Reply"),
                        ),
                    ];
                }

                return t.button(
                    {
                        type: "submit",
                        className: () => `btn expanded-lg submit-comment-create-form-btn m-l-auto ${local.isSaving ? "loading" : ""}`,
                        disabled: () => local.isSaving,
                        ariaDescription: app.attrs.tooltip(() => !local.canSave ? requiredMsg : undefined),
                    },
                    t.i({ className: "ri-chat-new-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "New comment"),
                );
            },
        ),
    );
};
