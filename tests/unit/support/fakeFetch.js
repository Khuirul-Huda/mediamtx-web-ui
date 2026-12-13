// A stand-in for fetch that answers from a script and, like the real one, rejects when it is aborted.

const ABORT_MESSAGE = 'The operation was aborted.';

export const json = (body, { status = 200 } = {}) =>
    new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

export const text = (body, { status = 200 } = {}) => new Response(body, { status });

/** An answer that never comes, like a host that silently drops packets. */
export const never = () => new Promise(() => {});

/** What fetch does when the network fails or CORS blocks the page: reject with a TypeError. */
export const networkFailure = () => Promise.reject(new TypeError('Failed to fetch'));

/**
 * `respond(url)` returns what the server answers: a Response, or a promise of one.
 * The returned function records its calls in `.calls` as { url, signal }.
 */
export function fakeFetch(respond) {
    const calls = [];

    async function fetchImpl(url, { signal } = {}) {
        calls.push({ url, signal });
        if (signal?.aborted) throw abortError();
        return Promise.race([respond(url), rejectWhenAborted(signal)]);
    }

    fetchImpl.calls = calls;
    return fetchImpl;
}

function rejectWhenAborted(signal) {
    return new Promise((_, reject) => {
        signal?.addEventListener('abort', () => reject(abortError()), { once: true });
    });
}

const abortError = () => new DOMException(ABORT_MESSAGE, 'AbortError');
