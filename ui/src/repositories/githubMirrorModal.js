window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the "GitHub mirror" modal for a single repository - export it to a
 * brand-new GitHub repo (if it isn't linked yet), or manage an existing
 * link's two-way sync / per-branch status (if it is) - see
 * docs/features/github-two-way-mirroring.md §7.6, §7.1, §8.
 *
 * @example
 * ```js
 * app.modals.openGithubMirror(repository, app.store.activeProject)
 * ```
 *
 * @param {Object} repository
 * @param {Object} project
 * @param {Object} [modalSettings]
 */
window.app.modals.openGithubMirror = function(repository, project, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    onupdate: null, // function(repository) {},
}) {
    if (!app.store.hasProjectPermission("manageRepositories", project?.id)) {
        console.warn("[openGithubMirror] need manageRepositories on the project to use this method");
        return;
    }

    app.store.errors = null; // reset

    const modal = githubMirrorModal(repository, project, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

const branchStatusColor = {
    synced:   "success",
    conflict: "danger",
};

function githubMirrorModal(repository, project, modalSettings) {
    const formId = "githubMirror" + app.utils.randomString();

    let modal;

    const data = store({
        repository:    JSON.parse(JSON.stringify(repository)),
        branches:      [],
        isLoading:     false,
        isExporting:   false,
        isSyncing:     false,
        isTogglingDirection: false,
        exportName:    repository.name || "",
        exportPrivate: true,
        get isLinked() {
            return !!data.repository.githubFullName;
        },
        get isTwoWay() {
            return data.repository.mirrorDirection == "twoWay";
        },
        get hasConflicts() {
            return data.branches.some((b) => b.status == "conflict");
        },
    });

    function notifyUpdate() {
        Object.assign(repository, data.repository);
        modalSettings?.onupdate?.(data.repository);
    }

    async function loadBranches() {
        if (!data.isTwoWay) {
            data.branches = [];
            return;
        }

        data.isLoading = true;

        try {
            data.branches = await app.pb.collection("githubMirrorBranches").getFullList({
                sort:       "name",
                filter:     app.pb.filter("repository={:id}", { id: data.repository.id }),
                requestKey: "githubMirror:branches:" + data.repository.id,
            });
            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    async function exportToGithub() {
        if (data.isExporting || !data.exportName.trim()) {
            return;
        }

        data.isExporting = true;

        try {
            let updated = await app.pb.send(`/api/github/repositories/${data.repository.id}/export`, {
                method: "POST",
                body: {
                    name:    data.exportName.trim(),
                    private: data.exportPrivate,
                },
            });

            app.toasts.info(`Exporting "${updated.name}" to GitHub...`);

            // the actual GitHub repo creation + push run async on the
            // server (hooks/githubMirrorTwoWay.go) - poll briefly rather
            // than leaving the modal showing a stale "importing" state
            for (let i = 0; i < 30 && updated.importStatus == "importing"; i++) {
                await new Promise((r) => setTimeout(r, 1000));
                updated = await app.pb.collection("repositories").getOne(data.repository.id).catch(() => updated);
            }

            data.repository = updated;
            notifyUpdate();

            if (updated.importStatus == "failed") {
                app.toasts.error(`Export failed: ${updated.lastSyncError || "unknown error"}`, { key: formId });
            } else if (updated.importStatus == "synced") {
                app.toasts.success(`Exported "${updated.name}" to GitHub as "${updated.githubFullName}".`, { key: formId });
                await loadBranches();
            } else {
                app.toasts.info(`"${updated.name}" is still exporting in the background.`, { key: formId });
            }

            data.isExporting = false;
        } catch (err) {
            data.isExporting = false;

            if (!err?.isAbort) {
                app.checkApiError(err, false);
                app.toasts.error(err.message, { key: formId });
            }
        }
    }

    async function setMirrorDirection(direction) {
        if (data.isTogglingDirection) {
            return;
        }

        data.isTogglingDirection = true;

        try {
            const updated = await app.pb.send(`/api/github/repositories/${data.repository.id}/mirror-direction`, {
                method: "POST",
                body: { direction },
            });

            data.repository = updated;
            notifyUpdate();

            await loadBranches();

            app.toasts.success(
                direction == "twoWay"
                    ? `Local pushes to "${updated.name}" will now be mirrored to GitHub.`
                    : `"${updated.name}" is a read-only GitHub mirror again.`,
                { key: formId },
            );

            data.isTogglingDirection = false;
        } catch (err) {
            data.isTogglingDirection = false;

            if (!err?.isAbort) {
                app.checkApiError(err, false);
                app.toasts.error(err.message, { key: formId });
            }
        }
    }

    function confirmDowngrade() {
        if (!data.hasConflicts) {
            return setMirrorDirection("oneWay");
        }

        app.modals.confirm(
            t.div(
                null,
                t.h5(null, "Caution!"),
                t.p(
                    { className: "txt-lg" },
                    "This repository has branches that have diverged from GitHub. Making it read-only again will ",
                    t.strong(null, "discard the local-only commits"),
                    " on those branches the next time it syncs:",
                ),
                t.ul(null, () => {
                    return data.branches
                        .filter((b) => b.status == "conflict")
                        .map((b) => t.li(null, t.strong(null, b.name)));
                }),
                t.p(null, "Do you really want to continue?"),
            ),
            () => setMirrorDirection("oneWay"),
            null,
            { yesButton: "Yes, make read-only" },
        );
    }

    async function syncNow() {
        if (data.isSyncing) {
            return;
        }

        data.isSyncing = true;

        try {
            const updated = await app.pb.send(`/api/github/repositories/${data.repository.id}/sync`, {
                method: "POST",
            });

            data.repository = updated;
            notifyUpdate();

            await loadBranches();

            app.toasts.success(`Synced "${updated.name}".`, { key: formId });

            data.isSyncing = false;
        } catch (err) {
            data.isSyncing = false;

            if (!err?.isAbort) {
                app.checkApiError(err, false);
                app.toasts.error(err.message, { key: formId });
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "githubMirrorModal",
            className: "modal github-mirror-modal",
            inert: () => data.isLoading,
            onbeforeopen: (el) => {
                loadBranches();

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
        },
        t.header(
            { className: "modal-header" },
            t.h5({ className: "modal-title" }, "GitHub mirror"),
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
            () => {
                if (!data.isLinked) {
                    return t.div(
                        { className: "grid" },
                        t.div(
                            { className: "col-sm-12" },
                            t.p(
                                { className: "txt-hint" },
                                `Create a brand-new GitHub repository and push "${data.repository.name}" into it. ` +
                                "The repository will be mirrored both ways from then on.",
                            ),
                        ),
                        t.div(
                            { className: "col-sm-12" },
                            t.div(
                                { className: "field" },
                                t.label({ htmlFor: `${formId}.name` }, "GitHub repository name"),
                                t.input({
                                    id: `${formId}.name`,
                                    type: "text",
                                    required: true,
                                    spellcheck: false,
                                    disabled: () => data.isExporting,
                                    value: () => data.exportName,
                                    oninput: (e) => data.exportName = e.target.value,
                                }),
                            ),
                        ),
                        t.div(
                            { className: "col-sm-12" },
                            t.div(
                                { className: "field" },
                                t.input({
                                    id: `${formId}.private`,
                                    type: "checkbox",
                                    disabled: () => data.isExporting,
                                    checked: () => data.exportPrivate,
                                    onchange: (e) => data.exportPrivate = e.target.checked,
                                }),
                                t.label({ htmlFor: `${formId}.private` }, "Private repository"),
                            ),
                        ),
                    );
                }

                const statusColor = {
                    synced:         "success",
                    syncing:        "info",
                    importing:      "info",
                    failed:         "danger",
                    access_revoked: "warning",
                }[data.repository.importStatus] || "";

                return t.div(
                    { className: "grid" },
                    t.div(
                        { className: "col-sm-12 flex gap-5 align-items-center" },
                        t.i({ className: "ri-github-fill txt-lg", ariaHidden: true }),
                        t.strong(null, () => data.repository.githubFullName),
                        t.span(
                            { className: () => `label sm ${statusColor}` },
                            () => data.repository.importStatus || "",
                        ),
                        () => {
                            if (data.repository.githubSource == "exported") {
                                return t.span({ className: "txt-sm txt-hint" }, "(exported from this repository)");
                            }
                            return t.span({ className: "txt-sm txt-hint" }, "(imported from GitHub)");
                        },
                    ),
                    () => {
                        if (!data.repository.lastSyncError) {
                            return;
                        }
                        return t.div(
                            { className: "col-sm-12" },
                            t.p({ className: "txt-sm txt-danger" }, data.repository.lastSyncError),
                        );
                    },
                    t.div(
                        { className: "col-sm-12 flex gap-5" },
                        t.button(
                            {
                                type: "button",
                                className: () => `btn sm secondary ${data.isSyncing ? "loading" : ""}`,
                                disabled: () => data.isSyncing,
                                onclick: () => syncNow(),
                            },
                            t.i({ className: "ri-refresh-line", ariaHidden: true }),
                            t.span({ className: "txt" }, "Sync now"),
                        ),
                        () => {
                            if (data.isTwoWay) {
                                return t.button(
                                    {
                                        type: "button",
                                        className: () => `btn sm secondary transparent ${data.isTogglingDirection ? "loading" : ""}`,
                                        disabled: () => data.isTogglingDirection,
                                        onclick: () => confirmDowngrade(),
                                    },
                                    t.span({ className: "txt" }, "Make read-only again"),
                                );
                            }

                            return t.button(
                                {
                                    type: "button",
                                    className: () => `btn sm secondary ${data.isTogglingDirection ? "loading" : ""}`,
                                    disabled: () => data.isTogglingDirection,
                                    onclick: () => setMirrorDirection("twoWay"),
                                },
                                t.span({ className: "txt" }, "Allow pushing to GitHub"),
                            );
                        },
                    ),
                    () => {
                        if (!data.isTwoWay) {
                            return;
                        }

                        if (data.isLoading) {
                            return t.div(
                                { className: "col-sm-12" },
                                t.span({ className: "loader m-auto block" }),
                            );
                        }

                        if (!data.branches.length) {
                            return t.div(
                                { className: "col-sm-12" },
                                t.p({ className: "txt-sm txt-hint" }, "No branches tracked yet."),
                            );
                        }

                        return t.div(
                            { className: "col-sm-12" },
                            t.table(
                                { className: "table compact github-mirror-branches" },
                                t.thead(
                                    null,
                                    t.tr(
                                        null,
                                        t.th(null, "Branch"),
                                        t.th(null, "Status"),
                                        t.th(null, "Last synced"),
                                    ),
                                ),
                                t.tbody(
                                    null,
                                    () => data.branches.map((branch) => {
                                        return t.tr(
                                            null,
                                            t.td(null, branch.name),
                                            t.td(
                                                null,
                                                t.span(
                                                    {
                                                        className: `label sm ${branchStatusColor[branch.status] || ""}`,
                                                        ariaLabel: branch.lastSyncError
                                                            ? app.attrs.tooltip(branch.lastSyncError)
                                                            : undefined,
                                                    },
                                                    branch.status,
                                                ),
                                            ),
                                            t.td(null, (branch.lastSyncedSha || "").substring(0, 7) || "-"),
                                        );
                                    }),
                                ),
                            ),
                            () => {
                                if (!data.hasConflicts) {
                                    return;
                                }
                                return t.p(
                                    { className: "txt-sm txt-hint m-t-5" },
                                    "A diverged branch needs to be resolved manually: fetch both remotes from " +
                                    "a local clone, merge or rebase, then push the result back to this " +
                                    "repository - the next sync will push it on to GitHub automatically.",
                                );
                            },
                        );
                    },
                );
            },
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
            () => {
                if (data.isLinked) {
                    return;
                }

                return t.button(
                    {
                        type: "button",
                        className: () => `btn expanded ${data.isExporting ? "loading" : ""}`,
                        disabled: () => data.isExporting || !data.exportName.trim(),
                        onclick: () => exportToGithub(),
                    },
                    t.span({ className: "txt" }, "Export to GitHub"),
                );
            },
        ),
    );

    return modal;
}
