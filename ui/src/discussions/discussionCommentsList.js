import { commentPost } from "./commentPost";
import { pageData } from "./pageDiscussionViewStore";

export function discussionCommentsList() {
    const data = store({
        isLoading: true,
        comments: [],
        newComment: {},
    });

    let unsubscribeFunc;

    load();

    async function load() {
        data.isLoading = true;

        try {
            unsubscribeFunc?.();
            unsubscribeFunc = await app.pb.collection("comments").subscribe("*", (e) => {
                // not for the current discussion
                if (e.record.discussion != pageData.fullId) {
                    return;
                }

                if (e.action == "delete") {
                    app.utils.deleteCommentById(data.comments, e.record.id);
                } else {
                    app.utils.replaceOrInsertComment(data.comments, e.record);
                }
            }, { expand: app.utils.defaultCommentExpand });

            const allComments = await app.pb.collection("comments").getFullList({
                filter: app.pb.filter("discussion={:id}", { id: pageData.fullId }),
                expand: app.utils.defaultCommentExpand,
            });

            data.comments = app.utils.groupAndSortComments(allComments);

            data.isLoading = false;

            // scroll to the hash comment ellement
            if (window.location.hash.startsWith("#comment-")) {
                await new Promise((r) => setTimeout(r, 100)); // slight delay to ensure that all markup is rendered
                const commentElem = document.getElementById(window.location.hash.substring(1));
                commentElem?.scrollIntoView({ behavior: "smooth" });
            }
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    function resetForm() {
        data.newComment = {
            discussion: pageData.fullId,
            author: app.store.user?.id,
        };
    }

    return t.div(
        {
            className: "discussion-comments-list",
            onmount: () => {
                resetForm();
            },
            onunmount: () => {
                unsubscribeFunc?.();
            },
        },
        () => {
            if (data.isLoading) {
                return t.div({ className: "full-width txt-center" }, t.span({ className: "loader lg" }));
            }

            return data.comments.map(commentPost);
        },
        () => {
            if (!app.store.hasProjectPermission("manageDiscussions") && pageData.discussion.locked) {
                return t.div(
                    { className: "inline-flex txt-hint m-auto" },
                    t.i({ className: "ri-lock-line", ariaHidden: true }),
                    t.h6({ className: "txt" }, "The discussion is locked"),
                );
            }

            if (data.isLoading) {
                return;
            }

            return [
                t.hr(),
                t.div(
                    { className: "comment-form-wrapper" },
                    t.h5({ className: "m-b-sm" }, "Add new comment"),
                    () => app.components.commentForm({
                        comment: data.newComment,
                        onsave: (newComment) => {
                            app.utils.replaceOrInsertComment(data.comments, newComment);
                            resetForm();
                        },
                    }),
                ),
            ];
        },
    );
}
