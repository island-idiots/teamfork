window.app = window.app || {};
window.app.components = window.app.components || {};

/**
 * Renders a Git diff text as a side-by-side view.
 *
 * @example
 * ```js
 * app.components.diffPreview({
 *     diff: () => data.gitDiffTxt,
 * })
 * ```
 *
 * @param  {Object} [propsArg]
 * @return {Element}
 */
window.app.components.diffPreview = function(propsArg = {}) {
    const props = store({
        rid:       undefined,
        id:        undefined,
        hidden:    undefined,
        className: "",
        // ---
        diff: "",
    });

    const watchers = app.utils.extendStore(props, propsArg)

    const local = store({
        parsedDiff: [],
        search: "",
        get normalizedSearch() {
            return local.search.trim().toLowerCase()
        },
    })

    watchers.push(
        watch(() => props.diff, (newVal) => {
            parseAndLoadDiff(newVal)
        })
    )

    async function parseAndLoadDiff(diffTxt) {
        local.parsedDiff = [];

        const diffs = diffTxt.trim().split(/^diff --git /m).filter(Boolean)
        const total = diffs.length

        for (let i = 0; i < diffs.length; i++) {
            local.parsedDiff.push(parseDiffPart(diffs[i]))

            // yield to main with some room to "breathe"
            if (i > 0 && i % 5 == 0) {
                await new Promise((r) => setTimeout(r, 100))
            }
        }
    }

    function isExcluded(diff) {
        if (!local.normalizedSearch) {
            return false
        }

        return !((diff.newFilename || "") + (diff.oldFilename || "")).toLowerCase().includes(local.normalizedSearch)
    }

    function resetSearch() {
        local.search = "";
    }

    return t.div(
        {
            rid: props.rid,
            id: () => props.id,
            hidden: () => props.hidden,
            className: () => `diff-preview ${props.className}`,
            onunmount: () => {
                watchers.forEach((w) => w.unwatch())
            },
        },
        t.aside(
            { className: "diff-preview-sidebar" },
            t.div(
                { className: "fields diff-search" },
                t.div(
                    { className: "field" },
                    t.input({
                        type: "text",
                        placeholder: "Filter files...",
                        value: () => local.search || "",
                        oninput: (e) => local.search = e.target.value,
                    }),
                ),
                t.div(
                    {
                        hidden: () => !local.normalizedSearch,
                        className: "field addon",
                    },
                    t.button(
                        {
                            type: "button",
                            className: "btn sm circle secondary transparent",
                            onclick: () => resetSearch(),
                        },
                        t.i({ className: "ri-close-line", ariaHidden: true }),
                    ),
                ),
            ),
            t.nav(
                { className: "files-list" },
                () => {
                    const navItems = [];

                    for (let i = 0; i < local.parsedDiff.length; i++) {
                        const diff = local.parsedDiff[i]
                        if (isExcluded(diff)) {
                            continue
                        }

                        navItems.push(t.button(
                            {
                                rid: diff,
                                type: "button",
                                className: "list-item",
                                onclick: () => {
                                    document.getElementById("diff-card" + i)?.scrollIntoView({
                                        behavior: "smooth",
                                    })
                                },
                            },
                            () => {
                                if (!diff.oldFilename && diff.newFilename) {
                                    return t.i({ className: "ri-add-box-line txt-success", ariaHidden: true })
                                }
                                if (diff.oldFilename && !diff.newFilename) {
                                    return t.i({ className: "ri-checkbox-indeterminate-line txt-danger", ariaHidden: true })
                                }
                                if (diff.oldFilename && diff.newFilename) {
                                    return t.i({ className: "ri-add-box-line txt-warning", ariaHidden: true })
                                }
                            },
                            t.span({ className: "txt" }, diff.newFilename || diff.oldFilename)
                        ))
                    }

                    if (!navItems.length) {
                        return t.button({
                            className: "btn secondary sm",
                            textContent: "Clear search",
                            onclick: () => resetSearch(),
                        })
                    }

                    return navItems;
                },
            ),
        ),
        t.div(
            { className: "diff-preview-changes" },
            () => {
                const cards = [];

                for (let i = 0; i < local.parsedDiff.length; i++) {
                    const diff = local.parsedDiff[i]
                    if (isExcluded(diff)) {
                        continue
                    }

                    cards.push(
                        t.div(
                            {
                                rid: diff,
                                id: "diff-card" + i,
                                className: "diff-card",
                            },
                            t.div(
                                {
                                    className: `diff-header ${diff.hunks.length ? "handle" : ""}`,
                                    title: () => diff.hunks.length ? "Toggle diff content" : undefined,
                                    onclick: (e) => {
                                        if (!diff.hunks.length) {
                                            return
                                        }

                                        if (e.altKey) {
                                            // toggle all cards after the current one
                                            const newState = !diff.isMinimized
                                            local.parsedDiff.forEach((d, j) => {
                                                if (j >= i) {
                                                    d.isMinimized = newState
                                                }
                                            })
                                        } else {
                                            diff.isMinimized = !diff.isMinimized
                                        }
                                    },
                                },
                                t.strong(
                                    { className: "filename" },
                                    () => {
                                        // renamed
                                        if (diff.oldFilename && diff.newFilename && diff.oldFilename != diff.newFilename) {
                                            return [
                                                t.span({ className: "txt-danger txt-strikethrough", textContent: diff.oldFilename }),
                                                t.span({ className: "txt-success", textContent: diff.newFilename }),
                                            ]
                                        }

                                        // added
                                        if (!diff.oldFilename && diff.newFilename) {
                                            return t.span({ className: "txt-success", textContent: diff.newFilename })
                                        }

                                        // deleted
                                        if (diff.oldFilename && !diff.newFilename) {
                                            return t.span({ className: "txt-danger txt-strikethrough", textContent: diff.oldFilename })
                                        }

                                        return diff.newFilename
                                    },
                                    () => diff.isBinary ? "[Binary]" : "",
                                ),
                                () => {
                                    if (diff.oldMode && diff.newMode && diff.oldMode != diff.newMode) {
                                        return t.small({ className: "txt-disabled", textContent: `Mode: ${diff.oldMode} -> ${diff.newMode}` })
                                    }
                                },
                                () => {
                                    if (!diff.hunks.length) {
                                        return
                                    }

                                    return t.nav(
                                        { className: "ctrls" },
                                        t.div(
                                            { className: "ctrl ctrl-toggle" },
                                            t.i({ className: () => diff.isMinimized ? "ri-arrow-down-s-line" : "ri-arrow-up-s-line", ariaHidden: true }),
                                        ),
                                    )
                                },
                            ),
                            t.div(
                                {
                                    hidden: () => diff.isMinimized,
                                    className: "diff-content",
                                },
                                () => {
                                    const hunkElems = [];

                                    for (const hunk of diff.hunks) {
                                        const max = Math.max(hunk.oldLines.length, hunk.newLines.length)

                                        hunkElems.push(t.div(
                                            { className: "line head" },
                                            app.utils.truncate(hunk.header)
                                        ));

                                        for (let j = 0; j < max; j++) {
                                            const oldLine = hunk.oldLines[j] || {}
                                            const newLine = hunk.newLines[j] || {}

                                            hunkElems.push(
                                                t.div(
                                                    { className: "line sides" },
                                                    t.div(
                                                        { className: `line-side old ${oldLine?.state || ""}` },
                                                        t.span({ className: "line-number" }, oldLine.number),
                                                        t.span({ className: "line-content" }, oldLine.content),
                                                    ),
                                                    t.div(
                                                        { className: `line-side new ${newLine?.state || ""}` },
                                                        t.span({ className: "line-number" }, newLine.number),
                                                        t.span({ className: "line-content" }, newLine.content),
                                                    ),
                                                ),
                                            );
                                        }
                                    }

                                    return hunkElems
                                },
                            ),
                        )
                    )
                }

                if (!cards.length) {
                    return t.div({ className: "txt-hint" }, "No diff files to preview.")
                }

                return cards
            }
        ),
    )
}

