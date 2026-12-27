// The camera cards on the channels page and the summary above them. The channel's source is
// shown as the server returns it: its password is already masked.
import { h } from '../../lib/dom.js';
import { formatBytes } from '../../lib/format.js';
import { createKeyedList } from '../../lib/keyedList.js';
import { createPreview } from '../../lib/preview.js';
import { channelName, initialsOf } from '../watch/channelList.js';
import { studioHash } from '../watch/selection.js';

const LIST_LABEL = 'Channels';
const NO_VALUE = '—';
const ONLINE_TEXT = 'Online';
const OFFLINE_TEXT = 'Offline';
const WATCH_LABEL = 'Watch';
const EDIT_LABEL = 'Edit';
const DELETE_LABEL = 'Delete';
const RECORDING_TEXT = 'Recording';
const TRAFFIC_LABELS = ['Viewers', 'Traffic in', 'Traffic out'];

/** "3 paths · 2 online" for the page summary. */
export function summaryText(items) {
  const online = items.filter((item) => item.online).length;
  return `${items.length} ${items.length === 1 ? 'path' : 'paths'} · ${online} online`;
}

function traffic(item) {
  const values = [String(item.readerCount ?? 0), formatBytes(item.inboundBytes), formatBytes(item.outboundBytes)];
  return TRAFFIC_LABELS.flatMap((label, index) => [h('div', {}, h('dt', {}, label), h('dd', {}, values[index]))]);
}

function pills(item) {
  return [
    h('span', { class: `pill ${item.online ? 'pill-ok' : 'pill-role-viewer'}` }, item.online ? ONLINE_TEXT : OFFLINE_TEXT),
    item.recording ? h('span', { class: 'pill pill-rec' }, RECORDING_TEXT) : null,
  ];
}

/** The text of a card: name, path, description and where the video comes from. */
function identity(item) {
  const { channel } = item;
  return [
    h('h2', { class: 'card-name' }, channelName(item)),
    h('span', { class: 'mono sub' }, item.name),
    channel?.description ? h('span', { class: 'sub' }, channel.description) : null,
    h('span', { class: 'sub' }, item.source?.type || NO_VALUE),
    channel?.source ? h('span', { class: 'mono sub source-url' }, channel.source) : null,
  ].filter(Boolean);
}

/** The buttons of a card. actions ({onEdit, onDelete}) are given only to operators. */
function buttons(path, actions) {
  const watch = h('a', { class: 'btn btn-tonal', href: studioHash(path.name) }, WATCH_LABEL);
  if (!actions || !path.channel) {
    return [watch];
  }
  return [watch,
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => actions.onEdit(path.channel) }, EDIT_LABEL),
    h('button', { type: 'button', class: 'btn btn-danger', onClick: () => actions.onDelete(path.channel) }, DELETE_LABEL)];
}

function createCard({ pool, actions }, first) {
  const preview = createPreview({ pool, path: first.name });
  const badges = h('div', { class: 'card-badges' });
  const info = h('div', { class: 'card-info' });
  const stats = h('dl', { class: 'card-stats' });
  const tools = h('div', { class: 'tools' });
  const element = h('li', { class: 'channel-card' },
    h('div', { class: 'card-picture' }, preview.element, badges), info, stats, tools);
  let shownChannel = null;
  return {
    element,
    update(item) {
      badges.replaceChildren(...pills(item).filter(Boolean));
      info.replaceChildren(...identity(item));
      stats.replaceChildren(...traffic(item));
      // Buttons are rebuilt only when the channel changes, so keyboard focus is not lost.
      const channelKey = JSON.stringify(item.channel);
      if (channelKey !== shownChannel) {
        shownChannel = channelKey;
        tools.replaceChildren(...buttons(item, actions));
      }
      preview.update({ online: item.online === true, initials: initialsOf(channelName(item)) });
    },
    destroy: preview.destroy,
  };
}

/** Creates the card grid. update(paths) redraws it; destroy() releases the pictures. */
export function createChannelCards({ pool, actions }) {
  const element = h('ul', { class: 'card-grid', 'aria-label': LIST_LABEL });
  const list = createKeyedList({ container: element, keyOf: (item) => item.name,
    create: (item) => createCard({ pool, actions }, item) });
  return { element, update: list.update, destroy: list.destroy };
}
