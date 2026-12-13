// What a user may enter for a channel. Pure functions: no DOM, no storage.
//
// Every validator answers with { error } (a sentence for the user) or with the
// cleaned-up input, so callers show the message and never re-implement a rule.

const SCHEME_PREFIX = /^[a-z][a-z0-9+.-]*:\/\//i;
const DEFAULT_SCHEME = 'http://';
const ALLOWED_PROTOCOLS = ['http:', 'https:'];
const TRAILING_SLASHES = /\/+$/;
const WHITESPACE = /\s/;

const MESSAGES = {
    nameRequired: 'Enter a name for the channel.',
    pathRequired: 'Enter the stream path that is configured in MediaMTX.',
    nameTaken: 'A channel with this name already exists.',
    hostRequired: 'Enter the host of the MediaMTX server, for example http://192.168.1.5:9996.',
    hostInvalid: 'The host is not a valid address. Use a form like http://192.168.1.5:9996.',
    hostScheme: 'The host must be an http:// or https:// address.',
    hostCredentials: 'Remove the user name and password from the host: the browser refuses requests that carry them.',
};

function parseUrl(text) {
    try {
        return new URL(text);
    } catch (error) {
        if (error instanceof TypeError) return null;
        throw error;
    }
}

function withScheme(text) {
    return SCHEME_PREFIX.test(text) ? text : DEFAULT_SCHEME + text;
}

// No address contains whitespace, and parsers disagree on what to do with it: Node refuses a space
// in a host, Chromium encodes it as %20 into a host that can never answer, and both drop a tab or a
// line break without a word. Refusing it here makes every browser answer the same.
function parseAddress(text) {
    if (WHITESPACE.test(text)) return null;
    return parseUrl(withScheme(text));
}

function nameKey(name) {
    return name.trim().toLowerCase();
}

export function normalizeHost(input) {
    const text = input.trim();
    if (!text) return { error: MESSAGES.hostRequired };

    const url = parseAddress(text);
    if (!url) return { error: MESSAGES.hostInvalid };
    if (!ALLOWED_PROTOCOLS.includes(url.protocol)) return { error: MESSAGES.hostScheme };
    if (url.username || url.password) return { error: MESSAGES.hostCredentials };

    // Rebuilt from origin + path so a query string or fragment cannot leak into the URLs built from it.
    return { host: url.origin + url.pathname.replace(TRAILING_SLASHES, '') };
}

// The host name alone, for display. Saved data can be older than the rules above, so this never throws.
export function hostLabel(host) {
    const url = parseAddress(host);
    return url ? url.hostname : host;
}

export function validateConnectionInput({ host, path }) {
    const cleanPath = path.trim();
    if (!cleanPath) return { error: MESSAGES.pathRequired };

    const normalized = normalizeHost(host);
    if (normalized.error) return { error: normalized.error };

    return { values: { host: normalized.host, path: cleanPath } };
}

// otherChannels excludes the channel being edited, so keeping its own name is not a clash.
export function validateChannelInput({ name, host, path }, otherChannels) {
    const cleanName = name.trim();
    if (!cleanName) return { error: MESSAGES.nameRequired };

    const connection = validateConnectionInput({ host, path });
    if (connection.error) return connection;

    if (otherChannels.some((channel) => nameKey(channel.name) === nameKey(cleanName))) {
        return { error: MESSAGES.nameTaken };
    }

    return { values: { name: cleanName, ...connection.values } };
}
