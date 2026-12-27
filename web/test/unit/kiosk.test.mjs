// The kiosk's address: what goes in, what comes back, and how cameras split into pages.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { kioskHash, moved, pagesOf, parseSettings, DEFAULT_SETTINGS } from '../../js/pages/kiosk/settings.js';
import { parseHash } from '../../js/router.js';

test('a wall survives a trip through its address', () => {
  const settings = { cams: ['cam/gate', 'cam/yard'], grid: 6, rotate: 30, names: false, solo: 'cam/yard' };

  const hash = kioskHash(settings);
  const { name, params } = parseHash(hash);

  assert.equal(hash, '#/kiosk?cams=cam/gate,cam/yard&grid=6&rotate=30&names=0&solo=cam/yard');
  assert.equal(name, 'kiosk');
  assert.deepEqual(parseSettings(params), settings);
});

test('unknown or missing values take their defaults', () => {
  assert.deepEqual(parseSettings({}), { ...DEFAULT_SETTINGS, cams: [] });
  assert.equal(parseSettings({ grid: '5' }).grid, DEFAULT_SETTINGS.grid);
  assert.equal(parseSettings({ rotate: 'soon' }).rotate, DEFAULT_SETTINGS.rotate);
});

test('a camera listed twice is shown once', () => {
  assert.deepEqual(parseSettings({ cams: 'a,b,a,' }).cams, ['a', 'b']);
});

test('cameras split into pages of the grid size, never zero pages', () => {
  assert.deepEqual(pagesOf(['a', 'b', 'c', 'd', 'e'], 4), [['a', 'b', 'c', 'd'], ['e']]);
  assert.deepEqual(pagesOf([], 4), [[]]);
});

test('moving a camera swaps it with its neighbour and stops at the ends', () => {
  assert.deepEqual(moved(['a', 'b', 'c'], 1, -1), ['b', 'a', 'c']);
  assert.deepEqual(moved(['a', 'b'], 1, 1), ['a', 'b']);
});
