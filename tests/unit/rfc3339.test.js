import { test } from 'node:test';
import assert from 'node:assert/strict';
import { toMicros } from '../../dev/rfc3339.js';

const wholeSecondMicros = (isoSeconds) => BigInt(Date.parse(isoSeconds)) * 1000n;

test('keeps the microseconds that Date would round away', () => {
    assert.equal(toMicros('2026-06-15T03:00:00.123456Z'), wholeSecondMicros('2026-06-15T03:00:00Z') + 123456n);
});

test('treats a timestamp without a fraction as a whole second', () => {
    assert.equal(toMicros('2026-06-15T03:00:00Z'), wholeSecondMicros('2026-06-15T03:00:00Z'));
});

test('pads short fractions: .5 is half a second', () => {
    assert.equal(toMicros('2026-06-15T03:00:00.5Z'), wholeSecondMicros('2026-06-15T03:00:00Z') + 500000n);
});

test('ignores digits finer than a microsecond', () => {
    assert.equal(toMicros('2026-06-15T03:00:00.1234567Z'), toMicros('2026-06-15T03:00:00.123456Z'));
});

test('applies a UTC offset', () => {
    assert.equal(toMicros('2026-06-15T05:00:00+02:00'), toMicros('2026-06-15T03:00:00Z'));
});

test('orders timestamps one microsecond apart', () => {
    assert.ok(toMicros('2026-06-15T03:00:00.000001Z') > toMicros('2026-06-15T03:00:00.000000Z'));
});

test('returns null for text that is not an RFC 3339 timestamp', () => {
    for (const text of ['garbage', '', undefined, '2026-06-15', '2026-06-15T03:00:00', '2026-13-45T00:00:00Z']) {
        assert.equal(toMicros(text), null, String(text));
    }
});
