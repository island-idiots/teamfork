window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * The markdown editor component used in the discussion and comment forms.
 *
 * It operates on PB record models and by default will operate on:
 * - `content` property for the markdown content (can be changed via `contentProp`)
 * - `files` property for the attachments (can be changed via `filesProp`)
 * - `_filesToDelete` property for the deleted old files (can be changed via `deleteMarkedProp`)
 *
 * @example
 * ```js
 * app.components.contentWithFilesEditor({
 *     record: () => data.comment,
 *     required: true,
 * })
 * ```
 *
 * @param  {Object} propsArg
 * @return {Element}
 */
window.app.components.contentWithFilesEditor = function(propsArg = {}) {
    const uniqueId = "contentWithFilesEditor" + app.utils.randomString();

    const props = store({
        rid: undefined,
        id: undefined,
        hidden: undefined,
        inert: undefined,
        required: false,
        disabled: false,
        autofocus: false,
        placeholder: "Type Markdown text...",
        className: "",
        contentProp: "content",
        filesProp: "files",
        deleteMarkedProp: "_filesToDelete",
        namePrefix: "",
        record: {},
        // ---
        onmount: (el) => {},
        onunmount: (el) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg);

    const objectURLs = new Map();

    function getExistingFileURL(filename, absolute = false) {
        const path = [
            "/api/files",
            encodeURIComponent(props.record.collectionId),
            encodeURIComponent(props.record.id),
            encodeURIComponent(filename),
        ].join("/");

        return absolute ? app.pb.buildURL(path) : path
    }

    function getExistingImageMarkdown(filename) {
        if (app.utils.getFileType(filename) != "image") {
            return;
        }

        const relativeURL = getExistingFileURL(filename);

        return `![${filename}](${relativeURL})`;
    }

    function getNewFileURL(file) {
        let url;

        if (objectURLs.has(file)) {
            url = objectURLs.get(file);
        } else {
            url = URL.createObjectURL(file);
            objectURLs.set(file, url);
        }

        return url
    }

    function getUploadedImageMarkdown(file) {
        if (!file || app.utils.getFileType(file.name) != "image") {
            return;
        }

        const url = getNewFileURL(file);

        return `![${file.name}](${url})`;
    }

    function moveCursorToEnd(contentEditable) {
        if (!contentEditable?.isConnected) {
            return;
        }

        const range = document.createRange();
        range.selectNodeContents(contentEditable);
        range.collapse(false);

        const selection = window.getSelection();
        if (selection) {
            selection.removeAllRanges();
            selection.addRange(range);
        }
    }

    // trigger dummy change event for clearing field errors
    function triggerDummyChangeEvent() {
        filesInput?.dispatchEvent(
            new CustomEvent("change", {
                detail: { dummy: true },
                bubbles: true,
            }),
        );
    }

    async function autocompleteMentions(word) {
        if (word.length < 2 || word?.[0] != "@") {
            return [];
        }

        let result = [];
        try {
            result = await app.pb.collection("users").getList(1, 20, {
                skipTotal: 1,
                filter: app.pb.filter("username~{:search} || name~{:search}", { search: word.substring(1) }),
                requestKey: "mentionsAutocomplete",
            });
        } catch (err) {
            if (!err.isAbort) {
                console.warn("failed to retrieve users suggestions:", err);
            }
        }

        return result?.items?.map((user) => {
            return {
                value: "@" + user.username + " ",
                label: () => {
                    return t.div(
                        { className: "inline-flex gap-5" },
                        t.figure(
                            { className: "thumb xs circle" },
                            () => {
                                if (user.avatar) {
                                    return t.img({
                                        alt: user.username,
                                        src: app.pb.files.getURL(user, user.avatar, { thumb: "100x100" }),
                                    });
                                }

                                return app.utils.getUserInitials(user);
                            },
                        ),
                        t.span({ className: "txt" }, user.username),
                        t.span({ hidden: !user.name, className: "txt-hint" }, "(" + user.name + ")"),
                    );
                },
            };
        });
    }

    function addFiles(fileBlobs) {
        props.record[props.filesProp] = props.record[props.filesProp] || [];
        for (const file of fileBlobs) {
            props.record[props.filesProp].push(file);
        }
    }

    const filesInput = t.input({
        id: uniqueId + ".files",
        hidden: true,
        type: "file",
        multiple: true,
        name: () => props.namePrefix + props.filesProp,
        onchange: (e) => {
            if (e.detail?.dummy) {
                return;
            }

            addFiles(e.target.files)

            e.target.value = ""; // reset

            document.activeElement?.blur() // clear any focused stale tooltip or label
        },
    });

    watchers.push(watch(
        () => [props.record[props.filesProp]?.length, JSON.stringify(props.record[props.deleteMarkedProp])],
        (_, oldVal) => {
            if (typeof oldVal == "undefined") {
                return;
            }
            triggerDummyChangeEvent();
        },
    ));

    return app.components.markdownEditor({
        rid: props.rid,
        id: () => props.id,
        hidden: () => props.hidden,
        inert: () => props.inert,
        required: () => props.required,
        disabled: () => props.disabled,
        className: () => props.className,
        placeholder: () => props.placeholder,
        name: () => props.namePrefix + props.contentProp,
        value: () => props.record[props.contentProp],
        onchange: (newVal) => props.record[props.contentProp] = newVal,
        autocomplete: autocompleteMentions,
        onmount: (el) => {
            if (props.autofocus) {
                setTimeout(() => {
                    const input = el?.querySelector(".code-editor-content");
                    if (!input) {
                        return;
                    }

                    input.focus();

                    moveCursorToEnd(input);
                }, 0);
            }

            props.onmount?.(el);
        },
        onunmount: (el) => {
            props.onunmount?.(el);

            watchers.forEach((w) => w.unwatch());

            // cleanup created blob urls
            for (let entry of objectURLs) {
                URL.revokeObjectURL(entry[1]);
            }
            objectURLs.clear();
        },
        ondrop: (e, isPreview) => {
            // external file drop
            const files = e.dataTransfer?.files || [];
            if (files.length) {
                e.preventDefault();
                addFiles(files)
                return
            }

            if (isPreview) {
                return;
            }

            let snippet = e.dataTransfer.getData("markdownSnippet");
            if (!snippet) {
                return;
            }

            if (
                props.record[props.contentProp]?.length > 0
                && props.record[props.contentProp][props.record[props.contentProp].length - 1] != "\n"
            ) {
                snippet = "\n" + snippet;
            }

            snippet += "\n";

            // try to insert it where the cursor selection is
            const input = e.target.closest(".markdown-editor")?.querySelector(".code-editor-content");
            const selection = window.getSelection();
            if (input && selection?.anchorNode?.parentNode == input) {
                const range = selection.getRangeAt(0);
                range.insertNode(document.createTextNode(snippet));
                range.collapse(false);
                props.record[props.contentProp] = input.textContent;
                selection.removeAllRanges();
                selection.addRange(range);
            } else {
                props.record[props.contentProp] = (props.record[props.contentProp] || "") + snippet;
                setTimeout(() => {
                    moveCursorToEnd(input);
                }, 0);
            }
        },
        extraButtons: () => {
            return [
                t.span({ className: "delimiter" }),
                filesInput,
                app.components.sortable({
                    data: () => props.record.files || [],
                    className: "editor-files-list",
                    onchange: function(sortedList, fromIndex, toIndex) {
                        sortedList.sort(app.utils.sortStringsFirst);
                        props.record.files = sortedList;
                    },
                    dataItem: (file, fileIndex) => {
                        // existing file
                        if (typeof file == "string") {
                            const deleteIndex = props.record[props.deleteMarkedProp]?.indexOf(file);
                            const isMarkedForDelete = deleteIndex >= 0;

                            return t.span(
                                {
                                    className: () => `label label-file existing-file ${isMarkedForDelete ? "danger deleted" : ""}`,
                                    onclick: () => {
                                        app.modals.openFilePreview(getExistingFileURL(file, true))
                                    },
                                    ondragstart: (e) => {
                                        if (isMarkedForDelete) {
                                            return;
                                        }

                                        const snippet = getExistingImageMarkdown(file);
                                        if (snippet) {
                                            e.dataTransfer.setData("markdownSnippet", snippet);
                                        }
                                    },
                                },
                                t.i({
                                    ariaHidden: true,
                                    className: () => [
                                        app.utils.fileTypeIcons[app.utils.getFileType(file)],
                                        isMarkedForDelete ? "txt-hint" : "",
                                    ].filter(Boolean).join(" "),
                                }),
                                t.span({
                                    className: () => `txt ${isMarkedForDelete ? "txt-strikethrough" : ""}`,
                                    textContent: file,
                                    title: `Preview ${file}`,
                                }),
                                () => {
                                    const snippet = getExistingImageMarkdown(file);
                                    if (!isMarkedForDelete && snippet) {
                                        return app.components.copyButton(snippet);
                                    }
                                },
                                () => {
                                    if (isMarkedForDelete) {
                                        return t.button(
                                            {
                                                type: "button",
                                                className: "link-hint btn-attachment-restore",
                                                title: "Restore",
                                                onclick: (e) => {
                                                    e.preventDefault();
                                                    e.stopPropagation();
                                                    props.record[props.deleteMarkedProp]?.splice(deleteIndex, 1);
                                                },
                                            },
                                            t.i({ className: "ri-reset-left-line", ariaHidden: true }),
                                        );
                                    }

                                    return t.button(
                                        {
                                            type: "button",
                                            className: "link-hint btn-attachment-remove",
                                            title: "Remove file",
                                            onclick: (e) => {
                                                e.preventDefault();
                                                e.stopPropagation();
                                                props.record[props.deleteMarkedProp] = props.record[props.deleteMarkedProp] || [];
                                                props.record[props.deleteMarkedProp].push(file);
                                            },
                                        },
                                        t.i({ className: "ri-close-line", ariaHidden: true }),
                                    );
                                },
                            );
                        }

                        // new uploaded file
                        return t.span(
                            {
                                className: "label label-file uploaded-file success",
                                onclick: () => {
                                    // convert file to data:base64 string
                                    const reader = new FileReader();
                                    reader.onload = function(e) {
                                        app.modals.openFilePreview(e.target.result, { label: file.name })
                                    };
                                    reader.readAsDataURL(file);
                                },
                                ondragstart: (e) => {
                                    const snippet = getUploadedImageMarkdown(file);
                                    if (snippet) {
                                        e.dataTransfer.setData("markdownSnippet", snippet);
                                    }
                                },
                            },
                            t.i({
                                className: app.utils.fileTypeIcons[app.utils.getFileType(file.name)],
                                ariaHidden: true,
                            }),
                            t.span({
                                className: "txt",
                                textContent: file.name,
                                title: `Preview ${file.name}`,
                            }),
                            () => {
                                const snippet = getUploadedImageMarkdown(file);
                                if (snippet) {
                                    return app.components.copyButton(snippet);
                                }
                            },
                            t.button(
                                {
                                    type: "button",
                                    className: "link-hint btn-attachment-remove",
                                    title: "Remove file",
                                    onclick: (e) => {
                                        e.preventDefault();
                                        e.stopPropagation();
                                        props.record.files.splice(fileIndex, 1);
                                    },
                                },
                                t.i({ className: "ri-close-line", ariaHidden: true }),
                            ),
                        );
                    },
                    after: () => {
                        return t.button(
                            {
                                type: "button",
                                className: "toolbar-btn add-attachment-btn",
                                ariaDescription: app.attrs.tooltip("For code suggestions you can also generate a diff of your changes with 'git diff > change.diff' and attach it here"),
                                onclick: () => filesInput?.click(),
                            },
                            t.i({ className: "ri-attachment-2", ariaHidden: true }),
                            t.span({ className: "txt" }, "Add attachment"),
                        );
                    },
                }),
            ];
        },
    });
};
