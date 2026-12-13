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
const PAGE_SIZE = 50;
const AUDIT_ENTRIES = 60;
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
const AUDIT_ACTIONS = ['auth.login', 'user.create', 'config.patch', 'channel.update', 'client.kick', 'stream.watch', 'auth.logout'];
const AUDIT_OUTCOMES = ['ok', 'denied', 'error'];
const SERVER_CONFIG = {
  logLevel: 'info', readTimeout: '10s', writeTimeout: '10s', rtspAddress: ':8554', webrtcAddress: ':8889',
  hlsAddress: ':8888', authMethod: 'http', authInternalUsers: [{ user: 'any', pass: 'fake-secret-value' }],
  recordPath: './recordings/%path/%Y-%m-%d_%H-%M-%S-%f',
};

function seedUsers() {
  return [
    { id: 'u1', name: 'admin', role: 'admin', enrolled: true, disabled: false, lockedUntil: null, createdAt: '2026-06-01T08:00:00Z' },
    { id: 'u2', name: 'ops', role: 'operator', enrolled: true, disabled: false, lockedUntil: null, createdAt: '2026-06-02T08:00:00Z' },
    { id: 'u3', name: 'lobby-tv', role: 'viewer', enrolled: true, disabled: false, lockedUntil: null, createdAt: '2026-06-03T08:00:00Z' },
    { id: 'u4', name: 'guard', role: 'viewer', enrolled: false, disabled: false, lockedUntil: null, createdAt: '2026-06-04T08:00:00Z' },
  ];
}

function seedAudit() {
  const entries = [];
  for (let i = 0; i < AUDIT_ENTRIES; i += 1) {
    const id = AUDIT_ENTRIES - i;
    entries.push({
      id, at: new Date(Date.UTC(2026, 5, 15, 10, 0, 0) - i * 60000).toISOString(),
      actor: i % 3 === 0 ? 'admin' : 'ops', action: AUDIT_ACTIONS[i % AUDIT_ACTIONS.length],
      target: 'target-' + id, ip: '192.168.1.10', outcome: AUDIT_OUTCOMES[i % AUDIT_OUTCOMES.length], detail: '',
    });
  }
  return entries;
}

