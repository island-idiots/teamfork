import { loadReleaseFilesAttrs } from "./loadReleaseFilesAttrs";
import { releaseChannelSelect } from "./releaseChannelSelect";

window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens a release upsert modal.
 *
 * @example
 * ```js
 * // create
 * app.modals.openReleaseUpsert(repo)
 *
 * // update
 * app.modals.openReleaseUpsert(repo, release)
 * ```
 *
 * @param {Object} repo
 * @param {string|Object} [idOrRelease]
 * @param {Object} [modalSettings]
 */
window.app.modals.openReleaseUpsert = function(repo, idOrRelease = null, modalSettings = {
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    onsave: null, // function(release, isNew) {},
}) {
    app.store.errors = null; // reset

    const modal = releaseUpsertModal(repo, idOrRelease, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function releaseUpsertModal(repo, idOrRelease, modalSettings) {
    const formId = "releaseUpsert" + app.utils.randomString();

    let modal;

    const data = store({
        isLoading: true,
        isSaving: false,
        isSyncingGithub: false,
        originalRelease: {},
        release: {},
        tags: [],
        get isNew() {
            return !data.originalRelease?.id;
        },
        get originalReleaseHash() {
            return JSON.stringify(data.originalRelease);
        },
        get releaseHash() {
            return JSON.stringify(data.release);
        },
        get hasChanges() {
            return data.originalReleaseHash != data.releaseHash;
        },
    });

    async function initRelease(idOrRelease) {
        data.isLoading = true;

        const releaseId = typeof idOrRelease == "string" ? idOrRelease : idOrRelease?.id || "";

        try {
            // resets
            // (prematurely to allow the lazy default channel to be
            // assigned to the same object in case of new release)
            data.originalRelease = {};
            data.release = {};

            // load tags
            const tagsURL = [
                "/api/git",
                encodeURIComponent(app.store.activeProject.name),
                encodeURIComponent(repo.name),
                "refs",
            ].join("/") + "?type=tag";

            data.tags = await app.pb.send(tagsURL);

            // new release
            if (!releaseId) {
                if (!data.tags.length) {
                    app.toasts.error("To publish a release the repository must have at least one tag.");
                    setTimeout(() => app.modals.close(modal, true), 0);
                    return;
                }

                // preselect the latest tag
                const latestTag = data.tags[0]?.name.split("/").pop();

                data.originalRelease.tag = latestTag;
                data.release.tag = latestTag;
                data.isLoading = false;
                return;
            }

            if (app.utils.isObject(idOrRelease)) {
                const rawRelease = JSON.stringify(idOrRelease);
                data.originalRelease = JSON.parse(rawRelease);
                data.release = JSON.parse(rawRelease);
            }

            // refetch to ensure that the record is up-to-date
            const release = await app.pb.collection("releases").getOne(releaseId, {
                requestKey: "initRelease:" + releaseId,
            });

            await loadReleaseFilesAttrs(release);

            data.originalRelease = JSON.parse(JSON.stringify(release));
            data.release = release;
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
        if (data.isSaving) {
            return;
        }

        data.isSaving = true;

        try {
            const oldDraft = !!data.originalRelease?.draft;

            const isNew = app.utils.isEmpty(data.originalRelease?.id);

            const payload = Object.assign({
                repository: repo.id,
            }, data.release);

            // unset app specific props
            delete payload._toDelete;
            delete payload._filesAttrs;
            delete payload._isLoadingFilesAttrs;

            // unset deleted files
            if (data.release._toDelete?.length && data.release.files?.length) {
                for (const filename of data.release._toDelete) {
                    app.utils.removeByValue(payload.files, filename);
                }
            }

            let savedRelease;
            if (isNew) {
                savedRelease = await app.pb.collection("releases").create(payload, {
                    expand: app.utils.defaultReleaseExpand,
                });
            } else {
                savedRelease = await app.pb.collection("releases").update(data.originalRelease.id, payload, {
                    expand: app.utils.defaultReleaseExpand,
                });
            }

            const rawSavedRelease = JSON.stringify(savedRelease);

            data.originalRelease = JSON.parse(rawSavedRelease);
            data.release = JSON.parse(rawSavedRelease);

            app.store.errors = null;

            modalSettings?.onsave?.(JSON.parse(rawSavedRelease), isNew);

            if (!data.release.draft && oldDraft) {
                app.toasts.success(`Published release ${data.release.tag}.`, { key: formId });
            } else {
                app.toasts.success(`Saved release ${data.release.tag}.`, { key: formId });
            }

            data.isSaving = false;

            if (close) {
                app.modals.close(modal, true);
            }
        } catch (err) {
            if (!err.isAbort) {
                data.isSaving = false;
                app.checkApiError(err, false);
                app.toasts.error(err.message, { key: formId });
            }
        }
    }

    function resetForm() {
        data.release = JSON.parse(data.originalReleaseHash);
    }

    const filesInput = t.input({
        hidden: true,
        type: "file",
        name: "files",
        multiple: true,
        onchange: (e) => {
            data.release.files = data.release.files || [];

            for (const file of e.target.files) {
                data.release.files.push(file);
            }

            e.target.value = ""; // reset
        },
    });

    const watchers = [
        // trigger files change event to clear errors
        watch(
            () => [JSON.stringify(data.release?.files), JSON.stringify(data.release?._toDelete)],
            (newVal, oldVal) => {
                if (typeof oldVal == "undefined") {
                    return;
                }

                filesInput?.dispatchEvent(
                    new CustomEvent("change", {
                        detail: { files: data.release.files },
                        bubbles: true,
                    }),
                );
            },
        ),
    ];

    modal = t.div(
        {
            pbEvent: "releaseUpsertModal",
            className: "modal lg release-upsert-modal",
            inert: () => data.isLoading || data.isSaving,
            onbeforeopen: () => {
                initRelease(idOrRelease);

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
            t.h4(
                { className: "modal-title" },
                () => {
                    if (data.isLoading) {
                        return t.span({ className: "loader" });
                    }

                    return `${data.isNew ? "New" : "Edit"} release`;
                },
            ),
        ),
        t.form(
            {
                id: formId,
                className: "modal-content",
                inert: () => data.isSaving,
                onsubmit: (e) => {
                    e.preventDefault();
                    // note: require manual submit btn click to prevent accidental publishing
                },
            },
            t.div(
                { className: "grid" },
                t.div(
                    { className: "col-sm-6" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".tag" }, "Tag"),
                        app.components.select({
                            id: formId + ".tag",
                            name: "tag",
                            required: true,
                            placeholder: () => data.isLoading ? "Loading..." : "Select tag",
                            options: () =>
                                data.tags.map((tag) => {
                                    const name = tag.name.split("/").pop();
                                    return {
                                        value: name,
                                        label: () => {
                                            return [
                                                t.i({ className: app.utils.refIcon(tag.name) }),
                                                t.span({ className: "txt" }, name),
                                            ];
                                        },
                                    };
                                }),
                            value: () => data.release.tag || "",
                            onchange: (opts) => data.release.tag = opts[0]?.value,
                        }),
                    ),
                ),
                t.div(
                    { className: "col-sm-6" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".channel" }, "Channel"),
                        () => releaseChannelSelect({
                            id: formId + ".channel",
                            name: "channel",
                            required: true,
                            manage: true,
                            repository: () => repo,
                            value: () => data.release.channel || "",
                            onchange: (id) => data.release.channel = id,
                        }),
                    ),
                ),
                t.div(
                    { className: "col-sm-8" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".name" }, "Title ", t.span({ className: "txt-hint" }, "(optional)")),
                        t.input({
                            id: formId + ".name",
                            type: "text",
                            name: "name",
                            value: () => data.release.name || "",
                            oninput: (e) => data.release.name = e.target.value,
                        }),
                    ),
                ),
                t.div(
                    { className: "col-sm-4" },
                    t.div(
                        { className: "field" },
                        t.input({
                            id: formId + ".prerelease",
                            type: "checkbox",
                            name: "prerelease",
                            checked: () => !!data.release.prerelease,
                            onchange: (e) => data.release.prerelease = e.target.checked,
                        }),
                        t.label({ htmlFor: formId + ".prerelease" }, "Prerelease"),
                    ),
                ),
                () => {
                    if (!data.release.githubReleaseId) {
                        return;
                    }

                    const statusColor = {
                        synced:   "success",
                        failed:   "warning",
                        conflict: "danger",
                    }[data.release.githubSyncStatus] || "";

                    return t.div(
                        { className: "col-sm-12" },
                        t.div(
                            { className: "field github-release-sync-status flex gap-5 align-items-center" },
                            t.i({ className: "ri-github-fill", ariaHidden: true }),
                            t.span(
                                { className: () => `label sm ${statusColor}` },
                                () => data.release.githubSyncStatus || "github",
                            ),
                            () => {
                                if (!data.release.githubSyncedAt) {
                                    return;
                                }
                                return t.span(
                                    { className: "txt-sm txt-hint" },
                                    () => "Synced " + app.utils.sinceNow(data.release.githubSyncedAt),
                                );
                            },
                            t.button(
                                {
                                    type: "button",
                                    className: () => `btn sm secondary transparent m-l-auto ${data.isSyncingGithub ? "loading" : ""}`,
                                    disabled: () => data.isSyncingGithub,
                                    onclick: async () => {
                                        data.isSyncingGithub = true;
                                        try {
                                            const updated = await app.pb.send(
                                                `/api/github/releases/${data.release.id}/sync`,
                                                { method: "POST" },
                                            );
                                            Object.assign(data.release, updated);
                                            Object.assign(data.originalRelease, updated);
                                            app.toasts.success("Synced with GitHub.", { key: formId });
                                        } catch (err) {
                                            if (!err?.isAbort) {
                                                app.checkApiError(err, false);
                                                app.toasts.error(err.message, { key: formId });
                                            }
                                        } finally {
                                            data.isSyncingGithub = false;
                                        }
                                    },
                                },
                                t.i({ className: "ri-refresh-line", ariaHidden: true }),
                                t.span({ className: "txt" }, "Sync now"),
                            ),
                        ),
                        () => {
                            if (!data.release.githubSyncError) {
                                return;
                            }
                            return t.p(
                                { className: "txt-sm txt-danger m-t-5" },
                                data.release.githubSyncError,
                            );
                        },
                    );
                },
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "field" },
                        app.components.markdownEditor({
                            id: formId + ".content",
                            required: true,
                            name: "content",
                            value: () => data.release.content,
                            onchange: (newVal) => data.release.content = newVal,
                        }),
                    ),
                ),
                t.div(
                    { className: "col-sm-12" },
                    app.components.sortable({
                        className: "list sm release-files-list",
                        data: () => data.release.files || [],
                        onchange: function(sortedList) {
                            sortedList.sort(app.utils.sortStringsFirst);
                            data.release.files = sortedList;
                        },
                        dataItem: (file, fileIndex) => {
                            // existing file
                            if (typeof file == "string") {
                                return t.div(
                                    {
                                        className: () =>
                                            `list-item ${
                                                data.release._toDelete?.includes(file) ? "disabled deleted" : ""
                                            }`,
                                    },
                                    t.figure(
                                        { className: "thumb sm" },
                                        t.i({
                                            className: app.utils.fileTypeIcons[app.utils.getFileType(file)],
                                            ariaHidden: true,
                                        }),
                                    ),
                                    t.span({ className: "release-filename" }, () => file),
                                    () => {
                                        if (data.release._isLoadingFilesAttrs) {
                                            return t.span({
                                                className: "skeleton-loader release-file-size-loader",
                                                style: "width: 100px",
                                            });
                                        }

                                        if (!data.release._filesAttrs?.[file]?.size) {
                                            return;
                                        }

                                        return t.small(
                                            { className: "release-file-size" },
                                            () => app.utils.formattedFileSize(data.release._filesAttrs?.[file]?.size),
                                        );
                                    },
                                    () => {
                                        const i = data.release._toDelete?.indexOf(file);

                                        if (i >= 0) {
                                            return t.button(
                                                {
                                                    type: "button",
                                                    className: "btn circle sm success transparent m-l-auto",
                                                    title: app.attrs.tooltip("Restore file"),
                                                    onclick: () => {
                                                        data.release._toDelete?.splice(i, 1);
                                                    },
                                                },
                                                t.i({ className: "ri-reset-left-line", ariaHidden: true }),
                                            );
                                        }

                                        return t.button(
                                            {
                                                type: "button",
                                                className: "btn circle sm secondary transparent m-l-auto",
                                                title: app.attrs.tooltip("Remove file"),
                                                onclick: () => {
                                                    data.release._toDelete = data.release._toDelete || [];
                                                    data.release._toDelete.push(file);
                                                },
                                            },
                                            t.i({ className: "ri-close-line", ariaHidden: true }),
                                        );
                                    },
                                );
                            }

                            // new file
                            return t.div(
                                { className: "list-item" },
                                t.figure(
                                    { className: "thumb sm" },
                                    t.i({
                                        className: app.utils.fileTypeIcons[app.utils.getFileType(file.name)],
                                        ariaHidden: true,
                                    }),
                                ),
                                t.span({ className: "txt" }, file.name),
                                t.small({ className: "txt-hint" }, app.utils.formattedFileSize(file.size)),
                                t.span({ className: "label success" }, "New"),
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn circle sm secondary transparent m-l-auto",
                                        title: app.attrs.tooltip("Remove file"),
                                        onclick: () => {
                                            data.release.files.splice(fileIndex, 1);
                                        },
                                    },
                                    t.i({ className: "ri-close-line", ariaHidden: true }),
                                ),
                            );
                        },
                        after: () => {
                            const items = [];

                            if (!data.release.files?.length) {
                                items.push(
                                    t.div(
                                        { className: "list-item" },
                                        t.p(
                                            { className: "txt-hint m-auto txt-center" },
                                            "Upload release files such as binary artifacts, documentation, etc.",
                                        ),
                                    ),
                                );
                            }

                            items.push(
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn block secondary",
                                        onclick: () => filesInput?.click(),
                                    },
                                    t.i({ className: "ri-upload-cloud-line", ariaHidden: true }),
                                    t.span({ className: "txt" }, "Upload files"),
                                ),
                            );

                            return items;
                        },
                    }),
                    t.div({ className: "plain-field" }, filesInput),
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
                    // for now hide converting published releases to draft
                    hidden: () => data.isLoading || (!data.isNew && !data.release.draft),
                    type: "button",
                    className: () => `btn transparent ${data.isSaving && data.release.draft ? "loading" : ""}`,
                    disabled: () => !data.hasChanges || data.isLoading || data.isSaving,
                    onclick: () => {
                        data.release.draft = true;
                        save();
                    },
                },
                t.span({ className: "txt" }, () => data.isNew ? "Save draft" : "Update draft"),
            ),
            t.button(
                {
                    type: "button",
                    className: () => `btn expanded-lg ${data.isLoading || (data.isSaving && !data.release.draft) ? "loading" : ""}`,
                    disabled: () => data.isLoading || data.isSaving || (!data.isNew && (!data.hasChanges && !data.release.draft)),
                    onclick: () => {
                        data.release.draft = false;
                        save();
                    },
                },
                t.span({
                    className: "txt",
                    textContent: () => data.isNew || data.release.draft ? "Publish release" : "Update release",
                }),
            ),
        ),
    );

    return modal;
}
