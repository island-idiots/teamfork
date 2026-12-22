import markdownit from "markdown-it";

window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Very simple markdown editor component.
 *
 * @example
 * ```js
 * app.components.markdownEditor({
 *     value: () => data.value,
 *     onchange: (newVal) => data.value = newVal,
 * })
 * ```
 *
 * @param  {Object>} [propsArg]
 * @return {Element}
 */
window.app.components.markdownEditor = function(propsArg = {}) {
    const uniqueId = "markdownEditor" + app.utils.randomString();

    const props = store({
        rid: undefined,
        id: undefined,
        hidden: undefined,
        inert: undefined,
        required: false,
        disabled: false,
        name: "",
        className: "",
        value: "",
        placeholder: "Type Markdown text...",
        extraButtons: null,
        autocomplete: undefined, // Array<string|Object> | function(word): Array<string|Object>,
        // ---
        onchange: (newVal, isPreview) => {},
        ondrop: (e, isPreview) => {},
        onmount: (el) => {},
        onunmount: (el) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg, "autocomplete");

    const local = store({
        preview: false,
    });

    watchers.push(
        watch(() => props.disabled, (disabled) => {
            local.preview = disabled;
        }),
    );

    const markdownDropdown = t.div(
        {
            pbEvent: "markdownSyntaxDropdown",
            className: "dropdown markdown-syntax-dropdown",
            popover: "manual",
        },
        t.ul(
            null,
            t.li(null, t.em(null, "*italic*")),
            t.li(null, t.strong(null, "**bold**")),
            t.li(null, t.span({ className: "txt-strikethrough" }, "~~strikethrough~~")),
            t.li(null, t.blockquote(null, "> blockquote...")),
            t.li(null, "[link text](https://example.com)"),
            t.li(null, "![image alt](https://example.com/image.png)"),
            t.li(null, t.code(null, "`inline code`")),
            t.li(
                null,
                t.pre(
                    { style: "line-height: 18px; padding: 4px 5px 0px" },
                    t.code(
                        { style: "line-height: inherit; padding: 0" },
                        "```js\ncode block\n```",
                    ),
                ),
            ),
            t.li(null, "Simple plain HTML is also allowed"),
        ),
    );

    return t.div(
        {
            rid: props.rid,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () => `markdown-editor ${local.preview ? "preview" : "edit"} ${props.className}`,
            onmount: (el) => {
                props.onmount?.(el);
            },
            onunmount: (el) => {
                props.onunmount?.(el);
                watchers.forEach((w) => w.unwatch());
            },
        },
        t.header(
            { hidden: () => local.disabled, className: "editor-toolbar" },
            t.button(
                {
                    type: "button",
                    className: () => `toolbar-btn toggle-btn ${local.preview ? "toggle-preview" : ""}`,
                    onclick: () => {
                        local.preview = !local.preview;
                        props.onchange?.(props.value, local.preview);
                    },
                },
                t.span({ className: "txt" }, () => local.preview ? "Back to edit" : "Preview"),
            ),
            (el) => {
                if (typeof props.extraButtons == "function") {
                    return props.extraButtons(el);
                }

                return props.extraButtons;
            },
            t.div({ className: "flex-fill" }),
            t.div(
                {
                    hidden: () => local.preview,
                    className: "toolbar-btn markdown-syntax-btn",
                    title: "Markdown syntax",
                    onmouseenter: (e) => {
                        const btn = e.target.closest(".toolbar-btn");
                        if (!btn) {
                            return;
                        }

                        clearTimeout(btn._dropdownTimeout);
                        btn._dropdownTimeout = setTimeout(() => {
                            if (markdownDropdown && btn?.isConnected) {
                                markdownDropdown?.showPopover({ source: btn });
                            }
                        }, 150);
                    },
                    onmouseleave: (e) => {
                        const btn = e.target.closest(".toolbar-btn");
                        if (!btn) {
                            return;
                        }

                        clearTimeout(btn._dropdownTimeout);
                        btn._dropdownTimeout = setTimeout(() => {
                            markdownDropdown?.hidePopover();
                        }, 250);
                    },
                },
                markdownDropdown,
                t.i({ className: "ri-markdown-fill", ariaHidden: true }),
            ),
        ),
        t.div(
            {
                className: "editor-content",
                // prevent default to allow drop
                // (https://developer.mozilla.org/en-US/docs/Web/API/HTMLElement/drop_event)
                ondragover: (e) => {
                    e.preventDefault();
                },
                ondrop: (e) => props.ondrop?.(e, local.preview),
            },
            () => {
                if (!local.preview) {
                    return;
                }

                return app.components.markdownPreview({
                    className: "editor-content-preview",
                    content: () => props.value,
                });
            },
            app.components.codeEditor({
                hidden: () => local.preview,
                id: () => props.id,
                name: () => props.name,
                required: () => props.required,
                disabled: () => props.disabled,
                language: "markdown",
                className: "pre-wrap",
                spellcheck: true,
                value: () => props.value || "",
                placeholder: () => props.placeholder,
                autocomplete: props.autocomplete,
                oninput: (newVal) => {
                    props.value = newVal;
                    props.onchange?.(newVal, local.preview);
                },
            }),
        ),
    );
};
