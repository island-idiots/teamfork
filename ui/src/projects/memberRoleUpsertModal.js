window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the role checklist for a single user on a single project (or, when
 * `project` is omitted/null, the user's project-less/global roles).
 *
 * Which checkboxes are actually toggleable depends on the signed-in user's
 * own permissions (see docs/features/project-roles-rbac.md §4.2):
 * - holding manageMembers on `project` (or grantGlobalRoles when `project`
 *   is null) unlocks every role.
 * - holding only the global assignProjectManagers grant (per-project mode
 *   only) unlocks just the "Project Manager" role - every other checkbox
 *   is shown but disabled.
 * - otherwise every checkbox is disabled (read-only view).
 *
 * @example
 * ```js
 * app.modals.openMemberRoleUpsert(user, project)
 * app.modals.openMemberRoleUpsert(user, null) // global roles
 * ```
 *
 * @param {Object}      user
 * @param {Object|null} [project]
 * @param {Object}      [modalSettings]
 */
window.app.modals.openMemberRoleUpsert = function(user, project, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // record specific events
    onsave: null, // function(user, projectRoleRows) {},
}) {
    app.store.errors = null; // reset

    const modal = memberRoleUpsertModal(user, project, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function memberRoleUpsertModal(user, project, modalSettings) {
    const formId = "memberRoleModal" + app.utils.randomString();

    let modal;

    const modalData = store({
        isLoading: true,
        isSaving: false,
        catalogRoles: [],
        originalRows: [],
        selectedRoleIds: new Set(),
        get canManageAny() {
            return project
                ? app.store.hasProjectPermission("manageMembers", project.id)
                : app.store.hasGlobalPermission("grantGlobalRoles");
        },
        // per-project only: a global assignProjectManagers grant lets its
        // holder toggle *just* the Project Manager role, even without
        // manageMembers on this specific project
        get canOnlyAssignProjectManager() {
            return !!project
                && !modalData.canManageAny
                && app.store.hasGlobalPermission("assignProjectManagers");
        },
        get hasChanges() {
            if (modalData.selectedRoleIds.size != modalData.originalRows.length) {
                return true;
            }
            return modalData.originalRows.some((r) => !modalData.selectedRoleIds.has(r.role));
        },
        get isBusy() {
            return modalData.isLoading || modalData.isSaving;
        },
    });

    function canToggle(role) {
        if (modalData.canManageAny) {
            return true;
        }
        return modalData.canOnlyAssignProjectManager && role.name == "Project Manager";
    }

    async function init() {
        modalData.isLoading = true;

        try {
            const [roles, rows] = await Promise.all([
                app.utils.loadRolesCatalog(),
                app.pb.collection("projectRoles").getFullList({
                    filter: app.pb.filter("project={:project} && user={:user}", {
                        project: project?.id || "",
                        user: user.id,
                    }),
                    requestKey: formId + ":rows",
                }),
            ]);

            // always keep whatever role(s) the user already holds visible/
            // removable here, even if it'd otherwise be filtered out of the
            // picker (e.g. a global-only role somehow assigned per-project)
            const heldRoleIds = new Set(rows.map((r) => r.role));
            modalData.catalogRoles = project
                ? roles.filter((r) => heldRoleIds.has(r.id) || !app.utils.isRoleGlobalOnly(r))
                : roles.filter((r) => heldRoleIds.has(r.id) || app.utils.isRoleGlobalMeaningful(r));
            modalData.originalRows = rows;
            modalData.selectedRoleIds = new Set(rows.map((r) => r.role));

            modalData.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                modalData.isLoading = false;
                setTimeout(() => app.modals.close(modal, true), 0);
            }
        }
    }

    function toggleRole(role) {
        if (!canToggle(role)) {
            return;
        }

        if (modalData.selectedRoleIds.has(role.id)) {
            modalData.selectedRoleIds.delete(role.id);
        } else {
            modalData.selectedRoleIds.add(role.id);
        }

        // force reactive update (Set mutations aren't tracked in place)
        modalData.selectedRoleIds = new Set(modalData.selectedRoleIds);
    }

    async function save() {
        if (modalData.isBusy || !modalData.hasChanges) {
            return;
        }

        modalData.isSaving = true;

        try {
            const newRels = [];
            for (const roleId of modalData.selectedRoleIds) {
                const existing = modalData.originalRows.find((r) => r.role == roleId);
                newRels.push(existing || {
                    project: project?.id || "",
                    user: user.id,
                    role: roleId,
                });
            }

            await app.saveRelations("projectRoles", modalData.originalRows, newRels);

            modalSettings.onsave?.(user, newRels);

            app.toasts.success(`Updated roles for ${user.username}.`);

            modalData.isSaving = false;

            app.modals.close(modal, true);
        } catch (err) {
            if (!err.isAbort) {
                app.checkApiError(err);
                modalData.isSaving = false;
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "memberRoleUpsertModal",
            className: "modal popup member-role-upsert-modal",
            inert: () => modalData.isSaving,
            onbeforeopen: (el) => {
                init();
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (forceClosed) {
                    return modalSettings.onbeforeclose?.(el, forceClosed);
                }

                if (modalData.isBusy) {
                    return false;
                }

                if (!modalData.hasChanges) {
                    return modalSettings.onbeforeclose?.(el, forceClosed);
                }

                return new Promise((r) => {
                    app.modals.confirm(
                        "You have unsaved changes. Do you really want to discard them?",
                        () => r(modalSettings.onbeforeclose?.(el, forceClosed)),
                        () => r(false),
                        { yesButton: "Yes, discard" },
                    );
                });
            },
            onafterclose: (el) => {
                app.pb.cancelRequest(formId + ":rows");
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title inline-flex" },
                t.span({ className: "txt" }, () => project ? "Project roles for" : "Global roles for"),
                app.components.userAvatar({ user: user, className: "xs" }),
                t.span({ className: "txt" }, user.username),
            ),
            t.button(
                {
                    type: "button",
                    className: "btn circle sm secondary transparent",
                    ariaLabel: app.attrs.tooltip("Close"),
                    disabled: () => modalData.isSaving,
                    onclick: () => app.modals.close(modal),
                },
                t.i({ className: "ri-close-line", ariaHidden: true }),
            ),
        ),
        t.div(
            { className: "modal-content" },
            () => {
                if (modalData.isLoading) {
                    return t.div(
                        { className: "list sm" },
                        t.div({ className: "list-item" }, t.span({ className: "skeleton-loader" })),
                        t.div({ className: "list-item" }, t.span({ className: "skeleton-loader" })),
                        t.div({ className: "list-item" }, t.span({ className: "skeleton-loader" })),
                    );
                }

                if (!project) {
                    return t.p(
                        { className: "txt-hint m-b-10" },
                        "Only the permissions below have any effect on a project-less role - everything else a role might also grant is scoped to a specific project and is ignored here.",
                    );
                }

                return [];
            },
            () => {
                if (modalData.isLoading) {
                    return;
                }

                return t.div(
                    { className: "list sm member-role-list" },
                    modalData.catalogRoles.map((role) => {
                        const checkboxId = formId + "." + role.id;
                        const toggleable = canToggle(role);

                        return t.div(
                            { className: "list-item" },
                            t.input({
                                id: checkboxId,
                                type: "checkbox",
                                className: "switch",
                                disabled: () => !toggleable,
                                checked: () => modalData.selectedRoleIds.has(role.id),
                                onchange: () => toggleRole(role),
                            }),
                            t.label(
                                {
                                    htmlFor: checkboxId,
                                    className: "flex-fill",
                                },
                                t.strong({ className: "name" }, role.name),
                                t.div(
                                    { className: "txt-sm txt-hint" },
                                    app.utils.rolePermissionsSummary(role),
                                ),
                            ),
                        );
                    }),
                );
            },
        ),
        t.footer(
            { className: "modal-footer" },
            t.button(
                {
                    type: "button",
                    className: "btn transparent m-r-auto",
                    disabled: () => modalData.isSaving,
                    onclick: () => app.modals.close(modal),
                },
                t.span({ className: "txt" }, "Close"),
            ),
            t.button(
                {
                    type: "button",
                    className: () => `btn expanded ${modalData.isSaving ? "loading" : ""}`,
                    disabled: () => modalData.isBusy || !modalData.hasChanges,
                    onclick: () => save(),
                },
                t.span({ className: "txt" }, "Save changes"),
            ),
        ),
    );

    return modal;
}
