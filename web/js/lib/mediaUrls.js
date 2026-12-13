// URLs for the media endpoints of the JSON API (see docs/API.md). Pure functions, no DOM.

const API_BASE = '/api/v1';
const PATH_SEPARATOR = '/';
const PLAYBACK_FORMAT = 'fmp4';
const DOWNLOAD_FORMAT = 'mp4';
const DOWNLOAD_FLAG = '1';
const PAD_WIDTH = 2;

/** Escapes each segment of a MediaMTX path and keeps the slashes that separate them. */
export function encodePath(path) {
  return path.split(PATH_SEPARATOR).map(encodeURIComponent).join(PATH_SEPARATOR);
}

/** The WHEP endpoint for a live path: POST an SDP offer here. */
export function liveWhepUrl(path) {
  return `${API_BASE}/live/${encodePath(path)}/whep`;
}

/** The recording spans of a path between two RFC 3339 times. Relative to the API base, for api.get. */
export function spansUrl({ path, start, end }) {
  const query = new URLSearchParams({ start, end });
  return `/spans/${encodePath(path)}?${query}`;
}

function playbackQuery({ path, start, duration, format }) {
  return new URLSearchParams({ path, start, duration: String(duration), format });
}

/** A fragmented MP4 stream of a recording from start for duration seconds, for the video element. */
export function playbackUrl({ path, start, duration }) {
  return `${API_BASE}/playback?${playbackQuery({ path, start, duration, format: PLAYBACK_FORMAT })}`;
}

/** The same recording as a plain MP4 file that the browser saves. */
export function downloadUrl({ path, start, duration }) {
  const query = playbackQuery({ path, start, duration, format: DOWNLOAD_FORMAT });
  query.set('download', DOWNLOAD_FLAG);
  return `${API_BASE}/playback?${query}`;
}

function twoDigits(value) {
  return String(value).padStart(PAD_WIDTH, '0');
}

function offsetText(date) {
  const minutesEast = -date.getTimezoneOffset();
  const sign = minutesEast < 0 ? '-' : '+';
  const absolute = Math.abs(minutesEast);
  return `${sign}${twoDigits(Math.floor(absolute / 60))}:${twoDigits(absolute % 60)}`;
}

/** A local date and time as RFC 3339 with its UTC offset, for example 2026-06-15T00:00:00+07:00. */
export function localRfc3339(date) {
  const clock = [date.getHours(), date.getMinutes(), date.getSeconds()].map(twoDigits).join(':');
  const day = [date.getFullYear(), twoDigits(date.getMonth() + 1), twoDigits(date.getDate())].join('-');
  return `${day}T${clock}${offsetText(date)}`;
}

/** Local midnight at the start and at the end of a day given as YYYY-MM-DD, as RFC 3339 strings. */
export function dayBounds(day) {
  const [year, month, date] = day.split('-').map(Number);
  const dayStart = new Date(year, month - 1, date);
  const dayEnd = new Date(year, month - 1, date + 1);
  return { start: localRfc3339(dayStart), end: localRfc3339(dayEnd), startMs: dayStart.getTime(), endMs: dayEnd.getTime() };
}
