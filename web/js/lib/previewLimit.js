// How many live pictures a screen of cameras opens at once. Each one is a WebRTC connection,
// so phones get fewer.

const NARROW_QUERY = '(max-width: 899px)';
const NARROW_LIMIT = 4;
const WIDE_LIMIT = 9;

export function previewLimit(win = window) {
  return win.matchMedia?.(NARROW_QUERY).matches ? NARROW_LIMIT : WIDE_LIMIT;
}
