import { test } from 'node:test';
import assert from 'node:assert/strict';
import { changedGlobalKeys, restorePath } from '../../js/pages/serverOverlay.js';

test('only global settings count as changed in the Server page', () => {
  const items = [
    { scope: 'global', name: '', key: 'logLevel', value: 'warn', base: 'info' },
    { scope: 'pathdefaults', name: '', key: 'record', value: true, base: false },
  ];

  assert.deepEqual([...changedGlobalKeys(items)], ['logLevel']);
});

test('an empty or missing overlay marks nothing', () => {
  assert.equal(changedGlobalKeys([]).size, 0);
  assert.equal(changedGlobalKeys(undefined).size, 0);
});

test('the restore path encodes the setting name', () => {
  assert.equal(restorePath('logLevel'), '/server/config/global/logLevel');
  assert.equal(restorePath('a/b'), '/server/config/global/a%2Fb');
});
