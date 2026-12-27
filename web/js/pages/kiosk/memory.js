// The last wall shown in this browser, so the Kiosk link reopens it.

const STORAGE_KEY = 'mtxui.kiosk';

/** The saved address parameters, or an empty object. */
export function savedParams(storage = globalThis.localStorage) {
  try {
    const hash = storage.getItem(STORAGE_KEY) ?? '';
    const [, query = ''] = hash.split('?');
    return Object.fromEntries(new URLSearchParams(query));
  } catch {
    return {};
  }
}

export function saveHash(hash, storage = globalThis.localStorage) {
  try {
    storage.setItem(STORAGE_KEY, hash);
  } catch {
    // Storage is off: the address bar still holds the wall.
  }
}
