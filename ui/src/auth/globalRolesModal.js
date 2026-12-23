window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the instance-wide/global roles roster (project-less projectRoles
 * rows - e.g. who holds Admin).
 *
 * @example
 * ```js
 * app.modals.openGlobalRoles()
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openGlobalRoles = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    if (!app.store.hasGlobalPermission("grantGlobalRoles")) {
        console.warn("[openGlobalRoles] need a global grantGlobalRoles grant to use this method");
        return;
    }

    const modal = globalRolesModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

const perPage = 25;

function globalRolesModal(modalSettings) {
    const uniqueId = "globalRolesModal" + app.utils.randomString();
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

    function rolesFor(user) {
        return (user.expand?.projectRoles_via_user || []).filter((pr) => !pr.project);
    }

    async function loadUsers(reset = false) {
        data.isLoading = true;

        if (reset) {
            clearList();
        }

        try {
            let filter;

            const normalizedSearchTerm = data.searchTerm?.toLowerCase()?.trim();
            if (normalizedSearchTerm) {
                filter = app.pb.filter(
                    "(username~{:search} || name~{:search})",
                    { search: normalizedSearchTerm },
                );
            } else {
                // show only users with an existing global grant by default
                // (?= since a user can hold several projectRoles rows and we
                // need "any of them", not "all of them")
                filter = "projectRoles_via_user.project ?= ''";
            }

            const page = reset ? 1 : data.lastPage + 1;

            const result = await app.pb.collection("users").getList(page, perPage, {
                filter: filter,
                expand: "projectRoles_via_user.role",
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

    function openRoles(user) {
        app.modals.openMemberRoleUpsert(user, null, {
            onsave: () => {
                clearSearch();
                loadUsers(true);
            },
        });
    }

    const watchers = [
        watch(() => data.searchTerm, () => loadUsers(true)),
    ];

    loadUsers(true);

    modal = t.div(
        {
            pbEvent: "globalRolesModal",
            className: "modal global-roles-modal",
            onbeforeopen: (el) => {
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
                app.pb.cancelRequest(searchRequestKey);
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title" },
                "Global roles",
            ),
            t.button(
                {
                    type: "button",
                    className: "btn circle sm secondary transparent",
                    ariaLabel: app.attrs.tooltip("Close"),
                    onclick: () => app.modals.close(modal),
                },
                t.i({ className: "ri-close-line", ariaHidden: true }),
            ),
        ),
        t.div(
            { className: "modal-content" },
            t.div(
                { className: "grid" },
                t.div(
                    { className: "col-sm-12" },
                    t.p(
                        { className: "txt-hint m-b-10" },
                        "Project-less/instance-wide grants - e.g. who can create projects, appoint Project Managers anywhere, or grant further global roles.",
                    ),
                ),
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
                                placeholder: "Search users to grant a global role...",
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
                        { className: "list sm global-roles-list" },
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
                                        () => data.searchTerm ? "No users found" : "No global role holders yet",
                                    ),
                                );
                            }

                            return data.users.map((user) => {
                                const roles = rolesFor(user);

                                return t.div(
                                    { className: "list-item" },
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
                                        if (!roles.length) {
                                            return t.span({ className: "txt-hint txt-sm" }, "No global roles");
                                        }

                                        return roles.map((pr) => {
                                            return t.span({
                                                className: "label sm",
                                                textContent: pr.expand?.role?.name || "?",
                                            });
                                        });
                                    },
                                    t.nav(
                                        { className: "ctrls" },
                                        t.button(
                                            {
                                                type: "button",
                                                className: "btn sm circle secondary transparent",
                                                ariaLabel: app.attrs.tooltip("Edit global roles", "left"),
                                                onclick: () => openRoles(user),
                                            },
                                            t.i({ className: "ri-user-settings-line", ariaHidden: true }),
                                        ),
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
