import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseRange } from '../../js/core/dateRange.js';

// The two fields hold "YYYY-MM-DDTHH:mm" in local time, which is how Date reads a string without an offset.
const FROM = '2026-06-15T09:30';
const TO = '2026-06-15T17:45';

test('parseRange reads both fields as local date-times', () => {
    const { values } = parseRange({ start: FROM, end: TO });

    assert.deepEqual(values, { start: new Date(2026, 5, 15, 9, 30), end: new Date(2026, 5, 15, 17, 45) });
});

test('parseRange asks for the start when the start field is empty', () => {
    assert.deepEqual(parseRange({ start: '', end: TO }), { error: 'Pick a start date and time.' });
});

test('parseRange asks for the end when the end field is empty', () => {
    assert.deepEqual(parseRange({ start: FROM, end: '' }), { error: 'Pick an end date and time.' });
});

test('parseRange asks for the start first when both fields are empty', () => {
    assert.deepEqual(parseRange({ start: '', end: '' }), { error: 'Pick a start date and time.' });
});

test('parseRange treats a field with only blanks as empty', () => {
    assert.equal(parseRange({ start: '   ', end: TO }).error, 'Pick a start date and time.');
});

test('parseRange treats a missing value as empty', () => {
    assert.equal(parseRange({ start: undefined, end: TO }).error, 'Pick a start date and time.');
    assert.equal(parseRange({ start: FROM, end: null }).error, 'Pick an end date and time.');
});

test('parseRange does not read null as the start of 1970', () => {
    assert.equal(parseRange({ start: null, end: TO }).values, undefined);
});

test('parseRange asks again for text that is not a date', () => {
    assert.equal(parseRange({ start: 'next tuesday', end: TO }).error, 'Pick a start date and time.');
    assert.equal(parseRange({ start: FROM, end: '2026-13-45T99:99' }).error, 'Pick an end date and time.');
});

test('parseRange accepts a value that has seconds', () => {
    const { values } = parseRange({ start: '2026-06-15T09:30:15', end: TO });

    assert.deepEqual(values.start, new Date(2026, 5, 15, 9, 30, 15));
});

test('parseRange returns no values alongside an error', () => {
    assert.deepEqual(Object.keys(parseRange({ start: '', end: TO })), ['error']);
});
