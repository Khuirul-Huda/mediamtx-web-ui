// Test-only server: serves web/ with the same CSP as the real server, plus an
// in-memory fake of the /api/v1 routes the UI uses (shapes as in docs/API.md).
// OPAQUE sign-in and enrollment cannot run here (the fake answers 501); those are
// tested against the Go binary. Start: node web/test/fakeApi.mjs
// Env: PORT (default 4173), FAKE_AUTH=off|signed-in|signed-out.
// Test control: GET /__test returns the state; POST /__test {auth, overrides} resets it.
import http from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { ADMIN_ROUTES, adminSeed, enrollInfo } from './fakeAdminRoutes.mjs';
import { NOTIFY_ROUTES, notifySeed } from './fakeNotifyRoutes.mjs';
import { MEDIA_ROUTES, mediaSeed, openEventStream, emitPaths, whepAnswer } from './fakeRoutes.mjs';

const WEB_ROOT = resolve(fileURLToPath(new URL('../', import.meta.url)));
const HOST = '127.0.0.1';
const DEFAULT_PORT = 4173;
const API_PREFIX = '/api/v1';
const TEST_PREFIX = '/__test';
const CSRF_HEADER = 'x-mtxui';
const UNSAFE = new Set(['POST', 'PATCH', 'PUT', 'DELETE']);
const ROLE_RANK = { viewer: 0, operator: 1, admin: 2 };
const NO_CONTENT = 204;
const NOT_IMPLEMENTED = 501;
const CSP = [
  "default-src 'self'", "script-src 'self' 'wasm-unsafe-eval'", "style-src 'self'", "worker-src 'self'",
  "img-src 'self' data: blob:", "media-src 'self' blob:", "connect-src 'self'",
  "font-src 'self'", "object-src 'none'", "base-uri 'none'", "frame-ancestors 'none'", "form-action 'self'",
].join('; ');
const CONTENT_TYPES = {
  '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8', '.wasm': 'application/wasm', '.woff2': 'font/woff2', '.svg': 'image/svg+xml',
  '.json': 'application/json; charset=utf-8', '.png': 'image/png', '.ico': 'image/x-icon',
};

/** Builds the in-memory state for an auth mode: off, signed-in or signed-out. */
export function createState(auth) {
  return {
    authEnabled: auth !== 'off',
    setupRequired: false,
    signedIn: auth !== 'signed-out',
    name: 'admin',
    role: 'admin',
    ...adminSeed(),
    ...notifySeed(),
    ...mediaSeed(),
  };
}

const reply = (status, body) => ({ status, body });
const notFound = (what) => reply(404, { error: `${what} not found` });

function authStateBody(state) {
  const user = state.authEnabled && state.signedIn ? { name: state.name, role: state.role } : null;
  return { authEnabled: state.authEnabled, setupRequired: state.setupRequired, user };
}

function authorize(state, minRole) {
  if (!state.authEnabled) {
    return null;
  }
  if (!state.signedIn) {
    return reply(401, { error: 'not signed in' });
  }
  if (ROLE_RANK[state.role] < ROLE_RANK[minRole]) {
    return reply(403, { error: 'role too low for this action' });
  }
  return null;
}

const notImplemented = () => reply(NOT_IMPLEMENTED, { error: 'the fake server cannot run OPAQUE' });

// [method, path pattern, minRole (undefined = public), handler(state, request)]; request = {match, body, query}
const ROUTE_TABLE = [
  ['GET', /^\/health$/, undefined, () => reply(200, { status: 'ok', version: '1.1.0' })],
  ['GET', /^\/auth\/state$/, undefined, (s) => reply(200, authStateBody(s))],
  ['POST', /^\/auth\/logout$/, undefined, (s) => { s.signedIn = false; return reply(NO_CONTENT, null); }],
  ['GET', /^\/auth\/enroll$/, undefined, (s, req) => enrollInfo(s, req.query.get('token'))],
  ['POST', /^\/auth\/(login|setup|enroll)\/(start|finish)$/, undefined, notImplemented],
  ['GET', /^\/me$/, 'viewer', (s) => reply(200, { name: s.name, role: s.role })],
  ['POST', /^\/me\/stream-token$/, 'viewer', () => reply(200, { token: 'fake-stream-token-0001' })],
  ['POST', /^\/me\/password\/(start|finish)$/, 'viewer', notImplemented],
];

const ALL_ROUTES = [...ROUTE_TABLE, ...ADMIN_ROUTES, ...NOTIFY_ROUTES, ...MEDIA_ROUTES];

function matchRoute(method, path) {
  for (const [verb, pattern, minRole, handler] of ALL_ROUTES) {
    const match = pattern.exec(path);
    if (match && verb === method) {
      return { minRole, handler, match };
    }
  }
  return null;
}

