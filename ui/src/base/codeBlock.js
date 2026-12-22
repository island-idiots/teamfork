window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Readonly code highlight component.
 *
 * @example
 * ```js
 * app.components.codeBlock({
 *     value: () => data.myCode,
 *     language: "html",
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.codeBlock = function(propsArg = {}) {
    const props = store({
        rid:         undefined,
        id:          undefined, // required if you want to have linkable line numbers
        hidden:      undefined,
        inert:       undefined,
        className:   "",
        language:    "js", // see Prism.languages
        value:       undefined,
        footnote:    undefined,
        lineNumbers: true,
        // thresholds that will disable the colored highlight to prevent freezes
        maxLines: 2000,
        maxChars: 50000,
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        get totalLines() {
            return props.value?.split("\n").length || 0
        },
        get allowLineNumbers() {
            return props.lineNumbers && data.totalLines <= props.maxLines
        },
        get hasReachedMaxHighlightThreshold() {
            return data.totalLines > props.maxLines || (props.value?.length << 0) > props.maxChars
        },
    })

    let highlightTimeoutId;

    return t.pre(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () => {
                // extra lines number check to avoid inserting too many DOM elements
                return `code-block optimize ${data.allowLineNumbers ? "linkable-line-numbers line-numbers" : ""} ${props.className}`;
            },
            tabIndex: -1, // explicit default to allow keyboard selection (Prism.highlightElement sets it to 0 anyway)
            onmount: (el) => {
                // no need because it is enabled globally so that it works the same for plain markdown rendered codeblocks
                // el.addEventListener("keydown", (e) => {
                //     if ((e.ctrlKey || e.metaKey) && (e.key == "a" || e.key == "A")) {
                //         e.preventDefault();
                //         window.getSelection().selectAllChildren(el);
                //     }
                // });

                // hacky workaround to allow line-number range selection
                el.addEventListener("click", (e) => {
                    const currentEl = e.target.closest(".line-numbers-rows > span");
                    if (!currentEl || !e.shiftKey) {
                        return;
                    }

                    const hash = window.location.hash;

                    const dotIndex = hash.lastIndexOf(".");
                    if (dotIndex == -1) {
                        return; // no previous selection
                    }

                    const hashStart = parseInt(hash.substring(dotIndex + 1), 10);
                    if (hashStart <= 0) {
                        return; // invalid or unsupported highlight format
                    }

                    e.preventDefault();

                    const current = Array.from(currentEl.parentElement.children).indexOf(currentEl) + 1;

                    const start = Math.min(hashStart, current);
                    const end = Math.max(hashStart, current);
                    const range = `${start}-${end}`;

                    setTimeout(() => {
                        // temp disable scroll
                        const lineHighlight = el.querySelector(".line-highlight");
                        if (lineHighlight) {
                            lineHighlight._oldScrollIntoView = lineHighlight.__proto__.scrollIntoView;
                            lineHighlight.__proto__.scrollIntoView = function() {};
                        }

                        // this will also trigger the highlight plugin
                        location.hash = hash.substring(0, dotIndex + 1) + range;

                        // restore original func
                        setTimeout(() => {
                            if (lineHighlight) {
                                lineHighlight.__proto__.scrollIntoView = lineHighlight._oldScrollIntoView;
                            }
                        }, 0);
                    }, 0);
                }, { capture: true });
            },
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        t.code({
            className: () => `language-${props.language}`,
            onmount: (el) => {
                el._contentWatcher = watch(() => [props.value, props.language, props.lineNumbers], () => {
                    if (!el) {
                        return;
                    }

                    el.textContent = props.value;

                    // highlight first as plain text since it is faster
                    el.classList.remove(`language-${props.language}`)
                    el.classList.add(`language-plain`)
                    Prism.highlightElement(el);
                    el.classList.add(`language-${props.language}`)

                    clearTimeout(highlightTimeoutId);
                    highlightTimeoutId = setTimeout(() => {
                        // rehighlight with colors
                        if (props.language != "plain" && !data.hasReachedMaxHighlightThreshold) {
                            el.classList.remove("language-plain")
                            Prism.highlightElement(el);
                        }

                        // manually trigger line numbers resize to workaround text wrapping bug
                        if (data.allowLineNumbers) {
                            const pre = el.closest("pre");
                            if (pre) {
                                Prism.plugins.lineNumbers.resize(pre);
                            }
                        }
                    }, 150)
                });
            },
            onunmount: (el) => {
                clearTimeout(highlightTimeoutId);
                el._contentWatcher?.unwatch();
            },
        }),
        t.div({ className: "footnote" }, (el) => {
            if (typeof props.footnote == "function") {
                return props.footnote(el);
            }

            return props.footnote;
        }),
    );
};
