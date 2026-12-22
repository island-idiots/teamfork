window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Renders a button with the current auth state.
 *
 * @example
 * ```js
 * app.components.authButton()
 * ```
 *
 * @param  {Object} propsArg
 * @return {Element}
 */
window.app.components.authButton = function (propsArg = {}) {
    const props = store({
        rid: undefined,
        id: undefined,
        hidden: undefined,
        inert: undefined,
        className: "",
    });

    const watchers = app.utils.extendStore(props, propsArg);

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            inert: () => props.inert,
            hidden: () => props.hidden,
            className: () => `auth-btn-wrapper ${props.className}`,
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (!app.store.user?.id) {
                return t.button(
                    {
                        type: "button",
                        className: "btn sm circle sm accent header-btn login-btn",
                        ariaLabel: app.attrs.tooltip("Sign in", "bottom"),
                        onclick: (e) => {
                            e.target.closest(".project-menu[popover]")?.hidePopover();
                            app.modals.openLogin();
                        },
                    },
                    t.i({ className: "ri-user-shared-line", ariaHidden: true }),
                );
            }

            return [
                t.button(
                    {
                        type: "button",
                        title: "Notifications and user settings",
                        className: "thumb circle sm accent handle user-btn",
                        "html-popovertarget": () => "notifications-dropdown" + app.store.user?.id,
                    },
                    () => {
                        if (app.store.user?.avatar) {
                            return t.img({
                                src: app.pb.files.getURL(app.store.user, app.store.user.avatar, { thumb: "100x100" }),
                                alt: "User avatar",
                            });
                        }

                        return t.span({
                            className: "txt",
                            textContent: app.utils.getUserInitials(app.store.user),
                        });
                    },
                ),
                t.span({
                    hidden: () => !app.store.totalNotifications,
                    title: () => app.store.totalNotifications == 1 ? "1 unread notification" : `${app.store.totalNotifications} unread notifications`,
                    className: "notifications-marker",
                }),
                t.div(
                    {
                        id: () => "notifications-dropdown" + app.store.user?.id,
                        className: () => `dropdown notifications-dropdown ${app.store.totalNotifications > 1 ? "has-unread-notifications" : ""}`,
                        popover: "auto",
                    },
                    t.header(
                        { className: "notifications-header" },
                        t.button(
                            {
                                type: "button",
                                className: "btn sm danger transparent",
                                onclick: (e) => {
                                    e.target.closest(".dropdown").hidePopover();
                                    e.target.closest(".project-menu[popover]")?.hidePopover();
                                    app.pb.authStore.clear();
                                },
                            },
                            t.i({ className: "ri-logout-box-line", ariaHidden: true }),
                            t.span({ className: "txt" }, "Logout"),
                        ),
                        t.div({ className: "flex-fill" }),
                        () => markAllReadBtn(),
                        t.button(
                            {
                                type: "button",
                                className: "btn sm transparent",
                                onclick: (e) => {
                                    e.target.closest(".project-menu[popover]")?.hidePopover();
                                    e.target.closest(".dropdown").hidePopover();
                                    app.modals.openUserSettings();
                                },
                            },
                            t.i({ className: "ri-user-settings-line", ariaHidden: true }),
                            t.span({ className: "txt" }, "Settings"),
                        ),
                    ),
                    t.hr(),
                    t.div(
                        { className: "notifications-list" },
                        () => {
                            if (!app.store.totalNotifications) {
                                return t.div(
                                    { className: "empty-notifications" },
                                    t.figure(
                                        { className: "icon" },
                                        t.i({ className: "ri-inbox-2-line", ariaHidden: true }),
                                    ),
                                    t.div({ className: "content" }, "No unread notifications"),
                                );
                            }

                            const items = [];

                            for (const notification of app.store.releaseNotifications) {
                                items.push(releaseNotificationCard(notification));
                            }

                            for (const notification of app.store.discussionNotifications) {
                                items.push(discussionNotificationCard(notification));
                            }

                            for (const notification of app.store.commentNotifications) {
                                items.push(commentNotificationCard(notification));
                            }

                            return items;
                        },
                    ),
                ),
            ];
        },
    );
};

