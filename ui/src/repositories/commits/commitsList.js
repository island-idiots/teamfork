import { cloneButton } from "../cloneButton";
import { repositoryRefButton } from "../repositoryRefButton";

const perPage = 50

export function commitsList(propsArg = {}) {
    const uniqueId = "commitsList" + app.utils.randomString()

    const props = store({
        repository: {},
        rev: "",
        onrevchange: function (newRev) {}
    });

    const watchers = app.utils.extendStore(props, propsArg)

    const local = store({
        isLoading: false,
        commits: [],
        lastLoadCount: 0,
        get canLoadMore() {
            return local.lastLoadCount >= perPage;
        },
        get commitsListURLPath() {
            return `/api/git/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(props.repository.name)}/commits`
        },
    })

    async function loadCommits(cursor = undefined) {
        local.isLoading = true;

        try {
            const commits = await app.pb.send(local.commitsListURLPath, {
                requestKey: uniqueId,
                perPage: perPage,
                rev: props.rev || undefined,
                cursor: cursor || undefined, // e.g. last commit hash
            })

            local.lastLoadCount = commits.length;

            if (!cursor) {
                local.commits = commits
            } else {
                for (let commit of commits) {
                    app.utils.pushOrReplaceObject(local.commits, commit, "hash")
                }
            }

            // preview commit
            const commitHashToPreview = (new URL(window.location.href)).searchParams.get("commit");
            if (commitHashToPreview) {
                let commitToPreview = local.commits.find((c) => c.hash.startsWith(commitHashToPreview))
                if (!commitToPreview) {
                    // fetch the single commit since it is not loaded yet
                    try {
                        commitToPreview = await app.pb.send(local.commitsListURLPath + `/${encodeURIComponent(commitHashToPreview)}`);
                    } catch (err) {
                        if (!err.isAbort) {
                            console.warn("failed to fetch preview commit:", err)
                        }
                    }
                }
                if (commitToPreview) {
                    app.modals.openCommitDiff(app.store.activeProject, props.repository, commitToPreview)
                }
            }

            local.isLoading = false;
        } catch (err) {
            if (!err.isAbort) {
                local.isLoading = false;
                app.checkApiError(err)
            }
        }
    }

    watchers.push(
        watch(() => props.repository.name + ":" + props.rev, () => {
            loadCommits()
        }),
    )

    return t.div(
        {
            className: "explorer-wrapper",
            onunmount: () => {
                app.pb.cancelRequest(uniqueId)
                watchers.forEach((w) => w.unwatch());
            },
        },
        t.div(
            { className: "explorer commits-explorer" },
            t.header(
                { className: "explorer-header" },
                () => repositoryRefButton({
                    disabled: () => local.isLoading || !local.commits.length,
                    repository: () => props.repository,
                    value: () => props.rev || "",
                    onchange: (newRef) => {
                        props.rev = newRef
                        props.onrevchange?.(newRef)
                    }
                }),
                t.div({ className: "flex-fill" }),
                () => {
                    if (!local.commits.length) {
                        return
                    }
                    return cloneButton(props.repository, props.rev);
                },
            ),
            t.div(
                { className: "explorer-list noscroll" },
                () => {
                    if (local.commits.length) {
                        return
                    }

                    if (local.isLoading) {
                        return t.div({ className: "list-item" }, t.span({ className: "skeleton-loader" }))
                    }

                    return t.div(
                        { className: "list-item help-text" },
                        "The repository doesn't have any commits yet",
                    )
                },
                () => {
                    return local.commits.map((commit) => {
                        const shortMessage = app.utils.commitShortMessage(commit)
                        const shortHash = app.utils.commitShortHash(commit)

                        return t.div(
                            { className: "list-item commit" },
                            t.button(
                                {
                                    type: "button",
                                    className: () => `label commit-hash ${!commit.isRoot ? "handle" : ""}`,
                                    ariaDescription: app.attrs.tooltip(() => !commit.isRoot ? "Preview diff" : ""),
                                    disabled: () => commit.isRoot,
                                    onclick: () => {
                                        app.modals.openCommitDiff(app.store.activeProject, props.repository, commit)
                                    },
                                },
                                app.components.copyButton(commit.hash),
                                t.span({ className: "txt" }, shortHash),
                            ),
                            t.div(
                                {
                                    className: "commit-message",
                                    ariaDescription: app.attrs.tooltip(() => shortMessage != commit.message.trim() ? commit.message : undefined),
                                },
                                () => {
                                    const coAuthors = [...commit.message.matchAll(/Co-authored-by:(.*)/gmi)];
                                    const suffix = coAuthors.length ? ` + ${coAuthors.length}` : "";

                                    return t.span(
                                        {
                                            className: "commit-author",
                                            ariaDescription: app.attrs.tooltip(() => {
                                                if (coAuthors.length) {
                                                    return "Co-authored-by:\n" + coAuthors.map((m) => m[1].trim()).join("\n");
                                                }
                                            })
                                        },
                                        commit.author + suffix + ": ",
                                    )
                                },
                                shortMessage,
                            ),
                            t.div(
                                { className: "meta" },
                                t.span({
                                    className: "meta-item commit-date",
                                    title: app.utils.toLocalDatetime(commit.date),
                                    textContent: app.utils.sinceNow(commit.date),
                                }),
                                t.a(
                                    {
                                        href: () => `/${encodeURIComponent(app.store.activeProject.name)}/${encodeURIComponent(props.repository.name)}?rev=${encodeURIComponent(shortHash)}`,
                                        className: "btn sm circle transparent secondary",
                                        ariaLabel: app.attrs.tooltip("Explore repository at this hash"),
                                    },
                                    t.i({ className: "ri-git-commit-line", ariaHidden: true }),
                                ),
                            ),
                        )
                    })
                },
            ),
        ),
        t.button(
            {
                hidden: () => !local.canLoadMore,
                type: "button",
                className: () => `btn secondary lg full-width ${local.isLoading ? "loading" : ""}`,
                onclick: () => {
                    loadCommits(local.commits[local.commits.length - 1]?.hash)
                },
            },
            t.span({ className: "txt" }, "Load more commits"),
        ),
    )
}