function parseDiffPart(diffPart) {
    const lines = diffPart.split(/\r?\n/);

    const parsedDiff = {
        oldFilename: "",
        oldMode:     "",
        newFilename: "",
        newMode:     "",
        hunks:       [],
        isBinary:    false,
        isMinimized: false,
    };

    let hunksTotalChars = 0;
    let hunksMaxLineChars = 0;
    function checkHunkLines(lines) {
        for (const l of lines) {
            if (!l.content?.length) {
                continue
            }

            if (l.content.length > hunksMaxLineChars) {
                hunksMaxLineChars = l.content.length
            }

            hunksTotalChars += l.content.length
        }
    }

    let i, line;

    // parse file metadata
    for (i = 0; i < lines.length; i++) {
        line = lines[i]

        // e.g. index abc..def 100644
        if (line.startsWith("index ")) {
            const lineParts = line.split(" ")
            if (lineParts.length > 2) {
                parsedDiff.oldMode = line.split(" ").pop()
                parsedDiff.newMode = parsedDiff.oldMode
            }
            continue
        }

        // e.g. old mode 100644
        if (line.startsWith("old mode ") || line.startsWith("deleted file mode ")) {
            parsedDiff.oldMode = line.split(" ").pop()
            continue
        }

        // e.g. new mode 100644
        if (line.startsWith("new mode ") || line.startsWith("new file mode ")) {
            parsedDiff.newMode = line.split(" ").pop()
            continue
        }

        // e.g. Binary files a/src/abc.txt and b/src/abc.txt differ
        if (line.startsWith("Binary files ")) {
            parsedDiff.isBinary = true

            // binary diffs doesn't have --- or +++ file lines
            const match = line.match(/^Binary files (.*) and (.*) differ/)
            if (!parsedDiff.oldFilename && match[1]) {
                parsedDiff.oldFilename = diffFilename(match[1])
            }
            if (!parsedDiff.newFilename && match[2]) {
                parsedDiff.newFilename = diffFilename(match[2])
            }
            continue
        }

        // e.g. --- a/src/abc.txt (or --- /dev/null)
        if (line.startsWith("--- ")) {
            parsedDiff.oldFilename = line.substring(4).trim()
            parsedDiff.oldFilename = diffFilename(parsedDiff.oldFilename)
            continue
        }

        // e.g. +++ b/src/abc.txt (or +++ /dev/null)
        if (line.startsWith("+++ ")) {
            parsedDiff.newFilename = line.substring(4).trim()
            parsedDiff.newFilename = diffFilename(parsedDiff.newFilename)
            continue
        }

        // e.g. rename from abc
        if (line.startsWith("rename from ")) {
            parsedDiff.oldFilename = line.substring(12).trim()
            continue
        }

        // e.g. rename to abc
        if (line.startsWith("rename to ")) {
            parsedDiff.newFilename = line.substring(10).trim()
            continue
        }

        // hunk change groups
        if (line.startsWith("@@ ")) {
            const hunk = parseHunk(i, lines)
            i = hunk.sectionEnd
            parsedDiff.hunks.push(hunk)

            checkHunkLines(hunk.oldLines)
            checkHunkLines(hunk.newLines)

            continue
        }
    }

    // Load the new file name from the diff start line ("diff --git " is already trimmed).
    //
    // It is loaded as a fallback to prioritize the information from the other lines.
    // Example diff:
    // ```
    // diff --git a/abc.diff b/abc.diff
    // new file mode 100644
    // index 0000000..7010c80
    // ```
    if (!parsedDiff.oldFilename && !parsedDiff.newFilename) {
        const zeroLineMatch = lines[0]?.match(/^(.*) (.*)$/)
        if (zeroLineMatch[2]) {
            parsedDiff.newFilename = diffFilename(zeroLineMatch[2])
        }
    }

    // minimize large diffs
    if (hunksMaxLineChars > 1000 || hunksTotalChars > 15000) {
        parsedDiff.isMinimized = true
    }

    return parsedDiff
}

