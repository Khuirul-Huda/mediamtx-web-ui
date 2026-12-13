// Table rows and summary text for the paths page. The channel's source is shown as the
// server returns it: its password is already masked.
import { h } from '../../lib/dom.js';
import { formatBytes } from '../../lib/format.js';

const NO_VALUE = '—';
const ONLINE_TEXT = 'Online';
const OFFLINE_TEXT = 'Offline';
const EDIT_LABEL = 'Edit';
const DELETE_LABEL = 'Delete';
const RECORDING_LABEL = 'Recording';

/** "3 paths · 2 online" for the page summary. */
export function summaryText(items) {
  const online = items.filter((item) => item.online).length;
  return `${items.length} ${items.length === 1 ? 'path' : 'paths'} · ${online} online`;
}

/** The source cell: the source type, with the channel's masked source URL under it when there is one. */
function sourceCell(item) {
  const type = item.source?.type || NO_VALUE;
  const lines = [h('span', {}, type)];
  if (item.channel?.source) {
    lines.push(h('span', { class: 'mono sub source-url' }, item.channel.source));
  }
  return h('td', {}, h('div', { class: 'stack path-name' }, ...lines));
}

function stateCell(item) {
  return h('span', { class: `pill ${item.online ? 'pill-ok' : 'pill-role-viewer'}` }, item.online ? ONLINE_TEXT : OFFLINE_TEXT);
}

function nameCell(item) {
  const cell = [h('strong', {}, item.channel?.name || item.name), h('span', { class: 'mono sub' }, item.name)];
  if (item.channel?.description) {
    cell.push(h('span', { class: 'sub' }, item.channel.description));
  }
  return h('td', {}, h('div', { class: 'stack path-name' }, ...cell));
}

function actionCell(item, { onEdit, onDelete }) {
  if (!item.channel) {
    return h('td', {});
  }
  return h('td', {}, h('div', { class: 'row-end' },
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => onEdit(item.channel) }, EDIT_LABEL),
    h('button', { type: 'button', class: 'btn btn-danger', onClick: () => onDelete(item.channel) }, DELETE_LABEL)));
}

/** One table row for a path. actions ({onEdit, onDelete}) are given only to operators. */
export function pathRow(item, actions) {
  return h('tr', {},
    nameCell(item),
    sourceCell(item),
    h('td', {}, stateCell(item)),
    h('td', {}, String(item.readerCount ?? 0)),
    h('td', {}, formatBytes(item.inboundBytes)),
    h('td', {}, formatBytes(item.outboundBytes)),
    h('td', {}, item.recording ? h('span', { class: 'rec-dot', title: RECORDING_LABEL, 'aria-label': RECORDING_LABEL }) : ''),
    actions ? actionCell(item, actions) : null);
}
