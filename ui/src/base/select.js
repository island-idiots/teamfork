window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Generic custom select element.
 * If max > 1 the select is multiple, otherwise - single (default).
 *
 * Note that if label or selected are custom DOM elements they need to be
 * wrapped in a function to allow recreation when toggling the select options.
 *
 * @example
 * ```js
 * app.components.select({
 *     options: [
 *         { value: "opt1", label: "Opt 1" },
 *         { value: "opt2", label: "Opt 2", selected: "Opt 2 selected label" },
 *         { value: "opt2", label: () => t.div(null, "Custom element") },
 *     ],
 *     value: () => data.selected,
 *     onchange: (opts) => data.selected = opts.map((opt) => opt.value),
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.select = function(propsArg = {}) {
    const props = store({
        rid: undefined,
        id: undefined, // used for associating with a label
        name: undefined, // used for error matching
        hidden: undefined,
        inert: undefined,
        className: "",
        value: undefined,
        options: [], // [{value, label?, selected?}, ...]
        before: null,
        after: null,
        max: 1,
        searchThreshold: 6,
        required: false,
        disabled: false,
        placeholder: "",
        noItemsFoundText: "No items found",
        onchange: function(selectedOpts) {},
        ondropdowntoggle: function(e) {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    if (props.max <= 0) {
        props.max = 1;
    }

    const maxLoadSize = 36;

    const local = store({
        selected: [],
        search: "",
        maxLoad: maxLoadSize,
        get hasSearch() {
            return local.search?.length > 0;
        },
        get allowRemove() {
            return !props.disabled && (!props.required || props.max > 1);
        },
        get filteredOptions() {
            const normalizedSearch = local.search.toLowerCase().replaceAll(" ", "");
            if (!normalizedSearch?.length) {
                return props.options;
            }

            let searchKey;
            return props.options.filter((opt) => {
                if (opt.search) {
                    searchKey = opt.search;
                } else {
                    searchKey = stringifyPrimitive(opt.value) || stringifyPrimitive(opt.label);
                }

                if (!searchKey) {
                    return false;
                }

                return searchKey.toLowerCase().replaceAll(" ", "").includes(normalizedSearch);
            });
        },
    });

    function stringifyPrimitive(value) {
        const valueType = typeof value;
        if (
            valueType == "string"
            || valueType == "boolean"
            || valueType == "number"
        ) {
            return "" + value;
        }

        return "";
    }

    function scrollHandler(e) {
        const offset = e.target.scrollHeight - e.target.clientHeight - e.target.scrollTop;

        if (offset <= 50 && local.maxLoad < local.filteredOptions.length) {
            local.maxLoad += maxLoadSize;
        }
    }

    function syncSelected() {
        if (typeof props.value === "undefined") {
            return; // nothing to sync
        }

        const optVals = app.utils.toArray(props.value, true);
        const cappedOptVals = optVals.slice(0, props.max || 1);

        if (optVals.length != cappedOptVals.length) {
            console.warn(
                `[select] the provided select values (${optVals.length}) are more than the allowed max selected options (${cappedOptVals.length}):`,
                optVals,
            );
            props.value = props.max > 1 ? cappedOptVals : cappedOptVals[0];
        }

        local.selected = optVals
            .map((value) => {
                return props.options.find((opt) => opt.value === value);
            })
            .filter(Boolean);
    }

    watchers.push(
        watch(
            () => props.value,
            () => syncSelected(),
        ),
        // always reset load size on search init/change
        watch(
            () => local.search,
            () => local.maxLoad = maxLoadSize,
        ),
    );

    async function toggle(opt) {
        const idx = local.selected.findIndex((o) => o.value === opt.value);
        if (idx >= 0) {
            if (!local.allowRemove) {
                dropdown?.hidePopover();
                return; // no change
            }

            local.selected.splice(idx, 1);
        } else {
            // clear last redundant elements (leaving place for the new selected)
            let toRemove = local.selected.length - props.max;
            while (toRemove >= 0) {
                local.selected.pop();
                toRemove--;
            }

            local.selected.push(opt);
        }

        if (props.max <= 1) {
            dropdown?.hidePopover();
        }

        if (props.onchange) {
            await props.onchange(local.selected);
            syncSelected(); // manually sync in case in the onchange handler the value didn't change
        }

        // trigger custom change event for clearing field errors
        if (selectedContainer?.isConnected) {
            selectedContainer.dispatchEvent(
                new CustomEvent("change", {
                    detail: local.selected,
                    bubbles: true,
                }),
            );
        }
    }

    function isSelected(opt) {
        return local.selected.findIndex((o) => o.value === opt.value) >= 0;
    }

    const searchInput = t.input({
        type: "text",
        placeholder: "Search...",
        value: () => local.search,
        oninput: (e) => (local.search = e.target.value),
    });

    function clearSearch(focus = false) {
        local.search = "";

        if (focus) {
            searchInput?.focus();
        }
    }

    async function toggleNoItemsFoundElem() {
        if (!dropdown) {
            return;
        }

        await new Promise((r) => setTimeout(r, 0));

        if (dropdown.querySelector(".select-option:not([hidden])")) {
            noItemsFoundElem.hidden = true;
        } else {
            noItemsFoundElem.hidden = false;
        }
    }

    const dropdown = t.div(
        {
            tabIndex: -1,
            popover: "auto",
            className: "dropdown",
            onscroll: scrollHandler,
            onresize: scrollHandler,
            onbeforetoggle: (e) => {
                return props.ondropdowntoggle?.(e);
            },
            ontoggle: (e) => {
                if (e.newState == "closed") {
                    local.maxLoad = maxLoadSize;
                } else {
                    clearSearch();
                }
            },
        },
        t.div(
            {
                className: "dropdown-search",
                hidden: () => props.options.length < props.searchThreshold,
            },
            t.div(
                { className: "fields" },
                t.div({ className: "field" }, searchInput),
                t.div(
                    {
                        className: "field addon p-r-5",
                        hidden: () => !local.hasSearch,
                    },
                    t.button(
                        {
                            type: "button",
                            title: "Clear",
                            className: "btn sm secondary transparent circle",
                            onclick: () => clearSearch(true),
                        },
                        t.i({ className: "ri-close-line", ariaHidden: true }),
                    ),
                ),
            ),
        ),
        () => props.before?.__raw || props.before,
        () => {
            return local.filteredOptions.slice(0, local.maxLoad).map((opt) => {
                return t.button(
                    {
                        rid: opt.value,
                        type: "button",
                        className: () => `dropdown-item select-option ${isSelected(opt) ? "active" : ""}`,
                        onclick: (e) => {
                            e.preventDefault();

                            if (!opt.disabled) {
                                toggle(opt);
                            }

                            return false;
                        },
                    },
                    (el) => {
                        if (typeof opt.label == "function") {
                            return opt.label(el, opt) || opt.value;
                        }

                        return opt.label || opt.value;
                    },
                );
            });
        },
        t.p(
            {
                className: "txt-hint txt-center m-0 p-10",
                hidden: () => local.filteredOptions.length,
            },
            (el) => {
                if (typeof props.noItemsFoundText == "function") {
                    return props.noItemsFoundText(el);
                }
                return props.noItemsFoundText;
            },
        ),
        () => props.after?.__raw || props.after,
    );

    const selectedContainer = t.button(
        {
            type: "button",
            id: () => props.id,
            disabled: () => props.disabled,
            className: "selected-container",
            popoverTargetElement: dropdown,
            onclick: (e) => {
                e.stopPropagation();
            },
        },
        () => {
            if (!local.selected.length) {
                return t.span(
                    { rid: "selected-placeholder", className: "placeholder" },
                    (el) => {
                        if (typeof props.placeholder == "function") {
                            return props.placeholder(el);
                        }
                        return props.placeholder;
                    },
                );
            }

            return local.selected.map((opt) => {
                return t.div({ className: "selected-item" }, opt.selected || opt.label || opt.value, () => {
                    if (!local.allowRemove) {
                        return;
                    }

                    return t.i({
                        tabIndex: -1,
                        role: "button",
                        className: "ri-close-line link-hint btn-option-unset",
                        ariaLabel: app.attrs.tooltip("Unset"),
                        onclick: () => {
                            toggle(opt);
                            return false;
                        },
                    });
                });
            });
        },
    );

    return t.output(
        {
            rid: props.rid,
            name: () => props.name,
            hidden: () => props.hidden,
            inert: () => props.inert,
            onmount: (el) => {
                el.addEventListener("focusout", function(e) {
                    if (!e.relatedTarget || !el.contains(e.relatedTarget)) {
                        dropdown?.hidePopover();
                    }
                });
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
            className: () => {
                return [
                    "input",
                    "select",
                    props.max > 1 ? "multiple" : "single",
                    props.disabled ? "disabled" : "",
                    props.required ? "required" : "",
                    props.className || "",
                ].join(" ");
            },
        },
        selectedContainer,
        dropdown,
    );
};
