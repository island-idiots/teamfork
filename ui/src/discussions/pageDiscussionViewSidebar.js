import { pageData } from "./pageDiscussionViewStore";

export function pageDiscussionViewSidebar() {
    return t.aside(
        { className: "page-sidebar discussion-view-sidebar" },
        t.nav(
            { className: "sidebar-menu" },
            t.div(
                { className: "menu-content" },
                () => {
                    // discussions list with filter
                    const prevAbsoluteURL = navigation.entries()[navigation.currentEntry.index - 1]?.url;
                    if (prevAbsoluteURL?.includes(app.store.activeProjectDiscussionsURL + "?")) {
                        return t.a(
                            {
                                href: prevAbsoluteURL,
                                className: "menu-item link-prev",
                            },
                            t.i({ className: "ri-arrow-left-line", ariaHidden: true }),
                            t.span({ className: "txt", textContent: "Back to list" }),
                        );
                    }

                    return t.a(
                        {
                            href: () => app.store.activeProjectDiscussionsURL,
                            className: "menu-item link-prev",
                        },
                        t.i({ className: "ri-arrow-left-line", ariaHidden: true }),
                        t.span({ className: "txt", textContent: "All discussions" }),
                    );
                },
            ),
        ),
        t.nav(
            { className: "sidebar-menu secondary sidebar-menu-category" },
            t.h6(
                { className: "menu-title" },
                t.span({ className: "txt" }, "Category"),
                () => {
                    if (app.store.hasMaintainerAuth) {
                        return categoryChangeBtn(pageData.discussion);
                    }
                },
            ),
            t.div(
                { className: "menu-content" },
                t.a(
                    {
                        className: "menu-item",
                        href: () => `${app.store.activeProjectDiscussionsURL}?category=${encodeURIComponent(pageData.category?.name)}`,
                        title: () => `${pageData.category?.name} discussions`,
                    },
                    t.i({ className: () => pageData.category?.icon, ariaHidden: true }),
                    t.span({ className: "txt" }, () => pageData.category?.name),
                ),
            ),
        ),
        t.nav(
            {
                hidden: () => !app.store.activeProjectLabels.length || (!app.store.hasMaintainerAuth && !pageData.discussion?.labels.length),
                className: "sidebar-menu secondary sidebar-menu-labels",
            },
            t.h6(
                { className: "menu-title" },
                t.span({ className: "txt" }, "Labels"),
                () => {
                    if (app.store.hasMaintainerAuth) {
                        return labelsChangeBtn(pageData.discussion);
                    }
                },
            ),
            t.div(
                { className: "menu-content" },
                t.div(
                    { className: "labels-list" },
                    () => {
                        if (!pageData.labels?.length) {
                            return t.em({ className: "txt-disabled" }, "No assigned labels");
                        }

                        return pageData.labels?.map((label) => {
                            return t.a({
                                href: () => `${app.store.activeProjectDiscussionsURL}?labels=${encodeURIComponent(label.name)}`,
                                className: () => `label sm handle ${app.utils.isDark(label.color) ? "dark" : "light"}`,
                                style: () => `--color:${label.color}`,
                                textContent: () => label.name,
                            });
                        });
                    },
                ),
            ),
        ),
        t.nav(
            {
                hidden: () => !app.store.user?.id,
                className: "sidebar-menu secondary sidebar-menu-actions",
            },
            t.h6({ className: "menu-title" }, "Actions"),
            t.div(
                { className: "menu-content" },
                () => {
                    if (app.store.user?.id) {
                        return watchDiscussionBtn(pageData.discussion);
                    }
                },
                () => {
                    if (app.store.hasMaintainerAuth) {
                        return pinDiscussionBtn(pageData.discussion);
                    }
                },
                () => {
                    if (
                        !app.store.hasMaintainerAuth
                        && app.store.user?.id != pageData.discussion?.author
                    ) {
                        return;
                    }

                    return t.div(
                        { className: "btns full-width m-t-5" },
                        () => closeDiscussionBtn(pageData.discussion),
                        () => {
                            if (!app.store.hasMaintainerAuth) {
                                return;
                            }

                            return [
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn sm outline secondary shrink p-l-10 p-r-10",
                                        title: "More actions",
                                        onclick: (e) => {
                                            const dropdown = document.getElementById(
                                                pageData.discussion.id + "actions-dropdown",
                                            );
                                            if (dropdown?.checkVisibility()) {
                                                dropdown.hidePopover();
                                            } else {
                                                dropdown?.togglePopover({
                                                    source: e.target.closest(".btns"),
                                                });
                                            }
                                        },
                                    },
                                    t.i({ className: "ri-arrow-down-s-line", ariaHidden: true }),
                                ),
                                t.div(
                                    {
                                        id: () => pageData.discussion.id + "actions-dropdown",
                                        className: "dropdown discussion-actions-dropdown",
                                        popover: "auto",
                                    },
                                    () => lockDiscussionBtn(pageData.discussion),
                                    () => privateDiscussionBtn(pageData.discussion),
                                    t.hr(),
                                    () => deleteDiscussionBtn(pageData.discussion),
                                ),
                            ];
                        },
                    );
                },
            ),
        ),
    );
}