function runApi(state, { method, path, body, query }) {
  const route = matchRoute(method, path);
  if (!route) {
    return notFound('route');
  }
  const denied = route.minRole ? authorize(state, route.minRole) : null;
  return denied ?? route.handler(state, { match: route.match, body, query });
}

async function readBody(req) {
  const chunks = [];
  for await (const chunk of req) {
    chunks.push(chunk);
  }
  return Buffer.concat(chunks).toString('utf8');
}

function parseJson(text) {
  try {
    return text ? JSON.parse(text) : undefined;
  } catch {
    return undefined;
  }
}

function sendRaw(res, { status, type, body, headers = {} }) {
  res.writeHead(status, { 'Content-Type': type, 'Content-Security-Policy': CSP, ...headers });
  res.end(body);
}

function sendApi(res, { status, body }) {
  const headers = { 'Cache-Control': 'no-store' };
  if (status === NO_CONTENT) {
    return sendRaw(res, { status, type: 'text/plain', body: '', headers });
  }
  return sendRaw(res, { status, type: 'application/json; charset=utf-8', body: JSON.stringify(body), headers });
}

const WHEP_OFFER_PATH = /^\/live\/.+\/whep$/;
const EVENTS_PATH = '/events';

function isStreamRequest(method, path) {
  return (method === 'GET' && path === EVENTS_PATH) || (method === 'POST' && WHEP_OFFER_PATH.test(path));
}

function sendWhepAnswer(res, path) {
  const answer = whepAnswer(path.slice('/live/'.length, -'/whep'.length));
  sendRaw(res, { ...answer, status: 201, headers: { ...answer.headers, 'Cache-Control': 'no-store' } });
}

/** Handles the non-JSON answers: the events stream, and WHEP offers. Returns false otherwise. */
function handleStreamRoute({ req, res, holder }, path) {
  if (!isStreamRequest(req.method, path)) {
    return false;
  }
  const denied = authorize(holder.state, 'viewer');
  if (denied) {
    sendApi(res, denied);
  } else if (path === EVENTS_PATH) {
    openEventStream(res, holder);
  } else {
    sendWhepAnswer(res, path);
  }
  return true;
}

async function handleApi(req, res, holder) {
  const url = new URL(req.url, 'http://x');
  const path = url.pathname.slice(API_PREFIX.length);
  if (UNSAFE.has(req.method) && req.headers[CSRF_HEADER] !== '1') {
    return sendApi(res, reply(403, { error: 'cross-origin request refused' }));
  }
  if (handleStreamRoute({ req, res, holder }, path)) {
    return undefined;
  }
  const body = parseJson(await readBody(req));
  return sendApi(res, runApi(holder.state, { method: req.method, path, body, query: url.searchParams }));
}

async function serveStatic(req, res) {
  const pathname = new URL(req.url, 'http://x').pathname;
  const file = resolve(WEB_ROOT, pathname === '/' ? 'index.html' : pathname.slice(1));
  if (!file.startsWith(WEB_ROOT + sep)) {
    return sendRaw(res, { status: 404, type: 'text/plain', body: 'not found' });
  }
  try {
    const body = await readFile(file);
    return sendRaw(res, { status: 200, type: CONTENT_TYPES[extname(file)] ?? 'application/octet-stream', body });
  } catch {
    return sendRaw(res, { status: 404, type: 'text/plain', body: 'not found' });
  }
}

async function handleTestControl(req, res, holder) {
  if (req.method === 'GET') {
    return sendRaw(res, { status: 200, type: 'application/json', body: JSON.stringify(holder.state) });
  }
  const body = parseJson(await readBody(req)) ?? {};
  if (req.url === `${TEST_PREFIX}/paths`) {
    emitPaths(holder, body.items ?? []);
    return sendRaw(res, { status: 200, type: 'application/json', body: '{}' });
  }
  holder.state = { ...createState(body.auth ?? 'signed-in'), ...(body.overrides ?? {}) };
  return sendRaw(res, { status: 200, type: 'application/json', body: '{}' });
}

/** Creates the HTTP server. holder.state is the current in-memory state (replaced by POST /__test). */
export function createFakeApi(initialAuth = 'signed-in') {
  const holder = { state: createState(initialAuth), subscribers: new Set() };
  const server = http.createServer((req, res) => {
    const pathname = new URL(req.url, 'http://x').pathname;
    if (pathname.startsWith(TEST_PREFIX)) {
      return handleTestControl(req, res, holder);
    }
    if (pathname.startsWith(API_PREFIX)) {
      return handleApi(req, res, holder);
    }
    return serveStatic(req, res);
  });
  return { server, holder };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  createFakeApi(process.env.FAKE_AUTH || 'signed-in').server.listen(Number(process.env.PORT || DEFAULT_PORT), HOST);
}
