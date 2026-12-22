window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens current authenticated user delete confirmation modal.
 *
 * @example
 * ```js
 * app.modals.openUserDelete()
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openUserDelete = function(modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // user specific events
    ondelete: null, // function(user) {},
}) {
    if (!app.store.user?.id) {
        console.warn("[openUserDelete] need to be authenticated to use this method");
        return;
    }

    const modal = userDeleteModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function userDeleteModal(modalSettings) {
    const formId = "userDelete" + app.utils.randomString();

    let modal;

    const data = store({
        isDeleting: false,
        confirmUsername: false,
        get canDelete() {
            return (
                app.store.user?.username
                && data.confirmUsername == app.store.user.username
            );
        },
    });

    async function submit() {
        if (data.isDeleting || !data.canDelete) {
            return;
        }

        data.isDeleting = true;

        try {
            await app.pb.collection("users").delete(app.store.user.id);

            data.isDeleting = false;

            modalSettings.ondelete?.(app.store.user);

            app.toasts.success(`Successfully deleted user ${app.store.user.username}.`);

            app.pb.authStore.clear();
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                data.isDeleting = false;
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "userDeleteModal",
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
            t.h5({ className: "modal-title" }, "Delete account"),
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
                        t.p(
                            null,
                            `Your account will be permanently deleted and all of your existing discussions and comments will be anonymized as "ghost" user.`,
                        ),
                    ),
                ),
                t.div(
                    { className: "col-sm-12" },
                    t.p(
                        null,
                        "Type your username ",
                        t.span(
                            { className: "label" },
                            () => app.store.user?.username,
                            () => app.components.copyButton(app.store.user?.username),
                        ),
                        " to confirm:",
                    ),
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".confirmUsername" }, "Username"),
                        t.input({
                            id: formId + ".confirmUsername",
                            name: "confirmUsername",
                            type: "text",
                            required: true,
                            autofocus: true,
                            value: () => data.confirmUsername || "",
                            oninput: (e) => data.confirmUsername = e.target.value,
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
                        t.span({ className: "txt" }, "Delete account"),
                    ),
                ),
            ),
        ),
    );

    return modal;
}
