window.app = window.app || {};
window.app.modals = window.app.modals || {};

app.components.latestReleaseLabel = function(propsArg = {}) {
    const uniqueId = "latestRelease" + app.utils.randomString();

    const props = store({
        rid:       undefined,
        id:        undefined,
        name:      undefined,
        hidden:    false,
        inert:     false,
        className: "",
        // ---
        repository: {},
        onload: (release) => {},
    });

    const watchers = app.utils.extendStore(props, propsArg)

    const data = store({
        isLoading: false,
        release: {},
        get cacheKey() {
            return "latestRelease:" + props.repository.id
        },
        get releaseTag() {
            return data.release?.tag || window.localStorage.getItem(data.cacheKey) || ""
        },
    })

    async function fetchLatestRelease(channelName = null) {
        if (!props.repository?.id) {
            return
        }

        const filterParts = [
            app.pb.filter("draft=false && channel.repository={:repository}", { repository: props.repository.id }),
        ];
        if (channelName) {
            filterParts.push(app.pb.filter("channel.name={:channelName}", { channelName: channelName }))
        }

        const result = await app.pb.collection("releases").getList(1, 1, {
            skipTotal: 1,
            sort: "-semver",
            filter: filterParts.join("&&"),
            requestKey: uniqueId,
        })

        return result?.items?.[0]
    }

    async function loadLatestRelease() {
        if (!props.repository?.id) {
            return
        }

        data.isLoading = true

        try {
            let release = await fetchLatestRelease("default")
            if (!release?.id) {
                // fallback to any other channel
                release = await fetchLatestRelease() || {}
            }

            // cache to minimize flickering while navigating between the different repo pages
            if (release.tag) {
                window.localStorage.setItem(data.cacheKey, release.tag)
            } else {
                window.localStorage.removeItem(data.cacheKey)
            }

            props.onload?.(release)

            data.release = release
            data.isLoading = false
        } catch (err) {
            if (!err.isAbort) {
                data.isLoading = false
                console.warn("failed to fetch latest release:", err)
            }
        }
    }

    watchers.push(
        watch(() => props.repository?.id, (newId, oldId) => {
            if (newId != oldId) {
                loadLatestRelease()
            }
        })
    )

    return t.span({
        rid: props.rid,
        id: () => props.id,
        hidden: () => props.hidden || !data.releaseTag,
        className: () => `label warning sm latest-relase-label ${props.className}`,
        textContent: () => data.releaseTag,
        title: "Latest release",
        onmount: (el) => {
            el._realtimeSync = (e) => {
                if (!data.release?.id || !e.detail?.record?.id) {
                    return
                }

                // refetch latest release
                if (
                    data.release.channel == e.detail.record.channel ||
                    e.detail.record.expand?.channel.repository == props.repository?.id
                ) {
                    loadLatestRelease()
                }
            };
            document.addEventListener("realtime:releases", el._realtimeSync);
        },
        onunmount: (el) => {
            document.removeEventListener("realtime:releases", el._realtimeSync);
            app.pb.cancelRequest(uniqueId)
            watchers.forEach((w) => w.unwatch())
        },
    })
}
