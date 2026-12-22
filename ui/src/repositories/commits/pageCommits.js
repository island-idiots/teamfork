import { baseRepositoryPage } from "../baseRepositoryPage";
import { commitsList } from "./commitsList";

export function pageCommits(route) {
    return baseRepositoryPage(route, "commits", (pageData) => {
        return t.div(
            { className: "page-content" },
            commitsList({
                repository: () => pageData.activeRepository,
                rev: () => pageData.rev,
                onrevchange: (newRev) => pageData.rev = newRev,
            }),
        )
    })
}
