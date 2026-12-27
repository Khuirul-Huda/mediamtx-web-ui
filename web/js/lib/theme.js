// Light or dark. The choice is remembered in this browser; without one the system setting decides.

const STORAGE_KEY = 'mtxui.theme';
const DARK_QUERY = '(prefers-color-scheme: dark)';
export const LIGHT = 'light';
export const DARK = 'dark';

function savedTheme(storage) {
  try {
    const saved = storage?.getItem(STORAGE_KEY);
    return saved === LIGHT || saved === DARK ? saved : null;
  } catch {
    return null;
  }
}

/** The theme to show: the saved one, or the system's. */
export function preferredTheme(win) {
  const saved = savedTheme(win.localStorage);
  if (saved) {
    return saved;
  }
  return win.matchMedia?.(DARK_QUERY).matches ? DARK : LIGHT;
}

/** Puts the preferred theme on the page. */
export function applyTheme(win = window) {
  win.document.documentElement.dataset.theme = preferredTheme(win);
}

/** Switches to the other theme and remembers it. */
export function toggleTheme(win = window) {
  const next = preferredTheme(win) === DARK ? LIGHT : DARK;
  try {
    win.localStorage.setItem(STORAGE_KEY, next);
  } catch {
    // Storage is off in this browser: the choice lasts until the page is reloaded.
  }
  win.document.documentElement.dataset.theme = next;
}
