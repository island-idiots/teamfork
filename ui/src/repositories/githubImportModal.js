window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the "Import from GitHub" repo picker for the specified project.
 *
 * @example
 * ```js
 * app.modals.openGithubImport(app.store.activeProject)
 * ```
 *
 * @param {Object} project
 * @param {Object} [modalSettings]
 */
window.app.modals.openGithubImport = function(project, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    onimport: null, // function(repository) {},
}) {
    if (!app.store.hasProjectPermission("manageRepositories", project?.id)) {
        console.warn("[openGithubImport] need manageRepositories on the project to use this method");
        return;
    }

    app.store.errors = null; // reset

    const modal = githubImportModal(project, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function githubImportModal(project, modalSettings) {
    let modal;

    const data = store({
        isLoading: true,
        isValidating: false,
        importingFullName: null,
        installation: {},
        available: [],
        existingRepositories: [],
        get isConnected() {
            return data.installation.status == "connected";
        },
        get existingFullNames() {
            return new Set(data.existingRepositories.map((r) => r.githubFullName).filter(Boolean));
        },
    });

    async function init() {
        data.isLoading = true;

        try {
            const [installation, existing] = await Promise.all([
                app.pb.send("/api/github/installation", {
                    requestKey: "githubImport:status",
                    query: { project: project.id },
                }),
                app.pb.collection("repositories").getFullList({
                    filter: app.pb.filter("project={:id}", { id: project.id }),
                    requestKey: "githubImport:existing",
                }),
            ]);

            data.installation = installation;
            data.existingRepositories = existing;

            if (data.isConnected) {
                await loadAvailable();
            }

            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    async function loadAvailable() {
        try {
            data.available = await app.pb.send("/api/github/repositories/available", {
                requestKey: "githubImport:available",
                query: { project: project.id },
            });
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
            }
        }
    }

    async function checkConnection() {
        if (data.isValidating) {
            return;
        }

        data.isValidating = true;

        try {
            data.installation = await app.pb.send("/api/github/installation/validate", {
                method: "POST",
                query: { project: project.id },
            });

            if (data.isConnected) {
                await loadAvailable();
            }

            data.isValidating = false;
        } catch (err) {
            if (!err?.isAbort) {
                data.isValidating = false;
                app.checkApiError(err, false);
                app.toasts.error(err.message);
            }
        }
    }

    async function importRepo(repo) {
        if (data.importingFullName) {
            return;
        }

        data.importingFullName = repo.full_name;

        try {
            const shortName = repo.full_name.split("/").pop();
            const name = app.utils.slugify(shortName, "-");

            let created = await app.pb.collection("repositories").create({
                project:             project.id,
                name:                name,
                githubFullName:      repo.full_name,
                githubDefaultBranch: repo.default_branch,
                importStatus:        "importing",
                readOnlyMirror:      true,
            });

            app.toasts.info(`Importing "${repo.full_name}" as "${name}"...`);

            // the clone itself runs async on the server (hooks/syncRepositoryOnDisk.go)
            // so the on-disk git repo may not exist yet right after create - poll
            // briefly rather than surfacing the repo in the sidebar/explorer before
            // there's anything there to show
            for (let i = 0; i < 20 && created.importStatus == "importing"; i++) {
                await new Promise((r) => setTimeout(r, 1000));
                created = await app.pb.collection("repositories").getOne(created.id).catch(() => created);
            }

            data.existingRepositories.push(created);

            // resync store data so the new repo shows up without a full reload
            if (app.store.activeProject?.id == project.id) {
                app.store.activeProject.expand = app.store.activeProject.expand || {};
                const list = app.store.activeProject.expand.repositories_via_project || [];
                list.push(created);
                app.store.activeProject.expand.repositories_via_project = list;
            }

            modalSettings?.onimport?.(created);

            if (created.importStatus == "failed") {
                app.toasts.error(`Import of "${repo.full_name}" failed: ${created.lastSyncError || "unknown error"}`);
            } else if (created.importStatus == "synced") {
                app.toasts.success(`Imported "${repo.full_name}" as "${name}".`);
            } else {
                app.toasts.info(`"${repo.full_name}" is still importing in the background.`);
            }

            data.importingFullName = null;
        } catch (err) {
            data.importingFullName = null;

            if (!err?.isAbort) {
                app.checkApiError(err, false);
                app.toasts.error(err.message);
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "githubImportModal",
            className: "modal lg github-import-modal",
            inert: () => data.isLoading,
            onbeforeopen: (el) => {
                init();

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
            t.h5(
                { className: "modal-title" },
                () => {
                    if (data.isLoading) {
                        return t.span({ className: "loader" });
                    }

                    return "Import from GitHub";
                },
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
            () => {
                if (data.isLoading) {
                    return t.span({ className: "loader lg m-auto block" });
                }

                if (!data.isConnected) {
                    return t.div(
                        { className: "placeholder-card full-width" },
                        t.figure({ className: "icon" }, t.i({ className: "ri-github-fill", ariaHidden: true })),
                        t.div(
                            { className: "content" },
                            () => {
                                if (data.installation.status == "unconfigured") {
                                    return "This instance has no GitHub App/installation configured.";
                                }

                                return data.installation.lastError || "Not connected to GitHub.";
                            },
                        ),
                        () => {
                            if (data.installation.status == "unconfigured") {
                                return;
                            }

                            return t.button(
                                {
                                    type: "button",
                                    className: () => `btn secondary ${data.isValidating ? "loading" : ""}`,
                                    disabled: () => data.isValidating,
                                    onclick: () => checkConnection(),
                                },
                                t.span({ className: "txt" }, "Check connection"),
                            );
                        },
                    );
                }

                if (!data.available.length) {
                    return t.div(
                        { className: "placeholder-card full-width" },
                        t.div(
                            { className: "content" },
                            () => `No repositories available from ${data.installation.accountLogin || "the configured org"}.`,
                        ),
                    );
                }

                return [
                    t.style(
                        null,
                        `.github-available-repositories .field.full-width { padding: 5px var(--inputPadding); }`,
                    ),
                    t.div(
                        { className: "fields-list github-available-repositories" },
                        () => {
                            return data.available.map((repo) => {
                                const imported = data.existingFullNames.has(repo.full_name);
                                const isImporting = data.importingFullName == repo.full_name;

                                return t.div(
                                    { className: "fields" },
                                    t.div(
                                        { className: "field full-width" },
                                        t.div(
                                            { className: "inline-flex gap-5" },
                                            t.span({ className: "txt-lg" }, repo.full_name),
                                            () => {
                                                if (repo.private) {
                                                    return t.i({
                                                        ariaHidden: true,
                                                        className: "ri-git-repository-private-line txt-sm",
                                                        ariaLabel: app.attrs.tooltip("Private repository", "right"),
                                                    });
                                                }
                                            },
                                        ),
                                        t.div(
                                            { className: "txt-sm txt-hint" },
                                            `default branch: ${repo.default_branch}`,
                                        ),
                                    ),
                                    t.div(
                                        { className: "field addon" },
                                        t.button(
                                            {
                                                type: "button",
                                                className: () => `btn sm secondary ${isImporting ? "loading" : ""}`,
                                                disabled: () => imported || isImporting || !!data.importingFullName,
                                                onclick: () => importRepo(repo),
                                            },
                                            t.span({ className: "txt" }, () => imported ? "Imported" : "Import"),
                                        ),
                                    ),
                                );
                            });
                        },
                    ),
                ];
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
        ),
    );

    return modal;
}
