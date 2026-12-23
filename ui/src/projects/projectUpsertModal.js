window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens a project upsert modal.
 *
 * @example
 * ```js
 * // create
 * app.modals.openProjectUpsert()
 *
 * // update
 * app.modals.openProjectUpsert(project)
 * ```
 *
 * @param {mixed}  [idOrProject]
 * @param {Object} [modalSettings]
 */
window.app.modals.openProjectUpsert = function(idOrProject = null, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // project specific events
    onsave: null, // function(project, isNew) {},
    ondelete: null, // function(project) {},
}) {
    app.store.errors = null; // reset

    const modal = projectUpsertModal(idOrProject, modalSettings);
    if (!modal) {
        return;
    }

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function projectUpsertModal(idOrProject, modalSettings) {
    const formId = "projectUpsert" + app.utils.randomString();

    let modal;

    const modalData = store({
        isLoading: true,
        isSaving: false,
        originalProject: {},
        project: {},
        originalLinks: [],
        links: [],
        get isNew() {
            return app.utils.isEmpty(modalData.originalProject?.id);
        },
        get originalProjectHash() {
            return JSON.stringify(modalData.originalProject);
        },
        get projectHash() {
            return JSON.stringify(modalData.project);
        },
        get originalLinksHash() {
            return JSON.stringify(modalData.originalLinks);
        },
        get linksHash() {
            return JSON.stringify(modalData.links);
        },
        get hasChanges() {
            return (
                modalData.originalProjectHash != modalData.projectHash
                || modalData.originalLinksHash != modalData.linksHash
            );
        },
    });

    async function initProject(idOrProject) {
        modalData.isLoading = true;

        const projectId = typeof idOrProject == "string" ? idOrProject : idOrProject?.id || "";

        // new project
        if (!projectId) {
            // normalize empty project data
            const emptyProject = app.utils.isObject(idOrProject) ? idOrProject : {};
            emptyProject.id = emptyProject.id || projectId;
            emptyProject.accentColor = emptyProject.accentColor || app.utils.predefinedAccentColors[0];
            const rawProject = JSON.stringify(emptyProject);

            modalData.originalProject = JSON.parse(rawProject);
            modalData.project = JSON.parse(rawProject);
            modalData.isLoading = false;
            return;
        }

        try {
            // refetch to ensure that all records are up-to-date
            const [
                project,
                links,
            ] = await Promise.all([
                app.pb.collection("projects").getOne(projectId, {
                    requestKey: "initProject:" + projectId,
                }),
                app.pb.collection("links").getFullList({
                    sort: "order",
                    filter: app.pb.filter("project={:id}", { id: projectId }),
                    requestKey: "initProjectLinks:" + projectId,
                }),
            ]);

            modalData.originalProject = JSON.parse(JSON.stringify(project));
            modalData.project = project;

            modalData.originalLinks = JSON.parse(JSON.stringify(links));
            modalData.links = links;

            modalData.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                modalData.isLoading = false;
                setTimeout(() => app.modals.close(modal, true), 0);
            }
        }
    }

    async function save(close = true) {
        if (modalData.isSaving || (!modalData.isNew && !modalData.hasChanges)) {
            return;
        }

        modalData.isSaving = true;

        try {
            const isNew = app.utils.isEmpty(modalData.originalProject?.id);

            // save project
            if (isNew || modalData.originalProjectHash != modalData.projectHash) {
                let rawProject;
                if (isNew) {
                    rawProject = await app.pb.collection("projects").create(modalData.project);
                } else {
                    rawProject = await app.pb.collection("projects").update(
                        modalData.originalProject.id,
                        modalData.project,
                    );
                }

                modalData.originalProject = JSON.parse(JSON.stringify(rawProject));
                modalData.project = rawProject;
            }

            // save links
            if (modalData.originalLinksHash != modalData.linksHash) {
                // normalize links data
                modalData.links.forEach((link) => {
                    if (!link.project) {
                        link.project = modalData.project.id;
                    }
                });

                await app.saveRelations("links", modalData.originalLinks, modalData.links);
                const rawLinks = JSON.stringify(modalData.links);
                modalData.originalLinks = JSON.parse(rawLinks);
            }

            modalSettings?.onsave?.(modalData.originalProject, isNew);

            // resync store data
            app.store.errors = null;
            if (modalData.project.id == app.store.activeProject?.id) {
                await app.store.loadActiveProject(modalData.project.name, true);
            }

            app.toasts.success(
                isNew ? `Created project ${modalData.project.title}` : "Updated project settings.",
                { key: formId },
            );

            modalData.isSaving = false;

            if (close) {
                app.modals.close(modal, true);
            }
        } catch (err) {
            if (!err?.isAbort) {
                modalData.isSaving = false;
                app.checkApiError(err);
            }
        }
    }

    function resetForm() {
        modalData.project = JSON.parse(modalData.originalProjectHash);
        modalData.links = JSON.parse(modalData.originalLinksHash);
    }

    const watchers = [
        // autosync key with title for new projects
        watch(() => modalData.project.title, (newTitle, oldTitle) => {
            if (!modalData.isNew || typeof oldTitle == "undefined") {
                return;
            }

            const oldKey = app.utils.slugify(oldTitle);
            if (!modalData.project.name || oldKey == modalData.project.name) {
                modalData.project.name = app.utils.slugify(newTitle);
            }
        }),

        // normalize links order prop
        watch(() => modalData.linksHash, () => {
            let order = 0;
            for (const link of modalData.links) {
                if (link._toDelete) {
                    continue;
                }
                link.order = order++;
            }
        }),
    ];

    const logoInput = t.input({
        hidden: true,
        type: "file",
        accept: "image/*",
        onchange: (e) => {
            modalData.project.logo = e.target.files?.[0];
            e.target.value = ""; // reset
        },
    });

    modal = t.div(
        {
            pbEvent: "projectUpsertModal",
            className: "modal project-upsert-modal accent-vars",
            "html-data-accent": () => app.utils.isDark(modalData.project?.accentColor) ? "dark" : "light",
            style: () => modalData.project.accentColor ? `--accentColor: ${modalData.project.accentColor}` : "",
            inert: () => modalData.isSaving,
            onbeforeopen: () => {
                initProject(idOrProject);

                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (forceClosed) {
                    return modalSettings.onbeforeclose?.(el, forceClosed);
                }

                if (modalData.isLoading || modalData.isSaving) {
                    return false;
                }

                if (!modalData.hasChanges) {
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
            t.div(
                { className: "flex" },
                t.h5(
                    { className: "modal-title" },
                    () => {
                        if (modalData.isLoading) {
                            return t.span({ className: "loader" });
                        }

                        if (modalData.isNew) {
                            return "Create new project";
                        }

                        return "Project settings";
                    },
                ),
                () => {
                    if (
                        modalData.isNew ||
                        (!app.store.hasProjectPermission("manageProjectSettings") && !app.store.hasGlobalPermission("manageProjects"))
                    ) {
                        return;
                    }

                    return [
                        t.button(
                            {
                                type: "button",
                                className: "btn circle sm secondary transparent",
                                title: "More options",
                                disabled: () => modalData.isSaving || modalData.isLoading,
                                "html-popovertarget": formId + "options-dropdown",
                            },
                            t.i({ className: "ri-more-line", ariaHidden: true }),
                        ),
                        t.div(
                            {
                                id: formId + "options-dropdown",
                                className: "dropdown nowrap",
                                popover: "auto",
                            },
                            () => deleteProjectButton(modalData, modalSettings),
                        ),
                    ];
                },
            ),
        ),
        t.form(
            {
                id: formId,
                className: "modal-content",
                inert: () => modalData.isLoading || modalData.isSaving,
                onsubmit: (e) => {
                    e.preventDefault();
                    save();
                },
            },
            t.div(
                { className: "grid" },
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "fields project-accent-picker" },
                        t.div(
                            { className: "field addon p-0" },
                            logoInput,
                            t.button(
                                {
                                    className: "thumb",
                                    type: "button",
                                    ariaDescription: app.attrs.tooltip(
                                        () =>
                                            (modalData.project.logo ? "Change logo" : "Upload logo")
                                            + "\n(recommended 40x40 SVG)",
                                        "bottom",
                                    ),
                                    onclick: () => logoInput.click(),
                                },
                                () => {
                                    if (!modalData.project.logo) {
                                        return t.i({ className: "ri-image-add-line", ariaHidden: true });
                                    }

                                    // existing file
                                    if (typeof modalData.project.logo == "string") {
                                        return t.img({
                                            alt: () => `${modalData.project.title} logo`,
                                            src: () =>
                                                app.pb.files.getURL(modalData.project, modalData.project.logo, {
                                                    thumb: "100x100",
                                                }),
                                        });
                                    }

                                    // new file
                                    return app.components.uploadedImagePreview({
                                        file: () => modalData.project.logo,
                                    });
                                },
                                t.span(
                                    {
                                        tabIndex: -1,
                                        role: "button",
                                        className: "remove-btn",
                                        title: "Clear",
                                        hidden: () => !modalData.project.logo,
                                        onclick: (e) => {
                                            e.preventDefault();
                                            e.stopPropagation();
                                            modalData.project.logo = "";
                                        },
                                    },
                                    t.i({ className: "ri-close-line", ariaHidden: true }),
                                ),
                            ),
                        ),
                        t.div({ className: "delimiter" }),
                        t.div(
                            { className: "field" },
                            t.label({ htmlFor: formId + ".accentColor" }, "Accent color"),
                            app.components.colorPicker({
                                id: formId + ".accentColor",
                                name: "accentColor",
                                value: () => modalData.project.accentColor || "",
                                onchange: (newColor) => modalData.project.accentColor = newColor,
                                predefinedColors: () => app.utils.predefinedAccentColors,
                            }),
                        ),
                    ),
                ),
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "fields" },
                        t.div(
                            { className: "field" },
                            t.label({ htmlFor: formId + ".title" }, "Title"),
                            t.input({
                                type: "text",
                                id: formId + ".title",
                                name: "title",
                                required: true,
                                spellcheck: false,
                                value: () => modalData.project.title || "",
                                oninput: (e) => modalData.project.title = e.target.value,
                            }),
                        ),
                        t.div({ className: "delimiter" }),
                        t.div(
                            { className: "field" },
                            t.label({ htmlFor: formId + ".name" }, "Name"),
                            t.input({
                                type: "text",
                                id: formId + ".name",
                                name: "name",
                                required: true,
                                spellcheck: false,
                                value: () => modalData.project.name || "",
                                oninput: (e) => {
                                    modalData.project.name = app.utils.slugify(e.target.value);
                                },
                            }),
                        ),
                    ),
                ),
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".description" }, "Description"),
                        t.input({
                            type: "text",
                            id: formId + ".description",
                            name: "description",
                            value: () => modalData.project.description || "",
                            oninput: (e) => modalData.project.description = e.target.value,
                        }),
                    ),
                ),
                // header links
                t.div(
                    { className: "col-sm-12" },
                    t.p({ className: "txt-bold txt-sm txt-hint" }, "Additional header menu links"),
                    app.components.sortable({
                        className: "fields-list project-header-links",
                        handle: ".sort-handle",
                        data: () => modalData.links,
                        onchange: function(sortedList, fromIndex, toIndex) {
                            modalData.links = sortedList;
                        },
                        dataItem: (link, linkIndex) => {
                            return t.div(
                                {
                                    "html-class": "fields flex-nowrap",
                                    className: () => `fields flex-nowrap ${link._toDelete ? "deleted" : ""}`,
                                },
                                t.div(
                                    { className: "field addon sort-handle", title: "Drag" },
                                    t.i({ className: "ri-draggable", ariaHidden: true }),
                                ),
                                t.div(
                                    { className: "field addon field-link-format m-r-5" },
                                    t.button(
                                        {
                                            type: "button",
                                            className: "btn sm circle secondary transparent",
                                            ariaLabel: app.attrs.tooltip(
                                                "Formats:\nShort - icon with tooltip\nLong - icon with text",
                                            ),
                                            disabled: () => link._toDelete,
                                            onclick: () => {
                                                link.compact = !link.compact;
                                            },
                                        },
                                        t.span({
                                            className: "txt",
                                            textContent: () => link.compact ? "Short" : "Long",
                                        }),
                                    ),
                                ),
                                t.div(
                                    { className: "field field-link-icon" },
                                    app.components.iconSelect({
                                        className: "inline-error",
                                        required: true,
                                        disabled: () => link._toDelete,
                                        name: () => `links/${linkIndex}/icon`,
                                        value: () => link.icon,
                                        onchange: (newIcon) => link.icon = newIcon,
                                    }),
                                ),
                                t.div(
                                    { className: "field field-link-title" },
                                    t.input({
                                        type: "text",
                                        required: true,
                                        className: "p-l-0 txt-lg inline-error",
                                        placeholder: "Link title*",
                                        ariaDescription: app.attrs.tooltip("Title", "top-left"),
                                        disabled: () => link._toDelete,
                                        name: () => `links/${linkIndex}/title`,
                                        value: () => link.title || "",
                                        oninput: (e) => link.title = e.target.value,
                                    }),
                                ),
                                t.div(
                                    { className: "field field-link-href" },
                                    t.input({
                                        type: "text",
                                        required: true,
                                        className: "p-l-0 txt-lg inline-error",
                                        placeholder: "Link href*",
                                        ariaDescription: app.attrs.tooltip("URL", "top-left"),
                                        disabled: () => link._toDelete,
                                        name: () => `links/${linkIndex}/href`,
                                        value: () => link.href || "",
                                        oninput: (e) => link.href = e.target.value,
                                    }),
                                ),
                                t.div(
                                    { className: "field addon field-link-action" },
                                    () => {
                                        if (link._toDelete) {
                                            return t.button(
                                                {
                                                    type: "button",
                                                    className: "btn sm circle success transparent",
                                                    ariaLabel: app.attrs.tooltip("Restore"),
                                                    onclick: () => {
                                                        delete link._toDelete;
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
                                                    if (!link.id) {
                                                        modalData.links.splice(linkIndex, 1);
                                                    } else {
                                                        link._toDelete = true;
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

                            if (!modalData.links.length) {
                                items.push(t.div(
                                    { rid: "noLinksTxt", className: "field nobg" },
                                    t.div({ className: "txt-center txt-hint" }, "No additional menu links."),
                                ));
                            }

                            items.push(t.div(
                                { rid: "newLinkBtn", className: "field field-btn" },
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn secondary",
                                        disabled: () => modalData.isLoading || modalData.isSaving,
                                        onclick: (e) => {
                                            modalData.links.push({
                                                project: modalData.project.id,
                                                compact: !!modalData.links[modalData.links.length - 1]?.compact,
                                                icon: "ri-puzzle-line",
                                                title: `Link ${modalData.links.length + 1}`,
                                                href: "https://example.com",
                                            });
                                            setTimeout(
                                                () =>
                                                    e.target.closest(".fields-list")?.querySelector(":invalid")
                                                        ?.focus(),
                                                0,
                                            );
                                        },
                                    },
                                    t.i({ className: "ri-add-line", ariaHidden: true }),
                                    t.span({ className: "txt" }, "New link"),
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
                    hidden: () => modalData.isNew || !modalData.hasChanges,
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
                    className: () =>
                        `btn expanded-lg ${modalData.isLoading || modalData.isSaving ? "loading" : ""}`,
                    disabled: () => modalData.isLoading || modalData.isSaving || !modalData.hasChanges,
                },
                t.span({ className: "txt" }, () => (modalData.isNew ? "Create project" : "Update project")),
            ),
        ),
    );

    return modal;
}

function deleteProjectButton(modalData, modalSettings) {
    return t.button(
        {
            type: "button",
            className: "dropdown-item txt-danger",
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();

                app.modals.openProjectDelete(modalData.project, {
                    ondelete: (project) => {
                        modalSettings.ondelete?.(project);
                        app.modals.close(e.target?.closest(".modal"), true);
                    },
                });
            },
        },
        t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
        t.span({ className: "txt" }, "Delete project"),
    );
}
