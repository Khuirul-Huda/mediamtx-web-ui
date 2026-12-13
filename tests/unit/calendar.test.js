import { test } from 'node:test';
import assert from 'node:assert/strict';
import { shiftMonth } from '../../js/core/calendar.js';

// Dates are built and read in local time, the way the calendar does, so the tests hold in any timezone.
const JANUARY = 0;
const FEBRUARY = 1;
const MARCH = 2;
const APRIL = 3;
const NOVEMBER = 10;
const DECEMBER = 11;

const MONTHS_IN_YEAR = 12;
// A common year, a leap year, and a century year that is not a leap year: February has 28 or 29 days.
const YEARS_TESTED = [2026, 2028, 2100];

const monthsInYear = Array.from({ length: MONTHS_IN_YEAR }, (_, month) => month);
const nextMonthOf = (month) => (month + 1) % MONTHS_IN_YEAR;
const previousMonthOf = (month) => (month + MONTHS_IN_YEAR - 1) % MONTHS_IN_YEAR;

const daysInMonth = (year, month) => new Date(year, month + 1, 0).getDate();
const daysOf = (year, month) => Array.from({ length: daysInMonth(year, month) }, (_, index) => new Date(year, month, index + 1));
const everyDayTested = YEARS_TESTED.flatMap((year) => monthsInYear.flatMap((month) => daysOf(year, month)));

function assertMonth(date, { year, month }) {
    assert.deepEqual({ year: date.getFullYear(), month: date.getMonth() }, { year, month });
}

test('shiftMonth steps to the next month within a year', () => {
    assertMonth(shiftMonth(new Date(2026, MARCH, 10), 1), { year: 2026, month: APRIL });
});

test('shiftMonth steps to the previous month within a year', () => {
    assertMonth(shiftMonth(new Date(2026, MARCH, 10), -1), { year: 2026, month: FEBRUARY });
});

test('shiftMonth goes from December into January of the next year', () => {
    assertMonth(shiftMonth(new Date(2026, DECEMBER, 15), 1), { year: 2027, month: JANUARY });
});

test('shiftMonth goes from January into December of the previous year', () => {
    assertMonth(shiftMonth(new Date(2026, JANUARY, 15), -1), { year: 2025, month: DECEMBER });
});

test('shiftMonth does not skip February when stepping forward from January 31', () => {
    assertMonth(shiftMonth(new Date(2026, JANUARY, 31), 1), { year: 2026, month: FEBRUARY });
});

test('shiftMonth does not skip February in a leap year either', () => {
    assertMonth(shiftMonth(new Date(2028, JANUARY, 31), 1), { year: 2028, month: FEBRUARY });
});

test('shiftMonth reaches February, not March again, when stepping back from March 31', () => {
    assertMonth(shiftMonth(new Date(2026, MARCH, 31), -1), { year: 2026, month: FEBRUARY });
});

test('shiftMonth steps from every day of every month to the neighbouring month', () => {
    for (const from of everyDayTested) {
        const where = from.toDateString();

        assert.equal(shiftMonth(from, 1).getMonth(), nextMonthOf(from.getMonth()), `forward from ${where}`);
        assert.equal(shiftMonth(from, -1).getMonth(), previousMonthOf(from.getMonth()), `back from ${where}`);
    }
});

test('shiftMonth lands on the first day of the month it reaches', () => {
    assert.equal(shiftMonth(new Date(2026, JANUARY, 31), 1).getDate(), 1);
    assert.equal(shiftMonth(new Date(2026, MARCH, 31), -1).getDate(), 1);
});

test('shiftMonth can move several months at once, across years', () => {
    assertMonth(shiftMonth(new Date(2026, NOVEMBER, 30), 3), { year: 2027, month: FEBRUARY });
    assertMonth(shiftMonth(new Date(2026, FEBRUARY, 28), -14), { year: 2024, month: DECEMBER });
});

test('shiftMonth by zero stays in the same month', () => {
    assertMonth(shiftMonth(new Date(2026, MARCH, 31), 0), { year: 2026, month: MARCH });
});

test('shiftMonth leaves the date it was given untouched', () => {
    const from = new Date(2026, JANUARY, 31);

    shiftMonth(from, 1);

    assert.deepEqual([from.getFullYear(), from.getMonth(), from.getDate()], [2026, JANUARY, 31]);
});
