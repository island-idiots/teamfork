window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens home settings edit modal.
 *
 * @example
 * ```js
 * app.modals.openHomeSettings({
 *     onsave: (newSettings) => { ... },
 * })
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openHomeSettings = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // model specific events
    onsave: null, // function(newSettings) {},
}) {
    // home.UpdateRule is now superuser-only (see
    // docs/features/project-roles-rbac.md §8) - no role permission covers
    // it, and the app UI never authenticates as an actual PocketBase
    // superuser, so this is unreachable until/unless there's a dedicated
    // UI story for it.
    console.warn("[openHomeSettings] editing the home intro now requires superuser auth, which this app UI never holds");
    return;

    app.store.errors = null; // reset

    const modal = homeSettingsModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function homeSettingsModal(modalSettings) {
    const formId = "homeSettings" + app.utils.randomString();

    let modal;

    const data = store({
        isSaving: false,
        isLoading: false,
        originalSettings: {},
        settings: {},
        get originalSettingsHash() {
            return JSON.stringify(data.originalSettings);
        },
        get settingsHash() {
            return JSON.stringify(data.settings);
        },
        get hasChanges() {
            return data.settingsHash != data.originalSettingsHash;
        },
    });

    async function init() {
        data.isLoading = true;

        try {
            const settings = await app.pb.collection("home").getOne("1");

            data.originalSettings = JSON.parse(JSON.stringify(settings));
            data.settings = settings;

            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    async function save() {
        if (data.isLoading || data.isSaving || !data.hasChanges) {
            return;
        }

        data.isSaving = true;

        try {
            const settings = await app.pb.collection("home").update(data.originalSettings.id, data.settings);
            const rawSettings = JSON.stringify(settings);

            data.originalSettings = JSON.parse(rawSettings); // deep clone to avoid nested props store confusion
            data.settings = JSON.parse(rawSettings);

            modalSettings?.onsave?.(settings);

            data.isSaving = false;

            app.toasts.success("Successfully saved changes.");

            app.modals.close(modal, true);
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isSaving = false;
            }
        }
    }

    function resetForm() {
        data.settings = JSON.parse(data.originalSettingsHash);
    }

    modal = t.div(
        {
            pbEvent: "homeSettingsModal",
            className: "modal lg home-settings-upsert-modal",
            inert: () => data.isLoading,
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
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title" },
                () => {
                    if (data.isLoading) {
                        return t.span({ className: "loader sm" });
                    }

                    return "Edit intro";
                },
            ),
        ),
        t.form(
            {
                id: formId,
                className: "modal-content",
                inert: () => data.isLoading || data.isSaving,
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
                        { className: "field" },
                        t.label({ htmlFor: formId + ".title" }, "Title"),
                        t.input({
                            type: "text",
                            required: true,
                            name: "title",
                            autofocus: "autofocus",
                            value: () => data.settings.title || "",
                            oninput: (e) => data.settings.title = e.target.value,
                        }),
                    ),
                ),
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "field" },
                        app.components.markdownEditor({
                            id: formId + ".content",
                            name: "content",
                            value: () => data.settings.content || "",
                            onchange: (newVal) => data.settings.content = newVal,
                        }),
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
                    disabled: () => data.isSaving,
                    onclick: () => app.modals.close(modal),
                },
                t.span({ className: "txt" }, "Close"),
            ),
            t.button(
                {
                    hidden: () => !data.originalSettings?.id || !data.hasChanges,
                    type: "button",
                    className: "btn secondary transparent",
                    disabled: () => data.isSaving,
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
