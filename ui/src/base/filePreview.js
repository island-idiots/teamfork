window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Creates a preview element for the specified file.
 *
 * Currently only the below file types support preview:
 * - image
 * - audio/video
 * - pdf
 * - Markdown and other common text files that fit under the `maxTextSize` limit (default to ~1.5MB)
 *
 * For everything else an information message is printed.
 *
 * @example
 * ```js
 * app.components.filePreview({
 *     url: () => data.url,
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.filePreview = function(propsArg = {}) {
    const props = store({
        rid:         undefined,
        id:          undefined,
        hidden:      undefined,
        inert:       undefined,
        className:   "",
        url:         "",
        filename:    "", // fallback to the last url path segment
        maxTextSize: 1500000,
        onload:      () => {},
        onerror:     (err) => {},
        // ---
        get resolvedFilename() {
            return props.filename || app.utils.getLastPathSegment(props.url)
        },
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        errMsg: "",
    });

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () => `file-preview ${props.className}`,
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (data.errMsg) {
                return t.div(
                    { className: "preview-fallback" },
                    () => {
                        return [
                            data.errMsg,
                            t.button({
                                type: "button",
                                className: "btn warning sm m-l-5 m-r-5",
                                textContent: "Try again",
                                onclick: () => {
                                    data.errMsg = "";
                                },
                            }),
                        ]
                    },
                );
            }

            // image
            if (app.utils.hasImageExtension(props.resolvedFilename)) {
                return t.img({
                    src: props.url,
                    alt: props.resolvedFilename + " preview",
                    onload: () => {
                        props.onload?.()
                    },
                    onerror: (e) => {
                        const err = new Error("Failed to load image preview.")
                        data.errMsg = err.message
                        props.onerror?.(err)
                    },
                });
            }

            // pdf, audio, video embed
            if (
                props.resolvedFilename.toLowerCase().endsWith(".pdf")
                || app.utils.hasAudioExtension(props.resolvedFilename)
                || app.utils.hasVideoExtension(props.resolvedFilename)
            ) {
                return t.object({
                    data: props.url,
                    title: props.resolvedFilename,
                    textContent: "Failed to load embedded preview.",
                    className: app.utils.getFileType(props.resolvedFilename),
                    onload: () => {
                        props.onload?.();
                    },
                    onerror: (e) => {
                        const err = new Error("Failed to load media preview.")
                        data.errMsg = err.message
                        props.onerror?.(err)
                    },
                });
            }

            return textFilePreview(props, (err) => {
                data.errMsg = err.response?.message || err.message || "Failed to load file"
            });
        },
    );
};

function textFilePreview(props, onerror) {
    const data = store({
        isLoading: true,
        file: {},
    });

    let contentController;

    async function loadContent() {
        data.isLoading = true;
        data.file = {};

        try {
            contentController?.abort();
            contentController = new AbortController();

            data.file = await app.fetchTextFileContent(props.url, {
                signal: contentController.signal,
                maxSize: props.maxTextSize,
            });

            contentController = null;

            data.isLoading = false;

            setTimeout(() => {
                onload?.()
                props.onload?.();
            }, 0);
        } catch (err) {
            if (!err.isAbort && err.name != "AbortError") {
                data.isLoading = false;

                // silence non-response errors
                if (err.status > 0) {
                    onerror?.(err)
                    props.onerror?.(err);
                } else {
                    console.warn("failed to load file content:", err)
                }
            }
        }
    }

    return t.div(
        {
            className: "text-file-preview",
            onmount: () => {
                loadContent();
            },
            onunmount: () => {
                contentController?.abort();
                data.file = null; // "force" GC cleanup
            },
        },
        () => {
            if (data.isLoading) {
                return t.span({ className: "loader" });
            }

            // invalid mimetype or above the size limit
            if (!data.file?.content) {
                return t.div({ className: "preview-fallback" }, "The resource can't be inline previewed.");
            }

            const lcFilename = props.resolvedFilename.toLowerCase() || "";

            // markdown or plain text
            if (lcFilename.endsWith(".md") || lcFilename.endsWith(".txt")) {
                return app.components.markdownPreview({
                    content: data.file.content,
                });
            }

            // diff/patch
            if (data.file.content.startsWith("diff --git ")) {
                return app.components.diffPreview({
                    diff: data.file.content,
                })
            }

            const shortExtOrName = lcFilename.split(".").pop();

            return app.components.codeBlock({
                language: app.utils.highlightExtensions[shortExtOrName] || "plaintext",
                value: () => data.file.content,
                // required for the line-highlight link (uses the filename if there are more than one instances)
                id: () => window.L ? props.url.split("/").pop() : "L",
            });
        },
    );
}
