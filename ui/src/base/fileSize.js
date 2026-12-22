window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Prints the file size of a remote file.
 *
 * @example
 * ```js
 * app.components.fileSize({
 *     url: () => data.url,
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.fileSize = function(propsArg = {}) {
    const props = store({
        rid: undefined,
        id: undefined,
        hidden: undefined,
        className: "",
        // ---
        url: "",
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        isLoading: true,
        attrs: {},
    });

    let contentController;

    async function loadAttrs() {
        data.isLoading = true;

        try {
            data.attrs = {};

            contentController?.abort();
            contentController = new AbortController();

            data.attrs = await app.fetchFileAttrs(props.url, {
                signal: contentController.signal,
            });

            contentController = null;

            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                console.warn("[loadAttrs]", err);
                data.isLoading = false;
            }
        }
    }

    loadAttrs();

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            className: () => `file-size ${props.className}`,
            onunmount: () => {
                contentController?.abort();
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (data.isLoading) {
                return t.span({ className: "loader sm" });
            }

            if (app.utils.isEmpty(data.attrs)) {
                return;
            }

            return app.utils.formattedFileSize(data.attrs.size);
        },
    );
};
