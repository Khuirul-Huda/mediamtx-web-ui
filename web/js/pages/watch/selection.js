// What the watch page shows is in its address: #/watch?path=&mode=&day=. Without a path it is
// the home screen.
import { isDayKey, todayDay } from '../../lib/clock.js';

export const MODE_LIVE = 'live';
export const MODE_RECORDINGS = 'recordings';
export const HOME_HASH = '#/watch';

/** The page selection from the URL parameters: a path, a mode (live by default) and a day. */
export function selectionFrom(params, nowMs = Date.now()) {
  return {
    path: params.path ?? '',
    mode: params.mode === MODE_RECORDINGS ? MODE_RECORDINGS : MODE_LIVE,
    day: isDayKey(params.day) ? params.day : todayDay(nowMs),
  };
}

/** The hash for a selection. */
export function watchHash(selection) {
  const query = new URLSearchParams({ path: selection.path, mode: selection.mode, day: selection.day });
  return `${HOME_HASH}?${query}`;
}

/** The hash that opens one path in the studio, live unless another mode is given. */
export function studioHash(path, mode = MODE_LIVE) {
  return watchHash({ path, mode, day: todayDay() });
}
