window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens a user settings modal.
 *
 * @example
 * ```js
 * app.modals.openUserSettings()
 * ```
 *
 * @param {String|Object} userIdOrRecord
 * @param {Object} [modalSettings]
 */
window.app.modals.openUserSettings = function(modalSettings = {
    activeTab: "",
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // user specific events
    onsave: null, // function(user) {},
    ondelete: null, // function(user) {},
}) {
    app.store.errors = null; // reset

    const modal = userSettingsModal(modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function userSettingsModal(modalSettings) {
    const uniqueId = "userSettings" + app.utils.randomString();

    let modal;

    // sshKeys.createRule dropped its maintainer gate entirely (see
    // docs/features/project-roles-rbac.md §8) - any authenticated user can
    // register their own key now, so this tab is no longer permission-gated.
    const tabs = {
        "Profile": profileTab,
        "Notifications": notificationsTab,
        "SSH keys": sshKeysTab,
    };

    const modalData = store({
        isLoading: true,
        isSaving: false,
        authMethods: {},
        originalExternalAuths: [],
        externalAuths: [],
        originalNotificationSettings: {},
        notificationSettings: {},
        originalSSHKeys: [],
        sshKeys: [],
        originalUser: {},
        user: {},
        activeTab: tabs[modalSettings.activeTab] ? modalSettings.activeTab : Object.keys(tabs)[0],
        get originalNotificationSettingsHash() {
            return JSON.stringify(modalData.originalNotificationSettings);
        },
        get notificationSettingsHash() {
            return JSON.stringify(modalData.notificationSettings);
        },
        get originalSSHKeysHash() {
            return JSON.stringify(modalData.originalSSHKeys);
        },
        get sshKeysHash() {
            return JSON.stringify(modalData.sshKeys);
        },
        get originalExternalAuthsHash() {
            return JSON.stringify(modalData.originalExternalAuths);
        },
        get externalAuthsHash() {
            return JSON.stringify(modalData.externalAuths);
        },
        get originalUserHash() {
            return JSON.stringify(modalData.originalUser);
        },
        get userHash() {
            return JSON.stringify(modalData.user);
        },
        get hasChanges() {
            return (
                modalData.originalUserHash != modalData.userHash
                || modalData.originalExternalAuthsHash != modalData.externalAuthsHash
                || modalData.originalSSHKeysHash != modalData.sshKeysHash
                || modalData.originalNotificationSettingsHash != modalData.notificationSettingsHash
            );
        },
    });

    async function initUser() {
        modalData.isLoading = true;

        try {
            if (!app.store.user?.id) {
                throw new Error("no logged in user found");
            }

            // refetch to ensure up-to-date data
            const [
                user,
                authMethods,
                externalAuths,
                sshKeys,
                notificationSettings,
            ] = await Promise.all([
                app.pb.collection("users").getOne(app.store.user.id, {
                    expand: app.utils.defaultUserExpand,
                }),
                app.pb.collection("users").listAuthMethods(),
                app.pb.collection("_externalAuths").getFullList({ sort: "@rowid" }),
                app.pb.collection("sshKeys").getFullList({ sort: "@rowid" }),
                app.pb.collection("notificationSettings").getFullList({
                    filter: app.pb.filter("user={:id}", { id: app.store.user.id }),
                }),
            ]);

            modalData.originalUser = JSON.parse(JSON.stringify(user));
            modalData.user = user;

            modalData.authMethods = authMethods;
            modalData.originalExternalAuths = JSON.parse(JSON.stringify(externalAuths));
            modalData.externalAuths = externalAuths;

            modalData.originalSSHKeys = JSON.parse(JSON.stringify(sshKeys));
            modalData.sshKeys = sshKeys;

            modalData.originalNotificationSettings = notificationSettings[0] ?? { user: user.id };
            modalData.notificationSettings = JSON.parse(JSON.stringify(modalData.originalNotificationSettings));

            modalData.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                modalData.isLoading = false;
                app.checkApiError(err);
                setTimeout(() => app.modals.close(modal, true), 0);
            }
        }
    }

    async function save(close = true) {
        if (modalData.isSaving || !modalData.hasChanges) {
            return;
        }

        modalData.isSaving = true;

        try {
            let needUserSave = modalData.originalUserHash != modalData.userHash;

            // save deleted external auths
            if (modalData.originalExternalAuthsHash != modalData.externalAuthsHash) {
                await app.saveRelations("_externalAuths", modalData.originalExternalAuths, modalData.externalAuths, {
                    presentableField: "provider",
                });
            }

            // save ssh keys
            if (modalData.originalSSHKeysHash != modalData.sshKeysHash) {
                await app.saveRelations("sshKeys", modalData.originalSSHKeys, modalData.sshKeys);
            }

            // save notification settings
            if (modalData.originalNotificationSettingsHash != modalData.notificationSettingsHash) {
                needUserSave = true;

                const payload = Object.assign({
                    user: app.store.user.id,
                }, modalData.notificationSettings.__raw);

                try {
                    if (modalData.originalNotificationSettings?.id) {
                        await app.pb.collection("notificationSettings").update(
                            modalData.originalNotificationSettings.id,
                            payload,
                        );
                    } else {
                        await app.pb.collection("notificationSettings").create(payload);
                    }
                } catch (err) {
                    app.utils.prefixErrorData(err, "notificationSettings/");
                    throw err;
                }
            }

            // save user last for the updated rels expand
            if (needUserSave) {
                const payload = Object.assign({}, modalData.user.__raw);
                delete payload.expand;

                const updatedUser = await app.pb.collection("users").update(modalData.originalUser.id, payload, {
                    expand: app.utils.defaultUserExpand,
                });
                const rawUpdatedUser = JSON.stringify(updatedUser);

                modalData.originalUser = JSON.parse(rawUpdatedUser);
                modalData.user = updatedUser;

                if (modalData.user.id == app.store.user?.id) {
                    app.store.user = JSON.parse(rawUpdatedUser);
                }
            }

            modalSettings?.onsave?.({
                user: JSON.parse(modalData.originalUserHash),
                sshKeys: JSON.parse(modalData.originalSSHKeysHash),
                externalAuths: JSON.parse(modalData.originalExternalAuthsHash),
                notificationSettings: JSON.parse(modalData.originalNotificationSettingsHash),
            });

            app.store.errors = null;

            modalData.isSaving = false;

            app.toasts.success("Successfully updated user settings.", { key: uniqueId });

            if (close) {
                app.modals.close(modal, true);
            }
        } catch (err) {
            if (!err?.isAbort) {
                modalData.isSaving = false;
                app.checkApiError(err, false);
                app.toasts.error(err.message, { key: uniqueId, duration: 4500 });
                setTimeout(changeToFirstErrorTab, 0);
            }
        }
    }

    async function saveWithConfirm(close = true) {
        const externalAuthsToDelete = modalData.externalAuths.filter((ea) => ea._toDelete);
        const sshKeysToDelete = modalData.sshKeys.filter((k) => k._toDelete);

        if (!externalAuthsToDelete.length && !sshKeysToDelete.length) {
            return save(close);
        }

        app.modals.confirm(
            t.div(
                null,
                t.h5(null, "Caution!"),
                t.p(
                    { className: "txt-lg" },
                    "The following relationions will be ",
                    t.strong(null, "permanently deleted"),
                    ":",
                ),
                t.ul(
                    null,
                    () => {
                        return externalAuthsToDelete.map((ea) => {
                            return t.li(null, "External auth ", t.strong(null, () => ea.provider));
                        });
                    },
                    () => {
                        return sshKeysToDelete.map((key) => {
                            return t.li(null, "SSH key ", t.strong(null, () => key.name));
                        });
                    },
                ),
                t.p(null, "Do you really want to continue?"),
            ),
            () => save(close),
            null,
            { yesButton: "Yes, save changes" },
        );
    }

    function resetForm() {
        modalData.externalAuths = JSON.parse(modalData.originalExternalAuthsHash);
        modalData.notificationSettings = JSON.parse(modalData.originalNotificationSettingsHash);
        modalData.sshKeys = JSON.parse(modalData.originalSSHKeysHash);
        modalData.user = JSON.parse(modalData.originalUserHash);
    }

    function changeToFirstErrorTab() {
        const formElem = document.getElementById(uniqueId);

        // ensure that the first invalid field is visible
        const invalidTabContent = formElem?.querySelector(":invalid,.error")?.closest(".tab-content");
        if (!invalidTabContent) {
            return;
        }

        modalData.activeTab = invalidTabContent.dataset.tab;
        setTimeout(() => formElem?.reportValidity?.(), 0);
    }

    modal = t.div(
        {
            pbEvent: "userSettingsModal",
            className: "modal user-settings-modal",
            inert: () => modalData.isLoading,
            onbeforeopen: () => {
                initUser();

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
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
        },
        t.header(
            { className: "modal-header isolated" },
            t.div(
                { className: "flex-column" },
                t.div(
                    { className: "flex" },
                    t.h5(
                        { className: "modal-title" },
                        () => {
                            if (modalData.isLoading) {
                                return t.span({ className: "loader" });
                            }
                            return "User settings";
                        },
                    ),
                    t.button(
                        {
                            type: "button",
                            className: "btn circle sm secondary transparent",
                            title: "More options",
                            disabled: () => modalData.isSaving || modalData.isLoading,
                            "html-popovertarget": uniqueId + "options-dropdown",
                        },
                        t.i({ className: "ri-more-line", ariaHidden: true }),
                    ),
                    t.div(
                        {
                            id: uniqueId + "options-dropdown",
                            className: "dropdown nowrap",
                            popover: "auto",
                        },
                        () => {
                            if (!modalData.user?.email) {
                                return;
                            }

                            return [
                                passwordChangeButton(modalData, modalSettings),
                                t.hr(),
                            ];
                        },
                        () => deleteAccountButton(modalData, modalSettings),
                    ),
                ),
                t.nav({ className: "tabs-header equal-width" }, () => {
                    const items = [];

                    for (let name in tabs) {
                        items.push(t.button({
                            type: "button",
                            className: () => `tab-item ${modalData.activeTab == name ? "active" : ""}`,
                            textContent: name,
                            onclick: (e) => {
                                e.preventDefault();
                                modalData.activeTab = name;
                            },
                        }));
                    }

                    return items;
                }),
            ),
        ),
        t.form(
            {
                id: uniqueId,
                className: "modal-content",
                noValidate: true,
                inert: () => modalData.isSaving,
                onsubmit: (e) => {
                    e.preventDefault();
                    if (e.target.reportValidity()) {
                        saveWithConfirm();
                    }
                },
            },
            () => {
                const items = [];

                for (let name in tabs) {
                    items.push(t.div(
                        {
                            className: "tab-content",
                            "html-data-tab": () => name,
                            hidden: () => name != modalData.activeTab,
                        },
                        tabs[name](modalData, modalSettings),
                    ));
                }

                return items;
            },
        ),
        t.footer(
            { className: "modal-footer" },
            t.button(
                {
                    type: "button",
                    className: "btn transparent m-r-auto",
                    disabled: () => modalData.isSaving,
                    onclick: () => app.modals.close(),
                },
                t.span({ className: "txt" }, "Close"),
            ),
            t.button(
                {
                    hidden: () => !modalData.hasChanges,
                    type: "button",
                    className: "btn secondary transparent",
                    disabled: () => modalData.isSaving,
                    onclick: (e) => {
                        resetForm();
                    },
                },
                t.span({ className: "txt" }, "Reset"),
            ),
            t.button(
                {
                    type: "submit",
                    "html-form": uniqueId,
                    className: () =>
                        `btn expanded  ${modalData.isLoading || modalData.isSaving ? "loading" : ""}`,
                    disabled: () => modalData.isLoading || modalData.isSaving || !modalData.hasChanges,
                },
                t.span({ className: "txt" }, "Save settings"),
            ),
        ),
    );

    return modal;
}

function passwordChangeButton(modalData, modalSettings) {
    const data = store({
        isSending: false,
    });

    async function send() {
        if (data.isSending || !modalData.originalUser?.email) {
            return;
        }

        data.isSending = true;

        try {
            await app.pb.collection("users").requestPasswordReset(modalData.originalUser.email);

            app.toasts.success(`Successfully sent password change email to ${modalData.originalUser.email}.`);
        } catch (err) {
            app.checkApiError(err);
        }

        data.isSending = false;
    }

    return t.button(
        {
            hidden: () => !modalData.originalUser?.email,
            type: "button",
            className: "dropdown-item",
            disabled: () => data.isSending,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();
                send();
            },
        },
        t.i({ className: "ri-mail-lock-line", ariaHidden: true }),
        t.span({ className: "txt" }, "Request password change"),
    );
}

function deleteAccountButton(modalData, modalSettings) {
    return t.button(
        {
            type: "button",
            className: "dropdown-item txt-danger",
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();

                app.modals.openUserDelete({
                    ondelete: () => {
                        modalSettings.ondelete?.(app.store.user);
                        app.modals.close(e.target?.closest(".modal"), true);
                    },
                });
            },
        },
        t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
        t.span({ className: "txt" }, "Delete account"),
    );
}

