import { test } from 'node:test';
import assert from 'node:assert/strict';
import { probeLatency } from '../../js/core/mediamtxApi.js';
import { ApiError, ErrorKind } from '../../js/core/apiError.js';
import { fakeFetch, json, text, never, networkFailure } from './support/fakeFetch.js';

const CHANNEL = { host: 'http://nvr.local:9996', path: 'cam1', useMp4: false };

/** A clock that reads the given instants one after the other. */
const clockReading = (...instants) => () => instants.shift();

const probe = (fetchImpl, options = {}) => probeLatency(CHANNEL, { fetchImpl, now: clockReading(0, 0), ...options });

async function failureOf(promise) {
    try {
        await promise;
    } catch (error) {
        return error;
    }
    assert.fail('expected the probe to fail');
}

test('probeLatency reports how long the server took, in whole milliseconds', async () => {
    const fetchImpl = fakeFetch(() => json([]));

    assert.equal(await probe(fetchImpl, { now: clockReading(100, 142.6) }), 43);
});

test('probeLatency reports zero for an answer that took no time, not nothing', async () => {
    assert.equal(await probe(fakeFetch(() => json([]))), 0);
});

test('probeLatency asks about the channel path with an empty range, which costs the server nothing', async () => {
    const fetchImpl = fakeFetch(() => json([]));

    await probe(fetchImpl);

    const url = new URL(fetchImpl.calls[0].url);
    assert.equal(url.origin + url.pathname, 'http://nvr.local:9996/list');
    assert.equal(url.searchParams.get('path'), 'cam1');
    assert.equal(url.searchParams.get('start'), url.searchParams.get('end'));
    assert.ok(url.searchParams.get('start'), 'the range has an instant');
});

test('probeLatency counts a 404 as an answer, since the server is there', async () => {
    assert.equal(typeof (await probe(fakeFetch(() => json({}, { status: 404 })))), 'number');
});

test('probeLatency counts an error status as an answer too, since the server is there', async () => {
    assert.equal(typeof (await probe(fakeFetch(() => text('boom', { status: 500 })))), 'number');
});

test('probeLatency rejects with a network error when the server cannot be reached', async () => {
    const error = await failureOf(probe(fakeFetch(networkFailure)));

    assert.ok(error instanceof ApiError);
    assert.equal(error.kind, ErrorKind.NETWORK);
});

test('probeLatency rejects with a timeout when the server stays silent', async () => {
    const error = await failureOf(probe(fakeFetch(never), { timeoutMs: 20 }));

    assert.ok(error instanceof ApiError);
    assert.equal(error.kind, ErrorKind.TIMEOUT);
});

test('probeLatency does not mistake a probe the caller abandoned for an unreachable server', async () => {
    const caller = new AbortController();
    const pending = failureOf(probe(fakeFetch(never), { signal: caller.signal }));

    caller.abort();

    const error = await pending;
    assert.ok(!(error instanceof ApiError));
    assert.equal(error.name, 'AbortError');
});

test('probeLatency leaves no timer running once the server has answered', async () => {
    const timers = () => process.getActiveResourcesInfo().filter((kind) => kind === 'Timeout').length;
    const before = timers();

    await probe(fakeFetch(() => json([])), { timeoutMs: 60_000 });

    assert.equal(timers(), before);
});

test('probeLatency waits at most five seconds by default, so a dead host does not hold a badge for long', { timeout: 2_000 }, async (t) => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const pending = failureOf(probeLatency(CHANNEL, { fetchImpl: fakeFetch(never) }));

    t.mock.timers.tick(5_000);

    const error = await pending;
    assert.equal(error.kind, ErrorKind.TIMEOUT);
});
