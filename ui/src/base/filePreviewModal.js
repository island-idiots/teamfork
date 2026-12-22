window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens a new file preview modal (using `app.components.filePreview()`).
 *
 * @example
 * ```js
 * app.modals.openFilePreview(url)
 * ```
 *
 * @param {string|Function} urlOrFactory
 * @param {Object} [modalSettings]
 */
window.app.modals.openFilePreview = function(urlOrFactory, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
    // ---
    filename: "", // The filename/label to show below the file content (fallback to the last url segment).
}) {
    const modal = filePreviewModal(urlOrFactory, modalSettings);

    document.body.appendChild(modal);

    app.modals.open(modal);
};

function filePreviewModal(urlOrFactory, modalSettings) {
    let modal;

    const data = store({
        url: "",
        get filename() {
            return modalSettings.filename || app.utils.getLastPathSegment(data.url)
        },
        get fileType() {
            return app.utils.getFileType(data.filename);
        },
    });

    async function resolveUrlOrFactory() {
        let url = "";

        try {
            if (typeof urlOrFactory == "function") {
                url = await urlOrFactory();
            } else {
                // string or Promise
                url = await urlOrFactory;
            }
        } catch (err) {
            if (!err.isAbort) {
                console.warn("resolveUrlOrFactory file preview failure:", err);
            }
        }

        data.url = url;

        return url;
    }

    async function openInNewTab() {
        // resolve again because it may have expired
        let url = await resolveUrlOrFactory();
        if (!url) {
            return;
        }

        window.open(url, "_blank", "noreferrer,noopener");
    }

    modal = t.div(
        {
            pbEvent: "filePreviewModal",
            className: () => `modal preview preview-${data.fileType}`,
            onbeforeopen: (el) => {
                resolveUrlOrFactory();
                return modalSettings.onbeforeopen?.(el);
            },
            onafteropen: (el) => {
                modalSettings.onafteropen?.(el);
            },
            onbeforeclose: (el, forceClosed) => {
                return modalSettings.onbeforeclose?.(el, forceClosed);
            },
            onafterclose: (el) => {
                modalSettings.onafterclose?.(el);
                el?.remove();
            },
        },
        t.div(
            { className: "modal-content" },
            () => {
                if (!data.url) {
                    return t.span({ className: "loader" });
                }

                return app.components.filePreview({
                    url: data.url,
                    filename: data.filename,
                })
            }
        ),
        t.footer(
            { className: "modal-footer" },
            t.button(
                {
                    type: "button",
                    className: "link-hint filename-link",
                    ariaDescription: app.attrs.tooltip("Open in new tab"),
                    onclick: () => openInNewTab(),
                    onauxclick: () => openInNewTab(),
                },
                t.span({ className: "txt" }, () => data.filename),
            ),
            t.button(
                {
                    type: "button",
                    className: "btn transparent m-l-auto",
                    onclick: () => app.modals.close(modal),
                },
                t.span({ className: "txt" }, "Close"),
            ),
        ),
    );

    return modal;
}
