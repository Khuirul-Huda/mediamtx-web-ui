import { test } from 'node:test';
import assert from 'node:assert/strict';
import { getEventListeners } from 'node:events';
import { setTimeout as sleep } from 'node:timers/promises';
import { listRecordings } from '../../js/core/mediamtxApi.js';
import { ApiError, ErrorKind } from '../../js/core/apiError.js';
import { fakeFetch, json, text, never, networkFailure } from './support/fakeFetch.js';

const CHANNEL = { host: 'http://nvr.local:9996', path: 'cam1', useMp4: false };
const RANGE = { start: new Date('2026-06-15T00:00:00Z'), end: new Date('2026-06-15T23:59:59.999Z') };
const CLIPS = [
    { start: '2026-06-15T08:15:30.250000Z', duration: 90, url: 'http://nvr.local:9996/get?x=1' },
    { start: '2026-06-15T14:05:00.000001Z', duration: 120.5, url: 'http://nvr.local:9996/get?x=2' },
];

const list = (fetchImpl, options = {}) => listRecordings(CHANNEL, RANGE, { fetchImpl, ...options });

const PROMPTLY_MS = 1_000;

/** Fails unless `promise` settles quickly: a request that was abandoned must stop at once, not at its timeout. */
async function promptly(promise) {
    const stopWaiting = new AbortController();
    const deadline = sleep(PROMPTLY_MS, undefined, { signal: stopWaiting.signal }).then(() => {
        throw new Error(`still pending after ${PROMPTLY_MS} ms`);
    });
    try {
        return await Promise.race([promise, deadline]);
    } finally {
        stopWaiting.abort();
    }
}

async function failureOf(promise) {
    try {
        await promise;
    } catch (error) {
        return error;
    }
    assert.fail('expected the request to fail');
}

function assertApiError(error, expected) {
    assert.ok(error instanceof ApiError, `expected an ApiError, got ${error}`);
    assert.deepEqual({ kind: error.kind, status: error.status, detail: error.detail }, expected);
}

test('listRecordings returns the clips the server lists, as they came', async () => {
    const fetchImpl = fakeFetch(() => json(CLIPS));

    assert.deepEqual(await list(fetchImpl), CLIPS);
});

test('listRecordings asks the server for the channel path and the range', async () => {
    const fetchImpl = fakeFetch(() => json(CLIPS));

    await list(fetchImpl);

    const url = new URL(fetchImpl.calls[0].url);
    assert.equal(url.origin + url.pathname, 'http://nvr.local:9996/list');
    assert.equal(url.searchParams.get('path'), 'cam1');
    assert.equal(url.searchParams.get('start'), '2026-06-15T00:00:00.000Z');
    assert.equal(url.searchParams.get('end'), '2026-06-15T23:59:59.999Z');
});

test('listRecordings treats a 404 as an empty day, which is how MediaMTX says nothing was recorded', async () => {
    const fetchImpl = fakeFetch(() => json({ status: 'error', error: 'no recording segments found' }, { status: 404 }));

    assert.deepEqual(await list(fetchImpl), []);
});

test('listRecordings treats a null answer as an empty list', async () => {
    assert.deepEqual(await list(fakeFetch(() => json(null))), []);
});

test('listRecordings reports an answer that is not a list as an invalid response', async () => {
    const error = await failureOf(list(fakeFetch(() => json({ hello: 'world' }))));

    assertApiError(error, { kind: ErrorKind.INVALID_RESPONSE, status: null, detail: '' });
});

test('listRecordings reports an answer that is not JSON as an invalid response', async () => {
    const error = await failureOf(list(fakeFetch(() => text('<html>welcome</html>'))));

    assertApiError(error, { kind: ErrorKind.INVALID_RESPONSE, status: null, detail: '' });
});

test('listRecordings reports an HTTP error with its status and the reason the server gave', async () => {
    const answer = json({ status: 'error', error: "path 'cam1' is not configured" }, { status: 400 });

    const error = await failureOf(list(fakeFetch(() => answer)));

    assertApiError(error, { kind: ErrorKind.HTTP, status: 400, detail: "path 'cam1' is not configured" });
});

