import { baseRepositoryPage } from "./baseRepositoryPage";
import { repositoryExplorer } from "./repositoryExplorer";

export function pageRepositoryFiles(route) {
    return baseRepositoryPage(route, "files", (pageData) => {
        return t.div(
            { className: "page-content" },
            repositoryExplorer({
                path: route.params.path || "",
                repository: () => pageData.activeRepository,
                rev: () => pageData.rev,
                onrevchange: (newRev) => pageData.rev = newRev,
            }),
        )
    })
}
