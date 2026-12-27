// The home screen's filters and featured camera, and the clip marks on the recordings timeline.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { FILTERS, featuredPath, filterPaths, neighbourName } from '../../js/pages/watch/filters.js';
import { clipBetween } from '../../js/pages/watch/clipBar.js';

const PATHS = [
  { name: 'a', online: false, recording: false },
  { name: 'b', online: true, recording: false },
  { name: 'c', online: true, recording: true },
];
const names = (paths) => paths.map((path) => path.name);
const filter = (id) => FILTERS.find((entry) => entry.id === id);

test('each tab keeps its own cameras', () => {
  assert.deepEqual(names(filterPaths(PATHS, filter('all'))), ['a', 'b', 'c']);
  assert.deepEqual(names(filterPaths(PATHS, filter('live'))), ['b', 'c']);
  assert.deepEqual(names(filterPaths(PATHS, filter('recording'))), ['c']);
  assert.deepEqual(names(filterPaths(PATHS, filter('offline'))), ['a']);
});

test('the featured camera is the chosen one, else the first that is live', () => {
  assert.equal(featuredPath(PATHS, 'c').name, 'c');
  assert.equal(featuredPath(PATHS, 'gone').name, 'b');
  assert.equal(featuredPath([], 'gone'), null);
});

test('the arrows go round the cameras', () => {
  assert.equal(neighbourName(PATHS, 'c', 1), 'a');
  assert.equal(neighbourName(PATHS, 'a', -1), 'c');
  assert.equal(neighbourName([], 'a', 1), '');
});

const SPANS = [{ startMs: 1_000, endMs: 61_000 }, { startMs: 90_000, endMs: 120_000 }];

test('a clip inside one recording has its start and length', () => {
  assert.deepEqual(clipBetween({ startMs: 5_000, endMs: 20_000, spans: SPANS }), { startMs: 5_000, seconds: 15 });
});

test('a clip across a gap, backwards or with one mark is refused with the reason', () => {
  assert.match(clipBetween({ startMs: 50_000, endMs: 100_000, spans: SPANS }).problem, /same recording/);
  assert.match(clipBetween({ startMs: 20_000, endMs: 5_000, spans: SPANS }).problem, /after the start/);
  assert.match(clipBetween({ startMs: 5_000, endMs: null, spans: SPANS }).problem, /set the end/);
  assert.match(clipBetween({ startMs: null, endMs: null, spans: SPANS }).problem, /Play to a moment/);
});
