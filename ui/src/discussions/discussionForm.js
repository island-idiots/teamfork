window.app = window.app || {};
window.app.components = window.app.components || {};

const unsavedDiscussionCacheKey = "bugstageUnsavedDiscussion";
const suggestionsRequestKey     = "discussionSuggestions";

// note: expect a discussion object populated with its minimal required props (e.g. category)
window.app.components.discussionForm = function(propsArg = {}) {
    const uniqueId = "discussionForm" + app.utils.randomString();

    const props = store({
        rid:       undefined,
        id:        undefined,
        hidden:    undefined,
        inert:     undefined,
        autofocus: false,
        className: "",
        // ---
        discussion: {},
        onsave:     (discussion, isNew) => {},
        onreset:    () => {},
        onmount:    (el) => {},
        onunmount:  (el) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const local = store({
        isSaving: false,
        discussion: {},
        isLoadingSuggestions: false,
        suggestions: [],
        get isNew() {
            return !props.discussion?.id;
        },
        get originalDiscussionHash() {
            return JSON.stringify(props.discussion);
        },
        get discussionHash() {
            return JSON.stringify(local.discussion);
        },
        get hasChanges() {
            return local.discussionHash != local.originalDiscussionHash;
        },
        get fieldNamePrefix() {
            return "discussion/" + (local.discussion.id || "new") + "/";
        },
    });

    async function save() {
        if (local.isSaving || !local.hasChanges) {
            return;
        }

        local.isSaving = true;

        try {
            const discussionId = props.discussion?.id;

            const payload = Object.assign({}, local.discussion);

            payload.title = payload.title.trim();
            payload.content = payload.content.trim();

            delete payload.expand;
            delete payload._filesToDelete;

            // unset deleted files
            if (local.discussion._filesToDelete?.length && local.discussion.files?.length) {
                for (const filename of local.discussion._filesToDelete) {
                    app.utils.removeByValue(payload.files, filename);
                }
            }

            let saved;
            if (!discussionId) {
                saved = await app.pb.collection("discussions").create(payload, {
                    expand: app.utils.defaultDiscussionExpand,
                });
            } else {
                saved = await app.pb.collection("discussions").update(discussionId, payload, {
                    expand: app.utils.defaultDiscussionExpand,
                });
            }
            const rawSaved = JSON.stringify(saved);

            resetCachedContent();

            props.discussion = JSON.parse(rawSaved);
            local.discussion = JSON.parse(rawSaved);

            app.store.errors = null;

            props.onsave?.(saved, !discussionId);

            const numberId = app.utils.partialId(local.discussion.id);
            app.toasts.success(`Successfully ${discussionId ? "updated" : "created"} discussion #${numberId}.`);

            local.isSaving = false;
        } catch (err) {
            if (!err?.isAbort) {
                app.utils.prefixErrorData(err, local.fieldNamePrefix);
                app.checkApiError(err);
                local.isSaving = false;
            }
        }
    }

    async function loadSuggestions() {
        const title = local.discussion.title.trim();
        if (!title) {
            local.suggestions = [];
            local.isLoadingSuggestions = false;
            app.pb.cancelRequest(suggestionsRequestKey);
            return;
        }

        local.isLoadingSuggestions = true;

        try {
            const normalizedSearch = app.utils.normalizeSearchFilter(
                title,
                ["title", "content", "comments_via_discussion.content"],
            );

            let filter = app.pb.filter("category.project={:project}", { project: app.store.activeProject.id })
            filter += "&& (" + normalizedSearch +")"

            const result = await app.pb.collection("discussions").getList(1, 15, {
                sort:       "lastActivity",
                filter:     filter,
                requestKey: suggestionsRequestKey,
            });

            local.suggestions = result.items;

            local.isLoadingSuggestions = false;
        } catch (err) {
            if (!err.isAbort) {
                local.isLoadingSuggestions = false;
                console.warn("failed to load discussion suggestions:", err);
            }
        }
    }

    function getCachedContent() {
        return localStorage.getItem(unsavedDiscussionCacheKey) || "";
    }

    function cacheContent() {
        // cache only new records
        if (local.discussion?.id) {
            return;
        }

        try {
            localStorage.setItem(unsavedDiscussionCacheKey, local.discussion.content || "");
        } catch (err) {
            console.warn("failed to cache discussion:", err);
        }
    }

    function resetCachedContent() {
        localStorage.removeItem(unsavedDiscussionCacheKey);
    }

    function resetForm() {
        resetCachedContent();
        local.discussion = JSON.parse(JSON.stringify(props.discussion));
        props.onreset?.();
    }

    let suggestionsTimeoutId;

    const suggestionsDropdown = t.div(
        {
            className: "dropdown discussion-suggestions-dropdown",
            popover: "auto",
        },
        () => {
            if (!local.suggestions.length) {
                return t.div({ className: "dropdown-item disabled" }, "No suggestions found");
            }

            return local.suggestions.map((suggestion) => {
                const numberId = app.utils.partialId(suggestion.id);
                const categoryIcon = app.store.activeProjectCategories.find((c) => c.id == suggestion.category)?.icon;
                const url = "/" + [
                    encodeURIComponent(app.store.activeProject.name),
                    "discussions",
                    encodeURIComponent(numberId),
                ].join("/");

                return t.a(
                    {
                        href: url,
                        target: "_blank",
                        rel: "noopener noreferrer",
                        className: "dropdown-item",
                    },
                    t.i({ className: () => `txt-hint ${categoryIcon || "ri-puzzle-line"}`, ariaHidden: true }),
                    t.span({ className: "txt" }, `#${numberId} ${suggestion.title}`),
                );
            });
        },
    );

    watchers.push(
        watch(() => JSON.stringify(props.discussion), (rawDiscussion) => {
            try {
                local.discussion = JSON.parse(rawDiscussion);
            } catch {
                local.discussion = {};
            }

            const cachedContent = getCachedContent();
            if (!local.discussion.id && cachedContent) {
                local.discussion.content = cachedContent;
            }
        }),
        // cache unsaved discussion
        watch(() => local.discussion?.content, (newVal, oldVal) => {
            if (typeof oldVal == "undefined") {
                return // the user most likely hasn't interacted with the field
            }
            cacheContent()
        }),
        // auto show the suggestions dropdown if it has at least one item
        watch(() => JSON.stringify(local.suggestions), () => {
            if (
                local.suggestions.length
                // the focus hasn't changed while loading
                && !!suggestionsDropdown.closest(".field:focus-within")
            ) {
                suggestionsDropdown.showPopover({
                    source: document.getElementById(`${uniqueId}.title`),
                });
            } else {
                suggestionsDropdown.hidePopover();
            }
        }),
    );

    return t.form(
        {
            className: () => `grid sm discussion-form ${local.discussion?.id ? "discussion-edit-form" : "discussion-create-form"}`,
            onsubmit: (e) => {
                e.preventDefault();
                save();
            },
            onmount: (el) => {
                props.onmount?.(el);
            },
            onunmount: (el) => {
                props.onunmount?.(el);
                watchers.forEach((w) => w.unwatch());
                clearTimeout(suggestionsTimeoutId);
                app.pb.cancelRequest(suggestionsRequestKey);
                resetCachedContent();
            },
        },
        t.div(
            { className: "col-sm-12" },
            t.div(
                { className: "field" },
                t.label({ htmlFor: `${uniqueId}.title` }, "Title"),
                t.input({
                    id: `${uniqueId}.title`,
                    required: true,
                    autocomplete: "off",
                    name: () => local.fieldNamePrefix + "title",
                    autofocus: () => !local.discussion?.id,
                    value: () => local.discussion.title || "",
                    oninput: (e) => {
                        local.discussion.title = e.target.value;

                        if (local.isNew) {
                            clearTimeout(suggestionsTimeoutId);
                            suggestionsTimeoutId = setTimeout(loadSuggestions, 50);
                        }
                    },
                }),
                suggestionsDropdown,
            ),
        ),
        t.div(
            { className: "col-sm-12" },
            t.div(
                { className: "field" },
                app.components.contentWithFilesEditor({
                    required: true,
                    autofocus: () => local.discussion?.id || false,
                    namePrefix: () => local.fieldNamePrefix,
                    record: () => local.discussion,
                }),
            ),
        ),
        t.div(
            { className: "col-sm-12" },
            () => {
                // create
                if (!local.discussion.id) {
                    return t.footer(
                        { className: "discussion-form-footer" },
                        t.div(
                            { className: "field inline private-toggle" },
                            t.input({
                                id: uniqueId + ".private",
                                type: "checkbox",
                                className: "switch",
                                name: () => local.fieldNamePrefix + "private",
                                checked: () => local.discussion.private,
                                onchange: (e) => local.discussion.private = e.target.checked,
                            }),
                            t.label(
                                { htmlFor: uniqueId + ".private" },
                                "Private (only maintainers will be able to read)",
                            ),
                        ),
                        t.button(
                            {
                                type: "submit",
                                className: () => `btn expanded-lg submit-discussion-create-form-btn ${local.isSaving ? "loading" : ""}`,
                                disabled: () => local.isSaving,
                            },
                            t.span({ className: "txt" }, "Create discussion"),
                        ),
                    );
                }

                // update
                return t.footer(
                    { className: "flex gap-sm" },
                    t.button(
                        {
                            type: "button",
                            className: "btn sm secondary transparent m-l-auto cancel-discussion-edit-form-btn",
                            disabled: () => local.isSaving,
                            onclick: () => resetForm(),
                        },
                        t.span({ className: "txt" }, "Cancel"),
                    ),
                    t.button(
                        {
                            type: "submit",
                            className: () => `btn sm expanded submit-discussion-edit-form-btn ${local.isSaving ? "loading" : ""}`,
                            disabled: () => local.isSaving || !local.hasChanges,
                        },
                        t.span({ className: "txt" }, "Update"),
                    ),
                );
            },
        ),
    );
};