// Tabs
// -------------------------------------------------------------------

function profileTab(modalData, modalSettings) {
    const uniqueId = "profile" + app.utils.randomString();

    const avatarInput = t.input({
        hidden: true,
        type: "file",
        accept: "image/*",
        onchange: (e) => {
            modalData.user.avatar = e.target.files?.[0];
            e.target.value = ""; // reset
        },
    });

    return t.div(
        { className: "grid" },
        t.div(
            { className: "col-sm-12 txt-center" },
            avatarInput,
            t.button(
                {
                    type: "button",
                    className: "thumb circle handle xl avatar-btn",
                    ariaLabel: app.attrs.tooltip(() => !modalData.user.avatar ? "Upload avatar" : "", "bottom"),
                    onclick: () => avatarInput.click(),
                },
                () => {
                    if (!modalData.user.avatar) {
                        return t.i({ className: "ri-image-add-line", ariaHidden: true });
                    }

                    // existing file
                    if (typeof modalData.user.avatar == "string") {
                        return t.img({
                            alt: "User avatar",
                            src: () =>
                                app.pb.files.getURL(modalData.user, modalData.user.avatar, {
                                    thumb: "100x100",
                                }),
                            ariaDescription: app.attrs.tooltip("Change avatar", "bottom"),
                        });
                    }

                    // new file
                    return app.components.uploadedImagePreview({
                        file: () => modalData.user.avatar,
                    });
                },
                t.span(
                    {
                        tabIndex: -1,
                        role: "button",
                        className: "remove-btn",
                        ariaLabel: app.attrs.tooltip("Clear", "top"),
                        hidden: () => !modalData.user.avatar,
                        onclick: (e) => {
                            e.preventDefault();
                            e.stopPropagation();
                            modalData.user.avatar = "";
                        },
                    },
                    t.i({ className: "ri-close-line", ariaHidden: true }),
                ),
            ),
        ),
        t.div(
            { className: "col-sm-12" },
            t.div(
                { className: "field" },
                t.label({ htmlFor: uniqueId + ".name" }, "Full name"),
                t.input({
                    id: uniqueId + ".name",
                    name: "name",
                    type: "text",
                    value: () => modalData.user.name || "",
                    oninput: (e) => modalData.user.name = e.target.value,
                }),
            ),
        ),
        t.div(
            { className: "col-sm-6" },
            t.div(
                { className: "field" },
                t.label({ htmlFor: uniqueId + ".username" }, "Username"),
                t.input({
                    id: uniqueId + ".username",
                    name: "username",
                    type: "text",
                    required: true,
                    value: () => modalData.user.username || "",
                    oninput: (e) => modalData.user.username = app.utils.slugify(e.target.value, "_"),
                }),
            ),
        ),
        t.div(
            { className: "col-sm-6" },
            t.div(
                { className: "fields" },
                t.div(
                    { className: "field" },
                    t.label({ htmlFor: uniqueId + ".email" }, "Email"),
                    t.input({
                        id: uniqueId + ".email",
                        name: "email",
                        type: "email",
                        required: true,
                        disabled: true,
                        value: () => modalData.user.email || "",
                    }),
                ),
                t.div(
                    { className: "field addon" },
                    t.button(
                        {
                            type: "button",
                            className: "btn sm circle transparent secondary",
                            ariaLabel: app.attrs.tooltip("Change email"),
                            onclick: () => app.modals.openEmailChange(),
                        },
                        t.i({ className: "ri-pencil-line", ariaHidden: true }),
                    ),
                ),
                // hide for now the email visibility toggle because we don't show the email anywhere
                // t.div(
                //     { className: "field addon" },
                //     t.button({
                //         type: "button",
                //         className: () =>
                //             `btn sm ${modalData.user.emailVisibility ? "success transparent" : "secondary"}`,
                //         textContent: () => `Public email: ${modalData.user.emailVisibility ? "On" : "Off"}`,
                //         onclick: () => modalData.user.emailVisibility = !modalData.user.emailVisibility,
                //     }),
                // ),
            ),
        ),
        () => {
            if (!modalData.externalAuths?.length) {
                return;
            }

            return t.div(
                { className: "col-sm-12" },
                externalAuthsSection(modalData),
            );
        },
    );
}

