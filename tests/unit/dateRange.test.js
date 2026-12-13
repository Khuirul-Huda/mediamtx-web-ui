import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseRange, dayBounds, toInputValue } from '../../js/core/dateRange.js';

// The two fields hold "YYYY-MM-DDTHH:mm" in local time, which is how Date reads a string without an offset.
const FROM = '2026-06-15T09:30';
const TO = '2026-06-15T17:45';

test('parseRange reads the start field as the first instant of its minute', () => {
    const { values } = parseRange({ start: FROM, end: TO });

    assert.deepEqual(values.start, new Date(2026, 5, 15, 9, 30, 0, 0));
});

test('parseRange reads the end field as the last instant of its minute, since the field cannot say more', () => {
    const { values } = parseRange({ start: FROM, end: TO });

    assert.deepEqual(values.end, new Date(2026, 5, 15, 17, 45, 59, 999));
});

test('parseRange keeps the seconds of a start that has them', () => {
    const { values } = parseRange({ start: '2026-06-15T09:30:15', end: TO });

    assert.deepEqual(values.start, new Date(2026, 5, 15, 9, 30, 15));
});

test('parseRange ends an end that has seconds in the last instant of its minute too', () => {
    const { values } = parseRange({ start: FROM, end: '2026-06-15T17:45:10' });

    assert.deepEqual(values.end, new Date(2026, 5, 15, 17, 45, 59, 999));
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

test('parseRange returns no values alongside an error', () => {
    assert.deepEqual(Object.keys(parseRange({ start: '', end: TO })), ['error']);
});

// The browser's timezone is the user's, so these run in several: with and without daylight saving time,
// ahead of and behind UTC, with a half-hour offset, and far enough ahead that the local date is not the UTC date.
const ZONES = ['UTC', 'America/New_York', 'Asia/Kolkata', 'Pacific/Auckland', 'Pacific/Kiritimati'];

function inEachZone(name, check) {
    for (const zone of ZONES) {
        test(`${name} (${zone})`, () => {
            const before = process.env.TZ;
            process.env.TZ = zone;
            try {
                check();
            } finally {
                if (before === undefined) delete process.env.TZ;
                else process.env.TZ = before;
            }
        });
    }
}

inEachZone('dayBounds runs from midnight to the last millisecond of the day', () => {
    const { start, end } = dayBounds(new Date(2026, 5, 15, 10, 30, 12, 345));

    assert.deepEqual(start, new Date(2026, 5, 15, 0, 0, 0, 0));
    assert.deepEqual(end, new Date(2026, 5, 15, 23, 59, 59, 999));
});

inEachZone('dayBounds still ends on the last millisecond of a day that is 23 hours long', () => {
    // 2026-03-08 is the day clocks go forward in the US; elsewhere it is an ordinary day
    const { end } = dayBounds(new Date(2026, 2, 8, 12));

    assert.deepEqual([end.getDate(), end.getHours(), end.getMinutes(), end.getSeconds(), end.getMilliseconds()], [8, 23, 59, 59, 999]);
});

test('dayBounds leaves the date it was given untouched', () => {
    const given = new Date(2026, 5, 15, 10, 30);

    dayBounds(given);

    assert.deepEqual(given, new Date(2026, 5, 15, 10, 30));
});

inEachZone('toInputValue writes the local date and time down to the minute, the way a date-time field holds it', () => {
    assert.equal(toInputValue(new Date(2026, 5, 5, 9, 5, 59, 999)), '2026-06-05T09:05');
    assert.equal(toInputValue(new Date(2026, 11, 31, 23, 59)), '2026-12-31T23:59');
    assert.equal(toInputValue(new Date(2026, 0, 1, 0, 0)), '2026-01-01T00:00');
});

inEachZone('a day written into the fields and read back is the same day, to the last millisecond', () => {
    const { start, end } = dayBounds(new Date(2026, 5, 15, 10, 30));

    const { values } = parseRange({ start: toInputValue(start), end: toInputValue(end) });

    assert.deepEqual(values, { start, end });
});

inEachZone('parseRange reads the fields in the local timezone', () => {
    const { values } = parseRange({ start: '2026-06-15T09:30', end: '2026-06-15T17:45' });

    assert.deepEqual(values, { start: new Date(2026, 5, 15, 9, 30), end: new Date(2026, 5, 15, 17, 45, 59, 999) });
});
