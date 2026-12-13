// In-memory user, audit and server routes for the fake API. Shapes as in docs/API.md.
// Used by fakeApi.mjs.
const NO_CONTENT = 204;
const PAGE_SIZE = 50;
const AUDIT_ENTRIES = 60;
const AUDIT_ACTIONS = ['auth.login', 'user.create', 'config.patch', 'channel.update', 'client.kick', 'stream.watch', 'auth.logout'];
const AUDIT_OUTCOMES = ['ok', 'denied', 'error'];
const SERVER_CONFIG = {
  logLevel: 'info', readTimeout: '10s', writeTimeout: '10s', rtspAddress: ':8554', webrtcAddress: ':8889',
  hlsAddress: ':8888', authMethod: 'http', authInternalUsers: [{ user: 'any', pass: 'fake-secret-value' }],
  recordPath: './recordings/%path/%Y-%m-%d_%H-%M-%S-%f',
};

// The MediaMTX defaults of a path, as GET /server/config/path-defaults answers them.
const PATH_DEFAULTS = { runOnInit: '', runOnDemand: '', record: false, maxReaders: 0 };
// A setting mtx-ui changed: logLevel is warn now and its mediamtx.yml value is info.
const SEEDED_OVERLAY = [{ scope: 'global', name: '', key: 'logLevel', value: 'warn', base: 'info' }];

const reply = (status, body) => ({ status, body });
const notFound = (what) => reply(404, { error: `${what} not found` });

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

/** The admin part of a fresh fake state: users, audit entries and the server config. */
export function adminSeed() {
  return {
    users: seedUsers(), nextUserId: 5, audit: seedAudit(),
    serverConfig: { ...SERVER_CONFIG, logLevel: 'warn' }, overlay: SEEDED_OVERLAY.map((item) => ({ ...item })),
    connections: false, connectionsBlocked: true,
  };
}

// The connections switch. Its seeded state refuses, as a runOnConnect that another tool owns would.
const CONNECTIONS_CONFLICT_MESSAGE = 'runOnConnect already runs another command; mtx-ui will not replace it';

function setConnections(state, body) {
  if (body.connections === true && state.connectionsBlocked) {
    return reply(409, { error: CONNECTIONS_CONFLICT_MESSAGE });
  }
  state.connections = body.connections === true;
  return reply(200, { connections: state.connections, mode: 'extended' });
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

// Puts a global setting back to the value it had before mtx-ui changed it, and forgets the change.
function restoreGlobal(state, key) {
  const change = state.overlay.find((item) => item.key === key);
  if (!change) {
    return notFound('setting mtx-ui has not changed');
  }
  state.serverConfig[key] = change.base;
  state.overlay = state.overlay.filter((item) => item !== change);
  return reply(NO_CONTENT, null);
}

export function enrollInfo(state, token) {
  const id = String(token).replace('fake-enroll-', '');
  const user = findUser(state, id);
  return user && !user.enrolled ? reply(200, { username: user.name }) : reply(404, { error: 'this invite link is not valid' });
}

// [method, path pattern, minRole, handler(state, request)], as in fakeApi.mjs
export const ADMIN_ROUTES = [
  ['GET', /^\/users$/, 'admin', (s) => reply(200, { items: s.users })],
  ['POST', /^\/users$/, 'admin', (s, req) => createUser(s, req.body)],
  ['PATCH', /^\/users\/([^/]+)$/, 'admin', (s, req) => patchUser(s, req.match[1], req.body)],
  ['POST', /^\/users\/([^/]+)\/reset$/, 'admin', (s, req) => resetUser(s, req.match[1])],
  ['DELETE', /^\/users\/([^/]+)$/, 'admin', (s, req) => deleteUser(s, req.match[1])],
  ['GET', /^\/audit$/, 'admin', (s, req) => auditPage(s, req.query)],
  ['GET', /^\/server\/info$/, 'admin', serverInfo],
  ['GET', /^\/server\/config\/global$/, 'admin', (s) => reply(200, s.serverConfig)],
  ['PATCH', /^\/server\/config\/global$/, 'admin', (s, req) => patchServerConfig(s, req.body)],
  ['DELETE', /^\/server\/config\/global\/([^/]+)$/, 'admin', (s, req) => restoreGlobal(s, decodeURIComponent(req.match[1]))],
  ['GET', /^\/server\/config\/overlay$/, 'admin', (s) => reply(200, { items: s.overlay })],
  ['GET', /^\/server\/config\/path-defaults$/, 'admin', () => reply(200, PATH_DEFAULTS)],
  ['GET', /^\/server\/monitoring$/, 'admin', (s) => reply(200, { connections: s.connections, mode: 'extended' })],
  ['PUT', /^\/server\/monitoring$/, 'admin', (s, req) => setConnections(s, req.body)],
];
