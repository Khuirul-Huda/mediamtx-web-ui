// Sign-in and password flows. The OPAQUE steps run in a worker through the
// opaqueClient; the server sees only the protocol messages. Usernames are trimmed
// and lowercased, and the password string is passed only to the worker.
import { createOpaqueClient } from './opaqueClient.js';
import { ApiError } from '../api.js';

export const MIN_PASSWORD_LENGTH = 12;
export const WRONG_CREDENTIALS_MESSAGE = 'Wrong username or password';
const OPAQUE_INVALID_CREDENTIALS = 'invalid credentials';

export function normalizeUsername(value) {
  return String(value ?? '').trim().toLowerCase();
}

/** Returns the reason a new password is not acceptable, or null when it is. */
export function passwordProblem(password, confirmation) {
  if (password.length < MIN_PASSWORD_LENGTH) {
    return `Use at least ${MIN_PASSWORD_LENGTH} characters.`;
  }
  if (password !== confirmation) {
    return 'The passwords do not match.';
  }
  return null;
}

/** Length-only hint shown under a new password field. */
export function passwordHint(password) {
  const missing = MIN_PASSWORD_LENGTH - password.length;
  if (missing > 0) {
    return `${missing} more characters needed`;
  }
  return 'Length is fine';
}

/** Runs one flow with a fresh worker and always terminates the worker afterwards. */
export async function withOpaqueClient(run) {
  const opaque = createOpaqueClient();
  try {
    return await run(opaque);
  } finally {
    opaque.terminate();
  }
}

function isWrongCredentials(err) {
  return (err instanceof ApiError && err.status === 401) || err.message === OPAQUE_INVALID_CREDENTIALS;
}

function toSignInError(err) {
  if (isWrongCredentials(err)) {
    return new Error(WRONG_CREDENTIALS_MESSAGE);
  }
  return err;
}

/** Signs in with OPAQUE. Resolves with {user}. Never reveals whether the user exists. */
export async function logIn({ api, opaque, username, password }) {
  const name = normalizeUsername(username);
  try {
    const { handle, ke1 } = await opaque.loginStart(password);
    const started = await api.post('/auth/login/start', { username: name, ke1 });
    const { ke3 } = await opaque.loginFinish(handle, started.ke2, name);
    return await api.post('/auth/login/finish', { flowId: started.flowId, ke3 });
  } catch (err) {
    throw toSignInError(err);
  }
}

/**
 * Registers a password (setup, enrollment, password change). `begin(request)` calls
 * the start endpoint and resolves with {flowId, response, username}.
 */
export async function setPassword({ api, opaque, password, begin, finishPath }) {
  const { handle, request } = await opaque.registrationStart(password);
  const started = await begin(request);
  const { record } = await opaque.registrationFinish(handle, started.response, started.username);
  return api.post(finishPath, { flowId: started.flowId, record });
}
