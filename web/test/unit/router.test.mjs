import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseHash, resolveRoute, roleAtLeast } from '../../js/router.js';

const ADMIN = { name: 'alice', role: 'admin' };
const VIEWER = { name: 'lobby', role: 'viewer' };
const OPERATOR = { name: 'ops', role: 'operator' };

test('parseHash returns watch for an empty hash', () => {
  assert.deepEqual(parseHash(''), { name: 'watch', params: {} });
});

test('parseHash returns watch for an unknown route name', () => {
  assert.equal(parseHash('#/nope').name, 'watch');
});

test('parseHash ignores inherited object keys such as constructor', () => {
  assert.equal(parseHash('#/constructor').name, 'watch');
});

test('parseHash reads the query string into params', () => {
  assert.deepEqual(parseHash('#/setup?token=abc%20d'), { name: 'setup', params: { token: 'abc d' } });
});

test('roleAtLeast orders viewer below operator below admin', () => {
  assert.equal(roleAtLeast('viewer', 'operator'), false);
  assert.equal(roleAtLeast('operator', 'operator'), true);
  assert.equal(roleAtLeast('admin', 'viewer'), true);
  assert.equal(roleAtLeast(undefined, 'viewer'), false);
});

test('signed-out visitor sent to login for a protected page', () => {
  const auth = { authEnabled: true, setupRequired: false, user: null };
  assert.deepEqual(resolveRoute({ name: 'users', params: {} }, auth), { redirect: '#/login' });
});

test('signed-out visitor may open the enroll page', () => {
  const auth = { authEnabled: true, setupRequired: false, user: null };
  assert.deepEqual(resolveRoute({ name: 'enroll', params: { token: 't' } }, auth), { name: 'enroll', params: { token: 't' } });
});

test('setup required sends every route to setup', () => {
  const auth = { authEnabled: true, setupRequired: true, user: null };
  assert.deepEqual(resolveRoute({ name: 'login', params: {} }, auth), { redirect: '#/setup' });
  assert.deepEqual(resolveRoute({ name: 'watch', params: {} }, auth), { redirect: '#/setup' });
});

test('signed-in user is sent away from the sign-in pages', () => {
  const auth = { authEnabled: true, setupRequired: false, user: VIEWER };
  assert.deepEqual(resolveRoute({ name: 'login', params: {} }, auth), { redirect: '#/watch' });
});

test('viewer is sent to watch instead of an admin page', () => {
  const auth = { authEnabled: true, setupRequired: false, user: VIEWER };
  assert.deepEqual(resolveRoute({ name: 'audit', params: {} }, auth), { redirect: '#/watch' });
});

test('operator may open clients but not users', () => {
  const auth = { authEnabled: true, setupRequired: false, user: OPERATOR };
  assert.deepEqual(resolveRoute({ name: 'clients', params: {} }, auth), { name: 'clients', params: {} });
  assert.deepEqual(resolveRoute({ name: 'users', params: {} }, auth), { redirect: '#/watch' });
});

test('admin may open the users page', () => {
  const auth = { authEnabled: true, setupRequired: false, user: ADMIN };
  assert.deepEqual(resolveRoute({ name: 'users', params: {} }, auth), { name: 'users', params: {} });
});
