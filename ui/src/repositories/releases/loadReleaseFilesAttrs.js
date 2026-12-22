export async function loadReleaseFilesAttrs(release) {
    if (release?._isLoadingFilesAttrs || !release?.files?.length) {
        return;
    }

    release._isLoadingFilesAttrs = true;

    try {
        const requests = release.files.map((filename) => {
            const url = app.pb.files.getURL(release, filename, {
                token: app.store.fileToken,
            });
            return app.fetchFileAttrs(url);
        });

        const results = await Promise.all(requests);

        release._filesAttrs = {};

        for (let i in release.files) {
            release._filesAttrs[release.files[i]] = results[i];
        }

        release._isLoadingFilesAttrs = false;
    } catch (err) {
        if (!err.isAbort) {
            app.checkApiError(err);

            release._isLoadingFilesAttrs = false;
        }
    }
}
