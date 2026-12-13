import { test } from 'node:test';
import assert from 'node:assert/strict';
import { formatBytes, formatDuration, formatRelative, formatAbsolute } from '../../js/lib/format.js';

const NOW = Date.parse('2026-06-15T10:00:00Z');

test('formatBytes shows plain bytes below one kilobyte', () => {
  assert.equal(formatBytes(0), '0 B');
  assert.equal(formatBytes(512), '512 B');
});

test('formatBytes scales to kilobytes and megabytes with one decimal below ten', () => {
  assert.equal(formatBytes(1536), '1.5 KB');
  assert.equal(formatBytes(1048576), '1.0 MB');
});

test('formatBytes returns a dash for negative or non-numeric input', () => {
  assert.equal(formatBytes(-1), '—');
  assert.equal(formatBytes(Number.NaN), '—');
});

test('formatDuration gives seconds, minutes, hours and days', () => {
  assert.equal(formatDuration(45), '45 s');
  assert.equal(formatDuration(180), '3 min');
  assert.equal(formatDuration(3900), '1 h 5 min');
  assert.equal(formatDuration(7200), '2 h');
  assert.equal(formatDuration(90000), '1 d 1 h');
});

test('formatDuration returns a dash for negative input', () => {
  assert.equal(formatDuration(-5), '—');
});

test('formatRelative says just now for a moment ago', () => {
  assert.equal(formatRelative('2026-06-15T09:59:50Z', NOW), 'just now');
});

test('formatRelative counts minutes and hours in the past', () => {
  assert.equal(formatRelative('2026-06-15T09:55:00Z', NOW), '5 minutes ago');
  assert.equal(formatRelative('2026-06-15T07:00:00Z', NOW), '3 hours ago');
});

test('formatAbsolute returns a dash for an invalid time', () => {
  assert.equal(formatAbsolute('not a time'), '—');
});

test('formatAbsolute includes the year for a valid time', () => {
  assert.match(formatAbsolute('2026-06-15T10:00:00Z'), /2026/);
});
