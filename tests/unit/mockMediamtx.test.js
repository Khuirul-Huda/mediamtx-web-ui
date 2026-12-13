// Contract tests for the mock MediaMTX playback server.
// The expectations below were measured against a real MediaMTX v1.22.1 instance, so the mock
// (and therefore every E2E test built on it) cannot silently drift from the real server.
import { test, before, after, beforeEach } from 'node:test';
import assert from 'node:assert/strict';
import { createMockMediamtx } from '../../dev/mockMediamtx.js';

const mock = createMockMediamtx();
let base;

const MORNING = { start: '2026-06-15T03:00:00.123456Z', duration: 60.5 };
const EVENING = { start: '2026-06-15T15:00:00.000001Z', duration: 120 };

before(async () => {
    ({ url: base } = await mock.start());
});
after(() => mock.close());
beforeEach(() => {
    mock.reset();
    mock.setRecordings('cam1', [MORNING, EVENING]);
    mock.setRecordings('empty', []);
});

const get = (route, init) => fetch(`${base}${route}`, init);
const errorBody = async (response) => (await response.json()).error;

test('exposes the URL it listens on, so specs can point a channel at it', () => {
    assert.match(mock.url, /^http:\/\/127\.0\.0\.1:\d+$/);
    assert.equal(mock.url, base);
});

test('/list returns start, a numeric duration and a url, keeping microsecond timestamps verbatim', async () => {
    const response = await get('/list?path=cam1');
    assert.equal(response.status, 200);
    assert.match(response.headers.get('content-type'), /application\/json/);
    const items = await response.json();
    assert.equal(items.length, 2);
    assert.equal(items[0].start, MORNING.start);
    assert.equal(items[0].duration, 60.5);
    assert.equal(typeof items[0].duration, 'number');
    assert.match(items[0].url, /\/get\?duration=60\.5&path=cam1&start=2026-06-15T03%3A00%3A00\.123456Z$/);
});

test('/list only returns recordings that overlap the requested range', async () => {
    const response = await get('/list?path=cam1&start=2026-06-15T10:00:00Z&end=2026-06-15T23:00:00Z');
    assert.deepEqual((await response.json()).map((item) => item.start), [EVENING.start]);
});

test('/list answers 404 "no recording segments found" for a configured path with nothing in range', async () => {
    const response = await get('/list?path=cam1&start=2026-01-01T00:00:00Z&end=2026-01-02T00:00:00Z');
    assert.equal(response.status, 404);
    assert.equal(await errorBody(response), 'no recording segments found');
});

test('/list answers 400 for an unknown path, naming it', async () => {
    const response = await get('/list?path=nope');
    assert.equal(response.status, 400);
    assert.equal(await errorBody(response), "path 'nope' is not configured");
});

test('/list answers 400 for an unparsable date', async () => {
    const response = await get('/list?path=cam1&start=garbage');
    assert.equal(response.status, 400);
    assert.match(await errorBody(response), /^invalid start:/);
});

test('/get streams video/mp4 that is chunked, not seekable and ignores Range', async () => {
    const response = await get(`/get?path=cam1&start=${encodeURIComponent(MORNING.start)}&duration=60.5`, { headers: { Range: 'bytes=10-20' } });
    assert.equal(response.status, 200);
    assert.equal(response.headers.get('content-type'), 'video/mp4');
    assert.equal(response.headers.get('accept-ranges'), 'none');
    assert.equal(response.headers.get('content-length'), null);
    assert.equal(response.headers.get('transfer-encoding'), 'chunked');
});

test('/get answers 404 when start is even 1 microsecond before the recording', async () => {
    // Real MediaMTX does this; a client that rounds timestamps to milliseconds breaks playback.
    const truncated = '2026-06-15T03:00:00.123Z';
    const response = await get(`/get?path=cam1&start=${encodeURIComponent(truncated)}&duration=60.5`);
    assert.equal(response.status, 404);
    assert.equal(await errorBody(response), 'no recording segments found');
});

test('/get accepts a start inside the recording', async () => {
    const response = await get(`/get?path=cam1&start=${encodeURIComponent('2026-06-15T03:00:30Z')}&duration=10`);
    assert.equal(response.status, 200);
});

test('echoes the request Origin for CORS and answers preflights', async () => {
    const response = await get('/list?path=cam1', { headers: { Origin: 'http://example.test' } });
    assert.equal(response.headers.get('access-control-allow-origin'), 'http://example.test');
    assert.equal(response.headers.get('vary'), 'Origin');

    const preflight = await get('/list?path=cam1', { method: 'OPTIONS', headers: { Origin: 'http://example.test' } });
    assert.equal(preflight.status, 204);
});

test('failWith makes every request for a path answer with that status', async () => {
    mock.failWith('cam1', { status: 401 });
    const response = await get('/list?path=cam1');
    assert.equal(response.status, 401);
    assert.equal(response.headers.get('www-authenticate'), 'Basic realm="mediamtx"');
});

test('hang makes a path never answer', async () => {
    mock.hang('cam1');
    await assert.rejects(get('/list?path=cam1', { signal: AbortSignal.timeout(150) }), { name: 'TimeoutError' });
});

test('delay postpones the answer by the returned number of milliseconds', async () => {
    mock.delay(() => 120);
    const startedAt = performance.now();
    await get('/list?path=cam1');
    assert.ok(performance.now() - startedAt >= 110);
});

test('records requests, flags latency probes (empty range) and forgets them on reset', async () => {
    await get('/list?path=cam1&start=2026-06-15T00:00:00Z&end=2026-06-16T00:00:00Z');
    await get('/list?path=cam1&start=2026-06-15T10:00:00Z&end=2026-06-15T10:00:00Z');
    assert.deepEqual(mock.requests.map((r) => [r.endpoint, r.path, r.kind]), [
        ['/list', 'cam1', 'query'],
        ['/list', 'cam1', 'probe'],
    ]);
    assert.equal(mock.listQueries().length, 1);

    mock.reset();
    assert.equal(mock.requests.length, 0);
    assert.equal((await get('/list?path=cam1')).status, 400, 'reset also forgets configured paths');
});
