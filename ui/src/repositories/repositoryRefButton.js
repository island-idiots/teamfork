const systemRefs = [
    {
        name: "",
        displayName: "HEAD",
        // isHead: true, // the name is enough, no need for label
    },
];

export function repositoryRefButton(propsArg = {}) {
    const uniqueId = "refSelect" + app.utils.randomString();

    const refsRequestKey = uniqueId + "refs";

    const props = store({
        rid: undefined,
        id: undefined,
        hidden: false,
        inert: false,
        disabled: false,
        className: "",
        name: undefined,
        // ---
        updateQueryParam: true,
        repository: {},
        value: "", // e.g. "refs/tags/v1.0.0"
        onchange: (newVal) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const maxLoadSize = 36;

    const data = store({
        isLoading: false,
        refs: [],
        search: "",
        maxLoad: maxLoadSize,
        get hasSearch() {
            return !!data.search?.length;
        },
        get normalizedSearch() {
            return normalizeSearchTerm(data.search);
        },
        get filteredRefs() {
            if (!data.normalizedSearch) {
                return data.refs;
            }

            return data.refs.filter((ref) => {
                let name = (ref.name.split("/").pop() || "") + (ref.displayName || "");

                if (app.utils.isTagRef(ref.name)) {
                    name = "tags" + name;
                } else {
                    name = "branches" + name;
                }

                return normalizeSearchTerm(name).includes(data.normalizedSearch);
            });
        },
        get pagedFilteredRefs() {
            return data.filteredRefs.slice(0, data.maxLoad)
        },
        get pagedFilteredSystem() {
            return data.pagedFilteredRefs.filter((ref) => !app.utils.isBranchRef(ref.name) && !app.utils.isTagRef(ref.name));
        },
        get pagedFilteredBranches() {
            return data.pagedFilteredRefs.filter((ref) => app.utils.isBranchRef(ref.name))
        },
        get pagedFilteredTags() {
            return data.pagedFilteredRefs.filter((ref) => app.utils.isTagRef(ref.name))
        },
    });

    function normalizeSearchTerm(str) {
        return str?.toLowerCase()?.replaceAll(" ", "") || "";
    }

    function scrollHandler(e) {
        const offset = e.target.scrollHeight - e.target.clientHeight - e.target.scrollTop;

        if (offset <= 50 && data.maxLoad < data.filteredRefs.length) {
            data.maxLoad += maxLoadSize;
        }
    }

    async function loadRefs() {
        if (!app.store.activeProject?.id || !props.repository?.id) {
            data.refs = [];
            data.isLoading = false;
            return;
        }

        data.isLoading = true;

        try {
            data.refs = JSON.parse(JSON.stringify(systemRefs));

            data.refs = data.refs.concat(await app.pb.send(
                `/api/git/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(props.repository.name)}/refs`,
                { requestKey: refsRequestKey }
            ));

            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                data.isLoading = false;
                app.checkApiError(err);
            }
        }
    }

    watchers.push(
        watch(() => props.repository?.id, () => {
            loadRefs();
        }),
        watch(() => props.value, (newRefName, oldRefName) => {
            if (typeof oldRefName == "undefined" || newRefName == oldRefName) {
                return;
            }

            if (props.updateQueryParam) {
                app.utils.replaceQueryParams({
                    "rev": newRefName || undefined,
                });
            }

            props.onchange?.(newRefName);
        }),
        // always reset load size on search init/change
        watch(
            () => data.search,
            () => data.maxLoad = maxLoadSize,
        ),
    );

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            inert: () => props.inert,
            className: () => `ctrl repository-refs-select ${props.className}`,
            onunmount: () => {
                app.pb.cancelRequest(refsRequestKey);
                watchers.forEach((w) => w.unwatch());
            },
        },
        t.button(
            {
                type: "button",
                name: () => props.name,
                className: "btn sm outline secondary repository-refs-selected",
                "html-popovertarget": uniqueId + "dropdown",
                disabled: () => props.disabled,
            },
            t.i({
                className: () => app.utils.refIcon(props.value),
                ariaHidden: true,
            }),
            t.span(
                { className: "ref-name" },
                () => props.value?.split("/").pop() || "HEAD",
            ),
            t.i({ className: "ri-arrow-down-s-line m-l-auto", ariaHidden: true }),
        ),
        t.div(
            {
                id: uniqueId + "dropdown",
                className: "dropdown left repository-refs-dropdown",
                popover: "auto",
                onscroll: scrollHandler,
                onresize: scrollHandler,
                ontoggle: (e) => {
                    if (e.newState == "closed") {
                        data.maxLoad = maxLoadSize;
                    } else {
                        data.search = "";
                    }
                },
            },
            t.div(
                { className: "dropdown-search" },
                t.div(
                    { className: "fields" },
                    t.div(
                        { className: "field" },
                        t.input({
                            type: "text",
                            placeholder: "Search refs...",
                            value: () => data.search || "",
                            oninput: (e) => data.search = e.target.value,
                        }),
                    ),
                    t.div(
                        {
                            className: "field addon p-r-5",
                            hidden: () => !data.hasSearch,
                        },
                        t.button(
                            {
                                type: "button",
                                title: "Clear",
                                className: "btn sm secondary transparent circle",
                                onclick: () => data.search = "",
                            },
                            t.i({ className: "ri-close-line", ariaHidden: true }),
                        ),
                    ),
                ),
            ),
            // loader
            () => {
                if (data.isLoading) {
                    return t.span({ className: "loader sm m-auto" });
                }
            },
            () => {
                if (!data.filteredRefs.length) {
                    return t.div({ className: "txt-center txt-hint p-10" }, "No references found.");
                }

                const items = [];

                // system
                for (let system of data.pagedFilteredSystem) {
                    items.push(refDropdownItem(props, system));
                }

                // branches
                if (data.pagedFilteredBranches.length) {
                    items.push(t.h6({
                        className: "dropdown-section-title",
                        textContent: () => `Branches (${data.pagedFilteredBranches.length})`,
                    }));
                    for (let branch of data.pagedFilteredBranches) {
                        items.push(refDropdownItem(props, branch));
                    }
                }

                // tags
                if (data.pagedFilteredTags.length) {
                    items.push(t.h6({
                        className: "dropdown-section-title",
                        textContent: () => `Tags (${data.pagedFilteredTags.length})`
                    }));
                    for (let tag of data.pagedFilteredTags) {
                        items.push(refDropdownItem(props, tag));
                    }
                }

                return items;
            },
        ),
    );
};

function refDropdownItem(props, ref) {
    return t.button(
        {
            rid: ref.__raw?.name,
            type: "button",
            className: () => `dropdown-item ${props.value == ref.name ? "active" : ""}`,
            onclick: (e) => {
                e.target.closest(".dropdown")?.hidePopover();
                props.value = ref.name;
            },
        },
        t.i({
            className: () => app.utils.refIcon(ref.name),
            ariaHidden: true,
        }),
        t.span({ className: "txt", textContent: () => ref.displayName || app.utils.shortRefName(ref.name) }),
        () => {
            if (ref.isHead) {
                return t.span({ className: "label sm info", textContent: "HEAD" });
            }
        },
    );
}
