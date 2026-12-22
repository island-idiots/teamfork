import { pageDiscussionViewSidebar } from "./pageDiscussionViewSidebar";
import { discussionCommentsList } from "./discussionCommentsList";
import { discussionPost } from "./discussionPost";
import { initPageData, pageData } from "./pageDiscussionViewStore";

export function pageDiscussionView(route) {
    initPageData(route);

    function toAllDiscussions() {
        window.location.replace(app.store.activeProjectDiscussionsURL);
    }

    load();

    async function load() {
        if (!app.store.activeProject?.id) {
            return;
        }

        pageData.isLoading = true;

        try {
            pageData.discussion = await app.pb.collection("discussions").getOne(pageData.fullId, {
                expand: app.utils.defaultDiscussionExpand,
            });

            pageData.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                pageData.isLoading = false;
                toAllDiscussions();
            }
        }
    }

    async function markDiscussionAsRead() {
        if (!app.store.user?.id || !pageData.discussion?.id) {
            return;
        }

        const notification = app.store.discussionNotifications.find((n) => n.discussion == pageData.discussion.id);
        if (!notification) {
            return;
        }

        return app.pb.collection("discussionNotifications")
            .update(notification.id, { read: true })
            .catch((err) => {
                if (!err.isAbort) {
                    console.warn("[markDiscussionAsRead] error:", err);
                }
            });
    }

    const watchers = [
        watch(() => pageData.discussion?.title, (title) => {
            const parts = [];
            if (title) {
                parts.push(title);
            }
            parts.push("Discussions");

            app.store.title = parts.join(" - ");
        }),
        watch(() => pageData.discussion?.id && app.store.user?.id, () => {
            markDiscussionAsRead();
        }),
    ];

    return t.div(
        {
            className: "app-body",
            onmount: (el) => {
                el._realtimeSync = (e) => {
                    if (!e.detail?.record?.id || e.detail.record.id != pageData.discussion.id) {
                        return;
                    }

                    if (e.detail.action == "delete") {
                        toAllDiscussions();
                    } else if (pageData.discussion) {
                        Object.assign(pageData.discussion, e.detail.record);
                    }
                };
                document.addEventListener("realtime:discussions", el._realtimeSync);
            },
            onunmount: (el) => {
                document.removeEventListener("realtime:discussions", el._realtimeSync);
                watchers.forEach((w) => w.unwatch());
            },
        },
        app.components.activeProjectHeader(),
        t.div(
            { className: "page page-discussion-view" },
            () => {
                if (pageData.isLoading || !pageData.discussion.id) {
                    return t.div({ className: "full-width txt-center" }, t.span({ className: "loader lg" }));
                }

                return [
                    pageDiscussionViewSidebar(),
                    t.div(
                        { className: "page-content" },
                        t.header(
                            { className: "page-heading" },
                            t.h1(
                                { className: "title" },
                                () => pageData.discussion.title,
                                t.span(
                                    { className: "txt-hint discussion-id" },
                                    () => " #" + app.utils.partialId(pageData.discussion.id),
                                ),
                            ),
                            t.span({
                                hidden: () => !pageData.discussion.closed,
                                className: "label danger",
                                textContent: "Closed",
                            }),
                            t.span({
                                hidden: () => !pageData.discussion.private,
                                className: "label info",
                                textContent: "Private",
                            }),
                            t.span({
                                hidden: () => !pageData.discussion.locked,
                                className: "label",
                                textContent: "Locked",
                            }),
                        ),
                        () => discussionPost(pageData.discussion),
                        () => discussionCommentsList(),
                    ),
                ];
            },
        ),
    );
}
