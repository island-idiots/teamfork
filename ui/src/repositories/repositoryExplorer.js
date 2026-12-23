import { cloneButton } from "./cloneButton";
import { repositoryRefButton } from "./repositoryRefButton";

// repositories no longer have a public/private distinction - every
// repository now requires the readRepositories permission to view at all
// (see docs/features/project-roles-rbac.md §1), so a file token is always
// needed for these content routes.
function apiURL(path) {
    let url = app.pb.buildURL(path)

    url += url.indexOf("?") > 0 ? "&" : "?"
    url += "token=" + app.store.fileToken

    return url
}

export function repositoryExplorer(propsArg = {}) {
    const uniqueId = "explorer" + app.utils.randomString();

    const explorerTreeRequestKey = "tree" + uniqueId;

    const props = store({
        repository: {},
        path: "",
        rev: "",
        onrevchange: function (newRev) {},
        // ---
        get skeletonCounterKey() {
            return `teamforkTreeCounter${props.repository.id}:`
        },
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const data = store({
        isLoading: true,
        tree: {},
        errMsg: "",
        get isNewRepository() {
            return data.tree.isDir && !data.tree.children?.length && !data.tree.path;
        },
    });

    function uiURL(path = "") {
        let parts = [
            app.store.activeProjectCodeURL,
            props.repository.name,
            "files",
        ];

        if (path) {
            parts.push(
                path.startsWith("/") ? path.substring(1) : path,
            );
        }

        let url = parts.join("/");

        if (props.rev) {
            const query = new URLSearchParams();
            query.set("rev", props.rev);
            url += "?" + query.toString();
        }

        return url;
    }

    function apiPath(treeOrContentPath, content = false) {
        let path = `/api/git/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(props.repository.name)}/`

        path += content ? "content/" : "tree/"

        if (treeOrContentPath) {
            path += (treeOrContentPath.startsWith("/") ? treeOrContentPath.substring(1) : treeOrContentPath);
        }

        return path + `?rev=${encodeURIComponent(props.rev || "HEAD")}`;
    }

    async function loadTree() {
        try {
            data.errMsg = "";
            data.isLoading = true;

            data.tree = await app.pb.send(apiPath(props.path), {
                requestKey: explorerTreeRequestKey,
            });

            // cache the length to minimize skeleton loaders flickering
            window.localStorage.setItem(props.skeletonCounterKey + props.path, data.tree.children?.length || 0);

            data.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                console.warn("[loadTree]", err);

                data.tree = {};
                data.isLoading = false;

                if (props.path) {
                    data.errMsg = "Missing or invalid path.";
                } else {
                    data.errMsg = "Unable to load Git reference.";
                }
            }
        }
    }

    watchers.push(
        watch(() => [props.rev, props.path], () => {
            loadTree();
        }),
    );

    // refresh the tree when the viewed repository's record changes (e.g. a
    // GitHub mirror sync just landed new commits) - content changes don't
    // otherwise have any signal since they aren't TeamFork records
    function onRepositoriesRealtime(e) {
        if (e.detail?.action != "delete" && e.detail?.record?.id == props.repository?.id) {
            loadTree();
        }
    }

    return t.div(
        { className: "explorer-wrapper" },
        t.div(
            {
                className: "explorer",
                onmount: () => {
                    document.addEventListener("realtime:repositories", onRepositoriesRealtime);
                },
                onunmount: () => {
                    document.removeEventListener("realtime:repositories", onRepositoriesRealtime);
                    app.pb.cancelRequest(explorerTreeRequestKey);
                    watchers.forEach((w) => w.unwatch());
                },
            },
            t.header(
                { className: "explorer-header" },
                () => {
                    return repositoryRefButton({
                        disabled: () => data.isNewRepository,
                        repository: () => props.repository,
                        value: () => props.rev || "",
                        onchange: (newRef) => {
                            props.rev = newRef
                            props.onrevchange?.(newRef)
                        },
                    })
                },
                // breadcrumb
                () => {
                    const parts = props.path.split("/").filter(Boolean);
                    if (!parts.length) {
                        return;
                    }

                    const partElems = [
                        t.a(
                            {
                                href: uiURL(),
                                className: "breadcrumb-item",
                                title: "Home",
                            },
                            t.i({ className: "ri-home-2-line", ariaHidden: true }),
                        ),
                    ];

                    let resolved = "";
                    for (let i = 0; i < parts.length; i++) {
                        resolved += "/" + encodeURIComponent(parts[i]);

                        partElems.push(t.span({ className: "delimiter" }));

                        if (i != parts.length - 1) {
                            partElems.push(
                                t.a({
                                    href: uiURL(resolved),
                                    className: "breadcrumb-item",
                                    textContent: parts[i],
                                }),
                            );
                        } else {
                            partElems.push(
                                t.span({ className: "breadcrumb-item" }, parts[i]),
                            );
                        }
                    }

                    return t.nav({ className: "breadcrumb" }, partElems);
                },
                t.div({ className: "flex-fill" }),
                // clone/raw btns
                () => {
                    if (data.isNewRepository || app.utils.isEmpty(data.tree)) {
                        return;
                    }

                    if (data.isLoading || data.tree.isDir) {
                        return cloneButton(props.repository, props.rev);
                    }

                    const url = apiURL(apiPath(data.tree.path, true));

                    return t.a(
                        {
                            href: url,
                            target: "_blank",
                            rel: "noopener noreferrer",
                            className: "btn sm secondary expanded btn-raw-file",
                            title: "Open file in new tab",
                        },
                        t.i({ className: "ri-external-link-line", ariaHidden: true }),
                        t.span({ className: "txt" }, "Raw"),
                        app.components.fileSize({ className: "txt-hint", url: url }),
                    );
                },
            ),
            t.div(
                { className: "explorer-list noscroll" },
                // "back" row
                () => {
                    if (!props.path) {
                        return;
                    }

                    return t.a(
                        {
                            href: () => {
                                const parts = props.path.split("/");
                                parts.pop();
                                return uiURL(parts.map(encodeURIComponent).join("/"));
                            },
                            title: "Back",
                            className: "list-item handle",
                        },
                        t.div(
                            { className: "name" },
                            t.i({ className: "ri-folder-open-fill", ariaHidden: true }),
                            t.span({ className: "txt", ariaHidden: true }, ".."),
                        ),
                    );
                },
                // dir list
                () => {
                    if (data.isLoading) {
                        const loaders = [];

                        const total = Math.min(
                            window.localStorage.getItem(props.skeletonCounterKey + props.path) << 0 || 1,
                            25,
                        );

                        for (let i = 0; i < total; i++) {
                            loaders.push(
                                t.div({ className: "list-item" }, t.span({ className: "skeleton-loader" })),
                            );
                        }

                        return loaders;
                    }

                    if (data.isNewRepository && app.store.hasProjectPermission("writeRepositories")) {
                        return t.div(
                            { className: "list-item p-0" },
                            t.div(
                                { className: "content p-xs full-width" },
                                t.h5({ className: "m-b-10" }, "Push your local repository from the command line:"),
                                t.pre(
                                    null,
                                    t.code(
                                        null,
                                        "git remote add origin ",
                                        t.strong(
                                            null,
                                            () => `${app.store.sshCloneBaseURL}/${encodeURIComponent(app.store.activeProject?.name)}/${encodeURIComponent(props.repository.name)}`,
                                        ),
                                        "\ngit push -u origin main",
                                    ),
                                ),
                                t.p(
                                    { className: "txt-sm txt-hint" },
                                    "Note: your public SSH key needs to be registered in the user settings (if not already).",
                                    t.br(),
                                    `If you don have SSH key generated yet, please search "How to create SSH key pair" for your specific OS and then add the public key in your settings.`
                                ),
                            ),
                        );
                    }

                    if (data.errMsg) {
                        return t.div({ className: "list-item help-text" }, data.errMsg);
                    }

                    if (data.tree.isDir && !data.tree.children?.length) {
                        return t.div({ className: "list-item help-text" }, "No files to show.");
                    }

                    if (!data.tree.isDir) {
                        return t.div(
                            { className: "list-item preview" },
                            app.components.filePreview({
                                url: () => apiURL(apiPath(props.path, true)),
                            }),
                        );
                    }

                    return data.tree.children?.map((entry) => {
                        return t.a(
                            {
                                href: () => {
                                    const encodedPath = entry.path.split("/").map(encodeURIComponent).join("/");
                                    return uiURL(encodedPath, !entry.isDir);
                                },
                                className: () => `list-item handle ${data.isLoading ? "faded" : ""}`,
                                inert: () => data.isLoading,
                            },
                            t.div(
                                { className: "name" },
                                t.i({
                                    className: () => entry.isDir ? "ri-folder-fill" : "ri-file-2-line",
                                    ariaHidden: true,
                                }),
                                t.span({ className: "txt" }, () => entry.path.split("/").pop()),
                            ),
                        );
                    });
                },
            ),
        ),
        () => {
            if (!data.isLoading) {
                return quickPreview(props.repository, data.tree, apiPath);
            }
        },
    );
}

// quick preview of common markdown files in the root of the tree
function quickPreview(repo, tree, apiPathFunc) {
    if (!tree?.isDir || !tree?.children?.length) {
        return;
    }

    const previewableFilenames = [
        "readme.md",
        "readme.txt",
        "changelog.md",
        "changelog.txt",
        "contributing.md",
        "contributing.txt",
        "license.md",
        "license.txt",
        "security.md",
        "security.txt",
    ];

    const children = [];

    // extract previewable tree children in the sorted order
    for (let seachName of previewableFilenames) {
        const found = tree.children.find((child) => {
            if (child.isDir) {
                return false;
            }

            const filename = child.path.split("/").pop().toLowerCase();

            return seachName == filename;
        });
        if (found) {
            children.push(found);
        }
    }

    if (!children.length) {
        return;
    }

    const data = store({
        active: children[0]?.path || "",
    });

    return t.div(
        {
            className: "tree-dir-preview",
        },
        t.nav(
            { className: "tabs-header post-tabs-header" },
            () => {
                return children.map((child) => {
                    const name = child.path.split("/").pop();

                    return t.a(
                        {
                            id: name,
                            href: "#" + name,
                            className: () => `tab-item ${data.active == child.path ? "active" : ""}`,
                            textContent: name,
                            onclick: (e) => {
                                data.active = child.path;
                            },
                        },
                    );
                });
            },
        ),
        t.div(
            { className: "post" },
            () => {
                return children.map((child) => {
                    return t.div(
                        {
                            hidden: () => data.active != child.path,
                            className: "post-content",
                        },
                        () => {
                            return app.components.filePreview({
                                url: () => apiURL(apiPathFunc(child.path, true)),
                                onload: () => {
                                    if (location.hash && child.path == location.hash.substring(1)) {
                                        data.active = child.path;
                                    }
                                },
                            });
                        },
                    );
                });
            },
        ),
    );
}
