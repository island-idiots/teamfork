// select all text on Ctrl+A for code blocks
document.body.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && (e.key == "a" || e.key == "A")) {
        const pre = e.target.closest("pre");
        if (!pre) {
            return;
        }

        e.preventDefault();
        window.getSelection().selectAllChildren(pre);
    }
});

// select all text on double click for inline and code blocks
document.body.addEventListener("dblclick", (e) => {
    const code = e.target.closest("code");
    if (code) {
        e.preventDefault();
        window.getSelection().selectAllChildren(code);
    }
});