test('listRecordings reports an HTTP error without a reason when the body is not the usual JSON', async () => {
    const error = await failureOf(list(fakeFetch(() => text('<h1>Bad gateway</h1>', { status: 502 }))));

    assertApiError(error, { kind: ErrorKind.HTTP, status: 502, detail: '' });
});

test('listRecordings reports an HTTP error without a reason when the JSON has no error text', async () => {
    const error = await failureOf(list(fakeFetch(() => json({ error: { code: 7 } }, { status: 500 }))));

    assertApiError(error, { kind: ErrorKind.HTTP, status: 500, detail: '' });
});

test('listRecordings reports a network failure, which is also what a CORS block looks like', async () => {
    const error = await failureOf(list(fakeFetch(networkFailure)));

    assertApiError(error, { kind: ErrorKind.NETWORK, status: null, detail: '' });
});

test('listRecordings gives up on a server that never answers, and says so', async () => {
    const error = await failureOf(list(fakeFetch(never), { timeoutMs: 20 }));

    assertApiError(error, { kind: ErrorKind.TIMEOUT, status: null, detail: '' });
});

test('listRecordings does not mistake an aborted request for a server problem', async () => {
    const caller = new AbortController();
    const pending = failureOf(list(fakeFetch(never), { signal: caller.signal }));

    caller.abort();

    const error = await promptly(pending);
    assert.ok(!(error instanceof ApiError), 'a request the caller abandoned is not an ApiError');
    assert.equal(error.name, 'AbortError');
});

test('listRecordings passes on a signal that aborts the request when the caller aborts', async () => {
    const caller = new AbortController();
    const fetchImpl = fakeFetch(never);
    const pending = failureOf(list(fetchImpl, { signal: caller.signal }));

    caller.abort();
    await promptly(pending);

    assert.equal(fetchImpl.calls[0].signal.aborted, true);
});

test('listRecordings does not ask the server at all when the caller has already given up', async () => {
    const caller = new AbortController();
    caller.abort();
    const fetchImpl = fakeFetch(() => json(CLIPS));

    const error = await failureOf(list(fetchImpl, { signal: caller.signal }));

    assert.equal(error.name, 'AbortError');
    assert.equal(fetchImpl.calls[0].signal.aborted, true);
});

test('listRecordings leaves no timer running once the server has answered', async () => {
    const timersBefore = process.getActiveResourcesInfo().filter((kind) => kind === 'Timeout').length;

    await list(fakeFetch(() => json(CLIPS)), { timeoutMs: 60_000 });

    const timersAfter = process.getActiveResourcesInfo().filter((kind) => kind === 'Timeout').length;
    assert.equal(timersAfter, timersBefore);
});

test('listRecordings leaves no timer running after a failure either', async () => {
    const timersBefore = process.getActiveResourcesInfo().filter((kind) => kind === 'Timeout').length;

    await failureOf(list(fakeFetch(networkFailure), { timeoutMs: 60_000 }));

    const timersAfter = process.getActiveResourcesInfo().filter((kind) => kind === 'Timeout').length;
    assert.equal(timersAfter, timersBefore);
});

test('listRecordings does not hide a programming error as a server problem', async () => {
    const fetchImpl = fakeFetch(() => {
        throw new RangeError('a bug, not a network error');
    });

    const error = await failureOf(list(fetchImpl));

    assert.ok(error instanceof RangeError);
});

test('listRecordings stops listening to the caller\'s signal once it is done, so a long-lived signal does not pile up listeners', async () => {
    const caller = new AbortController();

    await list(fakeFetch(() => json(CLIPS)), { signal: caller.signal });
    await failureOf(list(fakeFetch(networkFailure), { signal: caller.signal }));

    assert.equal(getEventListeners(caller.signal, 'abort').length, 0);
});

test('listRecordings does not turn a failure that follows the caller giving up into a network error', async () => {
    // Some browsers report a body that was cut off by an abort as a TypeError instead of an AbortError.
    const caller = new AbortController();
    const fetchImpl = (url, { signal }) =>
        new Promise((_, reject) => signal.addEventListener('abort', () => reject(new TypeError('network error')), { once: true }));
    const pending = failureOf(list(fetchImpl, { signal: caller.signal }));

    caller.abort();

    const error = await promptly(pending);
    assert.ok(!(error instanceof ApiError), 'the caller abandoned the request, so the server is not to blame');
});
