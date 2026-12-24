window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the repositories manage modal for the specified project.
 *
 * @example
 * ```js
 * app.modals.openRepositoriesManage(app.store.activeProject)
 * ```
 *
 * @param {Object} project
 * @param {Object} [modalSettings]
 */
window.app.modals.openRepositoriesManage = function(project, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    onsave: null, // function(repositories) {},
}) {
    app.store.errors = null; // reset

    const modal = repositoriesManageModal(project, modalSettings);
    if (!modal) {
        return;
    }

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function repositoriesManageModal(project, modalSettings) {
    const formId = "repositories" + app.utils.randomString();

    let modal;

    const data = store({
        isLoading: true,
        isSaving: false,
        originalRepositories: [],
        repositories: [],
        get originalRepositoriesHash() {
            return JSON.stringify(data.originalRepositories);
        },
        get repositoriesHash() {
            return JSON.stringify(data.repositories);
        },
        get hasChanges() {
            return data.originalRepositoriesHash != data.repositoriesHash
        },
    });

    async function initRepositories() {
        data.isLoading = true;

        try {
            const repositories = await app.pb.collection("repositories").getFullList({
                sort: "order",
                filter: app.pb.filter("project={:id}", { id: project.id }),
                requestKey: "initRepositories:" + project.id,
            });

            data.originalRepositories = JSON.parse(JSON.stringify(repositories));
            data.repositories = repositories;
            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isLoading = false;
                setTimeout(() => app.modals.close(modal, true), 0);
            }
        }
    }

    async function save(close = true) {
        if (data.isSaving || (!data.isNew && !data.hasChanges)) {
            return;
        }

        data.isSaving = true;

        try {
            await app.saveRelations("repositories", data.originalRepositories, data.repositories);

            const rawRepositories = JSON.stringify(data.repositories);

            data.originalRepositories = JSON.parse(rawRepositories);

            // resync store data
            app.store.errors = null;
            if (app.store.activeProject?.id == project.id) {
                app.store.activeProject.expand = app.store.activeProject.expand || {};
                app.store.activeProject.expand.repositories_via_project = JSON.parse(rawRepositories);
            }

            modalSettings?.onsave?.(JSON.parse(rawRepositories));

            app.toasts.success("Successfully updated repositories settings.", { key: formId });

            data.isSaving = false;

            if (close) {
                app.modals.close(modal, true);
            }
        } catch (err) {
            if (!err?.isAbort) {
                data.isSaving = false;
                app.checkApiError(err, false);
                app.toasts.error(err.message, { key: formId });
            }
        }
    }

    async function saveWithConfirm(close = true) {
        const toDelete = data.repositories.filter((l) => l._toDelete);
        if (!toDelete.length) {
            return save(close);
        }

        app.modals.confirm(
            t.div(
                null,
                t.h5(null, "Caution!"),
                t.p(
                    { className: "txt-lg" },
                    "The following repositories will be ",
                    t.strong(null, "permanently deleted"),
                    ":",
                ),
                t.ul(null, () => {
                    return toDelete.map((repository) => {
                        return t.li(null, "Repository ", t.strong(null, () => repository.name));
                    });
                }),
                t.p(null, "Do you really want to continue?"),
            ),
            () => save(close),
            null,
            { yesButton: "Yes, delete" },
        );
    }

    function resetForm() {
        data.repositories = JSON.parse(data.originalRepositoriesHash);
    }

    // applies a server-updated repository to both the editable row and its
    // originalRepositories snapshot, so GitHub-related actions (sync,
    // export, two-way toggle) never spuriously mark the form as dirty
    function applyRepositoryUpdate(repository, updated) {
        Object.assign(repository, updated);

        const orig = data.originalRepositories.find((r) => r.id == repository.id);
        if (orig) {
            Object.assign(orig, updated);
        }
    }

    const watchers = [
        // normalize repositories order prop
        watch(() => data.repositoriesHash, () => {
            let order = 0;
            for (const repo of data.repositories) {
                if (repo._toDelete) {
                    continue;
                }
                repo.order = order++;
            }
        }),
    ];

    modal = t.div(
        {
            pbEvent: "repositoriesManageModal",
            className: "modal repositories-manage-modal",
            inert: () => data.isLoading || data.isSaving,
            onbeforeopen: () => {
                initRepositories();

                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (forceClosed) {
                    return modalSettings.onbeforeclose?.(el, forceClosed);
                }

                if (data.isLoading || data.isSaving) {
                    return false;
                }

                if (!data.hasChanges) {
                    return modalSettings.onbeforeclose?.(el, forceClosed);
                }

                return new Promise((r) => {
                    app.modals.confirm(
                        "You have unsaved changes. Do you really want to discard them?",
                        () => {
                            return r(modalSettings.onbeforeclose?.(el, forceClosed));
                        },
                        () => r(false),
                        { yesButton: "Yes, discard" },
                    );
                });
            },
            onafterclose: (el) => {
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title" },
                () => {
                    if (data.isLoading) {
                        return t.span({ className: "loader" });
                    }

                    return "Manage repositories";
                },
            ),
            t.button(
                {
                    type: "button",
                    className: "btn circle sm secondary transparent",
                    ariaLabel: app.attrs.tooltip("Close"),
                    disabled: () => data.isSaving,
                    onclick: () => app.modals.close(modal),
                },
                t.i({ className: "ri-close-line", ariaHidden: true }),
            ),
        ),
        t.form(
            {
                id: formId,
                className: "modal-content",
                inert: () => data.isSaving,
                onsubmit: (e) => {
                    e.preventDefault();
                    saveWithConfirm(true);
                },
            },
            t.div(
                { className: "grid" },
                t.div(
                    { className: "col-sm-12" },
                    app.components.sortable({
                        className: "fields-list project-repositories",
                        handle: ".sort-handle",
                        data: () => data.repositories,
                        onchange: function(sortedList, fromIndex, toIndex) {
                            data.repositories = sortedList;
                        },
                        dataItem: (repository, repositoryIndex) => {
                            return t.div(
                                {
                                    rid: "" + repositoryIndex + repository.__raw.id + repository.__raw.order,
                                    "html-class": "fields",
                                    className: () => `fields ${repository._toDelete ? "deleted" : ""}`,
                                },
                                t.div(
                                    { className: "field addon sort-handle", title: "Drag" },
                                    t.i({ className: "ri-draggable", ariaHidden: true }),
                                ),
                                t.div(
                                    { className: "field full-width" },
                                    t.input({
                                        type: "text",
                                        className: "p-l-0 txt-lg repository-name-input inline-error",
                                        placeholder: "Repository name*",
                                        required: true,
                                        spellcheck: false,
                                        title: () => repository.id ? `ID: ${repository.id}` : undefined,
                                        name: () => `repositories/${repositoryIndex}/name`,
                                        disabled: () => repository._toDelete,
                                        value: () => repository.name || "",
                                        oninput: (e) => repository.name = app.utils.slugify(e.target.value, "-"),
                                    }),
                                ),
                                () => {
                                    if (repository.githubFullName || repository._toDelete || !repository.id) {
                                        return;
                                    }

                                    return t.div(
                                        { className: "field addon" },
                                        t.button(
                                            {
                                                type: "button",
                                                className: "btn sm secondary transparent",
                                                ariaLabel: app.attrs.tooltip("Export to GitHub"),
                                                onclick: () => {
                                                    app.modals.openGithubMirror(repository, project, {
                                                        onupdate: (updated) => applyRepositoryUpdate(repository, updated),
                                                    });
                                                },
                                            },
                                            t.i({ className: "ri-github-fill", ariaHidden: true }),
                                        ),
                                    );
                                },
                                () => {
                                    if (!repository.githubFullName) {
                                        return;
                                    }

                                    const statusColor = {
                                        synced: "success",
                                        syncing: "info",
                                        importing: "info",
                                        failed: "danger",
                                        access_revoked: "warning",
                                    }[repository.importStatus] || "";

                                    return t.div(
                                        { className: "field addon github-import-status" },
                                        t.span(
                                            {
                                                className: () => `label sm ${statusColor}`,
                                                ariaLabel: app.attrs.tooltip(
                                                    () => repository.lastSyncError || repository.githubFullName,
                                                ),
                                            },
                                            t.i({ className: "ri-github-fill", ariaHidden: true }),
                                            t.span({ className: "txt" }, () => repository.importStatus || "github"),
                                        ),
                                        t.button(
                                            {
                                                type: "button",
                                                className: () => `btn sm circle secondary transparent ${repository._syncing ? "loading" : ""}`,
                                                ariaLabel: app.attrs.tooltip("Sync now"),
                                                disabled: () => repository._syncing || repository._toDelete,
                                                onclick: async () => {
                                                    repository._syncing = true;
                                                    try {
                                                        const updated = await app.pb.send(
                                                            `/api/github/repositories/${repository.id}/sync`,
                                                            { method: "POST" },
                                                        );
                                                        applyRepositoryUpdate(repository, updated);

                                                        app.toasts.success(`Synced "${repository.name}".`, { key: formId });
                                                    } catch (err) {
                                                        if (!err?.isAbort) {
                                                            app.checkApiError(err, false);
                                                            app.toasts.error(err.message, { key: formId });
                                                        }
                                                    } finally {
                                                        // delete rather than set to false - a lingering
                                                        // "_syncing: false" key would still make this repo's
                                                        // JSON differ from its originalRepositories snapshot
                                                        // and spuriously mark the form as dirty
                                                        delete repository._syncing;
                                                    }
                                                },
                                            },
                                            t.i({ className: "ri-refresh-line", ariaHidden: true }),
                                        ),
                                        t.button(
                                            {
                                                type: "button",
                                                className: "btn sm circle secondary transparent",
                                                ariaLabel: app.attrs.tooltip("GitHub mirror settings"),
                                                disabled: () => repository._toDelete,
                                                onclick: () => {
                                                    app.modals.openGithubMirror(repository, project, {
                                                        onupdate: (updated) => applyRepositoryUpdate(repository, updated),
                                                    });
                                                },
                                            },
                                            t.i({ className: "ri-settings-3-line", ariaHidden: true }),
                                        ),
                                    );
                                },
                                t.div(
                                    { className: "field addon" },
                                    () => {
                                        if (repository._toDelete) {
                                            return t.button(
                                                {
                                                    type: "button",
                                                    className: "btn sm circle success transparent",
                                                    ariaLabel: app.attrs.tooltip("Restore"),
                                                    onclick: () => {
                                                        delete repository._toDelete;
                                                    },
                                                },
                                                t.i({ className: "ri-reset-left-line", ariaHidden: true }),
                                            );
                                        }

                                        return t.button(
                                            {
                                                type: "button",
                                                className: "btn sm circle secondary transparent",
                                                ariaLabel: app.attrs.tooltip("Delete"),
                                                onclick: () => {
                                                    if (!repository.id) {
                                                        data.repositories.splice(repositoryIndex, 1);
                                                    } else {
                                                        repository._toDelete = true;
                                                    }
                                                },
                                            },
                                            t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
                                        );
                                    },
                                ),
                            );
                        },
                        after: () => {
                            const items = [];

                            if (!data.repositories.length) {
                                items.push(t.div(
                                    { rid: "noRepositoriesTxt", className: "field nobg" },
                                    t.div({ className: "txt-center txt-hint" }, "No repositories."),
                                ));
                            }

                            items.push(t.div(
                                { rid: "newRepositoryBtn", className: "field field-btn" },
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn secondary",
                                        disabled: () => data.isLoading || data.isSaving,
                                        onclick: (e) => {
                                            data.repositories.push({
                                                project: project.id,
                                                name: "",
                                            });
                                            setTimeout(
                                                () =>
                                                    e.target.closest(".fields-list")?.querySelector(":invalid")
                                                        ?.focus(),
                                                0,
                                            );
                                        },
                                    },
                                    t.i({ className: "ri-add-line" }),
                                    t.span({ className: "txt" }, "New repository"),
                                ),
                            ));

                            return items;
                        },
                    }),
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
            t.button(
                {
                    hidden: () => !data.hasChanges,
                    type: "button",
                    className: "btn secondary transparent",
                    onclick: (e) => {
                        resetForm();
                    },
                },
                t.span({ className: "txt" }, "Reset"),
            ),
            t.button(
                {
                    type: "submit",
                    "html-form": formId,
                    className: () => `btn expanded  ${data.isLoading || data.isSaving ? "loading" : ""}`,
                    disabled: () => data.isLoading || data.isSaving || !data.hasChanges,
                },
                t.span({ className: "txt" }, "Save changes"),
            ),
        ),
    );

    return modal;
}
