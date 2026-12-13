// Live mode of the watch page: the WHEP player and its status line with a retry button.
import { h, clear } from '../../lib/dom.js';
import { createWhepPlayer, STATUS } from '../../lib/whep.js';

const CONNECTING_TEXT = 'Connecting…';
const LIVE_TEXT = 'Live';
const RETRY_TEXT = 'Retry';
const FAILED_PREFIX = 'Could not play this stream: ';

/** The status line for a player state. */
export function liveStatusText(state) {
  if (state.status === STATUS.CONNECTING) {
    return CONNECTING_TEXT;
  }
  if (state.status === STATUS.LIVE) {
    return state.rttMs === null || state.rttMs === undefined ? LIVE_TEXT : `${LIVE_TEXT} · ${state.rttMs} ms`;
  }
  if (state.status === STATUS.FAILED) {
    return `${FAILED_PREFIX}${state.message}`;
  }
  return '';
}

/**
 * Mounts the live player for path into host, starts it, and returns {stop}. The video
 * element is shared with the page; the status line and retry button go into host.
 */
export function mountLive({ video, path, host }) {
  const status = h('p', { class: 'live-status', role: 'status', 'aria-live': 'polite' });
  const retry = h('button', { type: 'button', class: 'btn btn-tonal', hidden: true, onClick: () => player.start() }, RETRY_TEXT);
  const player = createWhepPlayer({
    video,
    path,
    onState: (state) => {
      status.textContent = liveStatusText(state);
      retry.hidden = state.status !== STATUS.FAILED;
    },
  });
  clear(host);
  host.append(status, retry);
  player.start();
  return { stop: () => player.stop() };
}
