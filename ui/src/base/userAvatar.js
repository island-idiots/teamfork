window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.userAvatar = function(propsArg = {}) {
    const props = store({
        rid: undefined,
        id: undefined,
        hidden: undefined,
        // ---
        user: {},
        className: "",
    });

    const watchers = app.utils.extendStore(props, propsArg);

    return t.figure(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            className: () => `thumb circle ${props.className}`,
            onunmount: () => {
                watchers.forEach((w) => w.unwatch());
            },
        },
        () => {
            if (props.user?.avatar) {
                return t.img({
                    alt: props.user.username + " avatar",
                    src: app.pb.files.getURL(
                        props.user,
                        props.user.avatar,
                        { thumb: "100x100" },
                    ),
                });
            }

            return t.span({
                className: "txt",
                textContent: app.utils.getUserInitials(props.user),
            });
        },
    );
};
