// In-memory media routes for the fake API (paths, channels, clients, recordings, spans,
// playback, WHEP and the events stream). Shapes as in docs/API.md. Used by fakeApi.mjs.
const NO_CONTENT = 204;
const NOT_FOUND = 404;
const CONFLICT = 409;
const CANNED_SDP = 'v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\n';
const WHEP_SESSION = 's1';
const SSE_HEAD = { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-store', Connection: 'keep-alive' };
const HOUR_S = 3600;
const SPAN_TEMPLATES = [
  { offsetH: 1, duration: HOUR_S, segments: 2 },
  { offsetH: 5, duration: 1800, segments: 1 },
  { offsetH: 9, duration: 2400, segments: 3 },
];

const reply = (status, body) => ({ status, body });
const notFound = (what) => reply(NOT_FOUND, { error: `${what} not found` });

function channel(id, { name, path, ...extra }) {
  return { id, name, path, source: extra.source ?? null, description: extra.description ?? '', record: extra.record ?? false,
    managed: Boolean(extra.source || extra.record), extra: extra.extra ?? {},
    createdAt: '2026-06-01T08:00:00Z', updatedAt: '2026-06-01T08:00:00Z' };
}

function pathItem(name, chan, extra = {}) {
  return {
    name, confName: name, source: extra.source ?? { type: 'rtsp', id: `${name}-src` }, available: extra.online ?? true,
    online: extra.online ?? true, onlineTime: '2026-06-15T06:00:00Z', recording: extra.recording ?? false,
    tracks: [{ codec: 'H264' }], readerCount: extra.readers ?? 0, inboundBytes: extra.inbound ?? 0,
    outboundBytes: extra.outbound ?? 0, channel: chan,
  };
}

function seedChannels() {
  return [
    channel('c1', { name: 'Front door', path: 'cam/front', source: 'rtsp://admin:********@192.168.1.20/front', record: true, description: 'Main entrance' }),
    channel('c2', { name: 'Garage', path: 'cam/garage', source: 'rtsp://admin:********@192.168.1.21/garage' }),
    channel('c3', { name: 'Backyard', path: 'cam/yard', record: false }),
  ];
}

function seedPaths(channels) {
  return [
    pathItem('cam/front', channels[0], { recording: true, readers: 2, inbound: 123456, outbound: 99999 }),
    pathItem('cam/garage', channels[1], { readers: 1, inbound: 5000000 }),
    pathItem('cam/yard', channels[2], { online: false }),
  ];
}

function seedClients() {
  return [
    { kind: 'rtsp', id: 'r1', created: '2026-06-15T09:00:00Z', remoteAddr: '192.168.1.50:51000', state: 'read', path: 'cam/front', query: '', userAgent: 'VLC', inboundBytes: 0, outboundBytes: 5000000 },
    { kind: 'webrtc', id: 'w1', created: '2026-06-15T09:30:00Z', remoteAddr: '192.168.1.51:40000', state: 'read', path: 'cam/front', query: '', userAgent: 'Chrome', inboundBytes: 0, outboundBytes: 800000 },
    { kind: 'hls', id: 'h1', created: '2026-06-15T09:40:00Z', remoteAddr: '192.168.1.52:33000', state: 'read', path: 'cam/garage', query: '', userAgent: 'Safari', inboundBytes: 0, outboundBytes: 300000 },
  ];
}

function seedRecordings() {
  return [
    { name: 'cam/front', segments: [
      { start: '2026-06-14T10:00:00Z', duration: HOUR_S },
      { start: '2026-06-14T11:00:00Z', duration: HOUR_S },
      { start: '2026-06-15T09:00:00Z', duration: 1800 },
    ] },
    { name: 'cam/garage', segments: [{ start: '2026-06-15T08:00:00Z', duration: 600 }] },
  ];
}

/** The media part of the in-memory state, seeded like the rest of the fake. */
export function mediaSeed() {
  const channels = seedChannels();
  return { channels, nextChannelId: 4, paths: seedPaths(channels), clients: seedClients(), recordings: seedRecordings(), activity: seedActivity() };
}

// Monitoring events, newest first. cam/garage refuses monitoring with a runOn conflict, cam/yard with an unreachable mtx-ui.
const MONITOR_CONFLICT_PATH = 'cam/garage';
const MONITOR_UNREACHABLE_PATH = 'cam/front';
const CONFLICT_MESSAGE = 'runOnRead already runs another command; mtx-ui will not replace it';
const UNREACHABLE_MESSAGE = 'MediaMTX could not reach mtx-ui at http://127.0.0.1:9180, or curl is not installed where MediaMTX runs';

function seedActivity() {
  return [
    { id: 3, path: 'cam/front', event: 'online', at: '2026-06-15T10:02:00Z', details: { sourceId: 'src-1', sourceType: 'rtspSession' } },
    { id: 2, path: 'cam/front', event: 'read', at: '2026-06-15T10:01:00Z', details: { readerId: '7', readerType: 'rtspSession' } },
    { id: 1, path: 'cam/garage', event: 'online', at: '2026-06-15T10:00:00Z', details: {} },
  ];
}

function setMonitoring(state, id, body) {
  const target = state.channels.find((c) => String(c.id) === id);
  if (!target) {
    return notFound('channel');
  }
  if (target.path === MONITOR_CONFLICT_PATH) {
    return reply(409, { error: CONFLICT_MESSAGE });
  }
  if (target.path === MONITOR_UNREACHABLE_PATH) {
    return reply(502, { error: UNREACHABLE_MESSAGE });
  }
  target.monitored = body.enabled === true;
  return reply(200, target);
}

function activityPage(state, query) {
  const path = query.get('path') ?? '';
  const event = query.get('event') ?? '';
  const before = Number(query.get('before') ?? Infinity);
  const limit = Number(query.get('limit') ?? 100);
  const items = state.activity
    .filter((e) => (!path || e.path === path) && (!event || e.event === event) && e.id < before)
    .sort((a, b) => b.id - a.id)
    .slice(0, limit);
  return reply(200, { items });
}

function spansFor(path, startIso) {
  if (path === 'cam/yard') {
    return [];
  }
  const day = Date.parse(startIso);
  return SPAN_TEMPLATES.map(({ offsetH, duration, segments }) => {
    const start = new Date(day + offsetH * HOUR_S * 1000);
    return { start: start.toISOString(), end: new Date(start.getTime() + duration * 1000).toISOString(), duration, segments };
  });
}

function createChannel(state, body) {
  if (state.channels.some((c) => c.path === body.path)) {
    return reply(CONFLICT, { error: 'a channel already uses this path' });
  }
  const created = channel(`c${state.nextChannelId}`, body);
  state.nextChannelId += 1;
  state.channels.push(created);
  state.paths.push(pathItem(body.path, created, { online: false }));
  return reply(201, created);
}

function patchChannel(state, id, body) {
  const target = state.channels.find((c) => c.id === id);
  if (!target) {
    return notFound('channel');
  }
  Object.assign(target, body, { updatedAt: new Date().toISOString() });
  state.paths.forEach((item) => { if (item.channel?.id === id) item.channel = target; });
  return reply(200, target);
}

function deleteChannel(state, id) {
  const before = state.channels.length;
  state.channels = state.channels.filter((c) => c.id !== id);
  state.paths.forEach((item) => { if (item.channel?.id === id) item.channel = null; });
  return before === state.channels.length ? notFound('channel') : reply(NO_CONTENT, null);
}

function kickClient(state, kind, id) {
  const before = state.clients.length;
  state.clients = state.clients.filter((c) => !(c.kind === kind && c.id === id));
  return before === state.clients.length ? notFound('client') : reply(NO_CONTENT, null);
}

function deleteSegment(state, name, start) {
  const recording = state.recordings.find((r) => r.name === name);
  const kept = (recording?.segments ?? []).filter((s) => s.start !== start);
  if (!recording || kept.length === (recording.segments ?? []).length) {
    return notFound('segment');
  }
  recording.segments = kept;
  return reply(NO_CONTENT, null);
}

function pathsPayload(state) {
  return { items: state.paths };
}

/** Writes one paths event to an open events stream. */
function writePaths(res, items) {
  res.write(`event: paths\ndata: ${JSON.stringify({ items })}\n\n`);
}

/** Opens a long-lived events stream for a signed-in client and sends the current paths. */
export function openEventStream(res, holder) {
  res.writeHead(200, SSE_HEAD);
  writePaths(res, holder.state.paths);
  holder.subscribers.add(res);
  res.on('close', () => holder.subscribers.delete(res));
}

/** Replaces the paths and tells every open events stream. Used by the test control route. */
export function emitPaths(holder, items) {
  holder.state.paths = items;
  for (const res of holder.subscribers) {
    writePaths(res, items);
  }
}

/** Answers a WHEP offer with a canned SDP answer and a session location. */
export function whepAnswer(path) {
  return { status: 201, type: 'application/sdp', body: CANNED_SDP,
    headers: { Location: `/api/v1/live/${path}/whep/${WHEP_SESSION}` } };
}

const decodeSegments = (text) => decodeURIComponent(text);

// [method, pattern, minRole, handler(state, req)]; same shape as the table in fakeApi.mjs.
export const MEDIA_ROUTES = [
  ['GET', /^\/paths$/, 'viewer', (s) => reply(200, pathsPayload(s))],
  ['GET', /^\/channels$/, 'viewer', (s) => reply(200, { items: s.channels })],
  ['POST', /^\/channels$/, 'operator', (s, req) => createChannel(s, req.body)],
  ['PATCH', /^\/channels\/([^/]+)$/, 'operator', (s, req) => patchChannel(s, req.match[1], req.body)],
  ['PUT', /^\/channels\/([^/]+)\/monitoring$/, 'operator', (s, req) => setMonitoring(s, req.match[1], req.body)],
  ['GET', /^\/activity$/, 'operator', (s, req) => activityPage(s, req.query)],
  ['DELETE', /^\/channels\/([^/]+)$/, 'operator', (s, req) => deleteChannel(s, req.match[1])],
  ['GET', /^\/clients$/, 'operator', (s) => reply(200, { items: s.clients })],
  ['POST', /^\/clients\/([^/]+)\/([^/]+)\/kick$/, 'operator', (s, req) => kickClient(s, req.match[1], req.match[2])],
  ['GET', /^\/recordings$/, 'viewer', (s) => reply(200, { items: s.recordings })],
  ['DELETE', /^\/segments\/(.+)$/, 'operator', (s, req) => deleteSegment(s, decodeSegments(req.match[1]), req.query.get('start'))],
  ['GET', /^\/spans\/(.+)$/, 'viewer', (s, req) => reply(200, { tolerance: 1, spans: spansFor(decodeSegments(req.match[1]), req.query.get('start')) })],
  ['GET', /^\/playback$/, 'viewer', () => reply(NO_CONTENT, null)],
  ['DELETE', /^\/live\/(.+)\/whep\/([^/]+)$/, 'viewer', () => reply(NO_CONTENT, null)],
];
