// Clients page (operators): who is connected to which path, refreshed every few seconds while
// the page is visible. Operators can disconnect a client after a confirmation.
import { h, clear, confirmDialog } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { formatBytes } from '../lib/format.js';
import { ALL_KINDS, filterClients, kindsOf } from './clients/clientFilter.js';

const REFRESH_MS = 5000;
const ALL_LABEL = 'All';
const SEARCH_LABEL = 'Search by address or path';
const EMPTY_TEXT = 'No clients match.';
const KICK_LABEL = 'Disconnect';
const KICK_TITLE = (addr) => `Disconnect ${addr}?`;
const KICK_MESSAGE = 'The client stops now. It can connect again unless its access is removed.';
const KICK_CONFIRM = 'Disconnect client';
const COLUMNS = ['Client', 'Protocol', 'Path', 'Traffic in', 'Traffic out', 'State', ''];

function kindChip(kind, label, view) {
  return h('button', {
    type: 'button',
    class: 'chip',
    'aria-pressed': kind === view.kind ? 'true' : 'false',
    onClick: () => { view.kind = kind; drawAll(view); },
  }, label);
}

function clientRow(client, view) {
  return h('tr', {},
    h('td', { class: 'mono' }, client.remoteAddr),
    h('td', {}, h('span', { class: 'pill pill-role-viewer' }, client.kind)),
    h('td', { class: 'mono' }, client.path || '—'),
    h('td', {}, formatBytes(client.inboundBytes)),
    h('td', {}, formatBytes(client.outboundBytes)),
    h('td', {}, client.state || '—'),
    h('td', {}, h('button', { type: 'button', class: 'btn btn-danger', onClick: () => confirmKick(view, client) }, KICK_LABEL)));
}

function confirmKick(view, client) {
  confirmDialog({
    title: KICK_TITLE(client.remoteAddr),
    message: KICK_MESSAGE,
    confirmLabel: KICK_CONFIRM,
    onConfirm: () => kick(view, client),
  });
}

async function kick(view, client) {
  try {
    await view.context.api.post(`/clients/${client.kind}/${client.id}/kick`);
    await load(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function drawAll(view) {
  const kinds = kindsOf(view.clients);
  view.chips.replaceChildren(kindChip(ALL_KINDS, ALL_LABEL, view), ...kinds.map((kind) => kindChip(kind, kind, view)));
  const shown = filterClients(view.clients, { kind: view.kind, query: view.query });
  clear(view.body);
  view.body.append(...shown.map((client) => clientRow(client, view)));
  view.empty.hidden = shown.length > 0;
}

async function load(view) {
  try {
    const { items } = await view.context.api.get('/clients');
    view.clients = items;
    drawAll(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function buildView(context) {
  return {
    context,
    clients: [],
    kind: ALL_KINDS,
    query: '',
    chips: h('div', { class: 'chiprow', role: 'group', 'aria-label': 'Protocol' }),
    body: h('tbody'),
    empty: h('p', { class: 'sub', hidden: true }, EMPTY_TEXT),
  };
}

/** Refreshes the list every REFRESH_MS while the page is visible. */
function startRefresh(view) {
  const timer = setInterval(() => {
    if (document.visibilityState === 'visible') {
      load(view);
    }
  }, REFRESH_MS);
  return () => clearInterval(timer);
}

/** Renders the clients page. Returns the cleanup that stops the refresh timer. */
export function render(container, context) {
  const view = buildView(context);
  const search = h('input', {
    type: 'search',
    class: 'list-search',
    placeholder: SEARCH_LABEL,
    'aria-label': SEARCH_LABEL,
    onInput: (event) => { view.query = event.currentTarget.value.trim(); drawAll(view); },
  });
  const table = h('table', { class: 'audit-table' },
    h('thead', {}, h('tr', {}, ...COLUMNS.map((text) => h('th', { scope: 'col' }, text)))), view.body);
  container.replaceChildren(
    pageHeader({ title: 'Clients' }),
    h('div', { class: 'page-body stack' },
      h('div', { class: 'toolbar-row' }, view.chips, search),
      h('div', { class: 'table-wrap' }, table),
      view.empty));
  load(view);
  return startRefresh(view);
}

