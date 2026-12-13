// Fetch wrapper for the mtx-ui JSON API. Errors become ApiError; a 401 outside
// /auth/ emits a "signed-out" event so the router can send the user to sign-in.

export const SIGNED_OUT_EVENT = 'signed-out';

const DEFAULT_BASE = '/api/v1';
const AUTH_PATH_PREFIX = '/auth/';
const CSRF_HEADER = 'X-MTXUI';
const CSRF_VALUE = '1';
const UNAUTHORIZED = 401;
const NO_CONTENT = 204;
const UNSAFE_METHODS = new Set(['POST', 'PATCH', 'PUT', 'DELETE']);

/** An API answer that was not 2xx. The message is the server's error text. */
export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

async function readJson(response) {
  const text = await response.text();
  if (!text) {
    return null;
  }
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

function errorMessage(response, payload) {
  if (payload && typeof payload.error === 'string' && payload.error !== '') {
    return payload.error;
  }
  return response.statusText || `request failed with status ${response.status}`;
}

function buildInit(method, body) {
  const headers = { Accept: 'application/json' };
  if (UNSAFE_METHODS.has(method)) {
    headers[CSRF_HEADER] = CSRF_VALUE;
  }
  const init = { method, headers, credentials: 'same-origin' };
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(body);
  }
  return init;
}

function reportSignedOut(client, path, status) {
  const isAuthCall = path.startsWith(AUTH_PATH_PREFIX);
  if (status === UNAUTHORIZED && !isAuthCall) {
    client.events.dispatchEvent(new Event(SIGNED_OUT_EVENT));
  }
}

async function send(client, { method, path, body }) {
  // Called as a plain function: window.fetch throws when its receiver is not window.
  const { fetchImpl } = client;
  const response = await fetchImpl(client.base + path, buildInit(method, body));
  if (response.status === NO_CONTENT) {
    return null;
  }
  const payload = await readJson(response);
  if (response.ok) {
    return payload;
  }
  reportSignedOut(client, path, response.status);
  throw new ApiError(response.status, errorMessage(response, payload));
}

/**
 * Creates the API client. Methods resolve with the parsed JSON answer (null for 204).
 * `events` is an EventTarget that receives "signed-out".
 */
export function createApi({ fetchImpl = fetch, base = DEFAULT_BASE, events = new EventTarget() } = {}) {
  const client = { fetchImpl, base, events };
  return {
    events,
    get: (path) => send(client, { method: 'GET', path }),
    post: (path, body) => send(client, { method: 'POST', path, body }),
    patch: (path, body) => send(client, { method: 'PATCH', path, body }),
    put: (path, body) => send(client, { method: 'PUT', path, body }),
    del: (path) => send(client, { method: 'DELETE', path }),
  };
}
