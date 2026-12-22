# Markdown Toolbar for Discussion Forms

## Feature idea

Replace the hover-only "Markdown syntax" popover in `ui/src/base/markdownEditor.js`
(`markdownDropdown`, lines ~55-82) with clickable toolbar buttons that insert the
markdown syntax directly into the editor at the cursor (or wrap the current
selection, e.g. selecting text and clicking "bold" wraps it in `**`).

Current behavior: the popover only *shows* examples (`*italic*`, `**bold**`,
blockquote, link, image, inline code, code block) — it's a static reference,
not interactive.

Why this helps:
- Lowers the barrier to using markdown for users who don't know the syntax
  by heart.
- Gives a visual, discoverable affordance ("buttons exist here") rather than
  requiring a hover to even see that help is available.
- Easy to extend as new markdown elements are supported (just add a button).

This applies to every place that uses `markdownEditor` / `contentWithFilesEditor`:
discussion posts, comments, releases, etc. — it's one shared component.

## The core technical problem

`codeEditor.js` is a hand-rolled `contenteditable` editor (not a `<textarea>`,
chosen so `getBoundingClientRect()` can be used on the current selection for
positioning the autocomplete dropdown). It has no exposed API for "insert text
at the cursor" — `markdownEditor` would need one to implement toolbar buttons.

There's already a related bug in the existing mention-autocomplete insertion
(`contentWithFilesEditor.js`, via `codeEditor.js:253-255`): it replaces text by
writing to `editorContent.textContent` directly, which **breaks the browser's
native undo stack**. After an `@mention` is inserted this way, Ctrl+Z/Cmd+Z
does not reliably undo just the insertion — this is called out in an existing
code comment at `codeEditor.js:251`. Any new toolbar-insert logic would hit the
exact same issue if implemented the same way, so this is worth fixing as part
of the same change rather than copying the bug.

## Approaches considered

### 1. `document.execCommand("insertText", ...)` (recommended)

Use `execCommand("insertText", false, text)` for both the mention-insert fix
and the new toolbar buttons, instead of writing to `textContent` directly.

**Pros**
- Only API that mutates a `contenteditable` (or `<textarea>`) while keeping
  the browser's native undo/redo stack intact — no re-implementation of undo.
- Zero new dependencies; consistent with this project's minimal-dependency
  style (`ui/package.json` currently has 3 deps total: `dompurify`,
  `markdown-it`, `pocketbase`).
- Small, local change — add an "insert at cursor" helper in `codeEditor.js`
  and call it from both the toolbar buttons and the mention-autocomplete
  click handler.
- Still supported in all current browsers despite being marked
  "deprecated" in some specs/docs — there is no standardized replacement for
  undo-preserving programmatic insertion into `contenteditable`.

**Cons**
- Relies on a technically-deprecated API (low practical risk given current
  browser support, but worth a comment in the code explaining why it's used).
- Still manual DOM/selection bookkeeping for things like wrapping a selection
  vs. inserting at the caret.

### 2. Rewrite the editor on CodeMirror 6

Replace `codeEditor.js`'s `contenteditable` + Prism setup with CodeMirror 6,
which has its own transaction-based undo system and a built-in autocomplete
module (`@codemirror/autocomplete`) that could also replace the hand-rolled
mention dropdown.

**Pros**
- Undo/redo "just works" for any programmatic change (toolbar insert, mention
  insert, anything else) because every edit goes through the same transaction
  pipeline.
- Built-in markdown language mode, built-in autocomplete UI — could remove a
  fair amount of custom code (`getWord`, `getCaretPos`, the custom dropdown
  positioning logic in `codeEditor.js`).
- Well-maintained, modern, widely used.

**Cons**
- A real rewrite, not a toolbar add-on — `codeEditor.js` is used by things
  beyond markdown (e.g. it's a generic "code editor with syntax highlight"
  component per its own docstring), so the change could ripple into other
  consumers.
- New dependency (actually several `@codemirror/*` packages), working against
  this project's apparent preference for a tiny dependency footprint.
- Loses the current Prism-based highlighting setup for no real gain unless
  CodeMirror's own highlighting is adopted too.
- Biggest effort of the options by far, for a feature request that doesn't
  need it.

### 3. `textcomplete.js` (mentions-only library)

A library purpose-built for "@mention in a contenteditable/textarea" style
autocomplete; internally uses undo-safe insertion.

**Pros**
- Solves the mention-undo problem without hand-rolling the insertion logic.

**Cons**
- Only solves the mention/autocomplete half of the picture, not the markdown
  toolbar-insert half — would still need a custom solution for the buttons.
- Lightly maintained at this point.
- Another dependency for a fairly narrow slice of the functionality.

### 4. Naive string-splice from the toolbar button (not recommended)

Have each toolbar button directly modify `props.value` (the reactive store
value) as a string, the same way the dropdown currently just displays text.

**Pros**
- Trivial to implement, no new APIs.

**Cons**
- Loses cursor position after insertion (editor would need to force refocus
  and some assumption about where the cursor should land).
- Breaks native undo history — carries forward the exact bug already present
  in mention-insertion instead of fixing it.

## Recommendation

Go with **approach 1**: add an "insert/wrap at cursor" helper to
`codeEditor.js` built on `execCommand("insertText", ...)`, use it to fix the
existing mention-insertion undo issue, and build the new markdown toolbar
buttons on the same helper. This fixes a real existing bug, adds the
requested feature, and keeps the project's dependency footprint unchanged.
