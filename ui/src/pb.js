import PocketBase, { ClientResponseError, LocalAuthStore, getTokenPayload } from "pocketbase";

window.app = window.app || {};
window.app.pb = new PocketBase(
    import.meta.env.TEAMFORK_BACKEND_URL,
    new LocalAuthStore("__teamfork_user__"),
);

const X_REQUEST_SOURCE = "TeamForkUI"

// add UI specific header to all requests
app.pb.beforeSend = function (url, options) {
    // manually clear the auth store in case the user token has expired
    // while preparing to send the request
    //
    // this will almost never happen since we auto refresh the token
    // token but it is here to make it more clear to the user
    if (!app.pb.authStore.isValid && app.store.user?.id) {
        app.pb.authStore.clear();
        delete options.headers["Authorization"];
        app.toasts?.info("Auth session expired. Please relogin.");
    }

    options.headers["X-Request-Source"] = X_REQUEST_SOURCE;
    return { url, options };
};

async function authRefresh() {
    return app.pb.collection(app.pb.authStore.record?.collectionName)
        .authRefresh({ expand: app.utils.defaultUserExpand })
        .catch((err) => {
            console.warn("Failed to refresh the existing auth token:", err);

            // clear the store only on invalidated/expired token
            const status = err?.status << 0;
            if (status == 401 || status == 403) {
                app.pb.cancelAllRequests();
                app.pb.authStore.clear();
            }
        });
}

// refresh the token in the background
if (app.pb.authStore.isValid) {
    authRefresh();
} else if (app.pb.authStore.token) {
    app.pb.authStore.clear();
}

let autoAuthRefreshTimeoutId;

app.store.user = app.pb.authStore.record;
app.pb.authStore.onChange((token, record) => {
    // refresh realtime subscriptions (even in case of "logout")
    // @todo remove after enabled in the JS SDK
    if (app.store.user?.id != record?.id) {
        app.pb.realtime.connect();
        app.modals?.close(null, true); // close all modals because currently almost all of them are user specific

        // reset the currently rendered page synchronously, before the
        // async route re-dispatch (see router.js's watcher) has a chance
        // to run - otherwise a stale page from the previous identity would
        // briefly (or, on logout specifically, indefinitely) keep
        // rendering with now-invalid/cleared data. main.js treats
        // app.store.page === null as "nothing to show yet" and renders a
        // loader or the login wall as appropriate instead of blanking out.
        app.store.page = null;
    }

    if (record?.id && app.store.user?.id == record.id) {
        Object.assign(app.store.user, record); // extend to avoid unnecessary updates
    } else {
        app.store.user = record;
    }

    clearTimeout(autoAuthRefreshTimeoutId);

    // @todo consider adding by default in the SDKs?
    //
    // auto refresh the token for the cases when a small duration is
    // configured and the user has left their tab open for days
    const tokenPayload = token ? getTokenPayload(token) : null;
    if (tokenPayload?.exp) {
        const remaining = (tokenPayload.exp * 1000) - Date.now()

        // ignore in case there are more than 15 days left,
        // aka. the opposite case - token with very long duration
        if (remaining > 15 * 86400000) {
            return
        }

        // refresh ~5s before expiration
        autoAuthRefreshTimeoutId = setTimeout(authRefresh, remaining-5000);
    }
});

/**
 * Generic API error handler that loads the response error into the app store
 * with the option to show a generic toast message.
 *
 * Example:
 *
 * ```js
 * try {
 *     await app.pb.collection("example").getFullList()
 * } catch (err) {
 *     if (!err?.isAbort) {
 *         app.checkApiError(err)
 *     }
 * }
 * ```
 *
 * @param  {Error}  err
 * @param  {boolean} showToast
 * @return {Error}
 */
window.app.checkApiError = function (err, showToast = true) {
    if (!err || !(err instanceof Error) || err.isAbort) {
        console.warn("checkApiError - unexpected error type:", err);
        return err;
    }

    const statusCode = err?.status << 0;
    const response = err?.response || {};

    // add toast error notification
    let msg = showToast && (response.message || err.message || "Something went wrong!");
    if (msg) {
        app.toasts.error(msg);
    }

    // unknown client-side error
    if (statusCode == 0) {
        console.log(err);
    }

    // populate form field errors
    if (!app.utils.isEmpty(response.data)) {
        app.store.errors = response.data;
    }

    // unauthorized
    if (statusCode === 401) {
        app.pb.cancelAllRequests();
        app.pb.authStore.clear();
    }

    return err;
};

/**
 * @todo once the SDK support non-json responses replace with app.pb.send
 *
 * Retrieves the attributes (`size` and `mimeType`) of a remote file.
 *
 * @param  {string} url
 * @param  {Object} opts
 * @return {Object}
 */
