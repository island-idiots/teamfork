import { loadReleaseFilesAttrs } from "./loadReleaseFilesAttrs";
import { releaseChannelSelect } from "./releaseChannelSelect";

const initialVisibleAssets = 7;

const perPage = 30;

const defaultSearchParams = {
    expr: "",
    channel: "",
};

export function releasesList(propsArg) {
    const uniqueId = "releasesList" + app.utils.randomString();

    const props = store({
        repository: {},
        searchParams: structuredClone(defaultSearchParams),
        reset: undefined,
        // ---
        id: undefined,
        hidden: undefined,
        className: "",
        onchange: (searchParams) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        isLoading: false,
        releases: [],
        lastPage: 0,
        lastLoadCount: 0,
        tempSearchExpr: "",
        get canLoadMore() {
            return data.lastLoadCount >= perPage;
        },
    });

    async function loadList(reset = false) {
        if (!props.repository?.id) {
            console.warn("[releasesList] props.repository is not set");
            return;
        }

        data.isLoading = true;

        if (reset) {
            clearList();
        }

        try {
            const page = reset ? 1 : data.lastPage + 1;

            const filters = [
                app.pb.filter("channel.repository={:id}", { id: props.repository.id }),
            ];

            if (props.searchParams?.expr?.trim()?.length) {
                filters.push(app.utils.normalizeSearchFilter(
                    props.searchParams.expr.trim(),
                    ["tag", "content"],
                ));
            }

            if (props.searchParams?.channel) {
                filters.push(app.pb.filter("channel={:channel}", {
                    channel: props.searchParams?.channel,
                }));
            }

            const result = await app.pb.collection("releases").getList(page, perPage, {
                filter: filters.map((f) => "(" + f + ")").join("&&") || undefined,
                sort: "-created",
                requestKey: uniqueId,
                skipTotal: 1,
                expand: app.utils.defaultReleaseExpand,
            });

            if (result.page == 1) {
                clearList();
            }

            data.lastPage = result.page;
            data.lastLoadCount = result.items.length;
            data.isLoading = false;

            if (result.items.length == 1) {
                result.items[0]._showAllAssets = true;
            }

            for (let i = 0; i < result.items.length; i++) {
                app.utils.pushOrReplaceObject(data.releases, result.items[i]);

                // yield to main
                if (i > 1 && i % 5 == 0) {
                    await new Promise((r) => setTimeout(r, 0));
                }
            }
        } catch (err) {
            if (!err.isAbort) {
                data.isLoading = false;
                clearList();
                app.checkApiError(err);
            }
        }
    }

    async function clearList() {
        data.releases = [];
        data.lastPage = 0;
        data.lastLoadCount = 0;
    }

    function confirmDelete(release) {
        release._deleting = true;

        app.modals.confirm(
            `Do you really want to delete release ${release.tag}?`,
            () => deleteRelease(release),
            () => {
                release._deleting = false;
            },
            { yesButton: "Yes, delete" },
        );
    }

    async function deleteRelease(release) {
        if (!release._deleting) {
            return;
        }

        try {
            release._deleting = true;

            await app.pb.collection("releases").delete(release.id);

            await loadList(true);

            app.toasts.success(`Successfully deleted release ${release.tag}.`, { key: release.id });

            release._deleting = false;
        } catch (err) {
            if (!err.isAbort) {
                release._deleting = false;
                app.checkApiError(err);
            }
        }
    }

    async function markReleaseAsRead(release) {
        const notification = app.store.releaseNotifications.find((n) => n.release == release.id);
        if (notification) {
            app.pb.collection("releaseNotifications")
                .update(notification.id, { read: true })
                .catch((err) => {
                    if (!err.isAbort) {
                        console.warn("[markReleaseAsRead] error:", err);
                    }
                });
        }
    }

    function onreach(release) {
        markReleaseAsRead(release);

        // lazily load the files attributes
        if (
            release.files.length
            && !release._isLoadingFilesAttrs
            && app.utils.isEmpty(release._filesAttrs)
        ) {
            loadReleaseFilesAttrs(release);
        }
    }

    watchers.push(
        watch(() => [props.repository?.id, JSON.stringify(props.searchParams)], () => {
            loadList(true);
        }),
        watch(() => props.searchParams?.expr, (newVal) => {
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
            id: () => props.id,
            hidden: () => props.hidden,
            className: () => `releases-list ${props.className}`,
            onunmount: () => {
                app.pb.cancelRequest(uniqueId);
                watchers.forEach((w) => w.unwatch());
            },
        },
        // searchbar
        t.form(
            {
                className: "searchbar releases-searchbar",
                onsubmit: (e) => {
                    e.preventDefault();
                    props.searchParams.expr = data.tempSearchExpr.trim();
                },
            },
            t.div(
                { className: "fields" },
                t.div(
                    { className: "field addon p-l-xs search-icon" },
                    t.i({ className: "ri-search-line", ariaHidden: true }),
                ),
                t.div(
                    { className: "field search-field" },
                    () => app.components.codeEditor({
                        singleLine: true,
                        language: "pbrule",
                        className: "normal-font",
                        placeholder: "Search term or expression",
                        value: () => data.tempSearchExpr || "",
                        oninput: (val) => (data.tempSearchExpr = val),
                        onblur: (val) => data.tempSearchExpr = val.trim(),
                    }),
                ),
                t.div(
                    {
                        hidden: () => !data.tempSearchExpr?.length && !props.searchParams.expr?.length,
                        className: "field addon p-r-5 p-l-0",
                    },
                    t.button(
                        {
                            type: "button",
                            className: "btn secondary transparent sm",
                            textContent: "Clear",
                            onclick: () => {
                                props.searchParams.expr = "";
                                data.tempSearchExpr = "";
                            },
                        },
                    ),
                    t.button({
                        hidden: () => data.tempSearchExpr == props.searchParams.expr,
                        type: "submit",
                        className: "btn warning sm",
                        textContent: "Search",
                    }),
                ),
                t.div({ className: "delimiter" }),
                t.div(
                    { className: "field channel-filter-select" },
                    () => releaseChannelSelect({
                        allOption: true,
                        repository: () => props.repository,
                        value: () => props.searchParams.channel,
                        onchange: (id) => props.searchParams.channel = id,
                    }),
                ),
            ),
            () => {
                if (!app.store.hasProjectPermission("manageRepositories")) {
                    return t.a(
                        {
                            href: () => {
                                let feedURL = `/meta/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(props.repository.name)}/releases.atom`
                                if (props.searchParams?.channel) {
                                    feedURL += "?channel=" + props.searchParams.channel
                                }
                                return feedURL
                            },
                            target: "_blank",
                            rel: "noopener noreferrer",
                            className: "btn secondary transparent feed-release-btn circle",
                            ariaLabel: app.attrs.tooltip("Atom feed"),
                        },
                        t.i({ className: "ri-rss-fill", ariaHidden: true }),
                    );
                }

                return t.button(
                    {
                        type: "button",
                        className: "btn new-release-btn expanded",
                        onclick: () => {
                            app.modals.openReleaseUpsert(props.repository, null, {
                                onsave: (newRelease) => {
                                    loadList(true)
                                },
                            });
                        },
                    },
                    t.i({ className: "ri-add-line", ariaHidden: true }),
                    t.span({ className: "txt", textContent: "New Release" }),
                );
            },
        ),
        // no releases card
        () => {
            if (data.isLoading) {
                return t.span({ className: "loader lg m-auto" });
            }

            if (!data.releases.length) {
                return t.div(
                    { className: "placeholder-card" },
                    t.figure({ className: "icon" }, t.i({ className: "ri-article-line", ariaHidden: true })),
                    t.div(
                        { className: "content" },
                        () => `No "${props.repository?.name}" releases found${props.searchParams?.channel ? " in the selected channel" : ""}.`,
                    ),
                );
            }
        },
        // releases list
        () => {
            return data.releases.map((release, releaseIndex) => {
                let releaseURL = `${window.location.origin}/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(props.repository.name)}/releases`;
                releaseURL += `?expr=${encodeURIComponent(`tag="${release.tag}"`)}`;

                return t.section(
                    {
                        rid: release.__raw?.id + release.__raw?.updated,
                        className: () => `post release ${release._deleting ? "deleting" : ""}`,
                        onmount: (el) => {
                            el._reachedObserver?.disconnect();
                            el._reachedObserver = new IntersectionObserver((entries) => {
                                entries.forEach((entry) => {
                                    if (entry.isIntersecting) {
                                        el._reachedObserver?.disconnect();
                                        el._reachedObserver = null;
                                        el?.setAttribute("data-scroll-reached", 1);

                                        onreach(release);
                                    }
                                });
                            }, { threshold: 0.25 });
                            el._reachedObserver.observe(el);
                        },
                        onunmount: (el) => {
                            el._reachedObserver?.disconnect();
                        },
                    },
                    t.header(
                        { className: "meta post-header" },
                        t.h1(
                            { className: "post-title" },
                            t.a(
                                { href: releaseURL },
                                t.span({ className: "repo-name" }, () => props.repository.name + " "),
                                t.span({ className: "tag" }, () => release.tag),
                            ),
                        ),
                        () => {
                            if (!release.draft) {
                                return;
                            }

                            return t.div(
                                { className: "meta-item draft" },
                                t.span({ className: "label warning", textContent: "Draft" }),
                            );
                        },
                        () => {
                            if (!release.githubReleaseId) {
                                return;
                            }

                            const statusColor = {
                                synced:   "success",
                                failed:   "warning",
                                conflict: "danger",
                            }[release.githubSyncStatus] || "";

                            return t.a(
                                {
                                    href: () => `https://github.com/${props.repository.githubFullName}/releases/tag/${encodeURIComponent(release.tag)}`,
                                    target: "_blank",
                                    rel: "noopener noreferrer",
                                    className: "meta-item github-release-sync",
                                    ariaLabel: app.attrs.tooltip(
                                        () => release.githubSyncError || `Synced with GitHub (${release.githubSyncStatus})`,
                                    ),
                                },
                                t.span(
                                    { className: () => `label sm ${statusColor}` },
                                    t.i({ className: "ri-github-fill", ariaHidden: true }),
                                    t.span({ className: "txt" }, () => release.githubSyncStatus || "github"),
                                ),
                            );
                        },
                        () => {
                            // no expand loaded
                            if (!release.expand?.channel || release.expand.channel.name == "default") {
                                return;
                            }

                            return t.div(
                                { className: "meta-item release-channel" },
                                t.span(
                                    { className: "label", title: "Release channel" },
                                    () => release.expand?.channel?.name,
                                ),
                            );
                        },
                        t.div({
                            className: "meta-item date",
                            title: () => app.utils.toLocalDatetime(release.created),
                            textContent: () => app.utils.sinceNow(release.created),
                        }),
                        t.div(
                            { className: "meta-item release-options" },
                            t.button(
                                {
                                    type: "button",
                                    title: "Release options",
                                    className: "btn sm circle secondary transparent",
                                    "html-popovertarget": "release-options-dropdown" + release.id,
                                },
                                t.i({ className: "ri-more-line", ariaHidden: true }),
                            ),
                            t.div(
                                {
                                    id: "release-options-dropdown" + release.id,
                                    className: "dropdown release-options-dropdown",
                                    popover: "auto",
                                },
                                t.button(
                                    {
                                        type: "button",
                                        className: "dropdown-item",
                                        onclick: (e) => {
                                            e.target.closest(".dropdown")?.hidePopover();

                                            app.utils.copyToClipboard(releaseURL);

                                            app.toasts.info("Release link copied to the clipboard.");
                                        },
                                    },
                                    t.span({ className: "txt" }, "Copy link"),
                                ),
                                t.a(
                                    {
                                        href: () => `${app.store.activeProjectCodeURL}/${encodeURIComponent(props.repository.name)}?rev=refs%2Ftags%2F${encodeURIComponent(release.tag)}`,
                                        className: "dropdown-item",
                                    },
                                    t.span({ className: "txt" }, "Code source"),
                                ),
                                () => {
                                    if (!app.store.hasProjectPermission("manageRepositories")) {
                                        return;
                                    }

                                    return [
                                        t.button(
                                            {
                                                type: "button",
                                                className: "dropdown-item",
                                                onclick: (e) => {
                                                    e.target.closest(".dropdown")?.hidePopover();

                                                    app.modals.openReleaseUpsert(props.repository, release, {
                                                        onsave: (updatedRelease) => {
                                                            data.releases[releaseIndex] = updatedRelease;
                                                        },
                                                    });
                                                },
                                            },
                                            t.span({ className: "txt" }, "Edit release"),
                                        ),
                                        t.hr(),
                                        t.button(
                                            {
                                                type: "button",
                                                className: "dropdown-item txt-danger",
                                                onclick: (e) => {
                                                    e.target.closest(".dropdown")?.hidePopover();
                                                    confirmDelete(release);
                                                },
                                            },
                                            t.span({ className: "txt" }, "Delete release"),
                                        ),
                                    ];
                                },
                            ),
                        ),
                    ),
                    t.hr(),
                    t.div(
                        { className: "post-content" },
                        app.components.markdownPreview({
                            content: () => release.content,
                        }),
                    ),
                    () => {
                        if (!release.files.length) {
                            return;
                        }

                        return t.div(
                            { className: "assets" },
                            t.div(
                                { className: "list sm release-files-list" },
                                () => {
                                    const max = release._showAllAssets ? release.files.length : initialVisibleAssets

                                    return release.files.slice(0, max).map((filename) => {
                                        return t.a(
                                            {
                                                target: "_blank",
                                                rel: "noopener noreferrer",
                                                title: "Download " + filename,
                                                href: () => {
                                                    // use the "predictable" url redirect for easier copy-paste
                                                    let url = app.pb.buildURL([
                                                        "/meta",
                                                        encodeURIComponent(app.store.activeProject.name),
                                                        encodeURIComponent(props.repository.name),
                                                        "download",
                                                        encodeURIComponent(release.tag),
                                                        encodeURIComponent(filename),
                                                    ].join("/"));

                                                    // repositories no longer have a public/private
                                                    // distinction - every repository now requires
                                                    // readRepositories to view at all (see
                                                    // docs/features/project-roles-rbac.md §1), so a
                                                    // file token is always needed here
                                                    url += `?token=${encodeURIComponent(app.store.fileToken)}`;

                                                    return url;
                                                },
                                                className: "list-item handle release-file",
                                            },
                                            t.figure(
                                                { className: "thumb sm" },
                                                t.i({
                                                    className: app.utils.fileTypeIcons[app.utils.getFileType(filename)],
                                                    ariaHidden: true,
                                                }),
                                            ),
                                            t.span({ className: "release-filename" }, filename),
                                            () => {
                                                if (release._isLoadingFilesAttrs) {
                                                    return t.span({
                                                        className: "skeleton-loader release-file-size-loader",
                                                        style: "width: 100px",
                                                    });
                                                }

                                                if (!release._filesAttrs?.[filename]?.size) {
                                                    return;
                                                }

                                                return t.small(
                                                    { className: "release-file-size" },
                                                    () => app.utils.formattedFileSize(release._filesAttrs?.[filename]?.size),
                                                );
                                            },
                                        );
                                    });
                                },
                            ),
                            () => {
                                if (release._showAllAssets || release.files.length <= initialVisibleAssets) {
                                    return;
                                }

                                return t.div(
                                    { className: "assets-overlay" },
                                    t.button(
                                        {
                                            type: "button",
                                            className: "btn sm secondary",
                                            onclick: () => {
                                                release._showAllAssets = true;
                                            },
                                        },
                                        t.span({ className: "txt" }, "Show all assets"),
                                        t.i({ className: "ri-arrow-down-s-line", ariaHidden: true }),
                                    ),
                                );
                            },
                        );
                    },
                );
            });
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
            t.span({ className: "txt" }, "Load older"),
        ),
    );
}
