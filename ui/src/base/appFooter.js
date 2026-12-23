export function appFooter() {
    return t.footer(
        {
            pbEvent: "appFooter",
            className: "app-footer",
        },
        t.nav(
            { className: "links-list ctrls" },
            // theme picker
            t.button(
                {
                    type: "button",
                    className: "list-item handle",
                    "html-popovertarget": "app-theme-dropdown",
                },
                t.i({ className: "ri-pallete-line", ariaHidden: true }),
                t.span({ className: "txt" }, "Theme: ", () => app.utils.sentenize(app.store.activeColorScheme, false)),
                t.i({ className: "ri-arrow-drop-down-fill", ariaHidden: true }),
                t.div(
                    {
                        id: "app-theme-dropdown",
                        className: "dropdown sm theme-dropdown",
                        popover: "auto",
                    },
                    t.button({
                        type: "button",
                        className: () => `dropdown-item ${app.store.activeColorScheme == "light" ? "active" : ""}`,
                        textContent: "Light",
                        onclick: (e) => {
                            e.target.closest(".dropdown")?.hidePopover();
                            app.store.userColorScheme = "light"
                        },
                    }),
                    t.button({
                        type: "button",
                        className: () => `dropdown-item ${app.store.activeColorScheme == "dark" ? "active" : ""}`,
                        textContent: "Dark (exp)",
                        onclick: (e) => {
                            e.target.closest(".dropdown")?.hidePopover();
                            app.store.userColorScheme = "dark"
                        },
                    })
                )
            ),

            // users moderation btn - removed: bans is now a superuser-only
            // collection (see docs/features/project-roles-rbac.md §8), no
            // role permission covers user moderation anymore, so this was
            // unreachable for every regular app user. Re-add once/if there's
            // a dedicated UI story for it.

            // global roles btn
            () => {
                if (!app.store.hasGlobalPermission("grantGlobalRoles")) {
                    return;
                }

                return t.button(
                    {
                        type: "button",
                        className: "list-item handle",
                        onclick: () => {
                            app.modals.openGlobalRoles();
                        },
                    },
                    t.i({ className: "ri-shield-user-line", ariaHidden: true }),
                    t.span({ className: "txt" }, "Global roles"),
                );
            },
        ),
        t.nav(
            { className: "links-list credits" },
            () => {
                return app.store.creditLinks.map((link) => {
                    function resolveLink(el) {
                        return (typeof link.href == "function" ? link.href(el) : link.href) || "";
                    }

                    return t.a(
                        {
                            ariaLabel: app.attrs.tooltip(() => link.tooltip || undefined),
                            href: (el) => resolveLink(el),
                            target: (el) => {
                                const href = resolveLink(el);
                                return !href.startsWith("mailto:") && !href.startsWith("/") ? "_blank" : undefined
                            },
                            rel: (el) => !resolveLink(el).startsWith("/") ? "noopener noreferrer" : undefined,
                            className: (el) => {
                                let isActive = false;
                                if (link.isActive) {
                                    isActive = link.isActive(el, resolveLink(el));
                                } else {
                                    isActive = app.utils.isActivePath(
                                        resolveLink(el),
                                        false,
                                    );
                                }
                                return `list-item ${link.className || ""} ${isActive ? "active" : ""}`;
                            },
                        },
                        () => {
                            if (link.icon) {
                                return t.i({ className: link.icon, ariaHidden: true });
                            }
                        },
                        () => {
                            if (link.label) {
                                return t.span({ className: "txt", textContent: link.label })
                            }
                        },
                    );
                });
            },
        ),
    );
}
