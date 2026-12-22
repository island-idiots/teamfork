window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens user ban upsert modal.
 *
 * @example
 * ```js
 * app.modals.openBanUpsert(user)
 * ```
 *
 * @param {Object} [modalSettings]
 */
window.app.modals.openBanUpsert = function(user, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // record specific events
    onsave: null, // function(user, banRecord) {},
    ondelete: null, // function(user, banRecord) {},
}) {
    app.store.errors = null; // reset

    const modal = banUpsertModal(user, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function banUpsertModal(user, modalSettings) {
    const formId = "banModal" + app.utils.randomString();

    let modal;

    const modalData = store({
        isLoading: false,
        isSaving: false,
        isDeleting: false,
        originalBan: {},
        ban: {},
        get isNew() {
            return app.utils.isEmpty(modalData.originalBan?.id);
        },
        get originalBanHash() {
            return JSON.stringify(modalData.originalBan);
        },
        get banHash() {
            return JSON.stringify(modalData.ban);
        },
        get hasChanges() {
            return modalData.originalBanHash != modalData.banHash;
        },
        get isBusy() {
            return modalData.isLoading || modalData.isSaving || modalData.isDeleting;
        },
    });

    async function initBan() {
        modalData.isLoading = true;

        try {
            const result = await app.pb.collection("bans").getFullList({
                filter: app.pb.filter("user={:id}", { id: user.id }),
                requestKey: formId,
            });

            if (!result.length) {
                modalData.originalBan = {};
                modalData.ban = {};
            } else {
                modalData.originalBan = JSON.parse(JSON.stringify(result[0]));
                modalData.ban = result[0];
            }

            modalData.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.checkApiError(err);
                modalData.isLoading = false;
                setTimeout(() => app.modals.close(modal, true), 0);
            }
        }
    }

    async function saveBan() {
        if (modalData.isBusy) {
            return;
        }

        modalData.isSaving = true;

        try {
            const isNew = modalData.isNew;

            const payload = Object.assign({
                user: user.id,
            }, modalData.ban);

            let ban;
            if (isNew) {
                ban = await app.pb.collection("bans").create(payload);
            } else {
                ban = await app.pb.collection("bans").update(modalData.originalBan.id, payload);
            }

            modalSettings.onsave?.(user, ban);

            if (isNew) {
                app.toasts.success(`Successfully banned user ${user.username}.`);
            } else {
                app.toasts.success(`Successfully updated ban settings for user ${user.username}.`);
            }

            modalData.isSaving = false;

            app.modals.close(modal, true);
        } catch (err) {
            if (!err.isAbort) {
                app.checkApiError(err);
                modalData.isSaving = false;
            }
        }
    }

    async function removeBan() {
        if (modalData.isBusy || modalData.isNew) {
            return;
        }

        modalData.isDeleting = true;

        try {
            await app.pb.collection("bans").delete(modalData.originalBan.id);

            modalSettings.ondelete?.(user, modalData.originalBan);

            app.toasts.success(`Successfully unbanned user ${user.username}.`);

            modalData.isDeleting = false;

            app.modals.close(modal, true);
        } catch (err) {
            if (!err.isAbort) {
                app.checkApiError(err);
                modalData.isDeleting = false;
            }
        }
    }

    modal = t.div(
        {
            pbEvent: "banUpsertModal",
            className: "modal popup ban-upsert-modal",
            inert: () => modalData.isSaving,
            onbeforeopen: () => {
                initBan();
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                if (forceClosed) {
                    return modalSettings.onbeforeclose?.(el, forceClosed);
                }

                if (modalData.isLoading || modalData.isSaving) {
                    return false;
                }

                if (!modalData.hasChanges) {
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
                app.pb.cancelRequest(formId);
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
        },
        t.header(
            { className: "modal-header" },
            t.h5(
                { className: "modal-title inline-flex" },
                t.span({ className: "txt" }, () => modalData.isNew ? "Ban user" : "Ban settings for"),
                app.components.userAvatar({ user: user, className: "xs" }),
                t.span({ className: "txt" }, user.username),
            ),
            t.button(
                {
                    type: "button",
                    className: "btn circle sm secondary transparent",
                    ariaLabel: app.attrs.tooltip("Close"),
                    disabled: () => modalData.isSubmitting,
                    onclick: () => app.modals.close(modal),
                },
                t.i({ className: "ri-close-line", ariaHidden: true }),
            ),
        ),
        t.form(
            {
                id: formId,
                className: "modal-content",
                inert: () => modalData.isSaving,
                onsubmit: (e) => {
                    e.preventDefault();
                    saveBan();
                },
            },
            t.div(
                { className: "grid" },
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".until" }, "Ban until"),
                        t.input({
                            id: formId + ".until",
                            name: "until",
                            type: "datetime-local",
                            step: 1,
                            min: app.utils.toDatetimeLocalInputValue(new Date()),
                            value: () => app.utils.toDatetimeLocalInputValue(modalData.ban.until),
                            onchange: (e) => {
                                // don't clear until blur
                                // https://ganigeorgiev.com/pocketbase/pocketbase/issues/7726
                                if (!e.target.value) {
                                    return;
                                }
                                modalData.ban.until = app.utils.toRFC3339Datetime(e.target.value);
                            },
                            onblur: (e) => {
                                modalData.ban.until = null; // change to an invalid value to force reactive update
                                modalData.ban.until = app.utils.toRFC3339Datetime(e.target.value);
                            },
                        }),
                    ),
                    t.div({ className: "field-help" }, "Leave empty for Indefinitely."),
                ),
                t.div(
                    { className: "col-sm-12" },
                    t.div(
                        { className: "field" },
                        t.label({ htmlFor: formId + ".note" }, "Note"),
                        t.textarea({
                            id: formId + ".note",
                            name: "note",
                            rows: 3,
                            value: () => modalData.ban.note || "",
                            oninput: (e) => modalData.ban.note = e.target.value,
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
                    disabled: () => modalData.isSaving,
                    onclick: () => app.modals.close(modal),
                },
                t.span({ className: "txt" }, "Close"),
            ),
            () => {
                if (modalData.isNew) {
                    return;
                }

                return t.button(
                    {
                        type: "button",
                        className: "btn transparent success",
                        disabled: () => modalData.isBusy,
                        onclick: () => removeBan(),
                    },
                    t.span({ className: "txt" }, "Remove ban"),
                );
            },
            t.button(
                {
                    type: "submit",
                    "html-form": formId,
                    className: () => `btn expanded danger ${modalData.isSaving ? "loading" : ""}`,
                    disabled: () => modalData.isBusy || (!modalData.isNew && !modalData.hasChanges),
                },
                t.span({ className: "txt" }, () => modalData.isNew ? "Ban user" : "Save changes"),
            ),
        ),
    );

    return modal;
}
