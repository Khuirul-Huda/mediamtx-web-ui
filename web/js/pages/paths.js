// Channels page: a card for every MediaMTX path with its picture, state and traffic. Operators can
// add, edit and delete channels; viewers only see the cards. Live changes arrive on the events stream.
import { h, confirmDialog } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { createEventStream } from '../lib/events.js';
import { roleAtLeast } from '../router.js';
import { openChannelSheet } from './paths/channelSheet.js';
import { createChannelCards, summaryText } from './paths/channelCards.js';
import { createFeedPool } from '../lib/feeds.js';
import { previewLimit } from '../lib/previewLimit.js';

const EVENTS_PATH = '/api/v1/events';
const TITLE = 'Channels';
const SEARCH_LABEL = 'Search channels';
const ADD_LABEL = 'Add channel';
const EMPTY_TEXT = 'No channels match.';
const DELETE_TITLE_PREFIX = 'Delete ';
const DELETE_MESSAGE = 'The channel is removed and its path is no longer recorded. Viewers lose the stream.';
const DELETE_CONFIRM = 'Delete channel';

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
  drawCards(view);
}

function drawCards(view) {
  const shown = view.items.filter((item) => matchesQuery(item, view.query));
  view.cards.update(shown);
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

function buildView(context) {
  const canOperate = roleAtLeast(context.user.role, 'operator');
  const view = {
    context,
    canOperate,
    items: [],
    query: '',
    summary: h('span', { class: 'sub' }),
    pool: createFeedPool({ limit: previewLimit() }),
    empty: h('p', { class: 'sub', hidden: true }, EMPTY_TEXT),
  };
  const actions = canOperate ? { onEdit: (channel) => editSheet(view, channel), onDelete: (channel) => deleteChannel(view, channel) } : null;
  view.cards = createChannelCards({ pool: view.pool, actions });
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
      drawCards(view);
    },
  });
  return h('div', { class: 'toolbar-row' }, search, view.summary);
}

/** Renders the channels page. Returns the cleanup that releases the pictures and the events stream. */
export function render(container, context) {
  const view = buildView(context);
  container.replaceChildren(
    pageHeader({ title: TITLE, actions: headerActions(view) }),
    h('div', { class: 'page-body stack' }, toolbar(view), view.cards.element, view.empty));
  reloadPaths(view).catch((err) => context.toast(err.message, 'error'));
  view.events.start();
  return () => {
    view.events.stop();
    view.cards.destroy();
    view.pool.stop();
  };
}
