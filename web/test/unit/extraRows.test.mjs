import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  parseExtraValue, valueText, rowsFromExtras, extrasFromRows, sameExtras,
} from '../../js/pages/paths/extraRows.js';

test('a value that parses as JSON keeps its type', () => {
  assert.equal(parseExtraValue('5'), 5);
  assert.equal(parseExtraValue('true'), true);
  assert.deepEqual(parseExtraValue('["a"]'), ['a']);
});

test('a value that is not JSON is kept as text', () => {
  assert.equal(parseExtraValue('ffmpeg -i rtsp://cam/x'), 'ffmpeg -i rtsp://cam/x');
});

test('a text value that would parse as another type is shown quoted so it round-trips', () => {
  assert.equal(valueText('5'), '"5"');
  assert.equal(parseExtraValue(valueText('5')), '5');
  assert.equal(valueText('echo hi'), 'echo hi');
});

test('extras become rows and back without changing their values', () => {
  const extras = { runOnInit: 'echo hi', maxReaders: 3, record: true, tags: ['a'], note: '5' };

  const rows = rowsFromExtras(extras);

  assert.deepEqual(extrasFromRows(rows), extras);
});

test('a row with a blank key is left out', () => {
  assert.deepEqual(extrasFromRows([{ key: ' ', text: 'x' }, { key: 'maxReaders', text: '2' }]), { maxReaders: 2 });
});

test('sameExtras ignores key order and reports a changed value', () => {
  assert.equal(sameExtras({ a: 1, b: 'x' }, { b: 'x', a: 1 }), true);
  assert.equal(sameExtras({ a: 1 }, { a: 2 }), false);
  assert.equal(sameExtras({}, {}), true);
});
