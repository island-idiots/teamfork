import { discussionCard } from "@/discussions/discussionCard";

const perPage = 40;

const STATUS_OPEN   = "";
const STATUS_CLOSED = "closed";
const STATUS_ALL    = "all";

export const statusOptions = [
    { value: STATUS_OPEN, label: "Open" },
    { value: STATUS_CLOSED, label: "Closed" },
    { value: STATUS_ALL, label: "All" },
];

const defaultSearchParams = {
    category: "",
    labels:   [],
    status:   statusOptions[0].value,
    expr:     "",
};

const SKELETON_COUNTER_KEY = "bugstageLastCounter:";

export function discussionsList(propsArg = {}) {
    const uniqueId = "discussionsList" + app.utils.randomString();

    const props = store({
        searchParams: structuredClone(defaultSearchParams),
        reset: undefined,
        // ---
        rid: undefined,
        id: undefined,
        hidden: undefined,
        className: "",
        onchange: (searchParams) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        isLoading: false,
        discussions: [],
        lastPage: 0,
        lastLoadCount: 0,
        tempSearchExpr: "",
        get canLoadMore() {
            return data.lastLoadCount >= perPage;
        },
        get searchParamsCategory() {
            if (!props.searchParams.category) {
                return {};
            }

            return app.store.activeProjectCategories.find((c) => c.name == props.searchParams.category) || {}
        },
        get searchParamsCategoryId() {
            return data.searchParamsCategory.id || ""
        },
        get searchParamsLabelIds() {
            if (!props.searchParams.labels?.length) {
                return [];
            }

            return app.store.activeProjectLabels
                .filter((l) => props.searchParams.labels.includes(l.name))
                .map((l) => l.id);
        },
        get newDiscussionURL() {
            if (data.searchParamsCategory?.name && !data.searchParamsCategory.locked) {
                return app.store.activeProjectNewDiscussionURL + "/" + encodeURIComponent(data.searchParamsCategory?.name)
            }
            return app.store.activeProjectNewDiscussionURL
        },
    });

    async function clearList() {
        data.discussions = [];
        data.lastPage = 0;
        data.lastLoadCount = 0;
    }

    async function loadList(reset = false) {
        if (!app.store.activeProject?.id) {
            console.warn("loadList: missing activeProject");
            return;
        }

        data.isLoading = true;

        if (reset) {
            clearList();
        }

        try {
            const page = reset ? 1 : data.lastPage + 1;

            const filters = [
                app.pb.filter("category.project={:projectId}", {
                    "projectId": app.store.activeProject.id,
                }),
            ];

            if (data.searchParamsCategoryId) {
                filters.push(app.pb.filter(
                    "category={:categoryId}",
                    { categoryId: data.searchParamsCategoryId },
                ));
            }

            if (props.searchParams.status != STATUS_ALL) {
                filters.push(app.pb.filter(
                    "closed={:closed}",
                    { closed: props.searchParams.status == STATUS_CLOSED },
                ));
            }

            if (data.searchParamsLabelIds.length == 1) {
                filters.push(app.pb.filter(
                    "labels:each?={:labelId}",
                    { labelId: data.searchParamsLabelIds[0] },
                ));
            } else if (data.searchParamsLabelIds.length > 1) {
                filters.push(
                    data.searchParamsLabelIds.map((id) => `labels~'"${id}"'`).join(" && "),
                );
            }

            if (props.searchParams.expr?.trim()?.length) {
                filters.push(app.utils.normalizeSearchFilter(
                    props.searchParams.expr.trim(),
                    ["title", "content", "comments_via_discussion.content"],
                ));
            }

            const result = await app.pb.collection("discussions").getList(page, perPage, {
                filter: filters.map((f) => "(" + f + ")").join("&&"),
                sort: "-lastActivity",
                expand: "author,discussionStats_via_discussion",
                requestKey: uniqueId,
                skipTotal: 1,
            });

            if (result.page == 1) {
                clearList();

                // cache the length to minimize skeleton loaders flickering,
                window.localStorage.setItem(SKELETON_COUNTER_KEY + app.store.activeProject.id + data.searchParamsCategoryId, result.items.length)
            }

            data.lastPage = result.page;
            data.lastLoadCount = result.items.length;

            for (let i = 0; i < result.items.length; i++) {
                app.utils.pushOrReplaceObject(data.discussions, result.items[i]);

                // yield to main
                if (i > 1 && i % 15 == 0) {
                    await new Promise((r) => setTimeout(r, 0));
                }
            }

            data.isLoading = false;
        } catch (err) {
            if (!err?.isAbort) {
                data.isLoading = false;
                clearList();
                app.checkApiError(err);
            }
        }
    }

    function toggleSearchLabel(val) {
        props.searchParams.labels = props.searchParams.labels || [];
        const index = props.searchParams.labels?.indexOf(val);

        if (index >= 0) {
            props.searchParams.labels.splice(index, 1);
        } else {
            props.searchParams.labels.push(val);
        }
    }

    function defaultSearchParamsForCurrentCategory() {
        const newSearchParams = structuredClone(defaultSearchParams);
        newSearchParams.category = props.searchParams.category;
        return newSearchParams;
    }

    function resetSearchParams() {
        props.searchParams = defaultSearchParamsForCurrentCategory();
    }

    watchers.push(
        watch(() => app.store.user?.id + app.store.activeProject?.id + JSON.stringify(props.searchParams), (newVal, oldVal) => {
            if (newVal != oldVal) {
                loadList(true);
            }
        }),
        watch(() => props.searchParams.expr, (newVal) => {
            data.tempSearchExpr = newVal;
        }),
        watch(() => JSON.stringify(props.searchParams), (newVal, oldVal) => {
            if (typeof oldVal == "undefined" || newVal == oldVal) {
                return;
            }
            props.onchange?.(JSON.parse(newVal));
        }),
    );

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            className: () => `discussions-list-wrapper ${props.className}`,
            onunmount: () => {
                app.pb.cancelRequest(uniqueId);
                watchers.forEach((w) => w.unwatch());
            },
        },
        // searchbar
        t.div({ className: "discussions-searchbar-wrapper" },
            t.form(
                {
                    className: "searchbar discussions-searchbar",
                    onsubmit: (e) => {
                        e.preventDefault();
                        props.searchParams.expr = data.tempSearchExpr.trim();
                    },
                },
                t.div(
                    { className: "fields" },
                    t.div(
                        { className: "field addon p-l-5" },
                        () => {
                            if (!app.store.activeProjectLabels.length) {
                                return t.i({ className: "ri-search-line txt-disabled p-l-10 p-r-5", ariaHidden: true });
                            }

                            return [
                                t.button(
                                    {
                                        type: "button",
                                        className: "btn secondary transparent p-l-10 p-r-10 sm",
                                        "html-popovertarget": uniqueId + "search-dropdown",
                                    },
                                    t.i({ className: "ri-search-line search-icon", ariaHidden: true }),
                                    t.i({ className: "ri-arrow-down-s-line", ariaHidden: true }),
                                ),
                                t.div(
                                    {
                                        id: uniqueId + "search-dropdown",
                                        className: "dropdown left discussions-search-dropdown",
                                        popover: "auto",
                                    },
                                    t.div({ className: "labels-list" }, () => {
                                        return app.store.activeProjectLabels.map((label) => {
                                            return t.button({
                                                type: "button",
                                                className: () =>
                                                    `label sm handle ${app.utils.isDark(label.color) ? "dark" : "light"} ${
                                                        props.searchParams.labels?.indexOf(label.name) >= 0 ? "active" : ""
                                                    }`,
                                                style: () => `--color:${label.color}`,
                                                textContent: () => label.name,
                                                onclick: (e) => {
                                                    e.target.closest(".dropdown")?.hidePopover();
                                                    toggleSearchLabel(label.name);
                                                },
                                            });
                                        });
                                    }),
                                ),
                            ];
                        },
                    ),
                    t.div(
                        { className: "field search-field" },
                        () => app.components.codeEditor({
                            singleLine: true,
                            language: "pbrule",
                            className: "normal-font p-l-10",
                            placeholder: "Search term or expression",
                            value: () => data.tempSearchExpr || "",
                            oninput: (val) => (data.tempSearchExpr = val),
                            onblur: (val) => data.tempSearchExpr = val.trim(),
                        }),
                    ),
                    t.div(
                        {
                            hidden: () => !data.tempSearchExpr?.length && !props.searchParams.expr?.length,
                            className: "field addon p-r-5 p-l-0 m-l-auto",
                        },
                        t.button({
                            type: "button",
                            className: "btn secondary transparent sm",
                            textContent: "Clear",
                            onclick: () => {
                                props.searchParams.expr = "";
                                data.tempSearchExpr = "";
                            },
                        }),
                        t.button({
                            hidden: () => data.tempSearchExpr == props.searchParams.expr,
                            type: "submit",
                            className: "btn warning sm",
                            textContent: "Search",
                        }),
                    ),
                    t.span({ className: "delimiter" }),
                    t.div(
                        { className: "field status-field" },
                        app.components.select({
                            required: true,
                            options: statusOptions,
                            value: () => props.searchParams.status || statusOptions[0].value,
                            onchange: (selectedOpts) => {
                                props.searchParams.status = selectedOpts[0]?.value;
                            },
                        }),
                    ),
                ),
                () => {
                    // all categories are locked
                    if (
                        !app.store.hasProjectPermission("manageDiscussions") &&
                        !app.store.activeProjectCategories.find((c) => !c.locked)
                    ) {
                        return;
                    }

                    if (!app.store.user?.id) {
                        return t.button(
                            {
                                type: "button",
                                className: "btn expanded new-discussion-btn",
                                ariaDescription: app.attrs.tooltip("Sign in to create discussion"),
                                onclick: () => {
                                    app.modals.openLogin({
                                        onafterclose: () => {
                                            // authenticated
                                            if (app.store.user?.id) {
                                                window.location.href = data.newDiscussionURL;
                                            }
                                        },
                                    });
                                },
                            },
                            t.i({ className: "ri-add-line", ariaHidden: true }),
                            t.span({ className: "txt", textContent: "New discussion" }),
                        );
                    }

                    return t.a(
                        {
                            href: () => data.newDiscussionURL,
                            className: "btn expanded new-discussion-btn",
                        },
                        t.i({ className: "ri-add-line", ariaHidden: true }),
                        t.span({ className: "txt", textContent: "New discussion" }),
                    );
                },
            ),
            t.div(
                { className: "discussions-searchbar-labels" },
                () => {
                    const labels = [];

                    const params = props.searchParams.labels || [];
                    for (const param of params) {
                        const label = app.store.activeProject?.expand?.labels_via_project?.find((l) =>
                            l.name == param
                        );
                        if (!label) {
                            continue;
                        }

                        labels.push(t.span(
                            {
                                className: () => `label sm ${app.utils.isDark(label.color) ? "dark" : "light"}`,
                                style: () => `--color:${label.color}`,
                            },
                            t.span({ className: "txt" }, label.name),
                            t.i({
                                className: "ri-close-line link-faded",
                                onclick: () => toggleSearchLabel(label.name),
                            }),
                        ));
                    }

                    return labels;
                },
            ),
        ),

        // initial loader
        () => {
            if (!data.isLoading || data.discussions.length > 0) {
                return;
            }

            const cards = [];

            const total = Math.min(
                window.localStorage.getItem(SKELETON_COUNTER_KEY + app.store.activeProject.id + data.searchParamsCategoryId) << 0 || 1,
                10,
            );

            for (let i = 0; i < total; i++) {
                cards.push(
                    t.div(
                        { className: "post-card skeleton-card" },
                        t.div(
                            { className: "icon" },
                            t.i({ className: "ri-more-line txt-disabled", ariaHidden: true }),
                        ),
                        t.div(
                            { className: "content" },
                            t.h6(
                                { className: "title" },
                                t.span({ className: "skeleton-loader sm" }),
                            ),
                            t.div(
                                { className: "meta" },
                                t.div(
                                    { className: "meta-item full-width" },
                                    t.figure(
                                        { className: "thumb circle xs" },
                                    ),
                                    "\xa0", // nbsp
                                    t.span({ className: "skeleton-loader sm" }),
                                ),
                            ),
                        ),
                    ),
                );
            }

            return t.div(
                { className: "post-cards-list discussions-list", rid: "skeletons" },
                cards,
            );
        },

        // no discussions placeholder
        t.div(
            {
                hidden: () => data.isLoading || data.discussions.length > 0,
                className: "placeholder-card",
            },
            t.figure({ className: "icon" }, t.i({ className: "ri-question-answer-line", ariaHidden: true })),
            t.div(
                { className: "content" },
                "No ",
                () => {
                    if (props.searchParams.status == STATUS_ALL) {
                        return
                    }
                    return props.searchParams.status == STATUS_OPEN ? "open " : "closed "
                },
                () => data.searchParamsCategory?.name ? `"${data.searchParamsCategory?.name}" ` : "",
                "discussions found.",
            ),
        ),

        // discussions list
        t.div(
            {
                hidden: () => !data.discussions?.length,
                className: "post-cards-list discussions-list",
            },
            () => {
                return data.discussions.map((discussion) => {
                    return discussionCard(discussion, false);
                });
            },
        ),

        // suggest status change?
        () => {
            if (
                props.searchParams.expr &&
                data.discussions?.length < perPage &&
                props.searchParams.status != STATUS_ALL
            ) {
                return t.div({ className: "block txt-center" },
                    t.button({
                        type: "button",
                        className: "btn secondary",
                        textContent: "Search with all statuses?",
                        onclick: () => props.searchParams.status = STATUS_ALL,
                    })
                )
            }
        },

        // load more
        t.button(
            {
                hidden: () => !data.canLoadMore,
                type: "button",
                className: () => `btn lg secondary full-width ${data.isLoading ? "loading" : ""}`,
                disabled: () => data.isLoading,
                onclick: () => loadList(),
            },
            t.span({ className: "txt" }, "Load more"),
        ),
    );
}
