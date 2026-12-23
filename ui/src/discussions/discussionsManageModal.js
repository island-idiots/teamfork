window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the discussions manage modal for a single project.
 *
 * @example
 * ```js
 * app.modals.openDiscussionsManage(app.store.activeProject)
 * ```
 *
 * @param {Object} project
 * @param {Object} [modalSettings]
 */
window.app.modals.openDiscussionsManage = function(project, modalSettings = {
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    onsave: null, // function(categories, labels) {},
}) {
    if (!project?.id) {
        console.warn("[openDiscussionsManage] expects existing project record, got:", project);
        return;
    }

    app.store.errors = null; // reset

    const modal = discussionsManageModal(project, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function discussionsManageModal(project, modalSettings) {
    const formId = "discussions" + app.utils.randomString();

    let modal;

    const data = store({
        isLoading: true,
        isSaving: false,
        originalCategories: [],
        categories: [],
        originalLabels: [],
        labels: [],
        get originalCategoriesHash() {
            return JSON.stringify(data.originalCategories);
        },
        get categoriesHash() {
            return JSON.stringify(data.categories);
        },
        get originalLabelsHash() {
            return JSON.stringify(data.originalLabels);
        },
        get labelsHash() {
            return JSON.stringify(data.labels);
        },
        get hasChanges() {
            return (
                data.originalCategoriesHash != data.categoriesHash
                || data.originalLabelsHash != data.labelsHash
            );
        },
    });

    async function init() {
        data.isLoading = true;

        try {
            // refetch to ensure that all records are up-to-date
            const [categories, labels] = await Promise.all([
                app.pb.collection("categories").getFullList({
                    filter: app.pb.filter("project={:id}", { id: project.id }),
                    sort: "order",
                    requestKey: "initCategories:" + project.id,
                }),
                app.pb.collection("labels").getFullList({
                    filter: app.pb.filter("project={:id}", { id: project.id }),
                    sort: "order",
                    requestKey: "initLabels:" + project.id,
                }),
            ]);

            data.originalCategories = JSON.parse(JSON.stringify(categories));
            data.categories = categories;

            data.originalLabels = JSON.parse(JSON.stringify(labels));
            data.labels = labels;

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
            // save categories
            if (data.originalCategoriesHash != data.categoriesHash) {
                await app.saveRelations("categories", data.originalCategories, data.categories);
            }
            const rawCategories = JSON.stringify(data.categories);

            // save labels
            if (data.originalLabelsHash != data.labelsHash) {
                await app.saveRelations("labels", data.originalLabels, data.labels);
            }
            const rawLabels = JSON.stringify(data.labels);

            data.originalCategories = JSON.parse(rawCategories);
            data.originalLabels = JSON.parse(rawLabels);

            // resync store data
            app.store.errors = null;
            if (app.store.activeProject?.id == project.id) {
                app.store.activeProject.expand = app.store.activeProject.expand || {};
                app.store.activeProject.expand.categories_via_project = JSON.parse(rawCategories);
                app.store.activeProject.expand.labels_via_project = JSON.parse(rawLabels);
            }

            // note: reparse again to ensure deep cloned none-proxies
            modalSettings?.onsave?.(JSON.parse(rawCategories), JSON.parse(rawLabels));

            app.toasts.success("Successfully updated discussions settings.", { key: formId });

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
        const categoriesToDelete = data.categories.filter((c) => c._toDelete);
        const labelsToDelete = data.labels.filter((l) => l._toDelete);

        if (!categoriesToDelete.length && !labelsToDelete.length) {
            return save(close);
        }

        app.modals.confirm(
            t.div(
                null,
                t.h5(null, "Caution!"),
                t.p(
                    { className: "txt-lg" },
                    "The following relations will be ",
                    t.strong(null, "permanently deleted"),
                    ":",
                ),
                t.ul(
                    null,
                    () => {
                        return categoriesToDelete.map((category) => {
                            return t.li(
                                null,
                                "Category ",
                                t.strong(null, () => category.name),
                                t.em(null, " (and ALL related discussions!)"),
                            );
                        });
                    },
                    () => {
                        return labelsToDelete.map((label) => {
                            return t.li(null, "Label ", t.strong(null, () => label.name));
                        });
                    },
                ),
                t.p(null, "Do you really want to continue?"),
            ),
            () => save(close),
            null,
            { yesButton: "Yes, save changes" },
        );
    }

    function resetForm() {
        data.categories = JSON.parse(data.originalCategoriesHash);
        data.labels = JSON.parse(data.originalLabelsHash);
    }

    const watchers = [
        // normalize categories order prop
        watch(() => data.categoriesHash, () => {
            let order = 0;
            for (const category of data.categories) {
                if (category._toDelete) {
                    continue;
                }
                category.order = order++;
            }
        }),

        // normalize labels order prop
        watch(() => data.labelsHash, () => {
            let order = 0;
            for (const label of data.labels) {
                if (label._toDelete) {
                    continue;
                }
                label.order = order++;
            }
        }),
    ];

    modal = t.div(
        {
            pbEvent: "discussionsManageModal",
            className: "modal discussions-manage-modal",
            inert: () => data.isLoading || data.isSaving,
            onbeforeopen: () => {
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

                    return "Manage discussions";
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
                // categories
                t.div(
                    { className: "col-sm-12" },
                    t.p({ className: "txt-bold" }, "Categories"),
                    app.components.sortable({
                        className: "fields-list project-categories",
                        handle: ".sort-handle",
                        data: () => data.categories,
                        onchange: function(sortedList, fromIndex, toIndex) {
                            data.categories = sortedList;
                        },
                        dataItem: (category, categoryIndex) => {
                            return t.div(
                                {
                                    "html-class": "fields",
                                    className: () => `fields ${!category._toDelete && data.activeCategoryIndex === categoryIndex ? "active" : ""} ${category._toDelete ? "deleted" : ""}`,
                                },
                                t.div(
                                    { className: "field addon sort-handle", title: "Drag" },
                                    t.i({ className: "ri-draggable", ariaHidden: true }),
                                ),
                                t.div(
                                    { className: "field", style: "width: 85px" },
                                    app.components.iconSelect({
                                        className: "inline-error",
                                        required: true,
                                        disabled: () => category._toDelete,
                                        name: () => `categories/${categoryIndex}/icon`,
                                        value: () => category.icon,
                                        onchange: (newIcon) => category.icon = newIcon,
                                    }),
                                ),
                                t.div(
                                    { className: "field full-width" },
                                    t.input({
                                        type: "text",
                                        required: true,
                                        spellcheck: false,
                                        className: "p-l-0 txt-lg inline-error",
                                        placeholder: "Category name*",
                                        disabled: () => category._toDelete,
                                        name: () => `categories/${categoryIndex}/name`,
                                        value: () => category.name || "",
                                        oninput: (e) => category.name = e.target.value,
                                    }),
                                ),
                                () => {
                                    if (category.locked) {
                                        return t.div(
                                            { className: "field addon p-r-10" },
                                            t.span({ className: "label info sm" }, "Locked"),
                                        );
                                    }
                                },
                                t.div(
                                    { className: "field addon" },
                                    () => {
                                        if (category._toDelete) {
                                            return t.button(
                                                {
                                                    type: "button",
                                                    className: "btn sm circle success transparent",
                                                    ariaLabel: app.attrs.tooltip("Restore"),
                                                    onclick: () => {
                                                        delete category._toDelete;
                                                    },
                                                },
                                                t.i({ className: "ri-reset-left-line", ariaHidden: true }),
                                            );
                                        }

                                        return t.button(
                                            {
                                                type: "button",
                                                title: "Options",
                                                className: () => `btn circle sm secondary ${data.activeCategoryIndex === categoryIndex ? "" : "transparent"}`,
                                                onclick: () => {
                                                    if (data.activeCategoryIndex === categoryIndex) {
                                                        data.activeCategoryIndex = null;
                                                    } else {
                                                        data.activeCategoryIndex = categoryIndex;
                                                    }
                                                },
                                            },
                                            t.i({ className: "ri-settings-4-line", ariaHidden: true }),
                                        );
                                    },
                                ),
                                app.components.slide(
                                    () => !category._toDelete && data.activeCategoryIndex === categoryIndex,
                                    t.div(
                                        { className: "sub-fields" },
                                        t.div(
                                            { className: "grid sm" },
                                            t.div(
                                                { className: "col-sm-12" },
                                                t.div(
                                                    { className: "field" },
                                                    t.label(
                                                        {
                                                            htmlFor: () => `${data.uniqueId}.${categoryIndex}.description`,
                                                        },
                                                        t.span({ className: "txt", textContent: "Description" }),
                                                        t.i({
                                                            className: "ri-information-line link-hint",
                                                            ariaLabel: app.attrs.tooltip(
                                                                "Short text of what the category is intended for.",
                                                            ),
                                                        }),
                                                    ),
                                                    t.textarea({
                                                        className: "autoexpand",
                                                        id: () => `${data.uniqueId}.${categoryIndex}.description`,
                                                        name: () => `categories/${categoryIndex}/description`,
                                                        value: () => category.description || "",
                                                        oninput: (e) => category.description = e.target.value,
                                                    }),
                                                ),
                                            ),
                                            t.div(
                                                { className: "col-sm-12" },
                                                t.div(
                                                    { className: "field" },
                                                    t.label(
                                                        {
                                                            htmlFor: () => `${data.uniqueId}.${categoryIndex}.createNote`,
                                                        },
                                                        t.span({ className: "txt", textContent: "Create note" }),
                                                        t.i({
                                                            className: "ri-information-line link-hint",
                                                            ariaLabel: app.attrs.tooltip("Optional note usually shown in the sidebar when creating new discussions. Could be used for guidelines, recommendations, etc."),
                                                        }),
                                                    ),
                                                    t.textarea({
                                                        className: "autoexpand",
                                                        id: () => `${data.uniqueId}.${categoryIndex}.createNote`,
                                                        name: () => `categories/${categoryIndex}/createNote`,
                                                        value: () => category.createNote || "",
                                                        oninput: (e) => category.createNote = e.target.value,
                                                    }),
                                                ),
                                            ),
                                            t.div(
                                                { className: "col-sm-12" },
                                                t.div(
                                                    { className: "field" },
                                                    t.label(
                                                        { htmlFor: () => `${data.uniqueId}.${categoryIndex}.template` },
                                                        "Create template (Markdown)",
                                                    ),
                                                    t.textarea({
                                                        rows: 4,
                                                        id: () => `${data.uniqueId}.${categoryIndex}.template`,
                                                        name: () => `categories/${categoryIndex}/template`,
                                                        value: () => category.template || "",
                                                        oninput: (e) => category.template = e.target.value,
                                                    }),
                                                ),
                                            ),
                                            t.div(
                                                { className: "col-sm-12" },
                                                t.div(
                                                    { className: "flex" },
                                                    t.div(
                                                        { className: "field" },
                                                        t.input({
                                                            type: "checkbox",
                                                            className: "switch",
                                                            id: () => `${data.uniqueId}.${categoryIndex}.locked`,
                                                            name: () => `categories/${categoryIndex}/locked`,
                                                            checked: () => category.locked,
                                                            onchange: (e) => category.locked = e.target.checked,
                                                        }),
                                                        t.label({
                                                            htmlFor: () => `${data.uniqueId}.${categoryIndex}.locked`,
                                                            textContent: "Locked (only users who can manage discussions will be able to create new posts)",
                                                        }),
                                                    ),
                                                    t.button(
                                                        {
                                                            type: "button",
                                                            className: "btn sm circle secondary transparent m-l-auto",
                                                            ariaLabel: app.attrs.tooltip("Delete"),
                                                            onclick: () => {
                                                                data.activeCategoryIndex = null;
                                                                if (!category.id) {
                                                                    data.categories.splice(categoryIndex, 1);
                                                                } else {
                                                                    category._toDelete = true;
                                                                }
                                                            },
                                                        },
                                                        t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
                                                    ),
                                                ),
                                            ),
                                        ),
                                    ),
                                ),
                            );
                        },
                        after: () => {
                            const items = [];

                            if (!data.categories.length) {
                                items.push(t.div(
                                    { rid: "noCategoriesTxt", className: "field nobg" },
                                    t.div({ className: "txt-center txt-hint" }, "No categories yet."),
                                ));
                            }

                            items.push(t.div(
                                { rid: "newCategoryBtn", className: "field field-btn" },
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn secondary",
                                        disabled: () => data.isLoading || data.isSaving,
                                        onclick: (e) => {
                                            data.categories.push({
                                                project: project.id,
                                                icon: "ri-question-line",
                                                title: "",
                                            });
                                            setTimeout(() => {
                                                e.target.closest(".fields-list")?.querySelector(":invalid")?.focus()
                                            }, 0);
                                        },
                                    },
                                    t.i({ className: "ri-add-line", ariaHidden: true }),
                                    t.span({ className: "txt" }, "New category"),
                                ),
                            ));

                            return items;
                        },
                    }),
                ),
                // labels
                t.div(
                    { className: "col-sm-12" },
                    t.p({ className: "txt-bold" }, "Labels"),
                    app.components.sortable({
                        className: "fields-list project-labels",
                        handle: ".sort-handle",
                        data: () => data.labels,
                        onchange: function(sortedList, fromIndex, toIndex) {
                            data.labels = sortedList;
                        },
                        dataItem: (label, labelIndex) => {
                            return t.div(
                                {
                                    "html-class": "fields",
                                    className: () => `fields ${label._toDelete ? "deleted" : ""}`,
                                },
                                t.div(
                                    { className: "field addon sort-handle", title: "Drag" },
                                    t.i({ className: "ri-draggable", ariaHidden: true }),
                                ),
                                t.div(
                                    { className: "field", style: "width: 85px" },
                                    app.components.colorPicker({
                                        predefinedColors: [
                                            "#bc1a60", "#f8dd2a", "#37c5e1", "#ccdcf5", "#302de6",
                                            "#f5cccc", "#e31c1c", "#a3e1b5", "#249947", "#ccd4db",
                                        ],
                                        name: () => `labels/${labelIndex}/color`,
                                        disabled: () => label._toDelete,
                                        value: () => label.color,
                                        onchange: (newColor) => label.color = newColor,
                                    }),
                                ),
                                t.div(
                                    { className: "field full-width" },
                                    t.input({
                                        type: "text",
                                        className: "p-l-0 txt-lg label-name-input inline-error",
                                        placeholder: "Label name*",
                                        required: true,
                                        spellcheck: false,
                                        name: () => `labels/${labelIndex}/name`,
                                        disabled: () => label._toDelete,
                                        value: () => label.name || "",
                                        oninput: (e) => label.name = e.target.value,
                                    }),
                                ),
                                t.div({ className: "field addon" }, () => {
                                    if (label._toDelete) {
                                        return t.button(
                                            {
                                                type: "button",
                                                className: "btn sm circle success transparent",
                                                ariaLabel: app.attrs.tooltip("Restore"),
                                                onclick: () => {
                                                    delete label._toDelete;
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
                                                if (!label.id) {
                                                    data.labels.splice(labelIndex, 1);
                                                } else {
                                                    label._toDelete = true;
                                                }
                                            },
                                        },
                                        t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
                                    );
                                }),
                            );
                        },
                        after: () => {
                            const items = [];

                            if (!data.labels.length) {
                                items.push(t.div(
                                    { rid: "noLabelsTxt", className: "field nobg" },
                                    t.div({ className: "txt-center txt-hint" }, "No labels yet."),
                                ));
                            }

                            items.push(t.div(
                                { rid: "newLabelBtn", className: "field field-btn" },
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn secondary",
                                        disabled: () => data.isLoading || data.isSaving,
                                        onclick: (e) => {
                                            data.labels.push({
                                                project: project.id,
                                                name: "",
                                                color: "#000000",
                                            });
                                            setTimeout(() => {
                                                e.target.closest(".fields-list")?.querySelector(":invalid")?.focus()
                                            }, 0);
                                        },
                                    },
                                    t.i({ className: "ri-add-line" }),
                                    t.span({ className: "txt" }, "New label"),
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
                    onclick: () => resetForm(),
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
