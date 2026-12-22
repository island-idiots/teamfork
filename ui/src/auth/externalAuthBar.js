export function externalAuthBar(providers, props = {
    onbeforeauth: (name) => {},
    onafterauth: (name) => {},
    onauthsuccess: (authResponse) => {},
    onautherror: (err) => {},
}) {
    const data = store({
        authenticating: "",
    });

    return t.div(
        {
            hidden: () => app.store.mfa.method == "oauth2" || !providers?.length,
            className: "external-auth-bar",
        },
        () => {
            return providers?.map((provider) => {
                const name = provider.displayName || provider.name;

                return t.button(
                    {
                        type: "button",
                        "html-data-provider": provider.name,
                        ariaLabel: app.attrs.tooltip(`Authenticate with ${name}`),
                        className: () => `btn lg circle outline secondary ${data.authenticating == provider.name ? "loading" : ""}`,
                        disabled: () => !!data.authenticating,
                        onclick: () => {
                            if (props.onbeforeauth && props.onbeforeauth(name) === false) {
                                return;
                            }

                            data.authenticating = provider.name;

                            // note: don't use async click handler as it'll be blocked in Safari
                            app.pb.collection("users").authWithOAuth2({
                                provider: provider.name,
                                mfaId: app.store.mfa?.id || undefined,
                                expand: app.utils.defaultUserExpand,
                            }).then((authResponse) => {
                                props.onafterauth?.(authResponse);
                                app.store.errors = null;
                            }).catch((err) => {
                                props.onautherror?.(err);
                                checkAuthError(err, "oauth2");
                            }).finally(() => {
                                data.authenticating = "";
                                props.onafterauth?.();
                            });
                        },
                    },
                    () => {
                        if (provider.logo) {
                            return t.figure(
                                { className: "provider-logo" },
                                t.img({ alt: `${name} logo`, src: "data:image/svg+xml;base64," + btoa(provider.logo) }),
                            );
                        }

                        return t.i({ className: "ri-fingerprint-2-line", ariaHidden: true });
                    },
                );
            });
        },
    );
}

export function checkAuthError(err, authMethod = "") {
    if (!err?.isAbort && err?.response?.mfaId) {
        app.store.mfa = {
            id: err.response.mfaId,
            method: authMethod,
        };
        return err;
    }

    // overwrite the generic error message with a little bit more details
    const statusCode = err?.status << 0;
    if ((statusCode == 400 || statusCode == 403) && err.response) {
        err.response.message = "Invalid credentials or the user is not verified yet. If the latter, please check your mail inbox.";
    }

    return app.checkApiError(err);
}
