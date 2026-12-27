// What a kiosk shows, kept in its address so a reload or a shared link gives the same wall:
// #/kiosk?cams=cam/gate,cam/yard&grid=4&rotate=10&names=1&solo=cam/gate. Pure functions, no DOM.

export const GRIDS = Object.freeze([1, 4, 6, 9]);
export const ROTATIONS = Object.freeze([0, 10, 30]);
export const DEFAULT_SETTINGS = Object.freeze({ cams: [], grid: 4, rotate: 0, names: true, solo: '' });
const KIOSK_HASH = '#/kiosk';
const LIST_SEPARATOR = ',';
const NAMES_OFF = '0';
const NAMES_ON = '1';

function oneOf(choices, text, fallback) {
  const value = Number(text);
  return text !== undefined && choices.includes(value) ? value : fallback;
}

/** The settings in the address parameters; anything missing or unknown takes its default. */
export function parseSettings(params) {
  const cams = (params.cams ?? '').split(LIST_SEPARATOR).filter(Boolean);
  return {
    cams: [...new Set(cams)],
    grid: oneOf(GRIDS, params.grid, DEFAULT_SETTINGS.grid),
    rotate: oneOf(ROTATIONS, params.rotate, DEFAULT_SETTINGS.rotate),
    names: params.names !== NAMES_OFF,
    solo: params.solo ?? '',
  };
}

/** Slashes are left readable; MediaMTX path names cannot hold the separator. */
function encodePathName(name) {
  return name.split('/').map(encodeURIComponent).join('/');
}

/** The address of a kiosk with these settings. */
export function kioskHash({ cams, grid, rotate, names, solo }) {
  const parts = [`grid=${grid}`, `rotate=${rotate}`, `names=${names ? NAMES_ON : NAMES_OFF}`];
  if (cams.length > 0) {
    parts.unshift(`cams=${cams.map(encodePathName).join(LIST_SEPARATOR)}`);
  }
  if (solo) {
    parts.push(`solo=${encodePathName(solo)}`);
  }
  return `${KIOSK_HASH}?${parts.join('&')}`;
}

/** The camera names split into pages of the grid size; always at least one page. */
export function pagesOf(names, grid) {
  const pages = [];
  for (let start = 0; start < names.length; start += grid) {
    pages.push(names.slice(start, start + grid));
  }
  return pages.length > 0 ? pages : [[]];
}

/** names with the one at index moved one place up (-1) or down (+1). */
export function moved(names, index, step) {
  const target = index + step;
  if (target < 0 || target >= names.length) {
    return names;
  }
  const result = [...names];
  [result[index], result[target]] = [result[target], result[index]];
  return result;
}
