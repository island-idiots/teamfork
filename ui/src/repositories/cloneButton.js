export function cloneButton(repo, rev) {
    const uniqueId = "clone" + app.utils.randomString();

    function httpURL() {
        return `${app.store.httpCloneBaseURL}/${encodeURIComponent(app.store.activeProject?.name)}/${encodeURIComponent(repo.name)}`;
    }

    function sshURL() {
        return `${app.store.sshCloneBaseURL}/${encodeURIComponent(app.store.activeProject?.name)}/${encodeURIComponent(repo.name)}`;
    }

    function zipURL() {
        let url = app.pb.buildURL(`/api/git/${encodeURIComponent(app.store.activeProject?.name)}/${encodeURIComponent(repo.name)}/archive?rev=${encodeURIComponent(rev || "head")}`)

        // repositories no longer have a public/private distinction - every
        // repository now requires readRepositories to view at all (see
        // docs/features/project-roles-rbac.md §1), so a file token is
        // always needed here
        url += "&token=" + app.store.fileToken

        return url
    }

    return t.div(
        { className: "clone-btn-wrapper" },
        t.style(
            null,
            `.clone-dropdown { padding: 7px; width: min(80%, 350px); }`,
            `.clone-dropdown code { padding: 5px 10px; white-space: pre-wrap; word-break: break-all; }`,
        ),
        t.button(
            {
                type: "button",
                className: "btn sm expanded",
                "html-popovertarget": uniqueId + "dropdown",
            },
            t.i({ className: "ri-download-cloud-line", ariaHidden: true }),
            t.span({ className: "txt" }, "Clone"),
            t.i({ className: "ri-arrow-down-s-line m-l-auto", ariaHidden: true }),
        ),
        t.div(
            {
                id: uniqueId + "dropdown",
                className: "dropdown clone-dropdown",
                popover: "auto",
            },
            () => {
                let title, url;
                if (app.store.hasProjectPermission("writeRepositories")) {
                    url = sshURL();
                    title = "SSH clone";
                } else {
                    url = httpURL();
                    title = url.startsWith("https") ? "HTTPS clone" : "HTTP clone";
                }

                return [
                    t.div(
                        { className: "flex" },
                        t.h6({ className: "dropdown-section-title m-r-auto" }, title),
                        t.a(
                            {
                                href: () => zipURL(),
                                target: "_blank",
                                rel: "noopener noreferrer",
                                className: "txt-sm link-hint",
                            },
                            t.i({ className: "ri-file-zip-line", ariaHidden: true }),
                            t.span({ className: "txt" }, "Download ZIP"),
                        ),
                    ),
                    t.code(
                        {
                            onclick: (e) => {
                                window.getSelection().selectAllChildren(e.target);
                            },
                        },
                        "git clone --depth=1 ",
                        () => {
                            if (rev) {
                                return `--revision=${rev} `
                            }
                        },
                        t.strong(null, url),
                    ),
                ];
            },
        ),
    );
}