window.app.fetchFileAttrs = async function (url, opts = {
    signal: null,
    headers: {},
}) {
    // for data: URIs
    if (url.startsWith("data:")) {
        return {
            size:     url.length, // it doesn't need to be precise
            mimeType: url.substring(url.indexOf(":")+1, url.indexOf(";")) || "",
        }
    }

    // for urls created with createObjectURL
    if (url.startsWith("blob:")) {
        url = url.substring(5)
    }

    const response = await fetch(url, {
        method:  "HEAD",
        signal:  opts?.signal,
        headers: Object.assign({"X-Request-Source": X_REQUEST_SOURCE}, opts?.headers),
    });

    return {
        size:     response.headers.get("content-length") << 0,
        mimeType: response.headers.get("content-type")?.toLowerCase() || "",
    };
};

const textMimeTypePrefixes = [
    "text/",
    "application/json",
    "application/xml",
    "application/yaml",
    "application/atom+xml",
    "application/rss+xml",
    "application/x-latex",
    "application/manifest+json",
];

/**
 * @todo once the SDK support non-json responses replace with app.pb.send
 *
 * Downloads and returns as string the content of the specified text file.
 *
 * @param  {string} url
 * @param  {Object} opts
 * @return {string}
 */
window.app.fetchTextFileContent = async function (url, opts = {
    signal: null,
    maxSize: null,
    headers: {},
}) {
    try {
        const attrs = await app.fetchFileAttrs(url);

        // validate mimetype against the allowed list
        if (!textMimeTypePrefixes.find((prefix) => attrs.mimeType.startsWith(prefix))) {
            throw new Error("File is not text.");
        }

        // sends a HEAD request to prevent downloading large files
        if (opts?.maxSize > 0 && attrs.size > opts.maxSize) {
            throw new Error("File is too big.");
        }

        const response = await fetch(url, {
            signal:  opts?.signal,
            headers: Object.assign({"X-Request-Source": X_REQUEST_SOURCE}, opts?.headers),
        });

        if (response.status >= 400) {
            throw new ClientResponseError({
                url:    response.url,
                status: response.status,
                data:   await response.json(),
            });
        }

        attrs.content = await response.text();

        return attrs;
    } catch (err) {
        // normalize all errors
        throw new ClientResponseError(err);
    }
};

// Persists the changes in the relations array (create/update/delete) with some caveats:
//
// - both oldRels and newRels are updated in place to reflect the updated state
// - it expects the deleted entries to be flagged with the `_toDelete` prop
// - error attributes are prefixed with "collectionName/" (use `options.errorPrefix`` to specify a different one)
//
//
// note: executes the request groups separately to avoid conflicts with renamed unique constrained fields
window.app.saveRelations = async function (
    collectionName,
    oldRels,
    newRels,
    options = {
        errorPrefix:      undefined, // default to collectionName
        presentableField: undefined, // default to auto (looks for common string identifiers such as title, name, etc.)
        upsertExpand:     undefined,
    },
) {
    const errorPrefix = options.errorPrefix || collectionName;

    function presentableValue(record) {
        if (options.presentableField) {
            return record[options.presentableField] || record.id || ""
        }
        return record.title || record.name  || record.id || ""
    }

    // delete
    // ---
    for (let i = oldRels.length - 1; i >= 0; i--) {
        const oldRel = oldRels[i];

        const newI = newRels.findIndex((newRel) => newRel.id == oldRel.id);
        if (newI >= 0 && !newRels[newI]._toDelete) {
            continue;
        }

        await app.pb.collection(collectionName).delete(oldRel.id).catch((err) => {
            err.message = app.utils.sentenize(collectionName, false) + ": Failed to delete " + presentableValue(oldRel);
            throw app.utils.prefixErrorData(err, `${errorPrefix}/${i}/`);
        });
        oldRels.splice(i, 1);

        if (newI >= 0) {
            newRels.splice(newI, 1);
        }
    }

    for (const i in newRels) {
        const rel = newRels[i];

        const oldI = oldRels.findIndex((oldRel) => oldRel.id == rel.id);
        if (oldI >= 0 && JSON.stringify(rel) == JSON.stringify(oldRels[oldI])) {
            continue; // no change
        }

        if (oldI >= 0) {
            // update
            // ---
            newRels[i] = await app.pb.collection(collectionName)
                .update(rel.id, rel, { expand: options.upsertExpand })
                .catch((err) => {
                    err.message = app.utils.sentenize(collectionName, false) + ": Failed to update " + presentableValue(rel);
                    throw app.utils.prefixErrorData(err, `${errorPrefix}/${i}/`);
                });
        } else {
            // create
            // ---
            newRels[i] = await app.pb.collection(collectionName)
                .create(rel, { expand: options.upsertExpand })
                .catch((err) => {
                    err.message = app.utils.sentenize(collectionName, false) + ": Failed to create " + presentableValue(rel);
                    throw app.utils.prefixErrorData(err, `${errorPrefix}/${i}/`);
                });
        }

        // sync old entry
        const clone = JSON.parse(JSON.stringify(newRels[i]));
        if (oldI >= 0) {
            oldRels[oldI] = clone;
        } else {
            oldRels.push(clone);
        }
    }
};
