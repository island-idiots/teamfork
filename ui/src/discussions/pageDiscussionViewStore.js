export let pageData = {};

export function initPageData(route) {
    pageData = store({
        isLoading: false,
        discussion: {},
        get fullId() {
            return `${app.store.activeProject.id}-${route.params.numberId}`;
        },
        get category() {
            return app.store.activeProjectCategories.find((c) => c.id == pageData.discussion?.category);
        },
        get labels() {
            return app.store.activeProjectLabels.filter((l) => pageData.discussion?.labels?.includes(l.id));
        },
    });
}
