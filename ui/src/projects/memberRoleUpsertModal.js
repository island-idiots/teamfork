window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the role picker for a single user on a single project (or, when
 * `project` is omitted/null, the user's project-less/global role). A user
 * holds at most one role per project (and, independently, at most one
 * global role) - see docs/features/project-roles-rbac.md §2/§4.2 - so this
 * is a single-select, not a checklist.
 *
 * Which options are actually selectable depends on the signed-in user's own
 * permissions (see docs/features/project-roles-rbac.md §4.2):
 * - holding manageMembers on `project` (or grantGlobalRoles when `project`
 *   is null) unlocks every role, including removing the user entirely.
 * - holding only the global assignProjectManagers grant (per-project mode
 *   only) unlocks just the "Project Manager" option - every other option
 *   (including removal) is shown but disabled.
 * - otherwise every option is disabled (read-only view).
 *
 * @example
 * ```js
 * app.modals.openMemberRoleUpsert(user, project)
 * app.modals.openMemberRoleUpsert(user, null) // global role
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
    onsave: null, // function(user, projectRoleRowOrNull) {},
}) {
    app.store.errors = null; // reset

    const modal = memberRoleUpsertModal(user, project, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

const NO_ROLE = ""; // sentinel for "remove from project" / "no global role"

function memberRoleUpsertModal(user, project, modalSettings) {
    const formId = "memberRoleModal" + app.utils.randomString();

    let modal;

    const modalData = store({
        isLoading: true,
        isSaving: false,
        catalogRoles: [],
        originalRow: null,
        selectedRoleId: NO_ROLE,
        get canManageAny() {
            return project
                ? app.store.hasProjectPermission("manageMembers", project.id)
                : app.store.hasGlobalPermission("grantGlobalRoles");
        },
        // per-project only: a global assignProjectManagers grant lets its
        // holder select *just* the Project Manager role, even without
        // manageMembers on this specific project
        get canOnlyAssignProjectManager() {
            return !!project
                && !modalData.canManageAny
                && app.store.hasGlobalPermission("assignProjectManagers");
        },
        get hasChanges() {
            return modalData.selectedRoleId != (modalData.originalRow?.role || NO_ROLE);
        },
        get isBusy() {
            return modalData.isLoading || modalData.isSaving;
        },
    });

    function canSelect(roleId) {
        if (modalData.canManageAny) {
            return true;
        }

        if (!modalData.canOnlyAssignProjectManager || roleId == NO_ROLE) {
            return false;
        }

        const role = modalData.catalogRoles.find((r) => r.id == roleId);
        return role?.name == "Project Manager";
    }

    async function init() {
        modalData.isLoading = true;

        try {
            const [roles, row] = await Promise.all([
                app.utils.loadRolesCatalog(),
                app.pb.collection("projectRoles").getFirstListItem(
                    app.pb.filter("project={:project} && user={:user}", {
                        project: project?.id || "",
                        user: user.id,
                    }),
                    { requestKey: formId + ":row" },
                ).catch((err) => {
                    if (err?.status == 404) {
                        return null;
                    }
                    throw err;
                }),
            ]);

            // always keep whatever role the user already holds selectable/
            // removable here, even if it'd otherwise be filtered out of the
            // picker (e.g. a global-only role somehow assigned per-project)
            modalData.catalogRoles = project
                ? roles.filter((r) => r.id == row?.role || !app.utils.isRoleGlobalOnly(r))
                : roles.filter((r) => r.id == row?.role || app.utils.isRoleGlobalMeaningful(r));
            modalData.originalRow = row;
            modalData.selectedRoleId = row?.role || NO_ROLE;

            modalData.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                modalData.isLoading = false;
                setTimeout(() => app.modals.close(modal, true), 0);
            }
        }
    }

    function selectRole(roleId) {
        if (!canSelect(roleId)) {
            return;
        }

        modalData.selectedRoleId = roleId;
    }

    async function save() {
        if (modalData.isBusy || !modalData.hasChanges) {
            return;
        }

        modalData.isSaving = true;

        try {
            let savedRow = null;

            if (modalData.selectedRoleId == NO_ROLE) {
                await app.pb.collection("projectRoles").delete(modalData.originalRow.id);
            } else if (modalData.originalRow) {
                savedRow = await app.pb.collection("projectRoles").update(modalData.originalRow.id, {
                    role: modalData.selectedRoleId,
                });
            } else {
                savedRow = await app.pb.collection("projectRoles").create({
                    project: project?.id || "",
                    user: user.id,
                    role: modalData.selectedRoleId,
                });
            }

            modalSettings.onsave?.(user, savedRow);

            app.toasts.success(`Updated role for ${user.username}.`);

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
                app.pb.cancelRequest(formId + ":row");
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title inline-flex" },
                t.span({ className: "txt" }, () => project ? "Project role for" : "Global role for"),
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

                function radioItem(roleId, name, summary) {
                    const radioId = formId + "." + (roleId || "none");
                    const selectable = canSelect(roleId);

                    return t.div(
                        { className: "list-item" },
                        t.input({
                            id: radioId,
                            type: "radio",
                            name: formId + ".role",
                            disabled: () => !selectable,
                            checked: () => modalData.selectedRoleId == roleId,
                            onchange: () => selectRole(roleId),
                        }),
                        t.label(
                            {
                                htmlFor: radioId,
                                className: "flex-fill",
                            },
                            t.strong({ className: "name" }, name),
                            () => {
                                if (!summary) {
                                    return;
                                }
                                return t.div({ className: "txt-sm txt-hint" }, summary);
                            },
                        ),
                    );
                }

                return t.div(
                    { className: "list sm member-role-list" },
                    () => {
                        // only a full manageMembers/grantGlobalRoles holder
                        // can remove the role entirely - a restricted
                        // assignProjectManagers-only holder can only ever
                        // add/replace with Project Manager
                        if (!modalData.canManageAny && !modalData.originalRow) {
                            return;
                        }

                        return radioItem(
                            NO_ROLE,
                            project ? "No role (remove from project)" : "No global role",
                        );
                    },
                    modalData.catalogRoles.map((role) => {
                        return radioItem(role.id, role.name, app.utils.rolePermissionsSummary(role));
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
