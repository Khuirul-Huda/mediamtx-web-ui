// The camera posters on the home screen. Each is a link into the studio, with a live picture.
import { h } from '../../lib/dom.js';
import { createKeyedList } from '../../lib/keyedList.js';
import { createPreview } from '../../lib/preview.js';
import { channelName, initialsOf } from './channelList.js';
import { studioHash } from './selection.js';

const LIST_LABEL = 'Channel list';
const ONLINE_LABEL = 'Live';
const OFFLINE_LABEL = 'Offline';
const RECORDING_LABEL = 'Recording';

/** The path in mono before the status, left out when the name shown already is the path. */
function metaNodes(path) {
  const before = channelName(path) === path.name ? [] : [h('span', { class: 'mono' }, path.name), ' · '];
  const status = h('span', { class: `chan-status ${path.online ? 'is-online' : 'is-offline'}` },
    path.online ? ONLINE_LABEL : OFFLINE_LABEL);
  return [...before, status];
}

function createPoster(pool, path) {
  const preview = createPreview({ pool, path: path.name });
  const name = h('span', { class: 'poster-name' });
  const meta = h('span', { class: 'poster-meta' });
  const dot = h('span', { class: 'rec-dot', title: RECORDING_LABEL, 'aria-label': RECORDING_LABEL, hidden: true });
  const element = h('li', {},
    h('a', { class: 'chan-row poster', href: studioHash(path.name) },
      preview.element,
      h('span', { class: 'poster-text' }, name, meta),
      dot));
  return {
    element,
    update(item) {
      name.textContent = channelName(item);
      meta.replaceChildren(...metaNodes(item));
      dot.hidden = item.recording !== true;
      preview.update({ online: item.online === true, initials: initialsOf(channelName(item)) });
    },
    destroy: preview.destroy,
  };
}

/** Creates the poster grid. update(paths) redraws it; destroy() releases the pictures. */
export function createPosters({ pool }) {
  const element = h('ul', { class: 'poster-grid', 'aria-label': LIST_LABEL });
  const list = createKeyedList({ container: element, keyOf: (path) => path.name, create: (path) => createPoster(pool, path) });
  return { element, update: list.update, destroy: list.destroy };
}
