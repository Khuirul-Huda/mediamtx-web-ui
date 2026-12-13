// Server page (admin): MediaMTX version and metrics, a few safe scalar settings to edit,
// and the global configuration grouped by prefix with a search box.
import { h, field } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { formatAbsolute, formatBytes } from '../lib/format.js';
import { changedGlobalKeys, restorePath } from './serverOverlay.js';
import { connectionsCard } from './serverMonitoring.js';

const CONFIG_PATH = '/server/config/global';
const INFO_PATH = '/server/info';
const OVERLAY_PATH = '/server/config/overlay';
const CHANGED_BADGE = 'Changed in mtx-ui';
const RESTORE_LABEL = 'Restore mediamtx.yml value';
const OTHER_GROUP = 'Other';
const SETTING_GROUP_PREFIXES = ['api', 'rtsp', 'webrtc', 'hls', 'playback', 'record', 'auth', 'log', 'metrics', 'pprof'];
// Keys that can hold credentials (passwords, tokens, the internal user list) are shown masked.
const SECRET_KEY_WORDS = ['pass', 'secret', 'token', 'key', 'users'];
const MASKED_VALUE = '••••••';
const EDITABLE_SETTINGS = [['logLevel', 'Log level'], ['readTimeout', 'Read timeout'], ['writeTimeout', 'Write timeout']];
const NO_CLEANUP = () => {};

/** The prefix group a setting belongs to, such as "rtsp" for rtspAddress. */
export function settingGroup(key) {
  const prefix = SETTING_GROUP_PREFIXES.find((candidate) =>
    key.startsWith(candidate) && (key.length === candidate.length || /[A-Z]/.test(key[candidate.length])));
  return prefix ?? OTHER_GROUP;
}

/** True for settings whose value must not be shown in clear text. */
export function isSecretKey(key) {
  const lower = key.toLowerCase();
  return SECRET_KEY_WORDS.some((word) => lower.includes(word));
}

/** Display text for a setting value. */
export function settingText(key, value) {
  if (isSecretKey(key)) {
    return MASKED_VALUE;
  }
  return typeof value === 'object' && value !== null ? JSON.stringify(value) : String(value);
}

/** Groups a flat config object into a Map of group name to [key, value] pairs. */
export function groupSettings(config) {
  const groups = new Map();
  for (const [key, value] of Object.entries(config)) {
    const group = settingGroup(key);
    groups.set(group, [...(groups.get(group) ?? []), [key, value]]);
  }
  return groups;
}

function fact(term, value) {
  return [h('dt', {}, term), h('dd', {}, value)];
}

function infoCard(info) {
  const metrics = info.metrics ?? {};
  const traffic = metrics.available
    ? [fact('Received from publishers', formatBytes(metrics.inboundBytes)), fact('Sent to viewers', formatBytes(metrics.outboundBytes)),
      fact('Paths', String(metrics.paths)), fact('Readers', String(metrics.readers))]
    : [fact('Metrics', 'Not available')];
  return h('section', { class: 'card', 'aria-labelledby': 'status-h' },
    h('h2', { id: 'status-h' }, 'Status'),
    h('dl', { class: 'facts' },
      fact('MediaMTX', info.mediamtx.version), fact('Started', formatAbsolute(info.mediamtx.started)),
      fact('mtx-ui', info.mtxui.version), ...traffic));
}

function showValue(view, target) {
  const { key, label, row } = target;
  const current = settingText(key, view.config[key]);
  row.replaceChildren(
    h('span', {}, label),
    h('span', { class: 'mono setting-value' }, current),
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => showEditor(view, target) }, 'Edit'));
}

async function saveValue(view, { key, label, input }) {
  try {
    await view.context.api.patch(CONFIG_PATH, { [key]: input.value.trim() });
    view.context.toast(`${label} saved.`);
    await loadConfig(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function showEditor(view, target) {
  const { key, label, row } = target;
  const input = h('input', { type: 'text', class: 'mono', value: String(view.config[key]), 'aria-label': `New ${label}` });
  row.replaceChildren(
    h('span', {}, label),
    input,
    h('button', { type: 'button', class: 'btn btn-primary', onClick: () => saveValue(view, { key, label, input }) }, 'Save'),
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => showValue(view, target) }, 'Cancel'));
}

function editableRow(view, [key, label]) {
  const row = h('div', { class: 'setting-row' });
  showValue(view, { key, label, row });
  return row;
}

async function restoreSetting(view, key) {
  try {
    await view.context.api.del(restorePath(key));
    view.context.toast(`${key} restored.`);
    await loadConfig(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

/** One row of the all-settings list. A setting that mtx-ui changed shows a badge and a restore button. */
function settingRow(view, key, value) {
  const changed = view.changed.has(key);
  const badge = changed ? [h('span', { class: 'badge' }, CHANGED_BADGE),
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => restoreSetting(view, key) }, RESTORE_LABEL)] : [];
  return { key, element: h('div', { class: 'setting-row' }, h('span', { class: 'mono' }, key),
    h('span', { class: 'mono setting-value' }, settingText(key, value)), ...badge) };
}

function filterRows(view, query) {
  const needle = query.trim().toLowerCase();
  for (const { key, element } of view.settingRows) {
    element.hidden = needle !== '' && !key.toLowerCase().includes(needle);
  }
}

function groupCard(group, entries, view) {
  const rows = entries.map(([key, value]) => settingRow(view, key, value));
  view.settingRows.push(...rows);
  return h('section', { class: 'card' }, h('h3', {}, group), ...rows.map((row) => row.element));
}

function renderGroups(view) {
  view.settingRows = [];
  const cards = [...groupSettings(view.config)].map(([group, entries]) => groupCard(group, entries, view));
  view.groups.replaceChildren(...cards);
}

async function loadConfig(view) {
  try {
    const [config, overlay] = await Promise.all([view.context.api.get(CONFIG_PATH), view.context.api.get(OVERLAY_PATH)]);
    view.config = config;
    view.changed = changedGlobalKeys(overlay.items);
    view.editable.replaceChildren(...EDITABLE_SETTINGS.map((pair) => editableRow(view, pair)));
    renderGroups(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

async function loadInfo(view) {
  try {
    view.info.replaceChildren(infoCard(await view.context.api.get(INFO_PATH)));
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function searchBox(view) {
  const box = field('server-search', 'Search settings', { name: 'q', type: 'search', autocomplete: 'off' });
  box.querySelector('input').addEventListener('input', (event) => filterRows(view, event.currentTarget.value));
  return box;
}

/** Renders the server page. Only admins reach it; the router checks the role. */
export function render(container, context) {
  const view = {
    context, config: {}, changed: new Set(), settingRows: [],
    info: h('div', {}), editable: h('div', { class: 'card setting-list' }), groups: h('div', { class: 'stack' }),
  };
  container.replaceChildren(
    pageHeader({ title: 'Server', subtitle: 'MediaMTX status and global settings' }),
    h('div', { class: 'page-body stack' },
      view.info,
      connectionsCard(context.api),
      h('section', { class: 'stack', 'aria-labelledby': 'edit-h' }, h('h2', { id: 'edit-h' }, 'Common settings'), view.editable),
      h('section', { class: 'stack', 'aria-labelledby': 'all-h' }, h('h2', { id: 'all-h' }, 'All settings'), searchBox(view), view.groups)));
  loadInfo(view);
  loadConfig(view);
  return NO_CLEANUP;
}
