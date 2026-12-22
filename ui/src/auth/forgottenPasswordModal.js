import { externalAuthBar } from "./externalAuthBar";

window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens the forgotten password modal.
 *
 * @example
 * ```js
 * app.modals.openForgottenPassword()
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openForgottenPassword = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    // resets
    app.store.errors = null;

    const modal = forgottenPasswordModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function forgottenPasswordModal(modalSettings) {
    const formId = "forgottenPassword" + app.utils.randomString();

    let modal;

    const data = store({
        isSubmitting: false,
        submitted: false,
        email: "",
    });

    async function submit() {
        if (data.isSubmitting || data.submitted) {
            return;
        }

        data.isSubmitting = true;

        try {
            await app.pb.collection("users").requestPasswordReset(data.email);

            data.submitted = true;
            app.store.errors = null;
        } catch (err) {
            app.checkApiError(err);
        }

        data.isSubmitting = false;
    }

    modal = t.div(
        {
            pbEvent: "forgottenPasswordModal",
            className: "modal popup sm forgotten-password-modal",
            onbeforeopen: () => {
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (!forceClosed && data.isSubmitting) {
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
            t.h5({ className: "modal-title", textContent: "Forgotten password" }),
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
        t.div(
            { className: "modal-content" },
            t.form(
                {
                    id: formId,
                    className: "auth-form register-form grid",
                    inert: () => data.isSubmitting,
                    onsubmit: (e) => {
                        e.preventDefault();
                        if (e.target.reportValidity()) {
                            submit();
                        }
                    },
                    onmount: (el) => {
                        el.querySelector("[autofocus]")?.focus();
                    },
                },
                () => {
                    if (data.submitted) {
                        return t.div(
                            { className: "col-sm-12" },
                            t.div(
                                { className: "alert txt-center success" },
                                "We've sent a recovery link to:",
                                t.br(),
                                t.strong(null, data.email),
                            ),
                        );
                    }

                    return [
                        t.div(
                            { className: "col-sm-12" },
                            t.p(
                                { className: "txt-center" },
                                "Enter the email associated with your user and we'll send you a recovery link:",
                            ),
                            t.div(
                                { className: "field" },
                                t.label({ htmlFor: formId + ".email" }, "Email"),
                                t.input({
                                    id: formId + ".email",
                                    name: "email",
                                    type: "email",
                                    autofocus: true,
                                    required: true,
                                    value: () => data.email || "",
                                    oninput: (e) => data.email = e.target.value,
                                }),
                            ),
                        ),
                        t.div(
                            { className: "col-sm-12" },
                            t.button(
                                {
                                    type: "submit",
                                    className: () => `btn lg full-width ${data.isSubmitting ? "loading" : ""}`,
                                    disabled: () => data.isSubmitting,
                                },
                                t.i({ className: "ri-mail-send-line", ariaHidden: true }),
                                t.span({ className: "txt" }, "Send recovery link"),
                            ),
                        ),
                    ];
                },
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "txt-center" },
                        t.button({
                            type: "button",
                            className: "link-hint",
                            textContent: "Back to Login",
                            onclick: () => {
                                app.modals.close(modal);
                                app.modals.openLogin();
                            },
                        }),
                    ),
                ),
            ),
        ),
    );

    return modal;
}
