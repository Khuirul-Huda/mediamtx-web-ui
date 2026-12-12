// What can go wrong when asking a MediaMTX server for something, told apart by what the user can do about it.

export const ErrorKind = Object.freeze({
    /** fetch rejected: the server is down or unreachable, or CORS blocked the page (the browser does not say which). */
    NETWORK: 'network',
    /** Nothing came back within the time allowed. */
    TIMEOUT: 'timeout',
    /** The server answered with an error status. */
    HTTP: 'http',
    /** The server answered, but not with what a MediaMTX playback server sends. */
    INVALID_RESPONSE: 'invalid-response',
});

export class ApiError extends Error {
    /**
     * @param {string} kind one of ErrorKind
     * @param {{ status?: number | null, detail?: string }} [details]
     *   `status` of an HTTP error; `detail` is the reason the server gave, when it gave one.
     */
    constructor(kind, { status = null, detail = '' } = {}) {
        super([kind, status, detail].filter(Boolean).join(' '));
        this.name = 'ApiError';
        this.kind = kind;
        this.status = status;
        this.detail = detail;
    }
}