function categoryChangeBtn(discussion) {
    const data = store({
        isSaving: false,
    });

    async function save(category) {
        if (data.isSaving) {
            return;
        }

        data.isSaving = true;

        try {
            document.activeElement?.blur(); // prevent tooltip flickering

            const record = await app.pb.collection("discussions").update(discussion.id, {
                category: category.id,
            }, {
                requestKey: "categoryChange",
                expand: app.utils.defaultDiscussionExpand,
            });

            dropdown?.hidePopover();

            Object.assign(discussion, record);

            app.toasts.success(`Discussion moved to ${category.name}.`, { key: "categoryChange" });

            data.isSaving = false;
        } catch (err) {
            if (!err?.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    const dropdown = t.div(
        {
            className: "dropdown left category-change-dropdown",
            popover: "auto",
        },
        () => {
            return app.store.activeProjectCategories.map((category) => {
                return t.button(
                    {
                        type: "button",
                        className: () => `dropdown-item ${discussion.category == category.id ? "active" : ""}`,
                        inert: () => data.isSaving,
                        onclick: () => save(category),
                    },
                    t.i({ className: () => category.icon }),
                    t.span({ className: "txt" }, () => category.name),
                );
            });
        },
    );

    return [
        t.button(
            {
                type: "button",
                className: "link-hint category-change-btn",
                ariaLabel: app.attrs.tooltip("Change category"),
                onclick: (e) => {
                    if (dropdown.checkVisibility()) {
                        dropdown.hidePopover();
                    } else {
                        dropdown.showPopover({
                            source: e.target.closest(".menu-title") || e.target,
                        });
                    }
                },
            },
            t.i({ className: "ri-pencil-line txt-sm", ariaHidden: true }),
        ),
        dropdown,
    ];
}

function labelsChangeBtn(discussion) {
    const data = store({
        isSaving: false,
    });

    function toggleLabel(label) {
        const labels = discussion.labels || [];

        const foundIndex = labels.indexOf(label.id);
        if (foundIndex >= 0) {
            labels.splice(foundIndex, 1);
        } else {
            labels.push(label.id);
        }

        // reorder based on the project settings
        discussion.labels = app.store.activeProjectLabels.filter((l) => labels.includes(l.id)).map((l) => l.id);

        save();
    }

    async function save(labels) {
        if (data.isSaving) {
            return;
        }

        data.isSaving = true;

        try {
            const record = await app.pb.collection("discussions").update(discussion.id, {
                labels: discussion.labels,
            }, {
                requestKey: "discussionLabelsUpdate",
                expand: app.utils.defaultDiscussionExpand,
            });

            Object.assign(discussion, record);

            data.isSaving = false;
        } catch (err) {
            if (!err?.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    const dropdown = t.div(
        {
            className: "dropdown left up labels-change-dropdown",
            popover: "auto",
        },
        t.div(
            {
                className: "labels-list",
                inert: () => data.isSaving,
            },
            () => {
                return app.store.activeProjectLabels.map((label) => {
                    return t.button({
                        type: "button",
                        title: "Toggle label",
                        className: () => `label sm handle ${app.utils.isDark(label.color) ? "dark" : "light"} ${discussion.labels.includes(label.id) ? "active" : ""}`,
                        style: () => `--color:${label.color}`,
                        textContent: () => label.name,
                        onclick: (e) => {
                            toggleLabel(label);
                        },
                    });
                });
            },
        ),
    );

    return [
        t.button(
            {
                type: "button",
                className: "link-hint label-change-btn",
                ariaLabel: app.attrs.tooltip("Change labels"),
                onclick: (e) => {
                    if (dropdown.checkVisibility()) {
                        dropdown.hidePopover();
                    } else {
                        dropdown.showPopover({
                            source: e.target.closest(".menu-title") || e.target,
                        });
                    }
                },
            },
            t.i({ className: "ri-pencil-line txt-sm", ariaHidden: true }),
        ),
        dropdown,
    ];
}

function privateDiscussionBtn(discussion) {
    const data = store({
        isSaving: false,
    });

    async function togglePrivate() {
        data.isSaving = true;

        try {
            const updated = await app.pb.collection("discussions").update(discussion.id, {
                private: !discussion.private,
            }, {
                requestKey: "togglePrivate",
                expand: app.utils.defaultDiscussionExpand,
            });

            Object.assign(discussion, updated);

            app.toasts.success(
                `Changed discussion #${app.utils.partialId(discussion.id)} visibility to ${updated.private ? "private" : "public"}.`,
                { key: "togglePrivate" },
            );

            data.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    function confirmTogglePrivate() {
        // outside the reactive function to avoid unwanted updates while closing
        const isPrivate = !!discussion.private;
        const newVisibility = isPrivate ? "public" : "private";

        app.modals.confirm(
            t.div(
                { className: "txt-center" },
                t.h5(null, `Do you really want to change the discussion visibility to ${newVisibility}?`),
                () => {
                    if (isPrivate) {
                        return t.p(
                            { className: "txt-bold" },
                            "Note that everyone will be able to access the discussion.",
                        );
                    }

                    return t.p(
                        { className: "txt-bold" },
                        "Note that only maintainers and the discussion's author will be able to access it.",
                    );
                },
            ),
            () => togglePrivate(),
            null,
            { yesButton: `Change to ${newVisibility}` },
        );
    }

    return t.button(
        {
            type: "button",
            className: "dropdown-item",
            disabled: () => data.isSaving,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();
                confirmTogglePrivate();
            },
        },
        () => {
            if (discussion.private) {
                return [
                    t.i({ className: "ri-global-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Change to public"),
                ];
            }

            return [
                t.i({ className: "ri-shield-user-line", ariaHidden: true }),
                t.span({ className: "txt" }, "Change to private"),
            ];
        },
    );
}

function lockDiscussionBtn(discussion) {
    const data = store({
        isSaving: false,
    });

    async function toggleLocked() {
        data.isSaving = true;

        try {
            const updated = await app.pb.collection("discussions").update(discussion.id, {
                locked: !discussion.locked,
            }, {
                requestKey: "toggleLocked",
                expand: app.utils.defaultDiscussionExpand,
            });

            Object.assign(discussion, updated);

            app.toasts.success(
                `${updated.locked ? "Locked" : "Unlocked"} discussion #${app.utils.partialId(discussion.id)}.`,
                {
                    key: "toggleLocked",
                },
            );

            data.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    return t.button(
        {
            type: "button",
            className: "dropdown-item",
            disabled: () => data.isSaving,
            onclick: () => toggleLocked(),
        },
        () => {
            if (discussion.locked) {
                return [
                    t.i({ className: "ri-lock-unlock-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Unlock discussion"),
                ];
            }

            return [
                t.i({ className: "ri-lock-line", ariaHidden: true }),
                t.span({ className: "txt" }, "Lock discussion"),
            ];
        },
    );
}

function watchDiscussionBtn(discussion) {
    const data = store({
        isSaving: false,
        isLoading: false,
        watcher: null,
        get implicitWatch() {
            const notificationSettings = app.store.user?.expand?.notificationSettings_via_user
            if (!notificationSettings?.id) {
                return false
            }

            return notificationSettings.implicitWatch && (
                notificationSettings.projects?.includes(app.store.activeProject.id) ||
                notificationSettings.categories?.includes(discussion.category) ||
                !!(discussion.labels?.length && notificationSettings.labels?.find((l) => discussion.labels.includes(l)))
            )
        },
        get isWatching() {
            // has explicit watch preference
            if (data.watcher?.id) {
                return data.watcher.active
            }

            return data.implicitWatch
        }
    });

    let unsubscribeFunc;

    async function loadWatchState() {
        if (!app.store.user?.id) {
            return;
        }

        data.isLoading = true;

        try {
            unsubscribeFunc?.();
            unsubscribeFunc = await app.pb.collection("discussionWatchers").subscribe("*", (e) => {
                if (
                    e.record.discussion != discussion.id
                    || e.record.user != app.store.user?.id
                ) {
                    return;
                }

                if (e.action == "delete") {
                    data.watcher = null;
                } else {
                    data.watcher = e.record;
                }
            });

            const found = await app.pb.collection("discussionWatchers").getFullList({
                requestKey: "watchState",
                filter: app.pb.filter("discussion={:discussionId} && user={:userId}", {
                    discussionId: discussion.id,
                    userId: app.store.user.id,
                }),
            });

            data.watcher = found[0];
            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isLoading = false;
                app.checkApiError(err);
            }
        }
    }

    async function toggleWatch() {
        if (data.isLoading || !app.store.user?.id) {
            return;
        }

        data.isSaving = true;

        try {
            const requestKey = "toggleWatch";

            const payload = {
                discussion: discussion.id,
                user: app.store.user.id,
                active: !data.isWatching,
            };

            if (data.watcher?.id) {
                data.watcher = await app.pb.collection("discussionWatchers").update(data.watcher.id, payload, {
                    requestKey,
                });
            } else {
                data.watcher = await app.pb.collection("discussionWatchers").create(payload, { requestKey });
            }

            if (data.watcher.active) {
                app.toasts.success(`Started watching discussion #${app.utils.partialId(discussion.id)}.`, {
                    key: requestKey,
                });
            } else {
                app.toasts.success(`No longer watching discussion #${app.utils.partialId(discussion.id)}.`, {
                    key: requestKey,
                });
            }

            data.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    const watchers = [
        watch(() => app.store.user?.id, (newVal) => {
            if (newVal) {
                loadWatchState();
            }
        }),
    ];

    return t.button(
        {
            type: "button",
            className: "menu-item",
            disabled: () => data.isLoading || data.isSaving,
            onclick: () => toggleWatch(),
            onunmount: () => {
                unsubscribeFunc?.();
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (data.isWatching) {
                return [
                    t.i({ className: "ri-eye-off-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Unwatch discussion"),
                ];
            }

            return [
                t.i({ className: "ri-eye-line", ariaHidden: true }),
                t.span({ className: "txt" }, "Watch discussion"),
            ];
        },
    );
}

function closeDiscussionBtn(discussion) {
    const data = store({
        isSaving: false,
    });

    async function toggleClosed() {
        data.isSaving = true;

        try {
            const updated = await app.pb.collection("discussions").update(discussion.id, {
                closed: !discussion.closed,
            }, {
                requestKey: "toggleClosed",
                expand: app.utils.defaultDiscussionExpand,
            });

            Object.assign(discussion, updated);

            app.toasts.success(
                `${discussion.closed ? "Closed" : "Reopened"} discussion #${app.utils.partialId(discussion.id)}.`,
                { key: "toggleClosed" },
            );

            data.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    return t.button(
        {
            type: "button",
            className: "btn sm outline secondary",
            "html-loading": () => data.isSaving,
            disabled: () => data.isSaving,
            onclick: (e) => toggleClosed(),
        },
        t.span({
            className: () => `txt ${discussion.closed ? "txt-success" : ""}`,
            textContent: () => discussion.closed ? "Reopen discussion" : "Close discussion",
        }),
    );
}

function deleteDiscussionBtn(discussion) {
    const data = store({
        isDeleting: false,
    });

    async function deleteDiscussion() {
        data.isDeleting = true;

        try {
            await app.pb.collection("discussions").delete(discussion.id);

            app.toasts.success(`Successfully deleted discussion #${app.utils.partialId(discussion.id)}.`);

            data.isDeleting = false;

            window.location.replace(app.store.activeProjectDiscussionsURL);
        } catch (err) {
            if (!err.isAbort) {
                data.isDeleting = false;
                app.checkApiError(err);
            }
        }
    }

    return t.button(
        {
            type: "button",
            className: "dropdown-item txt-danger",
            disabled: () => data.isDeleting,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();

                app.modals.confirm(
                    "Do you really want to delete the discussion and all of its comments?",
                    () => deleteDiscussion(),
                    null,
                    { yesButton: "Yes, delete" },
                );
            },
        },
        t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
        t.span({ className: "txt" }, "Delete discussion"),
    );
}

function pinDiscussionBtn(discussion) {
    const data = store({
        isSaving: false,
        get isPinned() {
            return app.store.activeProject.pinnedDiscussions?.includes(discussion.id);
        },
        get hasReachedPinLimit() {
            return app.store.activeProject.pinnedDiscussions.length >= 5;
        },
    });

    async function togglePin() {
        data.isSaving = true;

        try {
            const pinned = app.store.activeProject.pinnedDiscussions || [];

            const foundIndex = pinned.indexOf(discussion.id);
            if (foundIndex >= 0) {
                pinned.splice(foundIndex, 1);
            } else {
                pinned.push(discussion.id);
            }

            await app.pb.collection("projects").update(app.store.activeProject.id, {
                pinnedDiscussions: pinned,
            }, { requestKey: "togglePin" });

            app.toasts.success(
                `${foundIndex == -1 ? "Pinned" : "Unpinned"} discussion #${app.utils.partialId(discussion.id)}.`,
                { key: "togglePin" },
            );

            data.isSaving = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    return t.button(
        {
            type: "button",
            className: "menu-item",
            disabled: () => data.isSaving || (!data.isPinned && data.hasReachedPinLimit),
            onclick: () => togglePin(),
            ariaDescription: app.attrs.tooltip(() => {
                if (!data.isPinned && data.hasReachedPinLimit) {
                    return "Too many pins.\nPlease unpin some of the other discussions.";
                }
            }),
        },
        () => {
            if (data.isPinned) {
                return [
                    t.i({ className: "ri-unpin-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Unpin discussion"),
                ];
            }

            return [
                t.i({ className: "ri-pushpin-line", ariaHidden: true }),
                t.span({ className: "txt" }, "Pin discussion"),
            ];
        },
    );
}
