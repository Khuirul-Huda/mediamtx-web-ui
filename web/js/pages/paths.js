// Paths page: every MediaMTX path with its state and traffic. Operators can add, edit and
// delete channels; viewers only see the list. Live changes arrive on the events stream.
import { h, clear, confirmDialog } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { createEventStream } from '../lib/events.js';
import { roleAtLeast } from '../router.js';
import { openChannelSheet } from './paths/channelSheet.js';
import { pathRow, summaryText } from './paths/pathRows.js';

const EVENTS_PATH = '/api/v1/events';
const SEARCH_LABEL = 'Search paths';
const ADD_LABEL = 'Add channel';
const EMPTY_TEXT = 'No paths match.';
const DELETE_TITLE_PREFIX = 'Delete ';
const DELETE_MESSAGE = 'The channel is removed and its path is no longer recorded. Viewers lose the stream.';
const DELETE_CONFIRM = 'Delete channel';
const COLUMNS = ['Channel', 'Source', 'State', 'Viewers', 'Traffic in', 'Traffic out', 'Recording'];
const ACTION_COLUMN = 'Actions';

function matchesQuery(item, query) {
  if (query === '') {
    return true;
  }
  const needle = query.toLowerCase();
  return [item.name, item.channel?.name ?? ''].some((text) => text.toLowerCase().includes(needle));
}

function reloadPaths(view) {
  return view.context.api.get('/paths').then(({ items }) => applyItems(view, items));
}

function applyItems(view, items) {
  view.items = items;
  view.summary.textContent = summaryText(items);
  drawRows(view);
}

function drawRows(view) {
  const shown = view.items.filter((item) => matchesQuery(item, view.query));
  clear(view.body);
  view.body.append(...shown.map((item) => pathRow(item, view.actions)));
  view.empty.hidden = shown.length > 0;
}

function deleteChannel(view, channel) {
  confirmDialog({
    title: `${DELETE_TITLE_PREFIX}${channel.name}?`,
    message: DELETE_MESSAGE,
    confirmLabel: DELETE_CONFIRM,
    onConfirm: async () => {
      try {
        await view.context.api.del(`/channels/${channel.id}`);
        await reloadPaths(view);
      } catch (err) {
        view.context.toast(err.message, 'error');
      }
    },
  });
}

function addSheet(view) {
  openChannelSheet({ api: view.context.api, toast: view.context.toast, admin: isAdmin(view), onSaved: () => reloadPaths(view) });
}

function editSheet(view, channel) {
  openChannelSheet({ api: view.context.api, toast: view.context.toast, channel, admin: isAdmin(view), onSaved: () => reloadPaths(view) });
}

function isAdmin(view) {
  return roleAtLeast(view.context.user.role, 'admin');
}

function headerActions(view) {
  if (!view.canOperate) {
    return [];
  }
  return [h('button', { type: 'button', class: 'btn btn-primary', onClick: () => addSheet(view) }, ADD_LABEL)];
}

function tableHead(canOperate) {
  const columns = canOperate ? [...COLUMNS, ACTION_COLUMN] : COLUMNS;
  return h('thead', {}, h('tr', {}, ...columns.map((text) => h('th', { scope: 'col' }, text))));
}

function buildView(context) {
  const canOperate = roleAtLeast(context.user.role, 'operator');
  const view = {
    context,
    canOperate,
    items: [],
    query: '',
    summary: h('span', { class: 'sub' }),
    body: h('tbody'),
    empty: h('p', { class: 'sub', hidden: true }, EMPTY_TEXT),
  };
  view.actions = canOperate ? { onEdit: (channel) => editSheet(view, channel), onDelete: (channel) => deleteChannel(view, channel) } : null;
  view.events = createEventStream({ url: EVENTS_PATH, onPaths: (items) => applyItems(view, items) });
  return view;
}

function toolbar(view) {
  const search = h('input', {
    type: 'search',
    class: 'list-search',
    placeholder: SEARCH_LABEL,
    'aria-label': SEARCH_LABEL,
    onInput: (event) => {
      view.query = event.currentTarget.value.trim();
      drawRows(view);
    },
  });
  return h('div', { class: 'toolbar-row' }, search, view.summary);
}

/** Renders the paths page. Returns the cleanup that stops the events stream. */
export function render(container, context) {
  const view = buildView(context);
  const table = h('table', { class: 'audit-table paths-table' }, tableHead(view.canOperate), view.body);
  container.replaceChildren(
    pageHeader({ title: 'Paths', actions: headerActions(view) }),
    h('div', { class: 'page-body stack' },
      toolbar(view),
      h('div', { class: 'table-wrap' }, table),
      view.empty));
  reloadPaths(view).catch((err) => context.toast(err.message, 'error'));
  view.events.start();
  return () => view.events.stop();
}


