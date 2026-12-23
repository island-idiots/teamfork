import DOMPurify from "dompurify";

const DEFAULT_RANDOM_ALPHABET = "abcdefghijklmnopqrstuvwxyz0123456789";

const navigationStore = store({
    url: new URL(window.location.href),
});

window.navigation?.addEventListener("navigate", (e) => {
    navigationStore.url = new URL(e.destination.url);
});

// -------------------------------------------------------------------

const PRISM_CLASS_PREFIX = "prism-";

Prism.plugins.customClass.prefix(PRISM_CLASS_PREFIX);

Prism.plugins.NormalizeWhitespace.setDefaults({
    "remove-trailing": true,
    "remove-indent": true,
    "left-trim": true,
    "right-trim": true,
});

// https://prismjs.com/extending.html
// https://prismjs.com/tokens
Prism.languages.pbrule = {
    "string": Prism.languages.js.string,
    "number": Prism.languages.js.number,
    "function": Prism.languages.js.function,
    "boolean": /\b(?:true|false)\b/i,
    "constant": /\b(?:null)\b/i,
    "comment": {
        pattern: /\/\/.*/,
        greedy: true,
    },
    "italic": /_via_|\:\w+/,
    "keyword": /&&|\|\||\??(?:!~|!=|>=|<=|=|~|>|>|<)(?=[@\w\s]|$)/,
};

// -------------------------------------------------------------------

// allow only prism specific classes
const allowedClassPrefixes = [
    PRISM_CLASS_PREFIX,
    "language-",
];

DOMPurify.addHook("uponSanitizeAttribute", (node, data) => {
    if (data.attrName != "class") {
        return;
    }

    const allowed = data.attrValue.split(/\s+/).filter((c) => {
        for (const prefix of allowedClassPrefixes) {
            if (c.startsWith(prefix)) {
                return true;
            }
        }
        return false;
    });

    if (allowed.length > 0) {
        data.attrValue = allowed.join("");
    } else {
        data.keepAttr = false; // remove the class attr
    }
});

const DOMPurifyConfig = {
    ALLOW_DATA_ATTR: false,
    ALLOWED_TAGS: [
        "a", "p", "ul", "ol", "li", "img",
        "h1", "h2", "h3", "h4", "h5", "h6",
        "b", "i", "s", "em", "sub", "sup", "strong", "small", "code",
        "pre", "span", "blockquote", "cite", "br", "hr",
        "table", "tbody", "thead", "tfoot", "tr", "td", "th",
        "details", "summary",
    ],
    ALLOWED_ATTR: [
        // note: class is filtered addinitionally via hook
        "class", "href", "title", "alt", "src", "colspan", "rowspan",
        "align", "valign", "name", // for grouped details
    ],
    // extends the default regex and adds "blob:..." urls support for the dragged attachments
    // https://github.com/cure53/DOMPurify/blob/560ffd6725664996d017181b8b0ae37e4b0c68fa/src/regexp.ts#L8
    ALLOWED_URI_REGEXP: /^(?:(?:(?:f|ht)tps?|blob|mailto|tel|callto|sms|cid|xmpp|matrix):|[^a-z]|[a-z+.\-]+(?:[^a-z+.\-:]|$))/i
};

// -------------------------------------------------------------------

