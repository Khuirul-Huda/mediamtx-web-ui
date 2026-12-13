// Audit log (admin): newest first, filter by action prefix and actor, Load more by id.
import { h, field } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { formatAbsolute, formatRelative } from '../lib/format.js';

const PAGE_SIZE = 50;
const NO_CLEANUP = () => {};
const ACTION_FILTERS = [
  ['', 'All'], ['auth.', 'Sign-in'], ['user.', 'Users'], ['channel.', 'Channels'],
  ['client.', 'Clients'], ['config.', 'Config'], ['stream.', 'Streams'],
];
const OUTCOME_CLASSES = { ok: 'pill-ok', denied: 'pill-denied', error: 'pill-error' };
const NEUTRAL_OUTCOME_CLASS = 'pill-neutral';
const COLUMNS = ['Time', 'Actor', 'Action', 'Target', 'Address', 'Outcome', 'Detail'];

/** The request path for one page of audit entries. Empty filters are left out. */
export function auditQuery({ action = '', actor = '', before = null }) {
  const params = new URLSearchParams({ limit: String(PAGE_SIZE) });
  if (action) {
    params.set('action', action);
  }
  if (actor) {
    params.set('actor', actor);
  }
  if (before !== null) {
    params.set('before', String(before));
  }
  return `/audit?${params}`;
}

function outcomeClass(outcome) {
  return OUTCOME_CLASSES[outcome] ?? NEUTRAL_OUTCOME_CLASS;
}

function timeCell(at) {
  return h('td', { class: 'time-cell' }, formatAbsolute(at), h('br'), h('span', { class: 'sub' }, formatRelative(at)));
}

function entryRow(entry) {
  return h('tr', {},
    timeCell(entry.at),
    h('td', {}, entry.actor),
    h('td', { class: 'mono' }, entry.action),
    h('td', {}, entry.target),
    h('td', { class: 'mono' }, entry.ip),
    h('td', {}, h('span', { class: `pill ${outcomeClass(entry.outcome)}` }, entry.outcome)),
    h('td', {}, entry.detail));
}

function redraw(view) {
  view.body.replaceChildren(...view.rows.map(entryRow));
  view.more.hidden = view.next === null;
}

async function loadPage(view, before) {
  try {
    const { items, next } = await view.context.api.get(auditQuery({ action: view.filter, actor: view.actor, before }));
    view.rows = before === null ? items : view.rows.concat(items);
    view.next = next;
    redraw(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function renderChips(view) {
  const chips = ACTION_FILTERS.map(([prefix, label]) => h('button', {
    type: 'button',
    class: 'chip',
    'aria-pressed': prefix === view.filter ? 'true' : 'false',
    onClick: () => pickFilter(view, prefix),
  }, label));
  view.chips.replaceChildren(...chips);
}

function pickFilter(view, prefix) {
  view.filter = prefix;
  renderChips(view);
  loadPage(view, null);
}

function actorForm(view) {
  const form = h('form', { class: 'toolbar-form', role: 'search' },
    field('audit-actor', 'Actor', { name: 'actor', type: 'search', autocomplete: 'off' }),
    h('button', { type: 'submit', class: 'btn btn-tonal' }, 'Apply'));
  form.addEventListener('submit', (event) => {
    event.preventDefault();
    view.actor = new FormData(form).get('actor')?.trim() ?? '';
    loadPage(view, null);
  });
  return form;
}

function entriesTable(view) {
  const head = h('thead', {}, h('tr', {}, COLUMNS.map((column) => h('th', { scope: 'col' }, column))));
  return h('div', { class: 'table-wrap' },
    h('table', { class: 'audit-table' },
      h('caption', { class: 'sr-only' }, 'Audit entries, newest first'), head, view.body));
}

/** Renders the audit log page. */
export function render(container, context) {
  const view = {
    context, filter: '', actor: '', rows: [], next: null,
    body: h('tbody', {}), chips: h('div', { class: 'chiprow', role: 'group', 'aria-label': 'Kind' }),
    more: h('button', { type: 'button', class: 'btn btn-tonal', hidden: true, onClick: () => loadPage(view, view.next) }, 'Load more'),
  };
  container.replaceChildren(
    pageHeader({ title: 'Audit log', subtitle: 'Changes, sign-ins and watching, newest first' }),
    h('div', { class: 'page-body stack' }, actorForm(view), view.chips, entriesTable(view), view.more));
  renderChips(view);
  loadPage(view, null);
  return NO_CLEANUP;
}
