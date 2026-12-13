// Storage page (operators): recorded segments per path, with their totals. Expand a path to
// list its segments and delete one after a confirmation.
import { h, clear, confirmDialog } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { formatAbsolute, formatDuration } from '../lib/format.js';
import { encodePath } from '../lib/mediaUrls.js';
import { summarizeRecordings } from './storage/summary.js';

const NO_CLEANUP = () => {};
const EMPTY_TEXT = 'Nothing is recorded yet.';
const EXPAND_LABEL = 'Show segments';
const COLLAPSE_LABEL = 'Hide segments';
const DELETE_LABEL = 'Delete';
const DELETE_CONFIRM = 'Delete segment';
const DELETE_MESSAGE = 'This recording segment is deleted from disk. This cannot be undone.';
const SEGMENT_HEADING = 'Recorded segments';
const NO_TIME = '—';

function summaryRow(summary, view) {
  const expanded = view.expanded.has(summary.name);
  return h('tr', {},
    h('td', { class: 'mono' }, summary.name),
    h('td', {}, String(summary.count)),
    h('td', { class: 'time-cell' }, summary.oldestMs === null ? NO_TIME : formatAbsolute(new Date(summary.oldestMs).toISOString())),
    h('td', { class: 'time-cell' }, summary.newestMs === null ? NO_TIME : formatAbsolute(new Date(summary.newestMs).toISOString())),
    h('td', {}, formatDuration(summary.totalSeconds)),
    h('td', {}, h('button', {
      type: 'button',
      class: 'btn btn-tonal',
      'aria-expanded': expanded ? 'true' : 'false',
      onClick: () => toggle(view, summary.name),
    }, expanded ? COLLAPSE_LABEL : EXPAND_LABEL)));
}

function toggle(view, name) {
  if (view.expanded.has(name)) {
    view.expanded.delete(name);
  } else {
    view.expanded.add(name);
  }
  draw(view);
}

function segmentRow(item, segment, view) {
  return h('li', { class: 'span-row' },
    h('span', { class: 'span-range' }, formatAbsolute(segment.start)),
    h('span', { class: 'sub' }, formatDuration(segment.duration)),
    h('button', {
      type: 'button',
      class: 'btn btn-danger',
      onClick: () => confirmDelete(view, item.name, segment),
    }, DELETE_LABEL));
}

function segmentsBlock(item, view) {
  return h('section', { class: 'section', 'aria-label': `${SEGMENT_HEADING} of ${item.name}` },
    h('h3', {}, SEGMENT_HEADING),
    h('ul', { class: 'span-list' }, ...item.segments.map((segment) => segmentRow(item, segment, view))));
}

function draw(view) {
  const summaries = summarizeRecordings(view.items);
  clear(view.body);
  for (const summary of summaries) {
    view.body.append(summaryRow(summary, view));
    if (view.expanded.has(summary.name)) {
      const item = view.items.find((entry) => entry.name === summary.name);
      view.body.append(h('tr', {}, h('td', { colspan: 6 }, segmentsBlock(item, view))));
    }
  }
  view.empty.hidden = summaries.length > 0;
}

function confirmDelete(view, name, segment) {
  confirmDialog({
    title: DELETE_CONFIRM,
    message: DELETE_MESSAGE,
    confirmLabel: DELETE_CONFIRM,
    onConfirm: () => deleteSegment(view, name, segment),
  });
}

async function deleteSegment(view, name, segment) {
  try {
    await view.context.api.del(`/segments/${encodePath(name)}?${new URLSearchParams({ start: segment.start })}`);
    await load(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

async function load(view) {
  try {
    const { items } = await view.context.api.get('/recordings');
    view.items = items;
    draw(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

/** Renders the storage page. Only operators reach it; the router checks the role. */
export function render(container, context) {
  const view = { context, items: [], expanded: new Set(), body: h('tbody'), empty: h('p', { class: 'sub', hidden: true }, EMPTY_TEXT) };
  const table = h('table', { class: 'audit-table' },
    h('thead', {}, h('tr', {}, ...['Path', 'Segments', 'Oldest', 'Newest', 'Total', ''].map((text) => h('th', { scope: 'col' }, text)))),
    view.body);
  container.replaceChildren(pageHeader({ title: 'Storage' }), h('div', { class: 'page-body stack' },
    h('div', { class: 'table-wrap' }, table), view.empty));
  load(view);
  return NO_CLEANUP;
}
