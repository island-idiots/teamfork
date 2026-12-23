window.app = window.app || {};
window.app.modals = window.app.modals || {};

/**
 * Opens Git diff modal for the specified commit.
 *
 * @example
 * ```js
 * app.modals.openCommitDiff(app.store.activeProject, repo, commit)
 * ```
 *
 * @param {Object} project
 * @param {Object} repo
 * @param {Object} commit
 * @param {Object} [modalSettings]
 */
window.app.modals.openCommitDiff = function(project, repo, commit, modalSettings = {
    // base modal events
    onbeforeopen: null, // function(el) {},
    onafteropen: null, // function(el) {},
    onbeforeclose: null, // function(el) {},
    onafterclose: null, // function(el) {},
}) {
    const shortHash = app.utils.commitShortHash(commit)

    // append the hash at the end to prevent detecting the commit
    // message as some of the system extension
    const label = app.utils.commitShortMessage(commit) + ` (${shortHash})`

    function urlFunc() {
        let url = `/api/git/${encodeURIComponent(project.name)}/${encodeURIComponent(repo.name)}/commits/${encodeURIComponent(commit.hash)}/diff`

        // repositories no longer have a public/private distinction - every
        // repository now requires readRepositories to view at all (see
        // docs/features/project-roles-rbac.md §1), so a file token is
        // always needed here
        url += "?token=" + app.store.fileToken

        return app.pb.buildURL(url)
    }

    app.modals.openFilePreview(urlFunc, {
        filename: label,
        onbeforeopen: (el) => {
            return modalSettings.onbeforeopen?.(el);
        },
        onafteropen: (el) => {
            app.utils.replaceQueryParams({ "commit": shortHash });
            modalSettings.onafteropen?.(el);
        },
        onbeforeclose: (el, forceClosed) => {
            return modalSettings.onbeforeclose?.(el, forceClosed);
        },
        onafterclose: (el) => {
            app.utils.replaceQueryParams({ "commit": undefined });
            modalSettings.onafterclose?.(el);
            el?.remove();
        },
    })
};
