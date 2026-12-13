import { test } from 'node:test';
import assert from 'node:assert/strict';
import { normalizeUsername, passwordProblem, passwordHint, MIN_PASSWORD_LENGTH } from '../../js/auth/flows.js';
import { absoluteEnrollUrl, userStatus } from '../../js/pages/users.js';
import { auditQuery } from '../../js/pages/audit.js';
import { isSecretKey, settingGroup, settingText, groupSettings } from '../../js/pages/server.js';
import { roleAtLeast } from '../../js/router.js';

const TWELVE = 'a'.repeat(MIN_PASSWORD_LENGTH);

test('normalizeUsername trims and lowercases the name', () => {
  assert.equal(normalizeUsername('  Alice '), 'alice');
});

test('normalizeUsername treats a missing value as an empty name', () => {
  assert.equal(normalizeUsername(undefined), '');
});

test('passwordProblem refuses a password shorter than the minimum', () => {
  assert.equal(passwordProblem('short', 'short'), `Use at least ${MIN_PASSWORD_LENGTH} characters.`);
});

test('passwordProblem refuses a confirmation that does not match', () => {
  assert.equal(passwordProblem(TWELVE, `${TWELVE}x`), 'The passwords do not match.');
});

test('passwordProblem accepts a matching password of the minimum length', () => {
  assert.equal(passwordProblem(TWELVE, TWELVE), null);
});

test('passwordHint counts the characters still needed', () => {
  assert.equal(passwordHint('abc'), `${MIN_PASSWORD_LENGTH - 3} more characters needed`);
  assert.equal(passwordHint(TWELVE), 'Length is fine');
});

test('absoluteEnrollUrl joins the server path to the page origin', () => {
  assert.equal(absoluteEnrollUrl('/#/enroll?token=t1', 'https://mtx.example'), 'https://mtx.example/#/enroll?token=t1');
});

test('userStatus reports a turned-off user before anything else', () => {
  assert.equal(userStatus({ disabled: true, enrolled: true, lockedUntil: null }), 'Turned off');
});

test('userStatus reports an invite that has not been used yet', () => {
  assert.equal(userStatus({ disabled: false, enrolled: false, lockedUntil: null }), 'Invite pending');
});

test('userStatus reports a lock only while it is still in the future', () => {
  const user = { disabled: false, enrolled: true, lockedUntil: '2026-06-15T11:00:00Z' };
  assert.match(userStatus(user, Date.parse('2026-06-15T10:00:00Z')), /^Locked until /);
  assert.equal(userStatus(user, Date.parse('2026-06-15T12:00:00Z')), 'Enrolled');
});

test('auditQuery sends only the limit when no filter is set', () => {
  assert.equal(auditQuery({}), '/audit?limit=50');
});

test('auditQuery adds the action prefix, actor and cursor when given', () => {
  assert.equal(auditQuery({ action: 'auth.', actor: 'ops', before: 11 }), '/audit?limit=50&action=auth.&actor=ops&before=11');
});

test('isSecretKey masks credential-bearing keys and not ordinary ones', () => {
  assert.equal(isSecretKey('authInternalUsers'), true);
  assert.equal(isSecretKey('readTimeout'), false);
});

test('settingText never returns a credential in clear text', () => {
  assert.equal(settingText('authInternalUsers', [{ pass: 'x' }]).includes('x'), false);
});

test('settingText renders objects as JSON and scalars as text', () => {
  assert.equal(settingText('hlsAddress', ':8888'), ':8888');
  assert.equal(settingText('rtspTransports', ['tcp']), '["tcp"]');
});

test('settingGroup maps a camel-case key to its prefix group', () => {
  assert.equal(settingGroup('rtspAddress'), 'rtsp');
  assert.equal(settingGroup('authMethod'), 'auth');
  assert.equal(settingGroup('readTimeout'), 'Other');
});

test('settingGroup does not match a prefix that is only part of a word', () => {
  assert.equal(settingGroup('apiary'), 'Other');
});

test('groupSettings collects keys under their group in order', () => {
  const groups = groupSettings({ rtspAddress: ':8554', rtspTransports: [], logLevel: 'info' });
  assert.deepEqual([...groups.keys()], ['rtsp', 'log']);
  assert.equal(groups.get('rtsp').length, 2);
});

test('roleAtLeast treats an unknown role as having no rights', () => {
  assert.equal(roleAtLeast('guest', 'viewer'), false);
});