const utils = {
    /**
     * Checks whether value is plain object.
     *
     * @param  {Mixed} value
     * @return {boolean}
     */
    isObject(value) {
        return value !== null && typeof value === "object" && value.constructor === Object;
    },

    /**
     * Checks whether a value is empty. The following values are considered as empty:
     * - null
     * - undefined
     * - empty string
     * - empty array
     * - empty object
     *
     * @param  {Mixed} value
     * @return {boolean}
     */
    isEmpty(value) {
        return (
            value == null
            || value === ""
            || (Array.isArray(value) && value.length === 0)
            || (typeof value === "object" && app.utils.isEmptyObject(value))
        );
    },

    /**
     * Checks if an object doesn't have any properties.
     *
     * @param  {object obj
     * @return {boolean}
     */
    isEmptyObject(obj) {
        for (let i in obj) {
            return false;
        }
        return true;
    },

    /**
     * Normalizes and returns arr as a new array instance.
     *
     * @param  {Array}   arr
     * @param  {boolean} [allowEmpty]
     * @return {Array}
     */
    toArray(arr, allowEmpty = false) {
        if (Array.isArray(arr)) {
            return arr.slice();
        }

        return (allowEmpty || !utils.isEmpty(arr)) && typeof arr !== "undefined" ? [arr] : [];
    },

    /**
     * Removes single element from array by loosely comparying values.
     *
     * @param {Array} arr
     * @param {Mixed} value
     */
    removeByValue(arr, value) {
        if (!Array.isArray(arr)) {
            console.warn("[removeByValue] not an array:", arr);
            return;
        }

        for (let i = arr.length - 1; i >= 0; i--) {
            if (arr[i] == value) {
                arr.splice(i, 1);
                break;
            }
        }
    },

    /**
     * Removes single element from an objects array by matching a property value.
     *
     * @param {Array}  objectsArr
     * @param {string} key
     * @param {Mixed}  value
     */
    removeByKey(objectsArr, key, value) {
        if (!Array.isArray(objectsArr)) {
            console.warn("[removeByKey] not an array:", objectsArr);
            return;
        }

        for (let i in objectsArr) {
            if (objectsArr[i][key] == value) {
                objectsArr.splice(i, 1);
                break;
            }
        }
    },

    /**
     * Adds `value` in `arr` only if it's not added already.
     *
     * @param {Array} arr
     * @param {Mixed} value
     */
    pushUnique(arr, value) {
        if (!Array.isArray(arr)) {
            console.warn("[pushUnique] not an array:", arr);
            return;
        }

        if (!arr.includes(value)) {
            arr.push(value);
        }
    },

    /**
     * Merges all `valuesArr` items that don't exist in `targetArr`.
     *
     * @param {Array} targetArr
     * @param {Array} valuesArr
     */
    mergeUnique(targetArr, valuesArr) {
        for (let v of valuesArr) {
            app.utils.pushUnique(targetArr, v);
        }

        return targetArr;
    },

    /**
     * Adds or replace an object array element by comparing its key value.
     *
     * @param {Array}  objectsArr
     * @param {Object} item
     * @param {string} [key]
     */
    pushOrReplaceObject(objectsArr, item, key = "id") {
        for (let i = objectsArr.length - 1; i >= 0; i--) {
            if (objectsArr[i][key] == item[key]) {
                objectsArr[i] = item;
                return;
            }
        }

        objectsArr.push(item);
    },

    /**
     * Filters and returns a new objects array with duplicated elements removed.
     *
     * @param  {Array} objectsArr
     * @param  {string} key
     * @return {Array}
     */
    filterDuplicatesByKey(objectsArr, key = "id") {
        objectsArr = Array.isArray(objectsArr) ? objectsArr : [];

        const uniqueMap = {};

        for (const item of objectsArr) {
            uniqueMap[item[key]] = item;
        }

        return Object.values(uniqueMap);
    },

    /**
     * Safely access nested object/array key with dot-notation.
     *
     * @example
     * ```javascript
     * let myObj = {a: {b: {c: 3}}}
     * this.getByPath(myObj, "a.b.c");       // returns 3
     * this.getByPath(myObj, "a.b.c.d");     // returns null
     * this.getByPath(myObj, "a.b.c.d", -1); // returns -1
     * ```
     *
     * @param  {Object|Array} data
     * @param  {string}       path
     * @param  {Mixed}        [defaultVal]
     * @param  {string}       [delimiter]
     * @return {Mixed}
     */
    getByPath(data, path, defaultVal = null, delimiter = ".") {
        let result = data || {};
        let parts = (path || "").split(delimiter);

        for (const part of parts) {
            if ((!utils.isObject(result) && !Array.isArray(result)) || typeof result[part] === "undefined") {
                return defaultVal;
            }

            result = result[part];
        }

        return result;
    },

    /**
     * Sets a new value to an object (or array) by its key path.
     *
     * @example
     * ```javascript
     * this.setByPath({}, "a.b.c", 1);             // results in {a: b: {c: 1}}
     * this.setByPath({a: {b: {c: 3}}}, "a.b", 4); // results in {a: {b: 4}}
     * ```
     *
     * @param  {Array|Object} data
     * @param  {string}       path
     * @param  {string}       delimiter
     */
    setByPath(data, path, newValue, delimiter = ".") {
        if (data === null || typeof data !== "object") {
            console.warn("setByPath: data not an object or array.");
            return;
        }

        let result = data;
        let parts = path.split(delimiter);
        let lastPart = parts.pop();

        for (const part of parts) {
            if (
                (!utils.isObject(result) && !Array.isArray(result))
                || (!utils.isObject(result[part]) && !Array.isArray(result[part]))
            ) {
                result[part] = {};
            }

            result = result[part];
        }

        result[lastPart] = newValue;
    },

    /**
     * Recursively delete element from an object (or array) by its key path.
     * Empty array or object elements from the parents chain will be also removed.
     *
     * @example
     * ```javascript
     * this.deleteByPath({a: {b: {c: 3}}}, "a.b.c");       // results in {}
     * this.deleteByPath({a: {b: {c: 3, d: 4}}}, "a.b.c"); // results in {a: {b: {d: 4}}}
     * ```
     *
     * @param  {Array|Object} data
     * @param  {string}       path
     * @param  {string}       delimiter
     */
    deleteByPath(data, path, delimiter = ".") {
        let result = data || {};
        let parts = (path || "").split(delimiter);
        let lastPart = parts.pop();

        for (const part of parts) {
            if (
                (!utils.isObject(result) && !Array.isArray(result))
                || (!utils.isObject(result[part]) && !Array.isArray(result[part]))
            ) {
                result[part] = {};
            }

            result = result[part];
        }

        if (Array.isArray(result)) {
            result.splice(lastPart, 1);
        } else if (utils.isObject(result)) {
            delete result[lastPart];
        }

        // cleanup the parents chain
        if (
            parts.length > 0
            && ((Array.isArray(result) && !result.length) || (utils.isObject(result) && !Object.keys(result).length))
            && ((Array.isArray(data) && data.length > 0) || (utils.isObject(data) && Object.keys(data).length > 0))
        ) {
            utils.deleteByPath(data, parts.join(delimiter), delimiter);
        }
    },

    /**
     * Returns a new object with the zero value of the existing defined props.
     *
     * @param  {Object} obj
     * @param  {Array}  [preservedProps]
     * @return {Object}
     */
    emptyClone(obj, preservedProps = []) {
        const clone = JSON.parse(JSON.stringify(obj));

        for (let prop in clone) {
            if (preservedProps.includes(prop)) {
                continue;
            }

            if (typeof clone[prop] == "string") {
                clone[prop] = "";
            } else if (typeof clone[prop] == "number") {
                clone[prop] = 0;
            } else if (typeof clone[prop] == "boolean") {
                clone[prop] = false;
            } else if (Array.isArray(clone[prop])) {
                clone[prop] = [];
            } else if (app.utils.isObject(clone[prop])) {
                clone[prop] = {};
            }
        }

        return clone;
    },

    /**
     * Generates pseudo-random string (suitable for ids and keys).
     *
     * @param  {number} [length] The string of the resulting random string (default 8)
     * @return {string}
     */
    randomString(length = 8, alphabet = DEFAULT_RANDOM_ALPHABET) {
        let result = "";

        for (let i = 0; i < length; i++) {
            result += alphabet.charAt(Math.floor(Math.random() * alphabet.length));
        }

        return result;
    },

    /**
     * Attempts to generates cryptographically random secret when `crypto`
     * is supported, otherwise fallback to `app.utils.randomString`.
     *
     * @param  {number} [length] The string of the resulting random string (default 30)
     * @return {string}
     */
    randomSecret(length = 30) {
        if (typeof crypto === "undefined") {
            return app.utils.randomString(length);
        }

        const arr = new Uint8Array(length);
        crypto.getRandomValues(arr);

        const alphabet = "-_0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"; // 64 to devide "cleanly" 256

        let result = "";

        for (let i = 0; i < length; i++) {
            result += alphabet.charAt(arr[i] % alphabet.length);
        }

        return result;
    },

    /**
     * Converts and normalizes string into a sentence.
     *
     * @param  {string}  str
     * @param  {boolean} [stopCheck]
     * @return {string}
     */
    sentenize(str, stopCheck = true) {
        if (typeof str !== "string") {
            return "";
        }

        str = str.trim().split("_").join(" ");
        if (str === "") {
            return str;
        }

        str = str[0].toUpperCase() + str.substring(1);

        if (stopCheck) {
            let lastChar = str[str.length - 1];
            if (lastChar !== "." && lastChar !== "?" && lastChar !== "!") {
                str += ".";
            }
        }

        return str;
    },

    /**
     * Normalizes and converts the provided string to a slug.
     *
     * @param  {string} str
     * @param  {string} [delimiter]
     * @param  {Array}  [preserved] List of special characters to keep unmodified.
     * @return {string}
     */
    slugify(str, delimiter = "-", preserved = []) {
        if (!str) {
            return "";
        }

        // special characters
        const specialCharsMap = {
            a: /а|à|á|å|â/gi,
            b: /б/gi,
            c: /ц|ç/gi,
            d: /д/gi,
            e: /е|è|é|ê|ẽ|ë/gi,
            f: /ф/gi,
            g: /г/gi,
            h: /х/gi,
            i: /й|и|ì|í|î/gi,
            j: /ж/gi,
            k: /к/gi,
            l: /л/gi,
            m: /м/gi,
            n: /н|ñ/gi,
            o: /о|ò|ó|ô|ø/gi,
            p: /п/gi,
            q: /я/gi,
            r: /р/gi,
            s: /с/gi,
            t: /т/gi,
            u: /ю|ù|ú|ů|û/gi,
            v: /в/gi,
            w: /в/gi,
            x: /ь/gi,
            y: /ъ/gi,
            z: /з/gi,
            ae: /ä|æ/gi,
            oe: /ö/gi,
            ue: /ü/gi,
            Ae: /Ä/gi,
            Ue: /Ü/gi,
            Oe: /Ö/gi,
            ss: /ß/gi,
            and: /&/gi,
        };

        // replace special characters
        for (let k in specialCharsMap) {
            str = str.replace(specialCharsMap[k], k);
        }

        return str
            .replace(new RegExp("[" + preserved.join("") + "]", "g"), " ") // replace preserved characters with spaces
            .replace(new RegExp("[[^\\w\ \\" + delimiter + "]]", "gi"), "") // replaces all non-alphanumeric with empty string
            .replace(new RegExp("\\s+", "g"), delimiter) // collapse whitespaces with the delimiter
            .toLowerCase();
    },

    /**
     * Encodes the HTML entities of the specified string.
     *
     * @param  {string} str
     * @return {string}
     */
    encodeEntities(str) {
        if (!str) {
            return "";
        }

        return str
            .replaceAll("&", "&amp;")
            .replaceAll("<", "&lt;")
            .replaceAll(">", "&gt;")
            .replaceAll("\"", "&quot;")
            .replaceAll("'", "&#039;");
    },

    /**
     * Returns the plain text version (aka. strip tags) of the provided string.
     *
     * NB! HTML entities are preserved. If you want to remove them call
     * `app.utils.encodeEntities(result)` on the plainText result.
     *
     * @param  {string}  str
     * @return {string}
     */
    plainText(str) {
        if (!str) {
            return "";
        }

        const doc = new DOMParser().parseFromString(str, "text/html");

        return (doc.body.textContent || "").trim();
    },

    /**
     * Sanitizes the provided HTML content using DOMPurify.
     *
     * @param  {string} content
     * @return {string}
     */
    sanitizeHTML(content) {
        return DOMPurify.sanitize(content, DOMPurifyConfig);
    },

    /**
     * Truncates the provided text to the specified max characters length.
     *
     * @param  {string}  str
     * @param  {Number}  [length]
     * @param  {boolean} [dots]
     * @return {string}
     */
    truncate(str, length = 150, dots = true) {
        if (str == null) {
            str = "";
        } else {
            str = "" + str;
        }

        if (str.length <= length) {
            return str;
        }

        str = str.slice(0, length);

        if (dots) {
            while (str.endsWith(".")) {
                str = str.slice(0, -1);
            }
            str += "...";
        }

        return str;
    },

    /**
     * Returns a new object/array copy with truncated large text fields.
     *
     * @param  {Object|Array} objOrArr
     * @param  {Number}       [length]
     * @param  {boolean}      [dots]
     * @return {Object|Array}
     */
    truncateObject(objOrArr, length = 150, dots = true) {
        const truncated = Array.isArray(objOrArr) ? [] : {};

        for (let key in objOrArr) {
            let value = objOrArr[key];

            if (typeof value === "string") {
                value = app.utils.truncate(value, length, dots);
            } else if (Array.isArray(value)) {
                value = app.utils.truncateObject(value, length, dots);
            } else if (app.utils.isObject(value)) {
                value = app.utils.truncateObject(value, length, dots);
            }

            truncated[key] = value;
        }

        return truncated;
    },

    /**
     * Returns a human readable file size string from size in bytes.
     *
     * @param  {Number} size
     * @return {string}
     */
    formattedFileSize(size) {
        const i = size ? Math.floor(Math.log(size) / Math.log(1024)) : 0;

        return (size / Math.pow(1024, i)).toFixed(2) * 1 + " " + ["B", "KB", "MB", "GB", "TB"][i];
    },

    /**
     * Returns a RFC3339 datetime formatted string (YYYY-MM-DD HH:mm:ss.nnnZ)
     * from the specified `datetime-local` input value (e.g. YYYY-MM-DDTHH:mm:ss).
     *
     * @param  {string|number|Date} strOrDate
     * @return {string}
     */
    toRFC3339Datetime(strOrDate) {
        if (!strOrDate) {
            return "";
        }

        let date;
        if (strOrDate instanceof Date) {
            date = strOrDate;
        } else if (typeof strOrDate == "string") {
            date = new Date(strOrDate.replace(" ", "T"));
        } else {
            date = new Date(strOrDate);
        }

        return date.toISOString().replace("T", " ");
    },

    /**
     * Returns datetime formatted string (YYYY-MM-DD HH:mm:ss.nnn) in the local timezone.
     *
     * @param  {string|number|Date} strOrDate
     * @param  {boolean} [withMilliseconds]
     * @return {string}
     */
    toLocalDatetime(strOrDate, withMilliseconds = false) {
        if (!strOrDate) {
            return "";
        }

        let date;
        if (strOrDate instanceof Date) {
            date = strOrDate;
        } else if (typeof strOrDate == "string") {
            date = new Date(strOrDate.replace(" ", "T"));
        } else {
            date = new Date(strOrDate);
        }

        const year = date.getFullYear();
        if (isNaN(year)) {
            return ""; // invalid date
        }

        const month = (date.getMonth() + 1).toString().padStart(2, "0");
        const day = date.getDate().toString().padStart(2, "0");
        const hours = date.getHours().toString().padStart(2, "0");
        const minutes = date.getMinutes().toString().padStart(2, "0");
        const seconds = date.getSeconds().toString().padStart(2, "0");

        let result = `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;

        if (withMilliseconds) {
            const milliseconds = date.getMilliseconds().toString().padStart(3, "0");
            result += `.${milliseconds}`;
        }

        return result;
    },

    /**
     * Returns `datetime-local` input value string (YYYY-MM-DDTHH:mm:ss)
     * from the specified date (e.g. YYYY-MM-DD HH:mm:ss.nnnZ).
     *
     * @param  {string|number|Date} strOrDate
     * @return {string}
     */
    toDatetimeLocalInputValue(strOrDate) {
        if (!strOrDate) {
            return "";
        }

        let date;
        if (strOrDate instanceof Date) {
            date = strOrDate;
        } else if (typeof strOrDate == "string") {
            date = new Date(strOrDate.replaceAll(" ", "T"));
        } else {
            date = new Date(strOrDate);
        }

        const year = date.getFullYear();
        if (isNaN(year)) {
            return ""; // invalid date
        }

        const month = (date.getMonth() + 1).toString().padStart(2, "0");
        const day = date.getDate().toString().padStart(2, "0");
        const hours = date.getHours().toString().padStart(2, "0");
        const minutes = date.getMinutes().toString().padStart(2, "0");
        const seconds = date.getSeconds().toString().padStart(2, "0");

        return `${year}-${month}-${day}T${hours}:${minutes}:${seconds}`;
    },

    /**
     * Returns a loose human readable time string (e.g. "2 weeks ago")
     * representing the datetime duration since now.
     *
     * @param {string|number|Date} strOrDate
     * @return {string}
     */
    sinceNow(strOrDate) {
        let date;
        if (strOrDate instanceof Date) {
            date = strOrDate;
        } else if (typeof strOrDate == "string") {
            date = new Date(strOrDate.replaceAll(" ", "T"));
        } else {
            date = new Date(strOrDate);
        }

        const second = ((Date.now() - date.getTime()) / 1000) << 0;
        const minute = (second / 60) << 0;
        const hour = (minute / 60) << 0;
        const day = (hour / 24) << 0;
        const week = (day / 7) << 0;
        const month = (day / 31) << 0;
        const year = (day / 365) << 0;

        const parts = { year, month, week, day, hour, minute };

        for (const key in parts) {
            const val = parts[key];
            if (val > 0) {
                return `${val} ${key}${val == 1 ? "" : "s"} ago`;
            }
        }

        return "just now";
    },

    /**
     * Copies the string representation of `val` to the user clipboard.
     *
     * @param  {Mixed} val
     * @return {Promise}
     */
    async copyToClipboard(val) {
        // normalizes val
        if (val === null || typeof val == "undefined") {
            val = "";
        } else if (val instanceof Date) {
            val = val.toISOString();
        } else if (typeof val == "object") {
            val = JSON.stringify(val);
        } else {
            val = "" + val;
        }

        if (!val.length || !window.navigator?.clipboard) {
            return;
        }

        return window.navigator.clipboard.writeText(val).catch((err) => {
            console.warn("Failed to copy:", err);
        });
    },

    /**
     * Forces the browser to start downloading the specified url.
     *
     * @param {string} url  The url of the file to download.
     * @param {string} name The result file name.
     */
    download(url, name) {
        let tempLink = document.createElement("a");
        tempLink.setAttribute("href", url);
        tempLink.setAttribute("download", name);
        tempLink.setAttribute("target", "_blank");
        tempLink.setAttribute("rel", "noopener noreferrer");
        tempLink.click();
        tempLink = null;
    },

    /**
     * Returns if the specified href address match the current hash route path.
     *
     * @param  {string}  href
     * @param  {boolean} [subPathPattern] Whether to use exact or sub path matching pattern (default to true).
     * @param  {string}  [customPath] Hash string to parse (if not set, fallbacks to `navigationStore.url.pathname`).
     * @return {boolean}
     */
    isActivePath(href, subPathPattern = true, customPath = "") {
        customPath = customPath || navigationStore.url.pathname;

        let pattern;
        if (subPathPattern) {
            pattern = new RegExp("^" + RegExp.escape(href) + "\\/?.*$");
        } else {
            pattern = new RegExp("^" + RegExp.escape(href) + "\\/?(?:\\?.+)?$");
        }

        return pattern.test(customPath);
    },

    /**
     * Extends searchParams in-place with the plainParams entries.
     *
     * If a plain param entry has an empty values it is removed from searchParams.
     *
     * @param {URLSearchParams} searchParams The search parameters to extend.
     * @param {Object} plainParams           The parameters to load.
     */
    extendSearchParams(searchParams, plainParams = {}) {
        for (const key in plainParams) {
            const val = plainParams[key];

            if (utils.isEmpty(val)) {
                searchParams.delete(key);
            } else {
                if (Array.isArray(val)) {
                    searchParams.delete(key);
                    for (let item of val) {
                        searchParams.append(key, item);
                    }
                } else {
                    searchParams.set(key, val);
                }
            }
        }

        return searchParams;
    },

    /**
     * Replaces the current query parameters with the provided `params`
     * without triggering router navigation.
     *
     * Empty `params` values are removed from the final qyery string.
     *
     * @param {Object} params The new parameters to replace.
     * @param {null|boolean} [updateHistory] Specifies what to do with the navigation history:
     *                                       - true: push a new history state
     *                                       - false: does nothing to window.history
     *                                       - null/undefined: replaces the current history state (default)
     * @return {string} A new absolute url with the replaced hash query params.
     */
    replaceQueryParams(params, updateHistory = null) {
        params = params || {};

        const url = new URL(window.location.href);

        app.utils.extendSearchParams(url.searchParams, params);

        const newHref = url.toString();

        if (updateHistory === false) {
            // no-op...
        } else {
            navigation.navigate(newHref, {
                state: { nonavigate: true },
                history: updateHistory === true ? "push" : "replace",
            })
        }

        return newHref;
    },

    /**
     * Replaces the current path with the new one without triggering
     * router navigation.
     *
     * Existing path query params are preserved.
     *
     * @param {string} newPath The new path to replace.
     * @param {null|boolean} [updateHistory] Specifies what to do with the navigation history:
     *                                       - true: push a new history state
     *                                       - false: does nothing to window.history
     *                                       - null/undefined: replaces the current history state (default)
     * @return {string} A new absolute url with the replaced hash query params.
     */
    replacePath(newPath, updateHistory = null) {
        let currentURL = new URL(window.location.href);

        currentURL.pathname = newPath;

        const newURL = currentURL.toString();

        if (updateHistory === false) {
            // no-op...
        } else {
            navigation.navigate(newURL, {
                state: { nonavigate: true },
                history: updateHistory === true ? "push" : "replace",
            })
        }

        return newURL;
    },

    /**
     * Returns the last path segment of the specified URL string.
     *
     * @param  {string} url
     * @return {string}
     */
    getLastPathSegment(url) {
        const queryParamsIdx = url.indexOf("?");
        return url.substring(url.lastIndexOf("/") + 1, queryParamsIdx > 0 ? queryParamsIdx : undefined);
    },

    /**
     * Prefixes the API error response data with the specified key.
     *
     * @example
     * ```javascript
     * try {
     *     // call app.pb ...
     * } catch(err) {
     *     if (!err.isAbort) {
     *         // prefix with "a/b/c/" path
     *         // if has "name" error field it will result in err.response.data["a/b/c/name": { ... }]
     *         err = app.utils.prefixErrorData(err, "a/b/c/")
     *
     *         app.checkApiError(err)
     *     }
     * }
     * ```
     *
     * @param  {Error} err
     * @param  {String} keyPrefix
     * @return {Error}
     */
    prefixErrorData(err, keyPrefix = "") {
        if (err?.response?.data && keyPrefix) {
            const dataKeys = Object.keys(err.response.data);

            for (let key of dataKeys) {
                err.response.data[keyPrefix + key] = err.response.data[key];
                delete err.response.data[key];
            }
        }

        return err;
    },

    /**
     * Creates a thumbnail from `File` with the specified `width` and `height` params.
     * Returns a `Promise` with the generated base64 url.
     *
     * @param  {File}   file
     * @param  {Number} [width]
     * @param  {Number} [height]
     * @return {Promise}
     */
    generateThumb(file, width = 100, height = 100) {
        return new Promise((resolve) => {
            let reader = new FileReader();

            reader.onload = function(e) {
                let img = new Image();

                img.onload = function() {
                    let canvas = document.createElement("canvas");
                    let ctx = canvas.getContext("2d");
                    let imgWidth = img.width;
                    let imgHeight = img.height;

                    canvas.width = width;
                    canvas.height = height;

                    ctx.drawImage(
                        img,
                        imgWidth > imgHeight ? (imgWidth - imgHeight) / 2 : 0,
                        0, // top aligned
                        imgWidth > imgHeight ? imgHeight : imgWidth,
                        imgWidth > imgHeight ? imgHeight : imgWidth,
                        0,
                        0,
                        width,
                        height,
                    );

                    return resolve(canvas.toDataURL(file.type));
                };

                img.src = e.target.result;
            };

            reader.readAsDataURL(file);
        });
    },

    /**
     * Normalizes the search filter by converting a simple search term into
     * a wildcard filter expression using the provided fallback search fields.
     *
     * If searchTerm is already an expression it is returned without changes.
     *
     * @param  {string} searchTerm
     * @param  {Array}  fallbackFields
     * @return {string}
     */
    normalizeSearchFilter(searchTerm, fallbackFields = []) {
        searchTerm = (searchTerm || "").trim();
        if (!searchTerm || !fallbackFields.length) {
            return "";
        }

        const opChars = ["=", "~", ">", "<"];

        // loosely check if it is already a filter expression
        for (const op of opChars) {
            if (searchTerm.includes(op)) {
                return searchTerm;
            }
        }

        searchTerm = isNaN(searchTerm) && searchTerm != "true" && searchTerm != "false"
            ? searchTerm.replace(/^[\"\'\`]|[\"\'\`]$/gm, "")
            : searchTerm;

        // add wildcard placeholders between words
        searchTerm = "%" + searchTerm.split(" ").map((s) => s.trim()).filter(Boolean).join("%") + "%";

        return fallbackFields.map((field) => {
            return app.pb.filter(`${field}?~{:searchTerm}`, { searchTerm });
        }).join("||");
    },

    /**
     * @todo consider defining as helper in shablon?
     *
     * Extends a reactive baseStore with the provided attrs by applying
     * similar rules as the attrs for DOM elements.
     *
     * Returns an array with the resulting watchers that you can use to unsubscribe
     * once you are done with the store.
     *
     * @param  {Proxy} baseStore
     * @param  {Object} attrs
     * @param  {Array} [exclude]
     * @return {Array}
     */
    extendStore(baseStore, attrs = {}, ...exclude) {
        const watchers = [];

        for (let key in attrs) {
            let val = attrs[key];

            if (
                typeof baseStore.__raw?.[key] == "function" ||
                typeof val != "function" ||
                (key.length > 2 && key.startsWith("on")) ||
                exclude.includes(key)
            ) {
                baseStore[key] = val;
            } else {
                watchers.push(
                    watch(val, (result) => {
                        baseStore[key] = result;
                    }),
                );
            }
        }

        return watchers;
    },

    /**
     * Very rudimentary check to evaluate if the provided HEX color is "dark",
     * aka. whether it is suitable as background for a white text.
     *
     * @see https://en.wikipedia.org/wiki/YIQ
     * @see https://24ways.org/2010/calculating-color-contrast/
     *
     * @param  {string} hexcolor The HEX color in its 6 chars expanded format (with or without the "#" prefix).
     * @return {boolean}
     */
    isDark(hexcolor) {
        hexcolor = hexcolor?.startsWith("#") ? hexcolor.substring(1) : hexcolor;

        if (hexcolor?.length != 6) {
            return false;
        }

        const r = parseInt(hexcolor.substring(0, 2), 16);
        const g = parseInt(hexcolor.substring(2, 4), 16);
        const b = parseInt(hexcolor.substring(4, 6), 16);
        const yiq = ((r * 299) + (g * 587) + (b * 114)) / 1000;

        return yiq < 128;
    },

    /**
     * Extract the user initials from the provided user object
     * (eg. converts "john.doe@example.com" to "JD").
     *
     * @param  {Object} user
     * @return {string}
     */
    getUserInitials(user) {
        let identifier = user?.name || user?.username || "";

        identifier = (identifier || "").split("@")[0].trim();

        if (identifier.length <= 2) {
            return identifier.toUpperCase();
        }

        const parts = identifier.split(/[\.\_\-\ ]/);

        if (parts.length >= 2) {
            return (parts[0][0] + parts[1][0]).toUpperCase();
        }

        return identifier[0].toUpperCase();
    },

    /**
     * Returns the name of a role `author` holds on `projectId` (or a global
     * role if they hold none there), for use as a post author badge - e.g.
     * "Project Manager" next to a discussion/comment author's name.
     *
     * Expects `author` to have been fetched with its
     * `projectRoles_via_user.role` expanded (see defaultDiscussionExpand /
     * defaultCommentExpand).
     *
     * @param  {Object} author
     * @param  {string} [projectId] defaults to the active project
     * @return {string}
     */
    authorRoleLabel(author, projectId) {
        projectId = projectId || app.store.activeProject?.id;

        const roles = author?.expand?.projectRoles_via_user || [];
        if (!roles.length) {
            return "";
        }

        const onProject = projectId ? roles.find((pr) => pr.project == projectId) : null;
        const global = roles.find((pr) => !pr.project);

        return (onProject || global)?.expand?.role?.name || "";
    },

    // the "roles" collection's permission fields, split by whether they're
    // ever evaluated on a per-project projectRoles row or a project-less
    // (global/instance-wide) one - see docs/features/project-roles-rbac.md
    // §4.1/§4.2.
    projectPermissionNames: [
        "readRepositories",
        "writeRepositories",
        "manageRepositories",
        "manageDiscussions",
        "manageMembers",
        "manageProjectSettings",
    ],
    globalPermissionNames: [
        "manageProjects",
        "assignProjectManagers",
        "grantGlobalRoles",
    ],

    /**
     * Returns whether assigning `role` as a project-less/global grant would
     * actually grant anything (i.e. at least one of its instance-wide
     * permissions is set) - unlike a per-project assignment, a global row
     * grants nothing at all from a role with none of these set (there's no
     * equivalent of "plain membership" for a project-less row).
     *
     * @param  {Object} role
     * @return {boolean}
     */
    isRoleGlobalMeaningful(role) {
        return app.utils.globalPermissionNames.some((p) => !!role?.[p]);
    },

    /**
     * Returns whether `role` is designed purely for project-less/global
     * assignment - none of its project-scoped permissions are set, but at
     * least one of its global ones is (e.g. the seeded Admin role).
     * Assigning such a role *per-project* would still grant baseline
     * membership same as any other role, but every permission that gives
     * the role its name/purpose would silently never apply there, which is
     * confusing - hide these from the per-project role picker so "I just
     * want to grant membership" naturally points at Member instead.
     *
     * @param  {Object} role
     * @return {boolean}
     */
    isRoleGlobalOnly(role) {
        const hasProjectPerm = app.utils.projectPermissionNames.some((p) => !!role?.[p]);
        return !hasProjectPerm && app.utils.isRoleGlobalMeaningful(role);
    },

    /**
     * Returns a human-readable summary of every permission `role` grants
     * (both project-scoped and global ones), for use as a tooltip next to
     * a role checkbox/label.
     *
     * @param  {Object} role
     * @return {string}
     */
    rolePermissionsSummary(role) {
        const granted = [...app.utils.projectPermissionNames, ...app.utils.globalPermissionNames]
            .filter((p) => !!role?.[p]);

        if (!granted.length) {
            return "No specific permissions (grants baseline project membership only)";
        }

        return granted.join(", ");
    },

    _rolesCatalogPromise: null,

    /**
     * Returns the full "roles" catalog, cached for the lifetime of the
     * page (the catalog is superuser-curated and rarely changes - a hard
     * refresh picks up any edits).
     *
     * @return {Promise<Array>}
     */
    loadRolesCatalog() {
        if (!app.utils._rolesCatalogPromise) {
            app.utils._rolesCatalogPromise = app.pb.collection("roles").getFullList({
                sort: "name",
                requestKey: "rolesCatalog",
            }).catch((err) => {
                app.utils._rolesCatalogPromise = null;
                throw err;
            });
        }

        return app.utils._rolesCatalogPromise;
    },

    // ---------------------------------------------------------------

    imageExtensions: [".jpg", ".jpeg", ".png", ".svg", ".gif", ".jfif", ".webp", ".avif"],
    videoExtensions: [".mp4", ".avi", ".mov", ".3gp", ".wmv", ".webm"],
    audioExtensions: [".aa", ".aac", ".m4v", ".mp3", ".ogg", ".oga", ".mogg", ".amr"],
    documentExtensions: [".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".odp", ".odt", ".ods", ".txt"],
    archiveExtensions: [".zip", ".gz", ".tar", ".rar", ".7z"],

    /**
     * Loosely check if a file has an extension from the specified list.
     *
     * @param  {Array} extensionsList
     * @param  {string} filename
     * @return {boolean}
     */
    hasExtension(extensionsList, filename) {
        if (typeof filename != "string") {
            return false;
        }

        filename = filename.toLowerCase();
        return !!extensionsList?.find((ext) => filename.endsWith(ext));
    },

    /**
     * Loosely check if a file has image extension.
     *
     * @param  {string} filename
     * @return {boolean}
     */
    hasImageExtension(filename) {
        return app.utils.hasExtension(app.utils.imageExtensions, filename);
    },

    /**
     * Loosely check if a file has video extension.
     *
     * @param  {string} filename
     * @return {boolean}
     */
    hasVideoExtension(filename) {
        return app.utils.hasExtension(app.utils.videoExtensions, filename);
    },

    /**
     * Loosely check if a file has audio extension.
     *
     * @param  {string} filename
     * @return {boolean}
     */
    hasAudioExtension(filename) {
        return app.utils.hasExtension(app.utils.audioExtensions, filename);
    },

    /**
     * Loosely check if a file has document extension.
     *
     * @param  {string} filename
     * @return {boolean}
     */
    hasDocumentExtension(filename) {
        return app.utils.hasExtension(app.utils.documentExtensions, filename);
    },

    /**
     * Loosely check if a file has an archive extension.
     *
     * @param  {string} filename
     * @return {boolean}
     */
    hasArchiveExtension(filename) {
        return app.utils.hasExtension(app.utils.archiveExtensions, filename);
    },

    /**
     * Returns the file type based on its filename.
     *
     * @param  {string} filename
     * @return {string}
     */
    getFileType(filename) {
        if (app.utils.hasImageExtension(filename)) return "image";
        if (app.utils.hasVideoExtension(filename)) return "video";
        if (app.utils.hasAudioExtension(filename)) return "audio";
        if (app.utils.hasDocumentExtension(filename)) return "document";
        if (app.utils.hasArchiveExtension(filename)) return "archive";
        return "file";
    },

    fileTypeIcons: {
        image: "ri-image-line",
        video: "ri-movie-line",
        audio: "ri-music-2-line",
        document: "ri-file-line",
        archive: "ri-file-zip-line",
        file: "ri-file-line",
    },

    predefinedAccentColors: [
        "#dadfe7",
        "#53565f",
        "#1d1f20",
        "#bea4e5",
        "#a4aee5",
        "#a4c5e5",
        "#a4d1e5",
        "#a0d9c1",
        "#b5d9a6",
        "#e5a4a4",
        "#e5a4d7",
        "#d95c26",
        "#e0f000",
        "#0b4eea",
        "#c81919",
    ],

    // Default relation expand strings
    // ---------------------------------------------------------------

    defaultUserExpand: "notificationSettings_via_user,projectRoles_via_user.role",
    defaultProjectExpand: "pinnedDiscussions.author,labels_via_project,categories_via_project,repositories_via_project,links_via_project,projectRoles_via_project.role",
    defaultReleaseExpand: "channel",
    defaultCommentExpand: "author,author.projectRoles_via_user.role,commentHistory_via_comment",
    defaultDiscussionExpand: "author,author.projectRoles_via_user.role,pinnedComment.author,discussionHistory_via_discussion",
    defaultDiscussionNotificationsExpand: "discussion.author,discussion.category.project",
    defaultCommentNotificationsExpand: "comment.author,comment.discussion.category.project",
    defaultReleaseNotificationsExpand: "release.channel.repository.project",

    // Comment and discussion utils
    // ---------------------------------------------------------------

    /**
     * Extracts the secondary part of an 2 part id string.
     * @param  {string} id
     * @param  {string} [delimiter]
     * @return {string}
     */
    partialId(id, delimiter = "-") {
        return id?.substring(id?.lastIndexOf(delimiter) + 1) || id || "";
    },

    /**
     * Generic `sort`` callback that sorts strings first.
     *
     * @param  {string} a
     * @param  {string} b
     * @return {number}
     */
    sortStringsFirst(a, b) {
        const aIsString = typeof a == "string";
        const bIsString = typeof b == "string";

        if (aIsString && !bIsString) {
            return -1;
        }

        if (!aIsString && bIsString) {
            return 1;
        }

        return 0;
    },

    /**
     * @param  {Array} comments
     * @return {Array}
     */
    groupAndSortComments(comments) {
        return app.utils.sortComments(app.utils.groupComments(comments));
    },

    /**
     * Groups the flat comments array so that replies are combined under
     * their specific parent.
     *
     * @param  {Array}
     * @return {Array} The new grouped comments.
     */
    groupComments(comments) {
        const indexed = {};
        const primary = [];

        for (let comment of comments) {
            comment._replies = indexed[comment.id]?._replies || [];
            indexed[comment.id] = comment;

            if (comment.replyTo) {
                indexed[comment.replyTo] = indexed[comment.replyTo] || {};
                indexed[comment.replyTo]._replies = indexed[comment.replyTo]._replies || [];
                indexed[comment.replyTo]._replies.push(indexed[comment.id]);
            } else {
                primary.push(comment);
            }
        }

        return primary;
    },

    /**
     * Sorts the provided comments and their replies by their created date.
     *
     * @param  {Array} comments
     * @return {Array}
     */
    sortComments(comments) {
        comments.sort((a, b) => {
            if (a.created < b.created) {
                return -1;
            }
            if (a.created > b.created) {
                return 1;
            }
            return 0;
        });

        // sort replies
        for (const comment of comments) {
            if (comment._replies?.length) {
                app.utils.sortComments(comment._replies);
            }
        }

        return comments;
    },

    /**
     * Returns a single comment by its id from a flat or grouped comments list.
     *
     * @param  {Array}  comments
     * @param  {string} id
     * @return {Object|null}
     */
    findCommentById(comments, id) {
        for (const comment of comments) {
            if (comment.id == id) {
                return comment;
            }

            if (comment._replies?.length) {
                const reply = app.utils.findCommentById(comment._replies, id);
                if (reply) {
                    return reply;
                }
            }
        }

        return null;
    },

    /**
     * Deletes a single comment by its id from a flat or grouped comments list.
     *
     * Note that the comments list is modified in place.
     *
     * @param  {Array}  comments
     * @param  {string} id
     * @return {boolean}
     */
    deleteCommentById(comments, id) {
        for (let i = comments.length - 1; i >= 0; i--) {
            if (comments[i].id == id) {
                comments.splice(i, 1);
                return true;
            }

            if (
                comments[i]._replies?.length
                && app.utils.deleteCommentById(comments[i]._replies, id)
            ) {
                return true;
            }
        }

        return false;
    },

    /**
     * Inserts a new comment into a flat or replies grouped list.
     *
     * @param {Array}  comments
     * @param {Object} newComment
     */
    insertComment(comments, newComment) {
        const parent = newComment.replyTo && app.utils.findCommentById(comments, newComment.replyTo);
        if (parent) {
            parent._replies = parent._replies || [];
            parent._replies.push(newComment);
            app.utils.sortComments(parent._replies);
            return;
        }

        comments.push(newComment);
        app.utils.sortComments(comments);
    },

    /**
     * This is similar to `app.utils.insertComment` but will replace
     * existing matching comment with newComment, otherwise inserts as new one.
     *
     * @param {Array}  comments
     * @param {Object} newComment
     */
    replaceOrInsertComment(comments, newComment) {
        const existing = app.utils.findCommentById(comments, newComment.id);
        if (existing) {
            Object.assign(existing, newComment);
        } else {
            app.utils.insertComment(comments, newComment);
        }
    },

    // Git helpers
    // ---------------------------------------------------------------

    /**
     * Checks if the provided reference is a tag.
     *
     * @param  {string} refName
     * @return {boolean}
     */
    isTagRef(refName) {
        return !!refName?.startsWith("refs/tags/");
    },

    /**
     * Checks if the provided reference is a branch.
     *
     * @param  {string} refName
     * @return {boolean}
     */
    isBranchRef(refName) {
        return !!refName?.startsWith("refs/heads/");
    },

    /**
     * Returns the short branch or tag reference name
     * @param  {string} refName
     * @return {string}
     */
    shortRefName(refName) {
        const parts = refName.split("/")
        return parts.slice(2).join("/") || refName
    },

    /**
     * Returns the icon class for the specific ref type.
     *
     * @param  {string} refName
     * @return {string}
     */
    refIcon(refName) {
        if (app.utils.isTagRef(refName)) {
            return "ri-price-tag-3-line";
        }

        if (app.utils.isBranchRef(refName)) {
            return "ri-git-branch-line";
        }

        return "ri-git-commit-line";
    },

    /**
     * Returns the truncated version of the commit first message line.
     *
     * @param  {Object} commit
     * @return {string}
     */
    commitShortMessage(commit) {
        let shortMessage = app.utils.truncate(commit.message, 100).trim()

        const newLineIdx = shortMessage.indexOf("\n")
        if (newLineIdx >= 0) {
            shortMessage = commit.message.substring(0, newLineIdx)
        }

        return shortMessage
    },

    /**
     * Returns the short version of the commit hash.
     *
     * @param  {Object} commit
     * @return {string}
     */
    commitShortHash(commit) {
        return app.utils.truncate(commit.hash, 10, false)
    },
};

window.app = window.app || {};
window.app.utils = utils;
