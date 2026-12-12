// A stand-in for MediaMTX's playback server (GET /list and GET /get), used by the end-to-end
// tests and by `npm run mock` to develop the UI without a camera.
//
// Its answers mirror what a real MediaMTX v1.22 returns (pinned by tests/unit/mockMediamtx.test.js):
//   /list  200 [{ start, duration, url }] | 404 "no recording segments found" | 400 unknown path / bad date
//   /get   200 video/mp4, chunked, Accept-Ranges: none | 404 unless a recording contains `start`
import http from 'node:http';
import { pathToFileURL } from 'node:url';
import { setTimeout as sleep } from 'node:timers/promises';
import { listen, shutdown } from './serverLifecycle.js';

const RFC3339 = /^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})$/;
const GO_TIME_LAYOUT = '2006-01-02T15:04:05Z07:00';

/** Parses an RFC 3339 timestamp into integer microseconds since the epoch, or null when invalid. */
export function toMicros(text) {
    const match = RFC3339.exec(text ?? '');
    if (!match) return null;
    const [, wholeSeconds, fraction = '', zone] = match;
    const millis = Date.parse(`${wholeSeconds}${zone}`);
    if (Number.isNaN(millis)) return null;
    return BigInt(millis) * 1000n + BigInt(fraction.padEnd(6, '0').slice(0, 6));
}

function toRecording({ start, duration }) {
    const from = toMicros(start);
    if (from === null || !Number.isFinite(duration) || duration < 0) {
        throw new TypeError(`Invalid recording: ${JSON.stringify({ start, duration })}`);
    }
    return { start, duration, from, to: from + BigInt(Math.round(duration * 1e6)) };
}

export function createMockMediamtx({ host = '127.0.0.1', port = 0 } = {}) {
    const recordings = new Map(); // path name -> recordings, oldest first
    const failures = new Map(); // path name -> forced error response
    const hanging = new Set(); // path names that never answer
    const requests = []; // everything the server was asked, for assertions
    let latency = () => 0;

    const server = http.createServer((request, response) => {
        handle(request, response).catch(() => {
            if (!response.headersSent) jsonError(response, 500, 'internal error');
        });
    });

    async function handle(request, response) {
        const url = new URL(request.url, 'http://mock');
        allowCors(request, response);
        if (request.method === 'OPTIONS') return preflight(request, response);

        const endpoint = url.pathname;
        if (endpoint !== '/list' && endpoint !== '/get') return jsonError(response, 404, 'not found');

        const query = Object.fromEntries(url.searchParams);
        const entry = logRequest(endpoint, query);
        if (hanging.has(query.path)) return;

        const wait = latency(entry);
        if (wait > 0) await sleep(wait);

        if (failures.has(query.path)) return respondWithFailure(response, failures.get(query.path));
        return endpoint === '/list' ? list(request, response, query) : stream(response, query);
    }

    function logRequest(endpoint, query) {
        const kind = endpoint === '/get' ? 'stream' : query.start && query.start === query.end ? 'probe' : 'query';
        const entry = {
            endpoint,
            kind,
            path: query.path ?? null,
            start: query.start ?? null,
            end: query.end ?? null,
            duration: query.duration ?? null,
            format: query.format ?? null,
        };
        requests.push(entry);
        return entry;
    }

    function list(request, response, query) {
        const spans = recordings.get(query.path);
        if (!spans) return jsonError(response, 400, `path '${query.path}' is not configured`);

        const from = parseBound(query.start);
        const to = parseBound(query.end);
        if (from === INVALID) return jsonError(response, 400, invalidDate('start', query.start));
        if (to === INVALID) return jsonError(response, 400, invalidDate('end', query.end));

        const inRange = spans.filter((span) => (to === null || span.from < to) && (from === null || span.to > from));
        if (inRange.length === 0) return jsonError(response, 404, 'no recording segments found');

        const items = inRange.map(({ start, duration }) => ({
            start,
            duration,
            url: `http://${request.headers.host}/get?duration=${duration}&path=${encodeURIComponent(query.path)}&start=${encodeURIComponent(start)}`,
        }));
        response.writeHead(200, { 'Content-Type': 'application/json; charset=utf-8' });
        response.end(JSON.stringify(items));
    }

    function stream(response, query) {
        const spans = recordings.get(query.path);
        if (!spans) return jsonError(response, 400, `path '${query.path}' is not configured`);

        const from = toMicros(query.start);
        if (from === null) return jsonError(response, 400, invalidDate('start', query.start));
        if (!spans.some((span) => span.from <= from && from < span.to)) {
            return jsonError(response, 404, 'no recording segments found');
        }

        // Two writes with no Content-Length: Node sends this chunked, like MediaMTX does.
        response.writeHead(200, { 'Content-Type': 'video/mp4', 'Accept-Ranges': 'none' });
        response.write(Buffer.from('mock-mp4-stream-'));
        response.end(Buffer.from('end'));
    }

    server.on('connection', (socket) => socket.setNoDelay(true));

    return {
        start: () => listen(server, { host, port }),
        close: () => shutdown(server),
        requests,

        /** Replaces the recordings of a path (and thereby configures the path). */
        setRecordings(name, spans) {
            recordings.set(name, spans.map(toRecording).sort((a, b) => Number(a.from - b.from)));
        },
        /** Makes every request for a path answer with a fixed error status. */
        failWith(name, { status, body, headers = {} }) {
            failures.set(name, { status, body, headers });
        },
        /** Makes requests for a path never receive an answer (a host that silently drops packets). */
        hang(name) {
            hanging.add(name);
        },
        /** Delays answers by the number of milliseconds the function returns for each request. */
        delay(fn) {
            latency = fn;
        },
        /** The data queries the UI made (latency probes excluded). */
        listQueries: () => requests.filter((r) => r.endpoint === '/list' && r.kind === 'query'),
        /** Forgets configured paths, forced failures, delays and the request log. */
        reset() {
            recordings.clear();
            failures.clear();
            hanging.clear();
            latency = () => 0;
            requests.length = 0;
        },
    };
}

