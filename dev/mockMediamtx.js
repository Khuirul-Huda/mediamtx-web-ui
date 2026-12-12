// A stand-in for MediaMTX's playback server (GET /list and GET /get), used by the end-to-end
// tests and by `npm run mock` to develop the UI without a camera.
//
// Its answers mirror what a real MediaMTX v1.22 returns (pinned by tests/unit/mockMediamtx.test.js):
//   /list  200 [{ start, duration, url }] | 404 "no recording segments found" | 400 unknown path / bad date
//   /get   200 video/mp4, chunked, Accept-Ranges: none | 404 unless a recording contains `start`
import http from 'node:http';
import { setTimeout as sleep } from 'node:timers/promises';
import { listen, shutdown } from './serverLifecycle.js';
import { toMicros } from './rfc3339.js';
import * as Status from './httpStatus.js';

const LOOPBACK = '127.0.0.1';
const ANY_FREE_PORT = 0;
const LIST_ENDPOINT = '/list';
const GET_ENDPOINT = '/get';
const MICROS_PER_SECOND = 1_000_000;
const JSON_CONTENT_TYPE = 'application/json; charset=utf-8';
const GO_TIME_LAYOUT = '2006-01-02T15:04:05Z07:00';
const BASIC_AUTH_CHALLENGE = 'Basic realm="mediamtx"';
const UNPARSABLE = Symbol('unparsable range bound');

// Written in two chunks and without a Content-Length, so Node streams it chunked, like MediaMTX does.
const CLIP_FIRST_CHUNK = Buffer.from('mock-mp4-stream-');
const CLIP_LAST_CHUNK = Buffer.from('end');

export function createMockMediamtx({ host = LOOPBACK, port = ANY_FREE_PORT } = {}) {
    const recordings = new Map(); // path name -> recordings, oldest first
    const failures = new Map(); // path name -> forced error response
    const hanging = new Set(); // path names that never answer
    const requests = []; // everything the server was asked, for assertions
    let millisecondsToDelay = () => 0;
    let baseUrl = null;

    const server = http.createServer((request, response) => {
        handle(request, response).catch((error) => {
            console.error('Mock MediaMTX could not answer a request:', error);
            if (!response.headersSent) jsonError(response, Status.INTERNAL_SERVER_ERROR, 'internal error');
        });
    });

    async function handle(request, response) {
        const url = new URL(request.url, 'http://mock');
        allowCors(request, response);
        if (request.method === 'OPTIONS') return preflight(request, response);
        if (url.pathname !== LIST_ENDPOINT && url.pathname !== GET_ENDPOINT) {
            return jsonError(response, Status.NOT_FOUND, 'not found');
        }

        const query = Object.fromEntries(url.searchParams);
        const entry = describeRequest(url.pathname, query);
        requests.push(entry);
        if (hanging.has(query.path)) return;

        const wait = millisecondsToDelay(entry);
        if (wait > 0) await sleep(wait);

        if (failures.has(query.path)) return respondWithFailure(response, failures.get(query.path));
        return url.pathname === LIST_ENDPOINT ? list(request, response, query) : stream(response, query);
    }

    function list(request, response, query) {
        const spans = recordings.get(query.path);
        if (!spans) return unknownPath(response, query.path);

        const from = parseBound(query.start);
        const to = parseBound(query.end);
        if (from === UNPARSABLE) return invalidDate(response, 'start', query.start);
        if (to === UNPARSABLE) return invalidDate(response, 'end', query.end);

        const inRange = spans.filter((span) => overlaps(span, from, to));
        if (inRange.length === 0) return noRecordings(response);

        const items = inRange.map((span) => toListItem(span, request.headers.host, query.path));
        response.writeHead(Status.OK, { 'Content-Type': JSON_CONTENT_TYPE });
        response.end(JSON.stringify(items));
    }

    function stream(response, query) {
        const spans = recordings.get(query.path);
        if (!spans) return unknownPath(response, query.path);

        const from = toMicros(query.start);
        if (from === null) return invalidDate(response, 'start', query.start);
        if (!spans.some((span) => contains(span, from))) return noRecordings(response);

        response.writeHead(Status.OK, { 'Content-Type': 'video/mp4', 'Accept-Ranges': 'none' });
        response.write(CLIP_FIRST_CHUNK);
        response.end(CLIP_LAST_CHUNK);
    }

    return {
        async start() {
            const listening = await listen(server, { host, port });
            baseUrl = listening.url;
            return listening;
        },
        close: () => shutdown(server),
        /** Where the server can be reached; null until start() has resolved. */
        get url() {
            return baseUrl;
        },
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
        /** Delays answers by the number of milliseconds the function returns for each logged request. */
        delay(millisecondsFor) {
            millisecondsToDelay = millisecondsFor;
        },
        /** The data queries the UI made (latency probes excluded). */
        listQueries: () => requests.filter((entry) => entry.endpoint === LIST_ENDPOINT && entry.kind === 'query'),
        /** Forgets configured paths, forced failures, delays and the request log. */
        reset() {
            recordings.clear();
            failures.clear();
            hanging.clear();
            millisecondsToDelay = () => 0;
            requests.length = 0;
        },
    };
}

