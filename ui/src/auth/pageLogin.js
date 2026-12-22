import { createLoginStore, loginFormBody, loginTabsHeader } from "./loginModal";

/**
 * Renders a full page login screen, used in place of the regular app
 * content whenever there is no authenticated user.
 */
export function pageLogin() {
    const data = createLoginStore();

    return t.div(
        { className: "app-body login-page" },
        t.div(
            { className: "login-page-card" },
            () => {
                if (data.isLoading) {
                    return t.div({ className: "txt-center" }, t.span({ className: "loader lg m-auto" }));
                }

                if (app.utils.isEmpty(data.authMethods)) {
                    return t.h6({ className: "m-auto" }, "Failed to load the available auth methods.");
                }

                return [
                    t.div(
                        { className: "flex-column gap-sm login-page-header" },
                        t.h5({ className: "login-page-title" }, "Login required"),
                        t.p({ className: "txt-hint" }, "You need to sign in to access this content."),
                        loginTabsHeader(data),
                    ),
                    loginFormBody(data),
                ];
            },
        ),
    );
}
