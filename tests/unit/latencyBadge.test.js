import { test } from 'node:test';
import assert from 'node:assert/strict';
import { describeLatency, LATENCY_UNREACHABLE } from '../../js/core/latencyBadge.js';

const GOOD = 'latency-good';
const MEDIUM = 'latency-medium';
const BAD = 'latency-bad';
const UNKNOWN = 'latency-unknown';

test('a channel that has not been measured yet shows dots in the unknown colour', () => {
    assert.deepEqual(describeLatency(null), { className: UNKNOWN, text: '...' });
});

test('a channel that could not be reached shows N/A in the unknown colour', () => {
    assert.deepEqual(describeLatency(LATENCY_UNREACHABLE), { className: UNKNOWN, text: 'N/A' });
});

test('any negative reading counts as unreachable, not only the one the app records', () => {
    assert.deepEqual(describeLatency(-250), { className: UNKNOWN, text: 'N/A' });
});

test('a reading of zero is a real answer, not an unknown', () => {
    assert.deepEqual(describeLatency(0), { className: GOOD, text: '0ms' });
});

test('is good below 100 ms and medium from 100 ms', () => {
    assert.equal(describeLatency(99).className, GOOD);
    assert.equal(describeLatency(100).className, MEDIUM);
});

test('is medium below 300 ms and bad from 300 ms', () => {
    assert.equal(describeLatency(299).className, MEDIUM);
    assert.equal(describeLatency(300).className, BAD);
});

test('stays bad however slow the answer was', () => {
    assert.equal(describeLatency(4999).className, BAD);
    assert.equal(describeLatency(60_000).className, BAD);
});

test('writes a reading in milliseconds', () => {
    assert.equal(describeLatency(42).text, '42ms');
    assert.equal(describeLatency(1234).text, '1234ms');
});

test('records an unreachable channel as a negative number, which no real reading can be', () => {
    assert.ok(LATENCY_UNREACHABLE < 0);
});
