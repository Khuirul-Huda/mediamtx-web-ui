// Asks a MediaMTX playback server for its recordings and tells the user-relevant failures apart.
import { ApiError, ErrorKind } from './apiError.js';
import { buildListUrl } from './mediamtxUrls.js';

const HTTP_NOT_FOUND = 404;
const LIST_TIMEOUT_MS = 30_000;
const PROBE_TIMEOUT_MS = 5_000;

/**
 * The clips a channel recorded between `range.start` and `range.end`, as the server lists them.
 * Resolves to [] when nothing was recorded: MediaMTX answers 404 then.
 * Rejects with an ApiError; or with the AbortError of `signal` when the caller gives up.
 */
export async function listRecordings(channel, range, { signal, fetchImpl = fetch, timeoutMs = LIST_TIMEOUT_MS } = {}) {
    const url = buildListUrl(channel, range);

    return withinTimeout({ signal, timeoutMs }, async (guardedSignal) => {
        const response = await fetchImpl(url, { signal: guardedSignal });
        if (response.status === HTTP_NOT_FOUND) return [];
        if (!response.ok) throw await httpError(response);
        return readClipList(response);
    });
}

/**
 * How long the server takes to answer, in whole milliseconds. Any answer counts, an error status
 * included, because it proves the server is there; the question asked is an empty range, which is cheap.
 * Rejects with an ApiError (network or timeout) when there is no answer.
 */
export async function probeLatency(channel, { signal, fetchImpl = fetch, timeoutMs = PROBE_TIMEOUT_MS, now = () => performance.now() } = {}) {
    const instant = new Date();
    const url = buildListUrl(channel, { start: instant, end: instant });

    const startedAt = now();
    await withinTimeout({ signal, timeoutMs }, (guardedSignal) => fetchImpl(url, { signal: guardedSignal }));
    return Math.round(now() - startedAt);
}

async function readClipList(response) {
    const body = await response.json();
    if (body === null) return [];
    if (!Array.isArray(body)) throw new ApiError(ErrorKind.INVALID_RESPONSE);
    return body;
}

async function httpError(response) {
    return new ApiError(ErrorKind.HTTP, { status: response.status, detail: await readReason(response) });
}

/** MediaMTX explains its errors as { "status": "error", "error": "<reason>" }. */
async function readReason(response) {
    try {
        const body = await response.json();
        return typeof body?.error === 'string' ? body.error : '';
    } catch (error) {
        if (error instanceof SyntaxError) return '';
        throw error;
    }
}

/**
 * Runs `work(signal)` and turns what it throws into an ApiError. The signal aborts when the caller's
 * does or when `timeoutMs` has passed. A plain setTimeout, not AbortSignal.timeout, so tests can drive it
 * with a fake clock.
 */
async function withinTimeout({ signal: callerSignal, timeoutMs }, work) {
    const controller = new AbortController();
    let timedOut = false;
    const timer = setTimeout(() => {
        timedOut = true;
        controller.abort();
    }, timeoutMs);
    const followCaller = () => controller.abort();
    callerSignal?.addEventListener('abort', followCaller, { once: true });
    if (callerSignal?.aborted) controller.abort();

    try {
        return await work(controller.signal);
    } catch (error) {
        throw classify(error, { callerGaveUp: Boolean(callerSignal?.aborted), timedOut });
    } finally {
        clearTimeout(timer);
        callerSignal?.removeEventListener('abort', followCaller);
    }
}

/** Only failures that come from the server or the network become ApiErrors; anything else is a bug and surfaces as it is. */
function classify(error, { callerGaveUp, timedOut }) {
    if (error instanceof ApiError || callerGaveUp) return error;
    if (timedOut) return new ApiError(ErrorKind.TIMEOUT);
    if (error instanceof TypeError) return new ApiError(ErrorKind.NETWORK);
    if (error instanceof SyntaxError) return new ApiError(ErrorKind.INVALID_RESPONSE);
    return error;
}