function diffFilename(rawFilename) {
    // deleted or strip "a/|b/"
    return rawFilename == "/dev/null" ? "" : rawFilename.substring(2)
}

function parseHunk(startIndex, lines) {
    const hunk = {
        header: lines[startIndex],
        sectionStart: startIndex,
        sectionEnd: startIndex,
        oldLines: [],
        newLines: [],
    };

    const headerParts = hunk.header.match(/^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/)

    let oldNum = headerParts[1] << 0;
    let newNum = headerParts[2] << 0;

    let pendingDels = [];
    let pendingAdds = [];

    function commitPending() {
        let delLine, addLine;

        const max = Math.max(pendingDels.length, pendingAdds.length)
        for (let j = 0; j < max; j++) {
            delLine = pendingDels[j]
            addLine = pendingAdds[j]

            if (typeof delLine != "undefined" && typeof addLine != "undefined") {
                // del-add pair modification
                hunk.oldLines.push({ number: oldNum++, content: delLine, state: "mod" })
                hunk.newLines.push({ number: newNum++, content: addLine, state: "mod" })
            } else if (typeof delLine != "undefined") {
                // only del
                hunk.oldLines.push({ number: oldNum++, content: delLine, state: "del" })
                hunk.newLines.push({ number: null, content: null, state: null })
            } else if (typeof addLine != "undefined") {
                // only add
                hunk.oldLines.push({ number: null, content: null, state: null })
                hunk.newLines.push({ number: newNum++, content: addLine, state: "add" })
            }
        }

        // reset
        pendingDels = [];
        pendingAdds = [];
    }

    let i, line;
    for (i = startIndex+1; i < lines.length; i++) {
        line = lines[i]

        if (line.startsWith("@@ ")) {
            break // reached another hunk
        }

        if (line.startsWith(" ")) {
            // no line change
            commitPending()
            const content = line.substring(1)
            hunk.oldLines.push({ number: oldNum++, content: content, state: "unchanged" })
            hunk.newLines.push({ number: newNum++, content: content, state: "unchanged" })
        } else if (line.startsWith("-")) {
            // deletion
            pendingDels.push(line.substring(1))
        } else if (line.startsWith("+")) {
            // addition
            pendingAdds.push(line.substring(1))
        }
    }

    hunk.sectionEnd = i-1;

    commitPending()

    return hunk
}
