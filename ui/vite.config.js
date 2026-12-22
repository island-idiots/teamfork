import { defineConfig } from "vite";

export default defineConfig({
    envPrefix: "BUGSTAGE",
    resolve: {
        alias: {
            "@": import.meta.dirname + "/src",
        },
    },
    build: {
        chunkSizeWarningLimit: 1000,
        reportCompressedSize: false,
        assetsDir: "@assets", // prefix with @ to minimize collisions
        rolldownOptions: {
            output: {
                // Generated files without hash to avoid rendering errors
                // because some browsers seem to cache pages on new tab click
                // (even with Cache-Control: no-store) and results in the server
                // incorrectly returning the fallback index.html since the
                // requested old assets are not found.
                //
                // To bust the cache we use versioned query strings instead (see below plugin).
                //
                // @todo eveluate if this is still needed once indexFallback callback support is added
                // in PocketBase that should allow manually returning 404 for missing "@assets" files
                entryFileNames: "@assets/[name].js",
                assetFileNames: "@assets/[name][extname]",
            },
        },
    },
    plugins: [
        {
            name: "temp-version-query",
            transformIndexHtml(html) {
                const timestamp = Date.now();
                html = html.replaceAll('.js"', `.js?v=${timestamp}"`)
                html = html.replaceAll('.css"', `.css?v=${timestamp}"`)
                return html
            },
        }
    ],
});