const INVALID = Symbol('invalid date');

/** Optional range bound: null when absent, INVALID when present but not RFC 3339. */
function parseBound(text) {
    if (text === undefined || text === '') return null;
    return toMicros(text) ?? INVALID;
}

const invalidDate = (name, value) => `invalid ${name}: parsing time "${value}" as "${GO_TIME_LAYOUT}": cannot parse "${value}" as "2006"`;

function allowCors(request, response) {
    const origin = request.headers.origin;
    if (!origin) return;
    response.setHeader('Access-Control-Allow-Origin', origin);
    response.setHeader('Vary', 'Origin');
}

function preflight(request, response) {
    response.writeHead(204, {
        'Access-Control-Allow-Methods': 'GET, OPTIONS',
        'Access-Control-Allow-Headers': request.headers['access-control-request-headers'] ?? 'Authorization, Content-Type',
    });
    response.end();
}

function jsonError(response, status, error) {
    response.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8' });
    response.end(JSON.stringify({ status: 'error', error }));
}

function respondWithFailure(response, { status, body, headers }) {
    const challenge = status === 401 ? { 'WWW-Authenticate': 'Basic realm="mediamtx"' } : {};
    response.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', ...challenge, ...headers });
    response.end(JSON.stringify(body ?? { status: 'error', error: http.STATUS_CODES[status] ?? 'error' }));
}

// `npm run mock`: serve demo recordings for cam1 and cam2 so the UI can be explored without a camera.
async function runDemo() {
    const mock = createMockMediamtx({ host: '0.0.0.0', port: Number(process.env.PORT || 9996) });
    const HOUR = 3_600_000;
    const midnight = new Date();
    midnight.setHours(0, 0, 0, 0);

    for (const name of ['cam1', 'cam2']) {
        const spans = [];
        for (let daysAgo = 0; daysAgo < 3; daysAgo++) {
            const dayStart = midnight.getTime() - daysAgo * 24 * HOUR;
            for (const [hour, minutes] of [[8, 45], [12, 10], [19, 30]]) {
                spans.push({ start: new Date(dayStart + hour * HOUR).toISOString(), duration: minutes * 60 });
            }
        }
        mock.setRecordings(name, spans);
    }

    const { url } = await mock.start();
    console.log(`Mock MediaMTX playback API at ${url}`);
    console.log(`In the UI add a channel with host ${url} and stream path cam1 (or cam2).`);
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
    await runDemo();
}
