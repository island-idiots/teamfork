import { baseRepositoryPage } from "../baseRepositoryPage";
import { releasesList } from "./releasesList";

export function pageReleases(route) {
    return baseRepositoryPage(route, "releases", (pageData) => {
        pageData.searchParams = {
            expr: route.query.expr?.[0] || "",
            channel: route.query.channel?.[0] || "",
        }

        const watchers = [
            watch(() => JSON.stringify(pageData.searchParams), (newVal, oldVal) => {
                if (typeof oldVal == "undefined" || newVal == oldVal) {
                    return;
                }

                app.utils.replaceQueryParams({
                    expr: pageData.searchParams?.expr || undefined,
                    channel: pageData.searchParams?.channel || undefined,
                });
            }),
        ];

        return t.div(
            {
                className: "page-content",
                onunmount: () => {
                    watchers.forEach((w) => w.unwatch());
                },
            },
            releasesList({
                repository: () => pageData.activeRepository,
                searchParams: () => pageData.searchParams,
                onchange: (newSearchParams) => {
                    pageData.searchParams = newSearchParams;
                },
            }),
        )
    })
}