function toRecording({ start, duration }) {
    const from = toMicros(start);
    const isValid = from !== null && Number.isFinite(duration) && duration >= 0;
    if (!isValid) throw new TypeError(`Invalid recording: ${JSON.stringify({ start, duration })}`);
    return { start, duration, from, to: from + BigInt(Math.round(duration * MICROS_PER_SECOND)) };
}

function toListItem({ start, duration }, serverHost, pathName) {
    const url = `http://${serverHost}${GET_ENDPOINT}?duration=${duration}&path=${encodeURIComponent(pathName)}&start=${encodeURIComponent(start)}`;
    return { start, duration, url };
}

/** Optional range bound: null when absent, UNPARSABLE when present but not RFC 3339. */
function parseBound(text) {
    if (text === undefined || text === '') return null;
    return toMicros(text) ?? UNPARSABLE;
}

function overlaps(span, rangeStart, rangeEnd) {
    const startsBeforeRangeEnds = rangeEnd === null || span.from < rangeEnd;
    const endsAfterRangeStarts = rangeStart === null || span.to > rangeStart;
    return startsBeforeRangeEnds && endsAfterRangeStarts;
}

const contains = (span, instant) => span.from <= instant && instant < span.to;

/** One entry of the request log: what was asked, and what the UI was doing by asking. */
function describeRequest(endpoint, query) {
    return {
        endpoint,
        kind: classifyRequest(endpoint, query),
        path: query.path ?? null,
        start: query.start ?? null,
        end: query.end ?? null,
        duration: query.duration ?? null,
        format: query.format ?? null,
    };
}

function classifyRequest(endpoint, query) {
    if (endpoint === GET_ENDPOINT) return 'stream';
    if (isLatencyProbe(query)) return 'probe';
    return 'query';
}

/** The UI measures latency with an empty range: start and end are the same instant. */
const isLatencyProbe = ({ start, end }) => Boolean(start) && start === end;

function allowCors(request, response) {
    const origin = request.headers.origin;
    if (!origin) return;
    response.setHeader('Access-Control-Allow-Origin', origin);
    response.setHeader('Vary', 'Origin');
}

function preflight(request, response) {
    response.writeHead(Status.NO_CONTENT, {
        'Access-Control-Allow-Methods': 'GET, OPTIONS',
        'Access-Control-Allow-Headers': request.headers['access-control-request-headers'] ?? 'Authorization, Content-Type',
    });
    response.end();
}

function jsonError(response, status, error) {
    response.writeHead(status, { 'Content-Type': JSON_CONTENT_TYPE });
    response.end(JSON.stringify({ status: 'error', error }));
}

const unknownPath = (response, name) => jsonError(response, Status.BAD_REQUEST, `path '${name}' is not configured`);
const noRecordings = (response) => jsonError(response, Status.NOT_FOUND, 'no recording segments found');

// An approximation of Go's time.Parse error: the wording after "cannot parse" depends on where the parser gave up.
const invalidDate = (response, field, value) =>
    jsonError(response, Status.BAD_REQUEST, `invalid ${field}: parsing time "${value}" as "${GO_TIME_LAYOUT}": cannot parse "${value}" as "2006"`);

function respondWithFailure(response, { status, body, headers }) {
    const challenge = status === Status.UNAUTHORIZED ? { 'WWW-Authenticate': BASIC_AUTH_CHALLENGE } : {};
    response.writeHead(status, { 'Content-Type': JSON_CONTENT_TYPE, ...challenge, ...headers });
    response.end(JSON.stringify(body ?? { status: 'error', error: http.STATUS_CODES[status] ?? 'error' }));
}
