window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Preview element for an image File/Blob value.
 *
 * @example
 * ```js
 * app.components.uploadedImagePreview({
 *     file: new File([...], "image.png"),
 *     alt: "Uploaded image preview...",
 *     width: 200,  // default to 100
 *     height: 300, // default to 100
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.uploadedImagePreview = function(propsArg = {}) {
    const props = store({
        rid: undefined,
        id: undefined, // used for associating with a label
        hidden: undefined,
        className: "",
        // ---
        file: undefined,
        alt: undefined,
        width: 100,
        height: 100,
    });

    const local = store({
        isLoading: false,
        thumb: "",
    });

    async function generateThumb() {
        if (local.isLoading || !props.file) {
            return;
        }

        local.isLoading = true;

        try {
            local.thumb = await app.utils.generateThumb(props.file, props.width, props.height);
        } catch (err) {
            console.warn("failed to generate thumb:", err);
        }

        local.isLoading = false;
    }

    const watchers = app.utils.extendStore(props, propsArg);

    watchers.push(
        watch(() => props.width + "" + props.height, (newVal, oldVal) => {
            if (!oldVal || newVal == oldVal || !props.file) {
                return;
            }

            generateThumb();
        }),
        watch(() => props.file, () => {
            generateThumb();
        }),
    );

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            className: () => `uploaded-file-preview ${props.className}`,
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (local.isLoading || !local.thumb) {
                return t.span({ className: "loader" });
            }

            return t.img({
                src: () => local.thumb,
                alt: () => props.alt,
            });
        },
    );
};
