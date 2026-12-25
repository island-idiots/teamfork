import { checkAuthError, externalAuthBar } from "./externalAuthBar";

window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens an auth login modal.
 *
 * @example
 * ```js
 * app.modals.openLogin()
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openLogin = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    // apply resets
    app.store.mfa = { id: "", method: "" };
    app.store.errors = null;

    const modal = loginModal(modalSettings);
    if (!modal) {
        return;
    }

    document.body.appendChild(modal);

    app.modals.open(modal);
};

/**
 * Creates the reactive store backing a login form (shared between the login
 * modal and the full-page login screen) and kicks off the auth methods load.
 *
 * @param  {Function} [onloaderror] optional callback invoked if the auth methods fail to load
 * @return {Object}
 */
export function createLoginStore(onloaderror) {
    const data = store({
        isLoading: false,
        isAuthenticating: false,
        authMethods: {},
        get tabs() {
            const result = [];

            if (data.authMethods.password?.enabled) {
                const title = app.utils.sentenize(data.authMethods.password.identityFields.join("/"), false);
                result.push({ title: title, method: "password", form: passwordForm });
            }

            if (data.authMethods.otp?.enabled) {
                result.push({ title: "OTP", method: "otp", form: otpForm });
            }

            return result;
        },
        _activeTabMethod: "",
        get activeTabMethod() {
            if (
                data._activeTabMethod
                && data.tabs.find((tab) =>
                    tab.method == data._activeTabMethod && tab.method != app.store.mfa.method
                )
            ) {
                return data._activeTabMethod;
            }

            return data.tabs.find((tab) => tab.method != app.store.mfa.method)?.method || "";
        },
        set activeTabMethod(method) {
            data._activeTabMethod = method;
        },
    });

    loadAuthMethods();

    async function loadAuthMethods() {
        data.isLoading = true;

        try {
            data.authMethods = await app.pb.collection("users").listAuthMethods();
            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                onloaderror?.(err);
                app.checkApiError(err);
                data.isLoading = false;
            }
        }
    }

    return data;
}

/**
 * Renders the method tabs header (eg. "Email/Username" vs "OTP") for the
 * provided login store, if more than one auth method is available.
 *
 * @param  {Object} modalData
 * @return {Function}
 */
export function loginTabsHeader(modalData) {
    return () => {
        if (modalData.tabs.length <= 1) {
            return;
        }

        return t.div(
            { className: "tabs-header equal-width" },
            () => {
                return modalData.tabs.map((tab) => {
                    return t.button({
                        type: "button",
                        className: () =>
                            `tab-item ${tab.method == modalData.activeTabMethod ? "active" : ""}`,
                        disabled: () => tab.method == app.store.mfa.method,
                        onclick: () => modalData.activeTabMethod = tab.method,
                        textContent: () => tab.title,
                        ariaDescription: app.attrs.tooltip(() =>
                            tab.method == app.store.mfa.method ? "Already used" : ""
                        ),
                    });
                });
            },
        );
    };
}

/**
 * Renders the shared login form content (mfa notice, active tab form,
 * register link and oauth2 bar) for the provided login store.
 *
 * @param  {Object} modalData
 * @return {Function}
 */
export function loginFormBody(modalData) {
    return t.div(
        { className: "flex-column" },
        () => {
            if (!app.store.mfa?.id) {
                return;
            }

            return t.div(
                { className: "alert info txt-center" },
                "Multi-factor authentication is enabled. To finalize your login, please authenticate again with a different method.",
            );
        },
        () => {
            const activeTab = modalData.tabs.find((tab) => tab.method == modalData.activeTabMethod);
            if (!activeTab || activeTab.method == app.store.mfa.method) {
                return; // missing or already used
            }

            return t.div(
                { className: `tab-item tab-${activeTab.method}` },
                () => activeTab.form(modalData),
            );
        },
        () => {
            const sections = [];

            // registration is closed by default (TEAMFORK_OPEN_REGISTRATION) -
            // the "Register" link is just UX, the users collection's createRule
            // is the actual enforcement (see hooks/openRegistration.go)
            const canRegister = modalData.tabs.length && app.store.teamforkOpenRegistration;
            const hasOAuth2 = modalData.authMethods.oauth2?.enabled;

            // "Register"/OAuth2 separator
            if (canRegister || hasOAuth2) {
                sections.push(t.hr());
            }

            if (canRegister) {
                sections.push(t.div(
                    {
                        hidden: () => !!app.store.mfa?.id,
                        className: "txt-center",
                    },
                    t.button({
                        type: "button",
                        className: "link-primary txt-bold",
                        textContent: "Register",
                        onclick: () => {
                            app.modals.close();
                            app.modals.openRegister();
                        },
                    }),
                    " if you don't have an account yet",
                    hasOAuth2 ? " or authenticate with:" : ".",
                ));
            }

            // OAuth2 auth
            if (hasOAuth2) {
                sections.push(externalAuthBar(modalData.authMethods.oauth2.providers, {
                    onbeforeauth: () => {
                        if (modalData.isAuthenticating) {
                            return false;
                        }
                        modalData.isAuthenticating = true;
                    },
                    onafterauth: () => modalData.isAuthenticating = false,
                }));
            }

            return sections;
        },
    );
}

function loginModal(modalSettings) {
    let modal;

    const modalData = createLoginStore(() => setTimeout(() => app.modals.close(modal), 0));

    modal = t.div(
        {
            pbEvent: "loginModal",
            className: "modal popup sm login-modal",
            onbeforeopen: () => {
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (!forceClosed && modalData.isAuthenticating) {
                    return false;
                }

                return modalSettings.onbeforeclose?.(el, forceClosed);
            },
            onafterclose: (el) => {
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
            onmount: (el) => {
                el._authStoreUnsub = app.pb.authStore.onChange((_, record) => {
                    if (record?.id) {
                        app.modals.close(modal, true);
                        app.toasts.success(`Authenticated as ${record.name || record.username}.`);
                    }
                });
            },
            onunmount: (el) => {
                el._authStoreUnsub?.();
            },
        },
        () => {
            if (modalData.isLoading) {
                return t.div({ className: "modal-content txt-center" }, t.span({ className: "loader lg m-auto" }));
            }

            if (app.utils.isEmpty(modalData.authMethods)) {
                return t.h6({ className: "m-auto" }, "Failed to load the available auth methods.");
            }

            return [
                t.header(
                    { className: () => `modal-header ${modalData.tabs.length > 1 ? "isolated" : ""}` },
                    t.div(
                        { className: "flex-column gap-sm" },
                        t.div(
                            { className: "flex" },
                            t.h5({ className: "modal-title", textContent: "Login" }),
                            t.button(
                                {
                                    type: "button",
                                    className: "btn circle sm secondary transparent m-l-auto",
                                    ariaLabel: app.attrs.tooltip("Close"),
                                    disabled: () => modalData.isAuthenticating,
                                    onclick: () => app.modals.close(modal),
                                },
                                t.i({ className: "ri-close-line", ariaHidden: true }),
                            ),
                        ),
                        loginTabsHeader(modalData),
                    ),
                ),
                t.div(
                    { className: "modal-content" },
                    loginFormBody(modalData),
                ),
            ];
        },
    );

    return modal;
}

function passwordForm(modalData) {
    const formId = "passwordForm" + app.utils.randomString();

    const local = store({
        isSubmitting: false,
        isPasswordVisible: false,
        identity: "",
        password: "",
    });

    async function submit() {
        if (modalData.isAuthenticating || local.isSubmitting) {
            return;
        }

        local.isSubmitting = true;
        modalData.isAuthenticating = true;

        try {
            // reuse the loosely detected email in the other forms
            if (local.identity.includes("@")) {
                modalData.prevEmail = local.identity;
            }

            await app.pb.collection("users").authWithPassword(
                local.identity,
                local.password,
                {
                    mfaId: app.store.mfa?.id || undefined,
                    expand: app.utils.defaultUserExpand,
                },
            );

            app.store.errors = null;
        } catch (err) {
            checkAuthError(err, "password");
        }

        local.isSubmitting = false;
        modalData.isAuthenticating = false;
    }

    const watchers = [
        watch(() => modalData.prevEmail, (email) => {
            if (email && modalData.authMethods.password.identityFields.includes("email")) {
                local.identity = email;
            }
        }),
    ];

    return t.form(
        {
            id: formId,
            className: "auth-form password-auth-form grid",
            inert: () => local.isSubmitting,
            onsubmit: (e) => {
                e.preventDefault();
                if (e.target.reportValidity()) {
                    submit();
                }
            },
            onmount: (el) => {
                el.querySelector("[autofocus]")?.focus();
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        t.div(
            { className: "col-sm-12" },
            t.div(
                { className: "field" },
                t.label({
                    htmlFor: formId + ".identity",
                    textContent: () => {
                        return app.utils.sentenize(modalData.authMethods.password.identityFields.join(" or "), false);
                    },
                }),
                t.input({
                    id: formId + ".identity",
                    name: "identity",
                    type: "text",
                    autofocus: true,
                    required: true,
                    value: () => local.identity,
                    oninput: (e) => local.identity = e.target.value,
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
                        required: true,
                        type: () => local.isPasswordVisible ? "text" : "password",
                        value: () => local.password,
                        oninput: (e) => local.password = e.target.value,
                    }),
                ),
                t.div({ className: "field addon" }, () => {
                    if (local.isPasswordVisible) {
                        return t.button(
                            {
                                type: "button",
                                className: "btn sm circle secondary transparent",
                                ariaLabel: app.attrs.tooltip("Hide password"),
                                onclick: () => local.isPasswordVisible = false,
                            },
                            t.i({ className: "ri-eye-off-line", ariaHidden: true }),
                        );
                    }

                    return t.button(
                        {
                            type: "button",
                            className: "btn sm circle secondary transparent",
                            ariaLabel: app.attrs.tooltip("Show password"),
                            onclick: () => local.isPasswordVisible = true,
                        },
                        t.i({ className: "ri-eye-line", ariaHidden: true }),
                    );
                }),
            ),
            t.button({
                type: "button",
                className: "link-hint txt-sm m-t-10",
                textContent: "Forgotten password?",
                onclick: () => {
                    app.modals.close();
                    app.modals.openForgottenPassword();
                },
            }),
        ),
        t.div(
            { className: "col-sm-12" },
            t.button(
                {
                    type: "submit",
                    className: () => `btn lg full-width next ${local.isSubmitting ? "loading" : ""}`,
                    disabled: () => local.isSubmitting || modalData.isAuthenticating,
                },
                t.span({ className: "txt" }, "Login"),
                t.i({ className: "ri-arrow-right-line", ariaHidden: true }),
            ),
        ),
    );
}

function otpForm(modalData) {
    const formId = "otpForm" + app.utils.randomString();

    const local = store({
        isSubmitting: false,
        otpEmail: "",
        otpId: "",
        otpPassword: "",
    });

    async function submit() {
        if (local.isSubmitting || modalData.isAuthenticating) {
            return;
        }

        local.isSubmitting = true;
        modalData.isAuthenticating = true;

        try {
            if (!local.otpId) {
                modalData.prevEmail = local.otpEmail;

                const result = await app.pb.collection("users").requestOTP(local.otpEmail);
                local.otpId = result.otpId;
                app.toasts.info("Check your email for the one-time password.", { duration: 4500 });

                setTimeout(() => {
                    document.getElementById(formId)?.querySelector("[autofocus]")?.focus();
                }, 0);
            } else {
                await app.pb.collection("users").authWithOTP(
                    local.otpId,
                    local.otpPassword,
                    {
                        mfaId: app.store.mfa?.id || undefined,
                        expand: app.utils.defaultUserExpand,
                    },
                );
            }

            app.store.errors = null;
        } catch (err) {
            checkAuthError(err, "otp");
        }

        local.isSubmitting = false;
        modalData.isAuthenticating = false;
    }

    const watchers = [
        watch(() => modalData.prevEmail, (email) => {
            local.otpEmail = email || "";
        }),
    ];

    return t.form(
        {
            id: formId,
            className: "auth-form otp-form grid",
            onsubmit: (e) => {
                e.preventDefault();
                submit();
            },
            onmount: (el) => {
                el.querySelector("[autofocus]")?.focus();
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (local.otpId) {
                return t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".password" }, "One-time password"),
                        t.input({
                            id: formId + ".password",
                            type: "text",
                            name: "password",
                            autofocus: true,
                            required: true,
                            value: () => local.otpPassword || "",
                            oninput: (e) => local.otpPassword = e.target.value,
                        }),
                    ),
                );
            }

            return t.div(
                { className: "col-sm-12" },
                t.div(
                    { className: "field" },
                    t.label({ htmlFor: formId + ".email" }, "Email"),
                    t.input({
                        id: formId + ".email",
                        type: "email",
                        name: "email",
                        autofocus: true,
                        required: true,
                        value: () => local.otpEmail || "",
                        oninput: (e) => local.otpEmail = e.target.value,
                    }),
                ),
            );
        },
        t.div(
            { className: "col-sm-12" },
            t.button(
                {
                    type: "submit",
                    className: () => `btn lg full-width next ${local.isSubmitting ? "loading" : ""}`,
                    disabled: () => local.isSubmitting || modalData.isAuthenticating,
                },
                t.span({ className: "txt" }, () => local.otpId ? "Login" : "Request OTP"),
                t.i({ className: "ri-arrow-right-line", ariaHidden: true }),
            ),
        ),
    );
}
