import { test } from 'node:test';
import assert from 'node:assert/strict';
import { kindsOf, filterClients } from '../../js/pages/clients/clientFilter.js';
import { summarizeRecordings } from '../../js/pages/storage/summary.js';

const CLIENTS = [
  { kind: 'rtsp', id: '1', remoteAddr: '10.0.0.5:5000', path: 'cam/front' },
  { kind: 'webrtc', id: '2', remoteAddr: '10.0.0.7:4000', path: 'cam/garage' },
  { kind: 'rtsp', id: '3', remoteAddr: '10.0.0.9:5100', path: 'cam/yard' },
];

test('kindsOf lists each protocol present once, in the order first seen', () => {
  assert.deepEqual(kindsOf(CLIENTS), ['rtsp', 'webrtc']);
});

test('filterClients with the all kind and an empty query keeps every client', () => {
  assert.equal(filterClients(CLIENTS, { kind: 'all', query: '' }).length, 3);
});

test('filterClients narrows by kind and by a search over address and path', () => {
  assert.deepEqual(filterClients(CLIENTS, { kind: 'rtsp', query: '' }).map((c) => c.id), ['1', '3']);
  assert.deepEqual(filterClients(CLIENTS, { kind: 'all', query: 'garage' }).map((c) => c.id), ['2']);
  assert.deepEqual(filterClients(CLIENTS, { kind: 'webrtc', query: 'cam/front' }), []);
});

const SEGMENTS = [
  { start: '2026-06-15T10:00:00Z', duration: 3600 },
  { start: '2026-06-14T08:00:00Z', duration: 60 },
  { start: '2026-06-15T12:00:00Z', duration: 30 },
];

test('summarizeRecordings gives count, oldest and newest start and total duration per path', () => {
  const [summary] = summarizeRecordings([{ name: 'cam/front', segments: SEGMENTS }]);

  assert.equal(summary.name, 'cam/front');
  assert.equal(summary.count, 3);
  assert.equal(summary.oldestMs, Date.parse('2026-06-14T08:00:00Z'));
  assert.equal(summary.newestMs, Date.parse('2026-06-15T12:00:00Z'));
  assert.equal(summary.totalSeconds, 3690);
});

test('summarizeRecordings gives an empty path zero segments and no times', () => {
  const [summary] = summarizeRecordings([{ name: 'cam/yard', segments: [] }]);

  assert.equal(summary.count, 0);
  assert.equal(summary.oldestMs, null);
  assert.equal(summary.totalSeconds, 0);
});