/** Builds the in-memory state for an auth mode: off, signed-in or signed-out. */
export function createState(auth) {
  return {
    authEnabled: auth !== 'off',
    setupRequired: false,
    signedIn: auth !== 'signed-out',
    name: 'admin',
    role: 'admin',
    streamToken: false,
    users: seedUsers(),
    nextUserId: 5,
    audit: seedAudit(),
    serverConfig: { ...SERVER_CONFIG },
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

function createUser(state, body) {
  if (state.users.some((u) => u.name === body.name)) {
    return reply(409, { error: 'a user with this name already exists' });
  }
  const user = { id: `u${state.nextUserId}`, name: body.name, role: body.role, enrolled: false, disabled: false, lockedUntil: null, createdAt: new Date().toISOString() };
  state.nextUserId += 1;
  state.users.push(user);
  return reply(201, { user, enrollUrl: `/#/enroll?token=fake-enroll-${user.id}` });
}

function findUser(state, id) {
  return state.users.find((u) => u.id === id);
}

function resetUser(state, id) {
  return findUser(state, id) ? reply(200, { enrollUrl: `/#/enroll?token=fake-enroll-${id}` }) : notFound('user');
}

function patchUser(state, id, body) {
  const user = findUser(state, id);
  if (!user) {
    return notFound('user');
  }
  Object.assign(user, body.role !== undefined ? { role: body.role } : {}, body.disabled !== undefined ? { disabled: body.disabled } : {});
  return reply(200, user);
}

function deleteUser(state, id) {
  const before = state.users.length;
  state.users = state.users.filter((u) => u.id !== id);
  return before === state.users.length ? notFound('user') : reply(NO_CONTENT, null);
}

function auditPage(state, query) {
  const limit = Number(query.get('limit') || PAGE_SIZE);
  const before = Number(query.get('before') || Infinity);
  const actor = query.get('actor');
  const action = query.get('action') || '';
  const matching = state.audit.filter((e) => e.id < before && (!actor || e.actor === actor) && e.action.startsWith(action));
  const items = matching.slice(0, limit);
  const next = matching.length > limit ? items[items.length - 1].id : null;
  return reply(200, { items, next });
}

function serverInfo() {
  return reply(200, {
    mediamtx: { version: 'v1.22.1', started: '2026-06-12T10:00:00Z' },
    mtxui: { version: '1.1.0' },
    metrics: { available: true, inboundBytes: 123456, outboundBytes: 987654321, paths: 3, readers: 2 },
  });
}

function patchServerConfig(state, body) {
  Object.assign(state.serverConfig, body);
  return reply(NO_CONTENT, null);
}

function enrollInfo(state, token) {
  const id = String(token).replace('fake-enroll-', '');
  const user = findUser(state, id);
  return user && !user.enrolled ? reply(200, { username: user.name }) : reply(404, { error: 'this invite link is not valid' });
}

const notImplemented = () => reply(NOT_IMPLEMENTED, { error: 'the fake server cannot run OPAQUE' });

// [method, path pattern, minRole (undefined = public), handler(state, request)]; request = {match, body, query}
const ROUTE_TABLE = [
  ['GET', /^\/health$/, undefined, () => reply(200, { status: 'ok', version: '1.1.0' })],
  ['GET', /^\/auth\/state$/, undefined, (s) => reply(200, authStateBody(s))],
  ['POST', /^\/auth\/logout$/, undefined, (s) => { s.signedIn = false; return reply(NO_CONTENT, null); }],
  ['GET', /^\/auth\/enroll$/, undefined, (s, req) => enrollInfo(s, req.query.get('token'))],
  ['POST', /^\/auth\/(login|setup|enroll)\/(start|finish)$/, undefined, notImplemented],
  ['GET', /^\/me$/, 'viewer', (s) => reply(200, { name: s.name, role: s.role, streamToken: s.streamToken })],
  ['POST', /^\/me\/stream-token$/, 'viewer', (s) => { s.streamToken = true; return reply(200, { token: 'fake-stream-token-0001' }); }],
  ['POST', /^\/me\/password\/(start|finish)$/, 'viewer', notImplemented],
  ['GET', /^\/users$/, 'admin', (s) => reply(200, { items: s.users })],
  ['POST', /^\/users$/, 'admin', (s, req) => createUser(s, req.body)],
  ['PATCH', /^\/users\/([^/]+)$/, 'admin', (s, req) => patchUser(s, req.match[1], req.body)],
  ['POST', /^\/users\/([^/]+)\/reset$/, 'admin', (s, req) => resetUser(s, req.match[1])],
  ['DELETE', /^\/users\/([^/]+)$/, 'admin', (s, req) => deleteUser(s, req.match[1])],
  ['GET', /^\/audit$/, 'admin', (s, req) => auditPage(s, req.query)],
  ['GET', /^\/server\/info$/, 'admin', serverInfo],
  ['GET', /^\/server\/config\/global$/, 'admin', (s) => reply(200, s.serverConfig)],
  ['PATCH', /^\/server\/config\/global$/, 'admin', (s, req) => patchServerConfig(s, req.body)],
];

function matchRoute(method, path) {
  for (const [verb, pattern, minRole, handler] of ROUTE_TABLE) {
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
  return text ? JSON.parse(text) : undefined;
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

async function handleApi(req, res, state) {
  const url = new URL(req.url, 'http://x');
  const path = url.pathname.slice(API_PREFIX.length);
  if (UNSAFE.has(req.method) && req.headers[CSRF_HEADER] !== '1') {
    return sendApi(res, reply(403, { error: 'cross-origin request refused' }));
  }
  const body = parseJson(await readBody(req));
  return sendApi(res, runApi(state, { method: req.method, path, body, query: url.searchParams }));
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
  holder.state = { ...createState(body.auth ?? 'signed-in'), ...(body.overrides ?? {}) };
  return sendRaw(res, { status: 200, type: 'application/json', body: '{}' });
}

/** Creates the HTTP server. holder.state is the current in-memory state (replaced by POST /__test). */
export function createFakeApi(initialAuth = 'signed-in') {
  const holder = { state: createState(initialAuth) };
  const server = http.createServer((req, res) => {
    const pathname = new URL(req.url, 'http://x').pathname;
    if (pathname.startsWith(TEST_PREFIX)) {
      return handleTestControl(req, res, holder);
    }
    if (pathname.startsWith(API_PREFIX)) {
      return handleApi(req, res, holder.state);
    }
    return serveStatic(req, res);
  });
  return { server, holder };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  createFakeApi(process.env.FAKE_AUTH || 'signed-in').server.listen(Number(process.env.PORT || DEFAULT_PORT), HOST);
}
