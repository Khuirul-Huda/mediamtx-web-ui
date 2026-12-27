// A kiosk screen that is signed out should come back to the same view after signing in.
// Only kiosk addresses are remembered, so this can never send anyone anywhere else.

const STORAGE_KEY = 'mtxui.return';
const KIOSK_PREFIX = '#/kiosk';

/** Remembers hash when it is a kiosk address. */
export function rememberReturn(hash, storage = globalThis.sessionStorage) {
  if (!String(hash).startsWith(KIOSK_PREFIX)) {
    return;
  }
  try {
    storage.setItem(STORAGE_KEY, hash);
  } catch {
    // Storage is off: signing in goes to the home screen.
  }
}

/** The remembered kiosk address, forgotten by this call; null when there is none. */
export function takeReturn(storage = globalThis.sessionStorage) {
  try {
    const hash = storage.getItem(STORAGE_KEY);
    storage.removeItem(STORAGE_KEY);
    return hash?.startsWith(KIOSK_PREFIX) ? hash : null;
  } catch {
    return null;
  }
}
