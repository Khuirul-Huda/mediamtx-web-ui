import { test } from 'node:test';
import assert from 'node:assert/strict';
import { encodePath, liveWhepUrl, spansUrl, playbackUrl, downloadUrl, dayBounds } from '../../js/lib/mediaUrls.js';

test('encodePath keeps the slashes between segments and escapes each segment', () => {
  assert.equal(encodePath('cam/front door?x'), 'cam/front%20door%3Fx');
});

test('liveWhepUrl addresses a nested path under /api/v1/live', () => {
  assert.equal(liveWhepUrl('cam/front'), '/api/v1/live/cam/front/whep');
});

test('spansUrl carries the path segments and an encoded time range', () => {
  const url = new URL(spansUrl({ path: 'cam/front', start: '2026-06-15T00:00:00+07:00', end: '2026-06-16T00:00:00+07:00' }), 'http://x');

  assert.equal(url.pathname, '/spans/cam/front');
  assert.equal(url.searchParams.get('start'), '2026-06-15T00:00:00+07:00');
  assert.equal(url.searchParams.get('end'), '2026-06-16T00:00:00+07:00');
});

test('playbackUrl asks for fmp4 with the clicked start and the span length', () => {
  const url = new URL(playbackUrl({ path: 'cam/front', start: '2026-06-15T10:00:00Z', duration: 90 }), 'http://x');

  assert.equal(url.pathname, '/api/v1/playback');
  assert.equal(url.searchParams.get('path'), 'cam/front');
  assert.equal(url.searchParams.get('start'), '2026-06-15T10:00:00Z');
  assert.equal(url.searchParams.get('duration'), '90');
  assert.equal(url.searchParams.get('format'), 'fmp4');
  assert.equal(url.searchParams.has('download'), false);
});

test('downloadUrl asks for mp4 marked as a download', () => {
  const url = new URL(downloadUrl({ path: 'cam/front', start: '2026-06-15T10:00:00Z', duration: 90 }), 'http://x');

  assert.equal(url.searchParams.get('format'), 'mp4');
  assert.equal(url.searchParams.get('download'), '1');
});

test('dayBounds gives local midnight of the day and of the next day as RFC 3339 with offsets', () => {
  const { start, end } = dayBounds('2026-06-15');

  assert.match(start, /^2026-06-15T00:00:00[+-]\d{2}:\d{2}$/);
  assert.match(end, /^2026-06-16T00:00:00[+-]\d{2}:\d{2}$/);
  assert.equal(Date.parse(end) - Date.parse(start), new Date(2026, 5, 16) - new Date(2026, 5, 15));
});
