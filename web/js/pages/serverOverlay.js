// The settings mtx-ui changed in MediaMTX, from GET /server/config/overlay. Pure: no DOM.

/** The keys of the global settings that mtx-ui changed. */
export function changedGlobalKeys(items) {
  return new Set((items ?? []).filter((item) => item.scope === 'global').map((item) => item.key));
}

/** The path of the request that restores one global setting to the value it had before mtx-ui changed it. */
export function restorePath(key) {
  return `/server/config/global/${encodeURIComponent(key)}`;
}
