// The grid of camera tiles. A tile that leaves the screen releases its connection; a tile whose
// picture fails tries again.
import { h } from '../../lib/dom.js';
import { createKeyedList } from '../../lib/keyedList.js';
import { createPreview } from '../../lib/preview.js';
import { STATUS } from '../../lib/whep.js';
import { channelName, initialsOf } from '../watch/channelList.js';

const RETRY_MS = 5000;
const LIST_LABEL = 'Cameras on screen';
const CONNECTING_TEXT = 'Connecting…';
const FAILED_TEXT = 'No picture. Trying again…';
const OFFLINE_TEXT = 'Offline';
const RECORDING_LABEL = 'Recording';

function createTile({ pool, onSelect, onFailed }, first) {
  const status = h('span', { class: 'tile-status' });
  const name = h('span', { class: 'tile-name' });
  const dot = h('span', { class: 'rec-dot', title: RECORDING_LABEL, 'aria-label': RECORDING_LABEL, hidden: true });
  let retryTimer = null;
  let playerState = STATUS.CONNECTING;
  let online = false;

  function drawStatus() {
    const texts = { [STATUS.CONNECTING]: CONNECTING_TEXT, [STATUS.FAILED]: FAILED_TEXT };
    status.textContent = online ? texts[playerState] ?? '' : OFFLINE_TEXT;
  }

  const preview = createPreview({ pool, path: first.name, onState: (state) => {
    playerState = state.status;
    drawStatus();
    clearTimeout(retryTimer);
    if (state.status === STATUS.FAILED) {
      onFailed();
      retryTimer = setTimeout(() => preview.retry(), RETRY_MS);
    }
  } });
  const element = h('li', { class: 'tile' },
    h('button', { type: 'button', class: 'tile-button', onClick: () => onSelect(first.name) },
      preview.element, status, h('span', { class: 'tile-label' }, dot, name)));

  return {
    element,
    update(item) {
      online = item.online === true;
      name.textContent = channelName(item);
      dot.hidden = item.recording !== true;
      preview.update({ online, initials: initialsOf(channelName(item)) });
      drawStatus();
    },
    destroy() {
      clearTimeout(retryTimer);
      preview.destroy();
    },
  };
}

/**
 * Creates the wall. update(items, {grid}) shows these path items in a grid of that size;
 * onSelect(name) is called for a tapped tile and onFailed() when a picture fails.
 */
export function createWall({ pool, onSelect, onFailed }) {
  const element = h('ul', { class: 'wall', 'aria-label': LIST_LABEL });
  const tiles = createKeyedList({ container: element, keyOf: (item) => item.name,
    create: (item) => createTile({ pool, onSelect, onFailed }, item) });
  return {
    element,
    update(items, { grid }) {
      element.dataset.grid = String(grid);
      tiles.update(items);
    },
    destroy: tiles.destroy,
  };
}
