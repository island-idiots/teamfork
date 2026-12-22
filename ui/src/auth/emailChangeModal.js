window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens a change email request modal.
 *
 * @example
 * ```js
 * app.modals.openEmailChange()
 * ```
 *
 * @param {String|Object} userIdOrRecord
 * @param {Object} [modalSettings]
 */
window.app.modals.openEmailChange = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    if (!app.store.user?.id) {
        console.warn("[openEmailChange] need to be authenticated to use this method");
        return;
    }

    app.store.errors = null; // reset

    const modal = emailChangeModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function emailChangeModal(modalSettings) {
    const formId = "emailChange" + app.utils.randomString();

    let modal;

    const data = store({
        isSubmitting: false,
        newEmail: false,
    });

    async function submit() {
        if (data.isSubmitting || !data.newEmail) {
            return;
        }

        data.isSubmitting = true;

        try {
            await app.pb.collection("users").requestEmailChange(data.newEmail);

            data.isSubmitting = false;

            app.modals.close(modal, true);

            app.toasts.success(`A confirmation link was sent to ${data.newEmail}.`);
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isSubmitting = false;
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "emailChangeModal",
            className: "modal popup sm email-change-modal",
            inert: () => data.isSubmitting,
            onbeforeopen: () => {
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
            t.h5({ className: "modal-title" }, "Change email"),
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
                inert: () => data.isSubmitting,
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
                        { className: "field" },
                        t.label({ htmlFor: formId + ".newEmail" }, "New email"),
                        t.input({
                            id: formId + ".newEmail",
                            name: "newEmail",
                            type: "email",
                            required: true,
                            autofocus: true,
                            value: () => data.newEmail || "",
                            oninput: (e) => data.newEmail = e.target.value,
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
                    disabled: () => data.isSubmitting,
                    onclick: () => app.modals.close(modal),
                },
                t.span({ className: "txt" }, "Close"),
            ),
            t.button(
                {
                    type: "submit",
                    "html-form": formId,
                    className: () => `btn expanded  ${data.isSubmitting ? "loading" : ""}`,
                    disabled: () => data.isSubmitting,
                },
                t.span({ className: "txt" }, "Send confirmation link"),
            ),
        ),
    );

    return modal;
}
