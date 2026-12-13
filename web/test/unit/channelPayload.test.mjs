import { test } from 'node:test';
import assert from 'node:assert/strict';
import { channelValues, changedFields, createBody } from '../../js/pages/paths/channelPayload.js';

const MASKED_SOURCE = 'rtsp://user:********@cam/x';
const SAVED = {
  id: 'c1', name: 'Front door', path: 'cam/front', source: MASKED_SOURCE, description: '', record: true,
};

test('editing only the name sends a body without source', () => {
  const values = { ...channelValues(SAVED), name: 'Front porch' };

  assert.deepEqual(changedFields(channelValues(SAVED), values), { name: 'Front porch' });
});

test('an untouched masked source is not sent back in a patch', () => {
  const values = channelValues(SAVED);

  assert.deepEqual(changedFields(channelValues(SAVED), values), {});
  assert.equal('source' in changedFields(channelValues(SAVED), values), false);
});

test('a source the operator typed is sent in the patch', () => {
  const values = { ...channelValues(SAVED), source: 'rtsp://cam2/live' };

  assert.deepEqual(changedFields(channelValues(SAVED), values), { source: 'rtsp://cam2/live' });
});

test('a channel without a source reads its source as an empty string', () => {
  assert.equal(channelValues({ ...SAVED, source: null }).source, '');
});

test('a new channel sends source only when one was given', () => {
  const base = { name: 'Garage', path: 'cam/garage', source: '', description: '', record: false };

  assert.deepEqual(createBody(base), { name: 'Garage', path: 'cam/garage', description: '', record: false });
  assert.deepEqual(createBody({ ...base, source: 'rtsp://x' }).source, 'rtsp://x');
});

test('changing only the extra settings sends only extra in the patch', () => {
  const saved = { ...SAVED, extra: { maxReaders: 2 } };
  const values = { ...channelValues(saved), extra: { maxReaders: 4 } };

  assert.deepEqual(changedFields(channelValues(saved), values), { extra: { maxReaders: 4 } });
});

test('unchanged extra settings are not sent in a patch', () => {
  const saved = { ...SAVED, extra: { maxReaders: 2 } };

  assert.deepEqual(changedFields(channelValues(saved), channelValues(saved)), {});
});

test('a new channel sends extra only when some were given', () => {
  const base = { name: 'Garage', path: 'cam/garage', source: 'rtsp://x', description: '', record: false, extra: {} };

  assert.equal('extra' in createBody(base), false);
  assert.deepEqual(createBody({ ...base, extra: { runOnInit: 'id' } }).extra, { runOnInit: 'id' });
});