function markAllReadBtn() {
    const data = store({
        isSaving: false,
    });

    async function markAll() {
        data.isSaving = true;

        try {
            const items = app.store.discussionNotifications.concat(
                app.store.commentNotifications,
                app.store.releaseNotifications,
            );

            // optimistic update
            app.store.discussionNotifications = [];
            app.store.commentNotifications = [];
            app.store.releaseNotifications = [];

            const promises = [];

            for (const item of items) {
                promises.push(
                    app.pb.collection(item.collectionName).update(item.id, {
                        read: true,
                    }, { requestKey: null }),
                );
            }

            await Promise.all(promises);

            data.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                app.checkApiError(err);
                data.isSaving = false;
            }
        }
    }

    return t.button(
        {
            type: "button",
            ariaLabel: app.attrs.tooltip("Mark all as read", "bottom"),
            hidden: () => !app.store.totalNotifications,
            disabled: () => data.isSaving,
            className: () => `btn sm circle success transparent ${data.isSaving ? "loading" : ""}`,
            onclick: () => {
                markAll();
            },
        },
        t.i({ className: "ri-check-double-line", ariaHidden: true }),
    );
}

function discussionNotificationCard(notification) {
    const projectName = notification.expand?.discussion?.expand?.category?.expand?.project?.name || "";
    const numberId = app.utils.partialId(notification.discussion);

    return t.a(
        {
            href: () => {
                if (!notification.expand?.discussion) {
                    return "#";
                }

                return "/" + [
                    encodeURIComponent(projectName),
                    "discussions",
                    numberId,
                ].join("/");
            },
            className: "notification-list-item discussion-notification",
        },
        t.figure(
            { className: "icon", ariaHidden: true },
            t.i({ className: "ri-question-answer-line" }),
        ),
        t.div(
            { className: "content" },
            () => {
                if (!notification.expand?.discussion) {
                    return `New discussion ${projectName}#${numberId}`;
                }

                const excerpt = app.utils.plainText(app.utils.renderMarkdown(
                    app.utils.truncate(notification.expand.discussion.content, 150),
                ));

                return [
                    t.div(
                        {
                            className: "description",
                            title: (el) => el.textContent,
                        },
                        `New discussion ${projectName}#${numberId} by `,
                        t.em(null, "@", notification.expand.discussion?.expand?.author?.username),
                    ),
                    t.div({ className: "excerpt" }, excerpt),
                ];
            },
        ),
        t.span({ className: "date" }, () => app.utils.sinceNow(notification.created)),
    );
}

function commentNotificationCard(notification) {
    const numberId = app.utils.partialId(notification.expand?.comment?.discussion);

    const projectName = notification.expand?.comment?.expand?.discussion?.expand?.category?.expand?.project?.name || "";

    return t.a(
        {
            href: () => {
                const hash = "#comment-" + encodeURIComponent(notification.comment);

                if (!notification.expand?.comment) {
                    return hash;
                }

                return "/" + [
                    encodeURIComponent(projectName),
                    "discussions",
                    numberId,
                ].join("/") + hash;
            },
            className: "notification-list-item comment-notification",
        },
        t.figure(
            { className: "icon", ariaHidden: true },
            t.i({ className: "ri-message-2-line" }),
        ),
        t.div(
            { className: "content" },
            () => {
                if (!notification.expand?.comment) {
                    return "New comment " + notification.comment;
                }

                const excerpt = app.utils.plainText(app.utils.renderMarkdown(
                    app.utils.truncate(notification.expand.comment.content, 150),
                ));

                return [
                    t.div(
                        {
                            className: "description",
                            title: (el) => el.textContent,
                        },
                        "New ",
                        notification.expand.comment.replyTo ? "reply" : "comment",
                        ` in ${projectName}#${numberId} by `,
                        t.em(null, "@", notification.expand.comment?.expand?.author?.username),
                    ),
                    t.div({ className: "excerpt" }, excerpt),
                ];
            },
        ),
        t.span({ className: "date" }, () => app.utils.sinceNow(notification.created)),
    );
}

function releaseNotificationCard(notification) {
    const projectName = notification.expand?.release?.expand?.channel?.expand?.repository?.expand?.project?.name || "";

    const repositoryName = notification.expand?.release?.expand?.channel?.expand?.repository?.name || "";

    return t.a(
        {
            href: () => {
                if (!notification.expand?.release) {
                    return "#";
                }

                const searchParams = "?expr=" + encodeURIComponent(
                    app.pb.filter("tag={:tag}", { tag: notification.expand.release.tag }),
                );

                return "/" + [
                    encodeURIComponent(projectName),
                    encodeURIComponent(repositoryName),
                    "releases",
                ].join("/") + searchParams;
            },
            className: "notification-list-item release-notification",
        },
        t.figure(
            { className: "icon", ariaHidden: true },
            t.i({ className: "ri-flag-2-line" }),
        ),
        t.div(
            { className: "content" },
            () => {
                if (!notification.expand?.release) {
                    return "New release " + notification.release;
                }

                const tag = notification.expand.release.tag;

                return `Released ${projectName}/${repositoryName} ${tag}`;
            },
        ),
        t.span({ className: "date" }, () => app.utils.sinceNow(notification.created)),
    );
}
