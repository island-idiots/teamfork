window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens project delete confirmation modal.
 *
 * @example
 * ```js
 * app.modals.openProjectDelete(project)
 * ```
 *
 * @param {Object} project
 * @param {Object} [modalSettings]
 */
window.app.modals.openProjectDelete = function(project, modalSettings = {
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    ondelete: null, // function(project) {},
}) {
    if (!project?.id) {
        console.warn("[openProjectDelete] missing or invalid project argument");
        return;
    }

    const modal = projectDeleteModal(project, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function projectDeleteModal(project, modalSettings) {
    const formId = "projectDelete" + app.utils.randomString();

    let modal;

    const data = store({
        isDeleting: false,
        confirmName: false,
        get canDelete() {
            return data.confirmName == project.name;
        },
    });

    async function submit() {
        if (data.isDeleting || !data.canDelete) {
            return;
        }

        data.isDeleting = true;

        try {
            await app.pb.collection("projects").delete(project.id);

            data.isDeleting = false;

            modalSettings.ondelete?.(project);

            app.modals.close(modal, true);

            app.toasts.success(`Successfully deleted project ${project.title}.`);

            navigation.navigate("/");
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isDeleting = false;
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "projectDeleteModal",
            className: "modal popup sm user-delete-modal",
            inert: () => data.isDeleting,
            onbeforeopen: () => {
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (!forceClosed && data.isDeleting) {
                    return false;
                }

                return modalSettings.onbeforeclose?.(el, forceClosed);
            },
            onafterclose: (el) => {
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5({ className: "modal-title" }, () => `Delete project ${project.title}`),
            t.button(
                {
                    type: "button",
                    className: "btn circle sm secondary transparent",
                    ariaLabel: app.attrs.tooltip("Close"),
                    disabled: () => data.isSubmitting,
                    onclick: () => app.modals.close(modal),
                },
                t.i({ className: "ri-close-line", ariaHidden: true }),
            ),
        ),
        t.form(
            {
                id: formId,
                className: "modal-content",
                inert: () => data.isDeleting,
                onsubmit: (e) => {
                    e.preventDefault();
                    submit();
                },
            },
            t.div(
                { className: "grid" },
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "alert danger" },
                        t.p({ className: "txt-bold" }, "This operation is not reversible!"),
                        t.p(null, `The project and all its existing data (repositories, releases, discussions, comments, etc.) will be permanently deleted.`),
                    ),
                ),
                t.div(
                    { className: "col-sm-12" },
                    t.p(
                        null,
                        "Type the project name ",
                        t.span(
                            { className: "label" },
                            () => project.name,
                            () => app.components.copyButton(project.name),
                        ),
                        " to confirm:",
                    ),
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".confirmName" }, "Project name"),
                        t.input({
                            id: formId + ".confirmName",
                            name: "confirmName",
                            type: "text",
                            required: true,
                            autofocus: true,
                            value: () => data.confirmName || "",
                            oninput: (e) => data.confirmName = e.target.value,
                        }),
                    ),
                ),
            ),
        ),
        t.footer(
            { className: "modal-footer p-sm" },
            t.div(
                { className: "grid sm" },
                t.div(
                    { className: "col-sm-6" },
                    t.button(
                        {
                            type: "button",
                            className: "btn lg block secondary",
                            disabled: () => data.isDeleting,
                            onclick: () => app.modals.close(modal),
                        },
                        t.span({ className: "txt" }, "Close"),
                    ),
                ),
                t.div(
                    { className: "col-sm-6" },
                    t.button(
                        {
                            type: "submit",
                            "html-form": formId,
                            className: () => `btn lg block danger ${data.isDeleting ? "loading" : ""}`,
                            disabled: () => !data.canDelete || data.isDeleting,
                        },
                        t.span({ className: "txt" }, "Delete project"),
                    ),
                ),
            ),
        ),
    );

    return modal;
}
