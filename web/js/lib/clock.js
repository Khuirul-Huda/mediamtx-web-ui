// Local clock and day helpers for the recordings timeline. Pure functions, no DOM.
const PAD_WIDTH = 2;
const DAY_PATTERN = /^\d{4}-\d{2}-\d{2}$/;
const RANGE_SEPARATOR = ' – ';
const DAY_OPTIONS = Object.freeze({ weekday: 'long', month: 'long', day: 'numeric' });

const twoDigits = (value) => String(value).padStart(PAD_WIDTH, '0');

/** HH:MM:SS in local time for epoch milliseconds. */
export function formatClock(ms) {
  const date = new Date(ms);
  return [date.getHours(), date.getMinutes(), date.getSeconds()].map(twoDigits).join(':');
}

/** HH:MM in local time, for timeline tick labels. */
export function formatShortClock(ms) {
  const date = new Date(ms);
  return `${twoDigits(date.getHours())}:${twoDigits(date.getMinutes())}`;
}

/** A span's start and end as "HH:MM:SS – HH:MM:SS". */
export function formatSpanRange(startMs, endMs) {
  return `${formatClock(startMs)}${RANGE_SEPARATOR}${formatClock(endMs)}`;
}

/** The local calendar day of epoch milliseconds as YYYY-MM-DD. */
export function dayKey(ms) {
  const date = new Date(ms);
  return [date.getFullYear(), twoDigits(date.getMonth() + 1), twoDigits(date.getDate())].join('-');
}

/** Today's local day as YYYY-MM-DD. */
export function todayDay(nowMs = Date.now()) {
  return dayKey(nowMs);
}

/** True when the text is a calendar day in YYYY-MM-DD form. */
export function isDayKey(text) {
  return typeof text === 'string' && DAY_PATTERN.test(text);
}

/** Shifts a YYYY-MM-DD day by a number of days, in local time. */
export function shiftDay(day, offsetDays) {
  const [year, month, date] = day.split('-').map(Number);
  return dayKey(new Date(year, month - 1, date + offsetDays).getTime());
}

/** A long day name for headings, for example "Monday, June 15". */
export function formatDayTitle(day) {
  const [year, month, date] = day.split('-').map(Number);
  return new Date(year, month - 1, date).toLocaleDateString('en-US', DAY_OPTIONS);
}
