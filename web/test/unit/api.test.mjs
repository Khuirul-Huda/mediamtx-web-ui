import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createApi, ApiError, SIGNED_OUT_EVENT } from '../../js/api.js';

function fakeFetch(response) {
  const calls = [];
  const fetchImpl = async (url, init) => {
    calls.push({ url, init });
    return typeof response === 'function' ? response() : response;
  };
  return { fetchImpl, calls };
}

function json(status, body) {
  return new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

test('get prefixes the API base, sends same-origin credentials and no CSRF header', async () => {
  const { fetchImpl, calls } = fakeFetch(json(200, { status: 'ok' }));
  const api = createApi({ fetchImpl });

  const body = await api.get('/health');

  assert.equal(calls[0].url, '/api/v1/health');
  assert.equal(calls[0].init.credentials, 'same-origin');
  assert.equal(calls[0].init.headers['X-MTXUI'], undefined);
  assert.deepEqual(body, { status: 'ok' });
});

test('post sends a JSON body with the X-MTXUI header', async () => {
  const { fetchImpl, calls } = fakeFetch(json(201, { id: 'u1' }));
  const api = createApi({ fetchImpl });

  const body = await api.post('/users', { name: 'bob', role: 'viewer' });

  assert.equal(calls[0].init.method, 'POST');
  assert.equal(calls[0].init.headers['X-MTXUI'], '1');
  assert.equal(calls[0].init.headers['Content-Type'], 'application/json');
  assert.deepEqual(JSON.parse(calls[0].init.body), { name: 'bob', role: 'viewer' });
  assert.deepEqual(body, { id: 'u1' });
});

test('patch and del send the X-MTXUI header', async () => {
  const { fetchImpl, calls } = fakeFetch(() => new Response(null, { status: 204 }));
  const api = createApi({ fetchImpl });

  await api.patch('/users/u1', { disabled: true });
  await api.del('/users/u1');

  assert.equal(calls[0].init.method, 'PATCH');
  assert.equal(calls[1].init.method, 'DELETE');
  assert.equal(calls[1].init.headers['X-MTXUI'], '1');
});

test('a 204 answer resolves to null', async () => {
  const { fetchImpl } = fakeFetch(new Response(null, { status: 204 }));
  const api = createApi({ fetchImpl });

  assert.equal(await api.post('/auth/logout'), null);
});

test('a non-2xx answer throws ApiError with the server error message', async () => {
  const { fetchImpl } = fakeFetch(json(409, { error: 'name already taken' }));
  const api = createApi({ fetchImpl });

  await assert.rejects(api.post('/users', { name: 'x' }), (err) => {
    assert.ok(err instanceof ApiError);
    assert.equal(err.status, 409);
    assert.equal(err.message, 'name already taken');
    return true;
  });
});

test('a non-2xx answer without a JSON body falls back to the status text', async () => {
  const { fetchImpl } = fakeFetch(new Response('<html>oops</html>', { status: 502, statusText: 'Bad Gateway' }));
  const api = createApi({ fetchImpl });

  await assert.rejects(api.get('/server/info'), (err) => {
    assert.equal(err.status, 502);
    assert.equal(err.message, 'Bad Gateway');
    return true;
  });
});

test('a 401 on a signed-in call emits signed-out and throws', async () => {
  const { fetchImpl } = fakeFetch(json(401, { error: 'not signed in' }));
  const api = createApi({ fetchImpl });
  let emitted = 0;
  api.events.addEventListener(SIGNED_OUT_EVENT, () => { emitted += 1; });

  await assert.rejects(api.get('/me'), ApiError);
  assert.equal(emitted, 1);
});

test('a 401 on an /auth/ call does not emit signed-out', async () => {
  const { fetchImpl } = fakeFetch(json(401, { error: 'invalid username or password' }));
  const api = createApi({ fetchImpl });
  let emitted = 0;
  api.events.addEventListener(SIGNED_OUT_EVENT, () => { emitted += 1; });

  await assert.rejects(api.post('/auth/login/finish', { flowId: 'f', ke3: 'k' }), ApiError);
  assert.equal(emitted, 0);
});
