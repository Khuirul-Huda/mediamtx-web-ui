// The channel list on the watch page: status rings, a recording dot and a search box.
// Each row is a link, so choosing a channel changes the URL.
import { h, clear } from '../../lib/dom.js';

const SEARCH_LABEL = 'Search channels';
const SEARCH_PLACEHOLDER = 'Search channels';
const EMPTY_TEXT = 'No channels match.';
const INITIALS_COUNT = 2;
const ONLINE_LABEL = 'Live';
const OFFLINE_LABEL = 'Offline';

/** The display name of a path: its channel name, or the path name when it has no channel. */
export function channelName(path) {
  return path.channel?.name || path.name;
}

/** Two capital letters from the first two words of a name, for the status ring. */
export function initialsOf(name) {
  return name.split(/\s+/).filter(Boolean).slice(0, INITIALS_COUNT)
    .map((word) => word[0].toUpperCase()).join('') || '?';
}

/** True when a path matches a search by channel name, path name or source. */
export function matchesSearch(path, query) {
  if (query === '') {
    return true;
  }
  const needle = query.toLowerCase();
  return [channelName(path), path.name, path.channel?.source ?? '']
    .some((text) => text.toLowerCase().includes(needle));
}

function ring(path) {
  const online = path.online === true;
  return h('span', { class: `ring ${online ? 'ring-online' : 'ring-offline'}`, 'aria-hidden': 'true' },
    initialsOf(channelName(path)));
}

function statusText(path) {
  return h('span', { class: `chan-status ${path.online ? 'is-online' : 'is-offline'}` },
    path.online ? ONLINE_LABEL : OFFLINE_LABEL);
}

/** The path in mono before the status, left out when the name shown already is the path. */
function pathBeforeStatus(path) {
  return channelName(path) === path.name ? [] : [h('span', { class: 'mono' }, path.name), ' · '];
}

function channelRow(path, selectedPath, hrefFor) {
  const selected = path.name === selectedPath;
  return h('li', {},
    h('a', { class: 'chan-row', href: hrefFor(path.name), 'aria-current': selected ? 'true' : false },
      ring(path),
      h('span', { class: 'chan-text' },
        h('span', { class: 'chan-name' }, channelName(path)),
        h('span', { class: 'chan-meta' }, ...pathBeforeStatus(path), statusText(path))),
      path.recording ? h('span', { class: 'rec-dot', title: 'Recording', 'aria-label': 'Recording' }) : null));
}

/**
 * Creates the channel list. update({paths, selectedPath}) redraws it; the search box filters
 * the paths already given. hrefFor(name) builds each row's link.
 */
export function renderChannelList({ hrefFor }) {
  const state = { paths: [], selectedPath: '', query: '' };
  const rows = h('ul', { class: 'chan-list', 'aria-label': 'Channel list' });
  const empty = h('p', { class: 'sub chan-empty', hidden: true }, EMPTY_TEXT);
  const search = h('input', {
    type: 'search',
    class: 'chan-search',
    placeholder: SEARCH_PLACEHOLDER,
    'aria-label': SEARCH_LABEL,
    onInput: (event) => {
      state.query = event.currentTarget.value.trim();
      redraw();
    },
  });

  function redraw() {
    const shown = state.paths.filter((path) => matchesSearch(path, state.query));
    clear(rows);
    rows.append(...shown.map((path) => channelRow(path, state.selectedPath, hrefFor)));
    empty.hidden = shown.length > 0 || state.paths.length === 0;
  }

  return {
    element: h('div', { class: 'chan-panel' }, search, rows, empty),
    update({ paths, selectedPath }) {
      state.paths = paths;
      state.selectedPath = selectedPath;
      redraw();
    },
  };
}
