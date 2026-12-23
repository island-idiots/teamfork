window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens users moderation modal.
 *
 * @example
 * ```js
 * app.modals.openModerationModal()
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openModerationModal = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    // bans is now a superuser-only collection (see
    // docs/features/project-roles-rbac.md §8) - no role permission covers
    // user moderation, and the app UI never authenticates as an actual
    // PocketBase superuser, so this is unreachable until/unless there's a
    // dedicated UI story for it.
    console.warn("[openModerationModal] user moderation now requires superuser auth, which this app UI never holds");
    return;

    const modal = moderationModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

const perPage = 25;

function moderationModal(modalSettings) {
    const uniqueId = "moderationModal" + app.utils.randomString();
    const bansRequestKey = uniqueId + ":bans";
    const searchRequestKey = uniqueId + ":search";

    let modal;

    const data = store({
        isLoading: false,
        searchTerm: "",
        users: [],
        lastPage: 0,
        lastLoadCount: 0,
        get canLoadMore() {
            return data.lastLoadCount >= perPage;
        },
    });

    async function loadUsers(reset = false) {
        data.isLoading = true;

        if (reset) {
            clearList();
        }

        try {
            let filter, sort;

            const normalizedSearchTerm = data.searchTerm?.toLowerCase()?.trim();
            if (normalizedSearchTerm) {
                sort: "@rowid";
                filter = app.pb.filter(
                    "(username~{:search} || name~{:search})",
                    { "search": normalizedSearchTerm },
                );
            } else {
                // show only banned users
                filter = app.pb.filter(
                    "bans_via_user.id ?!= '' && (bans_via_user.until ?= '' || bans_via_user.until ?> {:now})",
                    { now: (new Date()).toISOString().replace("T", " ") },
                );
                sort: "-bans_via_user.created";
            }

            const page = reset ? 1 : data.lastPage + 1;

            const result = await app.pb.collection("users").getList(page, perPage, {
                sort: sort,
                filter: filter,
                expand: "bans_via_user",
                requestKey: searchRequestKey,
            });

            if (result.page == 1) {
                clearList();
            }

            data.lastPage = result.page;
            data.lastLoadCount = result.items.length;

            for (let i = 0; i < result.items.length; i++) {
                app.utils.pushOrReplaceObject(data.users, result.items[i]);

                // yield to main
                if (i > 1 && i % 20 == 0) {
                    await new Promise((r) => setTimeout(r, 0));
                }
            }

            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    async function clearList() {
        data.users = [];
        data.lastPage = 0;
        data.lastLoadCount = 0;
    }

    function clearSearch() {
        data.searchTerm = "";
    }

    const watchers = [
        watch(() => data.searchTerm, (newVal, oldVal) => {
            loadUsers(true);
        }),
    ];

    modal = t.div(
        {
            pbEvent: "moderationModal",
            className: "modal moderation-modal",
            onbeforeopen: () => {
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                return modalSettings.onbeforeclose?.(el, forceClosed);
            },
            onafterclose: (el) => {
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
                app.pb.cancelRequest(bansRequestKey);
                app.pb.cancelRequest(searchRequestKey);
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title" },
                "Users moderation",
            ),
        ),
        t.div(
            { className: "modal-content" },
            t.div(
                { className: "grid" },
                // search
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "users-searchbar fields" },
                        t.div(
                            { className: "field addon p-l-5" },
                            t.i({ className: "ri-search-line txt-disabled p-l-10 p-r-5", ariaHidden: true }),
                        ),
                        t.div(
                            { className: "field" },
                            t.input({
                                type: "text",
                                className: "p-l-10",
                                placeholder: "Search users to ban...",
                                value: () => data.searchTerm,
                                oninput: (e) => data.searchTerm = e.target.value,
                            }),
                        ),
                        t.div(
                            {
                                hidden: () => !data.searchTerm,
                                className: "field addon p-r-5 p-l-0",
                            },
                            t.button({
                                type: "button",
                                className: "btn secondary transparent sm",
                                textContent: "Clear",
                                onclick: () => clearSearch(),
                            }),
                        ),
                    ),
                ),
                // users list
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "list sm banned-users-list" },
                        () => {
                            if (data.isLoading && !data.users.length) {
                                return t.div(
                                    { className: "list-item" },
                                    t.figure({ className: "thumb sm circle" }),
                                    t.span({ className: "skeleton-loader" }),
                                );
                            }

                            if (!data.users.length) {
                                return t.div(
                                    { className: "list-item" },
                                    t.span(
                                        { className: "txt-hint p-5" },
                                        () => data.searchTerm ? "No users found" : "No banned users",
                                    ),
                                    t.button({
                                        hidden: () => !data.searchTerm,
                                        className: "btn secondary outline sm",
                                        textContent: "Clear search",
                                        onclick: () => clearSearch(),
                                    }),
                                );
                            }

                            return data.users.map((user) => {
                                return t.div(
                                    {
                                        rid: user.__raw?.id + user.__raw?.expand?.bans_via_user?.updated,
                                        className: "list-item",
                                    },
                                    app.components.userAvatar({
                                        user: user,
                                        className: "sm",
                                    }),
                                    t.strong({ className: "name" }, user.username),
                                    () => {
                                        if (user.name) {
                                            return t.small({ className: "name" }, user.name);
                                        }
                                    },
                                    () => {
                                        if (!user.expand.bans_via_user?.id) {
                                            return;
                                        }

                                        const infoLines = [];

                                        if (user.expand.bans_via_user.until) {
                                            const date = app.utils.toLocalDatetime(user.expand.bans_via_user.until);
                                            infoLines.push(`Banned until ${date}`);
                                        }

                                        if (user.expand.bans_via_user.note) {
                                            infoLines.push(user.expand.bans_via_user.note);
                                        }

                                        return [
                                            t.span({
                                                className: "label danger sm",
                                                textContent: "banned",
                                            }),
                                            t.i({
                                                hidden: () => !infoLines.length,
                                                className: "ri-information-line link-hint",
                                                ariaLabel: app.attrs.tooltip(infoLines.join("\n")),
                                            }),
                                        ];
                                    },
                                    t.nav(
                                        { className: "ctrls" },
                                        () => {
                                            if (user.expand.bans_via_user?.id) {
                                                return t.button(
                                                    {
                                                        type: "button",
                                                        className: "btn sm circle secondary transparent",
                                                        ariaLabel: app.attrs.tooltip("Ban settings", "left"),
                                                        onclick: () => {
                                                            app.modals.openBanUpsert(user, {
                                                                ondelete: () => {
                                                                    clearSearch();
                                                                    loadUsers(true);
                                                                },
                                                                onsave: () => {
                                                                    clearSearch();
                                                                    loadUsers(true);
                                                                },
                                                            });
                                                        },
                                                    },
                                                    t.i({ className: "ri-spam-3-line", ariaHidden: true }),
                                                );
                                            }

                                            return t.button(
                                                {
                                                    type: "button",
                                                    className: "btn sm circle danger transparent",
                                                    ariaLabel: app.attrs.tooltip("Ban user", "left"),
                                                    onclick: () => {
                                                        app.modals.openBanUpsert(user, {
                                                            onsave: () => {
                                                                clearSearch();
                                                                loadUsers(true);
                                                            },
                                                        });
                                                    },
                                                },
                                                t.i({ className: "ri-spam-3-fill", ariaHidden: true }),
                                            );
                                        },
                                    ),
                                );
                            });
                        },
                        // load more
                        () => {
                            if (!data.canLoadMore) {
                                return;
                            }

                            return t.button(
                                {
                                    type: "button",
                                    className: () => `btn lg secondary full-width ${data.isLoading ? "loading" : ""}`,
                                    disabled: () => data.isLoading,
                                    onclick: () => loadUsers(),
                                },
                                t.span({ className: "txt" }, "Load more"),
                            );
                        },
                    ),
                ),
            ),
        ),
        t.footer(
            { className: "modal-footer" },
            t.button(
                {
                    type: "button",
                    className: "btn transparent m-r-auto",
                    onclick: () => app.modals.close(modal),
                },
                t.span({ className: "txt" }, "Close"),
            ),
        ),
    );

    return modal;
}