function externalAuthsSection(modalData) {
    return t.div(
        { className: "external-auth-accounts-list-wrapper" },
        t.div({ className: "txt-bold m-b-xs" }, "External accounts"),
        () => {
            return t.div({ className: "list sm external-auth-accounts-list" }, () => {
                return modalData.externalAuths.map((ea, eaIndex) => {
                    const providerInfo = modalData.authMethods?.oauth2?.providers?.find((p) => p.name == ea.provider);

                    return t.output(
                        {
                            "html-data-provider": () => ea.provider,
                            name: () => `_externalAuths/${eaIndex}`,
                            className: () => `list-item ${ea._toDelete ? "disabled" : ""}`,
                        },
                        t.figure({ className: "thumb sm p-5 noshadow" }, () => {
                            if (providerInfo?.logo) {
                                return t.img({
                                    alt: `${name} logo`,
                                    src: "data:image/svg+xml;base64," + btoa(providerInfo.logo),
                                });
                            }

                            return t.i({ className: "ri-fingerprint-2-line", ariaHidden: true });
                        }),
                        t.span({
                            className: "txt",
                            textContent: () => {
                                return providerInfo?.displayName || app.utils.sentenize(ea.provider, false);
                            },
                        }),
                        t.small({
                            className: "txt-hint",
                            textContent: () => ea.providerId,
                        }),
                        t.div(
                            { className: "ctrls" },
                            () => {
                                if (ea._toDelete) {
                                    return t.button(
                                        {
                                            type: "button",
                                            className: "btn sm circle success transparent",
                                            ariaLabel: app.attrs.tooltip("Restore"),
                                            onclick: () => {
                                                delete ea._toDelete;
                                            },
                                        },
                                        t.i({ className: "ri-reset-left-line", ariaHidden: true }),
                                    );
                                }

                                return t.button(
                                    {
                                        type: "button",
                                        className: "btn sm circle secondary transparent",
                                        ariaLabel: app.attrs.tooltip("Remove"),
                                        onclick: () => {
                                            ea._toDelete = true;
                                        },
                                    },
                                    t.i({ className: "ri-close-line", ariaHidden: true }),
                                );
                            },
                        ),
                    );
                });
            });
        },
    );
}

