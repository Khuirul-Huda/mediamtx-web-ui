// Formatting helpers for sizes, durations and times. Pure functions, no DOM.

const NO_VALUE = '—';
const BYTE_STEP = 1024;
const BYTE_UNITS = ['B', 'KB', 'MB', 'GB', 'TB'];
const SMALL_VALUE_LIMIT = 10;
const SECONDS_PER_MINUTE = 60;
const SECONDS_PER_HOUR = 3600;
const SECONDS_PER_DAY = 86400;
const JUST_NOW_LIMIT_S = 60;
const MINUTES_LIMIT_S = 45 * SECONDS_PER_MINUTE;
const HOURS_LIMIT_S = 36 * SECONDS_PER_HOUR;
const RELATIVE = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });

function isUsableNumber(value) {
  return Number.isFinite(value) && value >= 0;
}

function scaleBytes(bytes) {
  let value = bytes;
  let unit = 0;
  while (value >= BYTE_STEP && unit < BYTE_UNITS.length - 1) {
    value /= BYTE_STEP;
    unit += 1;
  }
  return { value, unit };
}

/** Formats a byte count as B, KB, MB, GB or TB. */
export function formatBytes(bytes) {
  if (!isUsableNumber(bytes)) {
    return NO_VALUE;
  }
  const { value, unit } = scaleBytes(bytes);
  if (unit === 0) {
    return `${value} B`;
  }
  const digits = value < SMALL_VALUE_LIMIT ? value.toFixed(1) : Math.round(value).toString();
  return `${digits} ${BYTE_UNITS[unit]}`;
}

function durationParts(totalSeconds) {
  const days = Math.floor(totalSeconds / SECONDS_PER_DAY);
  const hours = Math.floor((totalSeconds % SECONDS_PER_DAY) / SECONDS_PER_HOUR);
  const minutes = Math.floor((totalSeconds % SECONDS_PER_HOUR) / SECONDS_PER_MINUTE);
  return { days, hours, minutes };
}

function formatLongDuration(totalSeconds) {
  const { days, hours, minutes } = durationParts(totalSeconds);
  if (days > 0) {
    return `${days} d ${hours} h`;
  }
  const minuteText = minutes > 0 ? ` ${minutes} min` : '';
  return `${hours} h${minuteText}`;
}

/** Formats a number of seconds as a short human duration such as "1 h 5 min". */
export function formatDuration(seconds) {
  if (!isUsableNumber(seconds)) {
    return NO_VALUE;
  }
  if (seconds < SECONDS_PER_MINUTE) {
    return `${Math.floor(seconds)} s`;
  }
  if (seconds < SECONDS_PER_HOUR) {
    return `${Math.floor(seconds / SECONDS_PER_MINUTE)} min`;
  }
  return formatLongDuration(seconds);
}

/** Formats a time as "5 minutes ago" relative to now (both as epoch milliseconds). */
export function formatRelative(iso, now = Date.now()) {
  const time = Date.parse(iso);
  if (Number.isNaN(time)) {
    return NO_VALUE;
  }
  const elapsedS = Math.round((time - now) / 1000);
  const ago = -Math.abs(elapsedS);
  if (Math.abs(elapsedS) < JUST_NOW_LIMIT_S) {
    return 'just now';
  }
  if (Math.abs(elapsedS) < MINUTES_LIMIT_S) {
    return RELATIVE.format(Math.round(ago / SECONDS_PER_MINUTE), 'minute');
  }
  if (Math.abs(elapsedS) < HOURS_LIMIT_S) {
    return RELATIVE.format(Math.round(ago / SECONDS_PER_HOUR), 'hour');
  }
  return RELATIVE.format(Math.round(ago / SECONDS_PER_DAY), 'day');
}

/** Formats a time as a local date and clock time, for example "Jun 15, 2026, 10:00 AM". */
export function formatAbsolute(iso) {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return NO_VALUE;
  }
  return date.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}
