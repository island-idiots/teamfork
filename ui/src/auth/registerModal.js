import { externalAuthBar } from "./externalAuthBar";

window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens an auth registration modal.
 *
 * @example
 * ```js
 * app.modals.openRegister()
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openRegister = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    // apply resets
    app.store.mfa = { id: "", method: "" };
    app.store.errors = null;

    const modal = registerModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function registerModal(modalSettings) {
    const formId = "register" + app.utils.randomString();

    let modal;

    const data = store({
        isRegistering: false,
        isLoading: false,
        authMethods: {},
        // --- form fields
        email: "",
        username: "",
        password: "",
        passwordConfirm: "",
    });

    loadAuthMethods();

    async function loadAuthMethods() {
        data.isLoading = true;

        try {
            data.authMethods = await app.pb.collection("users").listAuthMethods();
            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                setTimeout(() => app.modals.close(modal), 0);
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    async function submit() {
        if (data.isRegistering) {
            return;
        }

        data.isRegistering = true;

        try {
            await app.pb.collection("users").create({
                email: data.email,
                username: data.username,
                password: data.password,
                passwordConfirm: data.passwordConfirm,
            }, { requestKey: "registerUser" });

            app.pb.collection("users").requestVerification(data.email);

            app.modals.close(modal, true);

            // for the simpler case when no verification or mfa is required,
            // try to authenticate the newly created user
            //
            // note: don't check mfa.enabled since it could be conditional
            if (data.authMethods?.password?.enabled) {
                try {
                    const identity = data.authMethods.password.identityFields.includes("email")
                        ? data.email
                        : data.username;

                    const record = await app.pb.collection("users").authWithPassword(identity, data.password, {
                        expand: app.utils.defaultUserExpand,
                    });

                    app.toasts.success(`Successfully created and authenticated as ${record.name || record.username}.`);
                } catch (err) {
                    app.modals.openLogin();

                    if (err.response?.mfaId) {
                        //  need mfa
                        app.store.mfa = {
                            id: err.response.mfaId,
                            method: "password",
                        };
                        app.toasts.success(`Successfully created new user.`);
                    } else if (err.status == 400 || err.status == 403) {
                        // most likely need verification
                        app.toasts.success(
                            `Successfully created new user. Please check your email for further instructions.`,
                            { duration: 5000 },
                        );
                    }
                }
            }

            app.store.errors = null;
        } catch (err) {
            app.checkApiError(err);
        }

        data.isRegistering = false;
    }

    function usernamify(val) {
        return app.utils.slugify(val, "_");
    }

    const watchers = [
        watch(() => data.email, (newEmail, oldEmail) => {
            const oldAutoUsername = usernamify(oldEmail?.split("@")?.[0] || oldEmail || "");
            if (oldAutoUsername == data.username) {
                data.username = usernamify(newEmail?.split("@")?.[0] || newEmail || "");
            }
        }),
    ];

    modal = t.div(
        {
            pbEvent: "registerModal",
            className: "modal popup sm register-modal",
            onbeforeopen: () => {
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (!forceClosed && data.isRegistering) {
                    return false;
                }

                return modalSettings.onbeforeclose?.(el, forceClosed);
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
            t.h5({ className: "modal-title", textContent: "Register" }),
            t.button(
                {
                    type: "button",
                    className: "btn circle sm secondary transparent",
                    ariaLabel: app.attrs.tooltip("Close"),
                    disabled: () => data.isRegistering,
                    onclick: () => app.modals.close(modal),
                },
                t.i({ className: "ri-close-line", ariaHidden: true }),
            ),
        ),
        t.div(
            { className: "modal-content" },
            t.div(
                { className: "flex-column" },
                t.form(
                    {
                        id: formId,
                        className: "auth-form register-form grid",
                        autocomplete: "off",
                        inert: () => data.isRegistering,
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
                    t.div(
                        { className: "col-sm-12" },
                        t.div(
                            { className: "field" },
                            t.label({ htmlFor: formId + ".email" }, "Email"),
                            t.input({
                                id: formId + ".email",
                                name: "email",
                                type: "email",
                                required: true,
                                autofocus: true,
                                autocomplete: "off",
                                value: () => data.email || "",
                                oninput: (e) => data.email = e.target.value,
                            }),
                        ),
                    ),
                    t.div(
                        { className: "col-sm-12" },
                        t.div(
                            { className: "field" },
                            t.label({ htmlFor: formId + ".username" }, "Username"),
                            t.input({
                                id: formId + ".username",
                                name: "username",
                                type: "text",
                                required: true,
                                autocomplete: "off",
                                value: () => data.username || "",
                                oninput: (e) => data.username = usernamify(e.target.value),
                            }),
                        ),
                    ),
                    t.div(
                        { className: "col-sm-12" },
                        t.div(
                            { className: "fields" },
                            t.div(
                                { className: "field" },
                                t.label({ htmlFor: formId + ".password" }, "Password"),
                                t.input({
                                    id: formId + ".password",
                                    name: "password",
                                    type: "password",
                                    required: true,
                                    maxLength: 72,
                                    className: "inline-error",
                                    autocomplete: "new-password",
                                    value: () => data.password,
                                    oninput: (e) => data.password = e.target.value,
                                }),
                            ),
                            t.span({ className: "delimiter" }),
                            t.div(
                                { className: "field" },
                                t.label({ htmlFor: formId + ".passwordConfirm" }, "Password confirm"),
                                t.input({
                                    id: formId + ".passwordConfirm",
                                    name: "passwordConfirm",
                                    type: "password",
                                    required: true,
                                    className: "inline-error",
                                    autocomplete: "new-password",
                                    value: () => data.passwordConfirm,
                                    oninput: (e) => data.passwordConfirm = e.target.value,
                                }),
                            ),
                        ),
                    ),
                    t.div(
                        { className: "col-sm-12" },
                        t.button(
                            {
                                type: "submit",
                                className: () =>
                                    `btn lg full-width next ${
                                        data.isRegistering || data.isLoading ? "loading" : ""
                                    }`,
                                disabled: () => data.isRegistering || data.isLoading,
                            },
                            t.span({ className: "txt" }, "Register"),
                            t.i({ className: "ri-arrow-right-line", ariaHidden: true }),
                        ),
                    ),
                ),
                () => {
                    if (app.utils.isEmpty(data.authMethods)) {
                        return;
                    }

                    const sections = [t.hr()];

                    // "Login" separator
                    sections.push(t.div(
                        { className: "txt-center" },
                        t.button({
                            type: "button",
                            className: "link-primary txt-bold",
                            textContent: "Login",
                            onclick: () => {
                                app.modals.close(modal);
                                app.modals.openLogin();
                            },
                        }),
                        " if you already have an account",
                        () => data.authMethods?.oauth2?.enabled ? " or authenticate with:" : ".",
                    ));

                    // OAuth2 auth
                    if (data.authMethods?.oauth2?.enabled) {
                        sections.push(externalAuthBar(data.authMethods.oauth2.providers, {
                            onbeforeauth: () => {
                                if (data.isRegistering) {
                                    return false;
                                }
                                data.isRegistering = true;
                            },
                            onafterauth: () => data.isRegistering = false,
                        }));
                    }

                    return sections;
                },
            ),
        ),
    );

    return modal;
}