function sshKeysTab(modalData, modalSettings) {
    const uniqueId = "sshKeysTab" + app.utils.randomString();

    return t.div(
        { className: "grid sm ssh-keys-tab" },
        () => {
            return modalData.sshKeys.map((key, keyIndex) => {
                return t.div(
                    {
                        "html-class": "fields-list ssh-key",
                        className: () => `fields-list ${key._toDelete ? "deleted" : null}`,
                    },
                    t.div(
                        { className: "fields" },
                        t.div(
                            { className: "field full-width" },
                            t.input({
                                type: "text",
                                required: true,
                                title: "SSH key name",
                                placeholder: "Name (e.g. Home PC) *",
                                className: () => `txt-lg inline-error ${key._toDelete ? "txt-strikethrough" : ""}`,
                                disabled: () => key._toDelete,
                                name: () => `sshKeys/${keyIndex}/name`,
                                value: () => key.name || "",
                                oninput: (e) => key.name = e.target.value,
                            }),
                        ),
                        t.div(
                            { className: "field addon" },
                            () => {
                                if (key._toDelete) {
                                    return t.button(
                                        {
                                            type: "button",
                                            className: "btn sm circle success transparent",
                                            ariaLabel: app.attrs.tooltip("Restore"),
                                            onclick: () => {
                                                delete key._toDelete;
                                            },
                                        },
                                        t.i({ className: "ri-reset-left-line", ariaHidden: true }),
                                    );
                                }

                                return t.button(
                                    {
                                        type: "button",
                                        className: "btn sm circle secondary transparent",
                                        ariaLabel: app.attrs.tooltip("Delete"),
                                        onclick: () => {
                                            if (!key.id) {
                                                modalData.sshKeys.splice(keyIndex, 1);
                                            } else {
                                                key._toDelete = true;
                                            }
                                        },
                                    },
                                    t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
                                );
                            },
                        ),
                    ),
                    t.div(
                        { className: "field" },
                        t.textarea({
                            rows: 4,
                            required: true,
                            title: "SSH public key",
                            placeholder: "Public key *",
                            disabled: () => key._toDelete,
                            className: () => `inline-error ${key._toDelete ? "txt-strikethrough" : ""}`,
                            id: () => `${uniqueId}.${keyIndex}.publicKey`,
                            name: () => `sshKeys/${keyIndex}/publicKey`,
                            value: () => key.publicKey || "",
                            oninput: (e) => key.publicKey = e.target.value,
                        }),
                    ),
                );
            });
        },
        t.button(
            {
                type: "button",
                className: () => `btn block ${modalData.sshKeys.length ? "transparent" : "secondary"}`,
                onclick: (e) => {
                    modalData.sshKeys.push({
                        user: modalData.user.id,
                        name: "",
                        publicKey: "",
                    });
                    setTimeout(() => e.target.closest(".ssh-keys-tab")?.querySelector(":invalid")?.focus(), 0);
                },
            },
            t.i({ className: "ri-add-line", ariaHidden: true }),
            t.span({ className: "txt" }, "Add new key"),
        ),
    );
}

