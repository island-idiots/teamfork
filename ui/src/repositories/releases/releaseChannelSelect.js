/**
 * Creates a select element with all release channels associated to a repository.
 *
 * @example
 * ```js
 * app.components.codeBlock({
 *     repository: () => data.repo,
 *     value: () => data.release.channel,
 *     onchange: (selected) => data.release.channel = selected?.id || "",
 *     manage: true, // show the inline create/update/delete channel controls
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
export function releaseChannelSelect(propsArg = {}) {
    const uniqueId = "channelSelect" + app.utils.randomString();

    const props = store({
        rid: undefined,
        id: undefined,
        name: undefined,
        hidden: false,
        inert: false,
        className: "",
        required: false,
        disabled: false,
        manage: false, // show the inline create/update/delete channel controls
        allOption: false, // allow an extra dropdown option usually indicating "All" (its change value will be null)
        repository: {},
        value: "", // channel id (leave empty for all options)
        onchange: (channelId) => {},
        onload: (channels) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        isLoading: true,
        channels: [],
        newChannel: {},
        get systemOptions() {
            const options = [];

            if (props.allOption) {
                options.push({ value: "", label: "All channels" });
            }

            return options;
        },
    });

    async function loadChannels() {
        if (!props.repository?.id) {
            console.warn("[releaseChannelSelect] missing required repository prop");
            return;
        }

        data.isLoading = true;

        try {
            const channels = await app.pb.collection("channels").getFullList({
                sort: "@rowid",
                filter: app.pb.filter("repository={:id}", { id: props.repository.id }),
            });

            props.onload?.(channels);

            if (!props.value && props.required && channels.length) {
                selectChannelId(channels[0].id);
            }

            data.channels = channels;
            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                console.warn("failed to load release channels:", err);
                data.isLoading = false;
            }
        }
    }

    async function upsertChannel(ch) {
        if (!props.repository?.id) {
            console.warn("[upsertChannel] missing required repository prop");
            return;
        }

        try {
            const isNew = !ch.id;

            if (
                // missing new name
                (isNew && !data.newChannel?.name)
                // missing update name or no change
                || (!isNew && (!ch._name || ch._name == ch.name))
            ) {
                stopEdit();
                return;
            }

            ch._saving = true;

            let savedChannel;
            if (isNew) {
                savedChannel = await app.pb.collection("channels").create({
                    repository: props.repository.id,
                    name: data.newChannel.name,
                });
            } else {
                savedChannel = await app.pb.collection("channels").update(ch.id, {
                    name: ch._name,
                });
            }

            Object.assign(ch, savedChannel);

            if (isNew) {
                data.newChannel = {};
                app.utils.pushOrReplaceObject(data.channels, ch);
                selectChannelId(ch.id);
            }

            stopEdit();
            ch._saving = false;
        } catch (err) {
            if (!err.isAbort) {
                ch._saving = false;

                let errMsg = "Failed to save channel";
                if (err.response?.data?.name?.message) {
                    errMsg += ": " + err.response?.data?.name?.message;
                }

                app.toasts.error(errMsg, { requestKey: uniqueId, duration: 4500 });
            }
        }
    }

    async function deleteChannel(ch) {
        ch._deleting = true;

        try {
            await app.pb.collection("channels").delete(ch.id);

            ch._deleting = false;

            app.utils.removeByKey(data.channels, "id", ch.id);

            stopEdit();

            app.toasts.success(`Successfully deleted channel "${ch.name}".`);
        } catch (err) {
            if (!err.isAbort) {
                ch._deleting = false;
                app.checkApiError(err);
            }
        }
    }

    function confirmDeleteChannel(ch) {
        app.modals.confirm(
            t.div(
                { className: "txt-center" },
                t.h5(null, `Do you really want to delete channel "${ch.name}"?`),
                t.p(
                    { className: "txt-bold" },
                    `Note that existing channel releases will be reassigned to the "default" channel.`,
                ),
            ),
            () => deleteChannel(ch),
            null,
            { yesButton: "Yes, delete channel" },
        );
    }

    function startEdit(ch) {
        if (!ch) {
            return;
        }

        stopEdit();
        ch._editing = true;
        ch._name = ch.name;
    }

    function stopEdit() {
        data.newChannel = {};
        data.channels?.forEach((ch) => {
            ch._name = ch.name;
            ch._editing = false;
        });
    }

    function selectChannelId(channelId) {
        stopEdit();
        props.value = channelId;
    }

    const selectedContainer = t.button(
        {
            type: "button",
            id: () => props.id,
            name: () => props.name,
            disabled: () => data.isLoading || props.disabled,
            className: "selected-container",
            "html-popovertarget": uniqueId + "dropdown",
        },
        t.div(
            { className: "selected-item" },
            (el) => {
                if (data.isLoading) {
                    return t.span({ className: "txt-hint", textContent: "..." });
                }

                const systemOpt = data.systemOptions.find((opt) => opt.value == props.value);
                if (systemOpt) {
                    if (typeof systemOpt.label == "function") {
                        return systemOpt.label(el, systemOpt);
                    }

                    return systemOpt.label || systemOpt.value;
                }

                const ch = data.channels.find((ch) => ch.id == props.value);
                if (ch) {
                    return ch.name;
                }

                return app.utils.truncate(props.value, 30);
            },
        ),
    );

    watchers.push(
        watch(() => props.repository?.id, () => {
            loadChannels();
        }),
        watch(() => props.value, (newVal, oldVal) => {
            if (newVal == oldVal) {
                return;
            }

            props.onchange?.(newVal);

            // trigger custom change event for clearing field errors
            if (selectedContainer?.isConnected) {
                selectedContainer.dispatchEvent(
                    new CustomEvent("change", {
                        detail: newVal,
                        bubbles: true,
                    }),
                );
            }
        }),
    );

    return t.div(
        {
            rid: props.rid,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () =>
                [
                    "input select channel-select",
                    props.className || null,
                    props.disabled ? "disabled" : null,
                    props.required ? "required" : null,
                ].filter(Boolean).join(" "),
            onmount: async (el) => {
                el._channelsSubscription?.();
                el._channelsSubscription = await app.pb.collection("channels").subscribe("*", (e) => {
                    if (e.action == "delete") {
                        if (props.value == e.record.id) {
                            props.value = data.systemOptions[0].value;
                        }

                        app.utils.removeByKey(data.channels, "id", e.record.id);
                    } else {
                        app.utils.pushOrReplaceObject(data.channels, JSON.parse(JSON.stringify(e.record)));
                    }
                });
            },
            onunmount: (el) => {
                watchers.forEach((w) => w.unwatch());
                el?._channelsSubscription?.();
            },
        },
        selectedContainer,
        t.div(
            {
                id: uniqueId + "dropdown",
                popover: "auto",
                className: "dropdown release-channels-dropdown",
                ontoggle: (e) => {
                    stopEdit();
                    data.newChannel = {};
                },
            },
            () => {
                return data.systemOptions.map((opt) => {
                    return t.button(
                        {
                            type: "button",
                            className: () => `dropdown-item ${props.value == opt.value ? "active" : ""}`,
                            onclick: (e) => {
                                e.target.closest(".dropdown")?.hidePopover();
                                selectChannelId(opt.value);
                            },
                        },
                        (el) => {
                            if (typeof opt.label == "function") {
                                return opt.label(el, opt);
                            }

                            return opt.label || opt.value;
                        },
                    );
                });
            },
            () => {
                return data.channels.map((ch) => {
                    if (props.manage && ch._editing) {
                        return t.div(
                            {
                                className: "dropdown-item editing",
                            },
                            t.input({
                                type: "text",
                                className: "channel-name-edit-input",
                                autofocus: true,
                                required: true,
                                title: "Channel name",
                                "html-data-channel": () => ch.id,
                                placeholder: () => ch.name || "Channel name*",
                                disabled: () => ch._saving,
                                value: () => ch._name || "",
                                oninput: (e) => ch._name = app.utils.slugify(e.target.value, "_"),
                            }),
                            t.div(
                                { className: "meta m-l-auto" },
                                t.button(
                                    {
                                        type: "button",
                                        className: "meta-item",
                                        onclick: (e) => {
                                            e.stopPropagation();
                                            stopEdit();
                                        },
                                    },
                                    t.i({ className: "ri-close-line", ariaHidden: true }),
                                ),
                                t.button(
                                    {
                                        type: "button",
                                        className: `meta-item ${ch._saving ? "txt-hint" : "txt-success"}`,
                                        disabled: () => ch._saving,
                                        onclick: (e) => {
                                            e.stopPropagation();
                                            upsertChannel(ch);
                                        },
                                    },
                                    t.i({ className: "ri-check-line", ariaHidden: true }),
                                ),
                                t.button(
                                    {
                                        type: "button",
                                        className: "meta-item txt-danger",
                                        onclick: (e) => {
                                            e.stopPropagation();
                                            confirmDeleteChannel(ch);
                                        },
                                    },
                                    t.i({ className: "ri-delete-bin-7-line", ariaHidden: true }),
                                ),
                            ),
                        );
                    }

                    return t.button(
                        {
                            type: "button",
                            className: () => `dropdown-item ${props.value == ch.id ? "active" : ""}`,
                            onclick: (e) => {
                                e.target.closest(".dropdown")?.hidePopover();
                                selectChannelId(ch.id);
                            },
                        },
                        t.span({ className: "channel-name" }, () => ch.name),
                        () => {
                            if (
                                !props.manage
                                // default channel cannot be deleted or edited
                                || (ch.id && ch.name == "default")
                            ) {
                                return;
                            }

                            return t.div(
                                { className: "meta m-l-auto" },
                                t.div(
                                    {
                                        hidden: () => ch._editing,
                                        className: "meta-item handle",
                                        onclick: (e) => {
                                            e.stopPropagation();

                                            // reference before the button is removed
                                            const dropdown = e.target.closest(".dropdown");

                                            startEdit(ch);

                                            // in case autofocus fail
                                            setTimeout(() => {
                                                dropdown.querySelector(`input[data-channel="${ch.id}"]`)?.focus();
                                            }, 100);
                                        },
                                    },
                                    t.i({ className: "ri-settings-4-line", ariaHidden: true }),
                                ),
                            );
                        },
                    );
                });
            },
            () => {
                if (!props.manage) {
                    return;
                }

                return [
                    t.hr(),
                    t.div(
                        { className: "new-channel-form" },
                        t.input({
                            type: "text",
                            className: "channel-name-create-input",
                            placeholder: "New channel name...",
                            value: () => data.newChannel.name || "",
                            disabled: () => !!data.channels.find((ch) => ch._editing),
                            oninput: (e) => {
                                data.newChannel.name = app.utils.slugify(e.target.value, "_");
                            },
                            onkeydown: (e) => {
                                if (e.key == "Enter") {
                                    e.preventDefault();
                                    upsertChannel(data.newChannel);
                                }
                            },
                        }),
                        t.button({
                            type: "button",
                            name: "test",
                            disabled: () => !data.newChannel.name?.trim(),
                            className: "btn sm success transparent",
                            textContent: "Create",
                            onclick: () => {
                                upsertChannel(data.newChannel);
                            },
                        }),
                    ),
                ];
            },
        ),
    );
};
