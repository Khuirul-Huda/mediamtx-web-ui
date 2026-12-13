// Activity page (operator and up): the monitoring events of one channel path, newest first, with live
// updates from GET /api/v1/activity/stream. Every field is shown as plain text.
import { h } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { formatAbsolute } from '../lib/format.js';

const API_BASE = '/api/v1';
const PAGE_SIZE = 100;
const NO_CLEANUP = () => {};
const EVENT_NAMES = ['available', 'unavailable', 'online', 'offline', 'read', 'unread',
  'segment_create', 'segment_complete', 'connect', 'disconnect'];
const COLUMNS = ['Time', 'Event', 'Details'];

/** The request path of one page of events. An empty filter is left out; before is an event id. */
export function activityQuery({ path = '', event = '', before = null }) {
  const params = new URLSearchParams({ limit: String(PAGE_SIZE) });
  if (path) {
    params.set('path', path);
  }
  if (event) {
    params.set('event', event);
  }
  if (before !== null) {
    params.set('before', String(before));
  }
  return `/activity?${params}`;
}

/** The URL of the live stream for one path. */
export function activityStreamUrl(path) {
  return `${API_BASE}/activity/stream?${new URLSearchParams({ path })}`;
}

/** Details as "key=value" pairs in key order, for one table cell. */
export function activityDetails(details = {}) {
  return Object.keys(details).sort().map((key) => `${key}=${details[key]}`).join(' ');
}

/** True when an event passes the event filter ('' passes all). */
export function matchesEvent(item, event) {
  return event === '' || item.event === event;
}

function eventRow(item) {
  return h('tr', {},
    h('td', { class: 'time-cell' }, formatAbsolute(item.at)),
    h('td', { class: 'mono' }, item.event),
    h('td', { class: 'mono' }, activityDetails(item.details)));
}

function filterSelect(view) {
  const options = [['', 'All events'], ...EVENT_NAMES.map((name) => [name, name])]
    .map(([value, label]) => h('option', { value, selected: value === view.event }, label));
  return h('label', {}, 'Event ', h('select', {
    onChange: (event) => {
      view.event = event.target.value;
      reload(view);
    },
  }, ...options));
}

function redraw(view) {
  view.body.replaceChildren(...view.rows.map(eventRow));
  view.more.hidden = view.next === null;
}

async function loadPage(view, before) {
  try {
    const { items } = await view.context.api.get(activityQuery({ path: view.path, event: view.event, before }));
    view.rows = before === null ? items : view.rows.concat(items);
    view.next = items.length === PAGE_SIZE ? items[items.length - 1].id : null;
    redraw(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function reload(view) {
  view.rows = [];
  loadPage(view, null);
}

function openStream(view) {
  if (typeof EventSource === 'undefined') {
    return () => {};
  }
  const source = new EventSource(activityStreamUrl(view.path));
  source.addEventListener('activity', (message) => {
    const item = JSON.parse(message.data);
    if (!matchesEvent(item, view.event)) {
      return;
    }
    view.rows = [item, ...view.rows];
    redraw(view);
  });
  return () => source.close();
}

/** Renders the Activity page for the path in context.params, and returns its cleanup. */
export function render(container, context) {
  const view = {
    context, path: context.params.path ?? '', event: context.params.event ?? '', rows: [], next: null,
    body: h('tbody'),
    more: h('button', { type: 'button', class: 'btn btn-tonal', hidden: true, onClick: () => loadPage(view, view.next) }, 'Load more'),
  };
  container.replaceChildren(
    pageHeader({ title: 'Activity', subtitle: view.path ? `Events of ${view.path}` : 'Events of every channel' }),
    h('div', { class: 'page-body stack' },
      h('div', { class: 'row' }, filterSelect(view)),
      h('table', {}, h('thead', {}, h('tr', {}, ...COLUMNS.map((c) => h('th', {}, c)))), view.body),
      view.more));
  reload(view);
  return openStream(view) ?? NO_CLEANUP;
}