function notificationsTab(modalData) {
    const uniqueId = "notificationsTab" + app.utils.randomString();

    const local = store({
        isLoading: false,
        projects: [],
        selectedProject: {},

        // projects
        get subscribedToAllProjectEvents() {
            return !!modalData.notificationSettings.projects?.find((id) => id == local.selectedProject?.id);
        },
        set subscribedToAllProjectEvents(state) {
            if (!local.selectedProject?.id) {
                return;
            }

            modalData.notificationSettings.projects = modalData.notificationSettings.projects || [];

            if (state) {
                if (local.subscribedToAllProjectEvents) {
                    return; // already subscribed
                }
                modalData.notificationSettings.projects.push(local.selectedProject.id);
            } else {
                if (!local.subscribedToAllProjectEvents) {
                    return; // already unsubscribed
                }
                app.utils.removeByValue(modalData.notificationSettings.projects, local.selectedProject.id);
            }
        },

        // categories
        get selectedNotificationCategories() {
            return local.selectedProject?.expand?.categories_via_project?.filter((c) => {
                return modalData.notificationSettings.categories?.includes(c.id);
            })?.map((c) => c.id) || [];
        },
        set selectedNotificationCategories(newIds) {
            modalData.notificationSettings.categories = modalData.notificationSettings.categories || [];
            updateNotificationArray(
                modalData.notificationSettings.categories,
                local.selectedNotificationCategories,
                newIds,
            );
        },

        // labels
        get selectedNotificationLabels() {
            return local.selectedProject?.expand?.labels_via_project?.filter((l) => {
                return modalData.notificationSettings.labels?.includes(l.id);
            })?.map((l) => l.id) || [];
        },
        set selectedNotificationLabels(newIds) {
            modalData.notificationSettings.labels = modalData.notificationSettings.labels || [];
            updateNotificationArray(
                modalData.notificationSettings.labels,
                local.selectedNotificationLabels,
                newIds,
            );
        },

        // channels
        get selectedNotificationChannels() {
            if (!modalData.notificationSettings.channels?.length) {
                return [];
            }

            const found = [];

            const repositories = local.selectedProject?.expand?.repositories_via_project || [];
            for (const repo of repositories) {
                const channels = repo?.expand?.channels_via_repository || [];
                for (const ch of channels) {
                    if (modalData.notificationSettings.channels.includes(ch.id)) {
                        found.push(ch.id);
                    }
                }
            }

            return found;
        },
        set selectedNotificationChannels(newIds) {
            modalData.notificationSettings.channels = modalData.notificationSettings.channels || [];
            updateNotificationArray(
                modalData.notificationSettings.channels,
                local.selectedNotificationChannels,
                newIds,
            );
        },
    });

    function updateNotificationArray(arr, oldIds, newIds) {
        // remove old ids
        for (const oldId of oldIds) {
            app.utils.removeByValue(arr, oldId);
        }

        // append new ids
        for (const newId of newIds) {
            arr.push(newId);
        }
    }

    async function loadProjects() {
        local.isLoading = true;

        try {
            local.projects = await app.pb.collection("projects").getFullList({
                sort: "name",
                expand: [
                    "categories_via_project",
                    "labels_via_project",
                    "repositories_via_project.channels_via_repository",
                ].join(","),
                requestKey: uniqueId,
            });

            // load default selected project
            const id = local.selectedProject?.id || app.store.activeProject?.id;
            local.selectedProject = local.projects.find((p) => p.id == id) || local.projects[0];

            local.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                local.isLoading = false;
                app.checkApiError(err);
            }
        }
    }

    return t.div(
        {
            className: "grid notifications-tab",
            onmount: () => {
                loadProjects();
            },
            onunmount: () => {
                app.pb.cancelRequest(uniqueId);
            },
        },
        t.div(
            { className: "col-sm-12" },
            t.div(
                { className: "field" },
                t.input({
                    id: uniqueId + ".emailNotifications",
                    className: "switch",
                    type: "checkbox",
                    name: "notificationSettings/emailNotifications",
                    checked: () => !!modalData.notificationSettings.emailNotifications,
                    onchange: (e) => modalData.notificationSettings.emailNotifications = e.target.checked,
                }),
                t.label({ htmlFor: uniqueId + ".emailNotifications" }, "Allow receiving an email on new notification"),
            ),
            t.div(
                { className: "field-help" },
                t.p(null, `When enabled, you\'ll receive a `, t.strong(null, "batched email"), " for:"),
                t.ul(
                    null,
                    t.li(null, () => `@${modalData.user.username} mentions`),
                    t.li(null, "new comments in watched discussions"),
                    t.li(null, "any of the subscribed project events below"),
                ),
            ),
        ),
        t.div(
            {
                hidden: () => !local.isLoading && !local.projects.length,
                className: "col-sm-12",
            },
            t.hr(),
            t.div(
                { className: "field" },
                t.label({ htmlFor: uniqueId + ".project" }, "Subscription events for project"),
                app.components.select({
                    required: true,
                    placeholder: () => local.isLoading ? "Loading..." : "Select project",
                    options: () =>
                        local.projects.map((p) => {
                            return {
                                value: p,
                                label: `${p.title} (${p.name})`,
                            };
                        }),
                    value: () => local.selectedProject,
                    onchange: (selectedOpts) => {
                        local.selectedProject = selectedOpts?.[0]?.value;
                    },
                }),
            ),
            // project specific events
            t.div(
                { className: "fields-list notification-project-events-settings" },
                t.div(
                    { className: "fields p-t-5 p-b-5 p-l-10" },
                    t.div(
                        { className: "field" },
                        t.input({
                            id: uniqueId + ".subscribedToAllProjectEvents",
                            className: "switch",
                            type: "checkbox",
                            checked: () => local.subscribedToAllProjectEvents,
                            onchange: (e) => local.subscribedToAllProjectEvents = e.target.checked,
                        }),
                        t.label(
                            { htmlFor: uniqueId + ".subscribedToAllProjectEvents" },
                            () => `All "${local.selectedProject?.title || "-"}" subscription events`,
                        ),
                    ),
                ),
                t.div(
                    { className: "field field-all-channels" },
                    t.label({ htmlFor: uniqueId + ".channels" }, "Releases in channels:"),
                    app.components.select({
                        id: uniqueId + ".channels",
                        max: 9999,
                        className: "inline-error",
                        name: "notificationSettings/channels",
                        disabled: () => !local.selectedProject?.id || local.subscribedToAllProjectEvents,
                        placeholder: () => {
                            if (local.subscribedToAllProjectEvents) {
                                return t.span({ className: "txt-success" }, "All channels");
                            }
                            return "none";
                        },
                        options: () => {
                            const options = [];

                            const repositories = local.selectedProject?.expand?.repositories_via_project || [];
                            for (const repo of repositories) {
                                const channels = repo.expand?.channels_via_repository || [];
                                for (const ch of channels) {
                                    options.push({
                                        value: ch.id,
                                        label: `${repo.name} - ${ch.name}`,
                                    });
                                }
                            }

                            return options;
                        },
                        value: () => !local.subscribedToAllProjectEvents ? local.selectedNotificationChannels : [],
                        onchange: (selectedOpts) => {
                            local.selectedNotificationChannels = selectedOpts.map((opt) => opt.value);
                        },
                    }),
                ),
                t.div(
                    { className: "field field-discussion-categories" },
                    t.label({ htmlFor: uniqueId + ".categories" }, "Discussions in categories:"),
                    app.components.select({
                        id: uniqueId + ".categories",
                        max: 9999,
                        className: "inline-error",
                        name: "notificationSettings/categories",
                        disabled: () => !local.selectedProject?.id || local.subscribedToAllProjectEvents,
                        placeholder: () => {
                            if (local.subscribedToAllProjectEvents) {
                                return t.span({ className: "txt-success" }, "All categories");
                            }
                            return "none";
                        },
                        options: () => {
                            return local.selectedProject?.expand?.categories_via_project?.map((c) => {
                                return { value: c.id, label: c.name };
                            }) || [];
                        },
                        value: () => !local.subscribedToAllProjectEvents ? local.selectedNotificationCategories : [],
                        onchange: (selectedOpts) => {
                            local.selectedNotificationCategories = selectedOpts.map((opt) => opt.value);
                        },
                    }),
                ),
                t.div(
                    { className: "field field-discussion-labels" },
                    t.label({ htmlFor: uniqueId + ".labels" }, "Discussions with labels:"),
                    app.components.select({
                        id: uniqueId + ".labels",
                        max: 9999,
                        className: "inline-error",
                        name: "notificationSettings/labels",
                        disabled: () => !local.selectedProject?.id || local.subscribedToAllProjectEvents,
                        placeholder: () => {
                            if (local.subscribedToAllProjectEvents) {
                                return t.span({ className: "txt-success" }, "All labels");
                            }
                            return "none";
                        },
                        options: () => {
                            return local.selectedProject?.expand?.labels_via_project?.map((l) => {
                                return { value: l.id, label: l.name };
                            }) || [];
                        },
                        value: () => !local.subscribedToAllProjectEvents ? local.selectedNotificationLabels : [],
                        onchange: (selectedOpts) => {
                            local.selectedNotificationLabels = selectedOpts.map((opt) => opt.value);
                        },
                    }),
                ),
            ),
        ),
        t.div(
            { className: "col-sm-12" },
            t.div(
                { className: "field field-implicit-watch" },
                t.input({
                    id: uniqueId + ".implicitWatch",
                    className: "switch",
                    type: "checkbox",
                    name: "notificationSettings/implicitWatch",
                    checked: () => modalData.notificationSettings.implicitWatch,
                    onchange: (e) => modalData.notificationSettings.implicitWatch = e.target.checked,
                }),
                t.label(
                    { htmlFor: uniqueId + ".implicitWatch" },
                    t.div(
                        null,
                        `Receive notifications for comments even if I don't explicitly "Watch" or participate in the above subscribed discussions`,
                        t.small({ className: "txt-hint" }, " (this could be a little spammy)"),
                    ),
                ),
            ),
        ),
    );
}
