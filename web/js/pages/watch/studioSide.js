// The studio's side column: recording and edit controls, the monitoring switch, who is connected
// to this camera and its latest events. Operators and up; viewers see no column.
import { h, confirmDialog } from '../../lib/dom.js';
import { createKeyedList } from '../../lib/keyedList.js';
import { formatRelative } from '../../lib/format.js';
import { openChannelSheet } from '../paths/channelSheet.js';
import { activityLink, monitoringControl } from '../paths/monitoringControl.js';
import { activityQuery } from '../activity.js';
import { confirmKick } from '../clients/kick.js';

const REFRESH_MS = 5000;
const EVENT_COUNT = 6;
const CONTROLS_TITLE = 'Camera';
const CLIENTS_TITLE = 'Connected now';
const EVENTS_TITLE = 'Events';
const START_LABEL = 'Start recording';
const STOP_LABEL = 'Stop recording';
const EDIT_LABEL = 'Edit';
const DROP_LABEL = 'Disconnect';
const ALL_EVENTS_LABEL = 'All events';
const STOP_TITLE = 'Stop recording?';
const STOP_MESSAGE = 'MediaMTX stops saving this camera until you start it again.';
const NO_CHANNEL_TEXT = 'This stream has no channel, so there is nothing to change here.';
const RECORDED_ELSEWHERE_TEXT = 'MediaMTX already records this camera from its own settings.';
const NO_CLIENTS_TEXT = 'Nobody is connected.';
const NO_EVENTS_TEXT = 'No events saved. Turn monitoring on to record them.';

function card(title, ...children) {
  return h('section', { class: 'section side-card' }, h('h2', {}, title), ...children);
}

async function setRecording(side, record) {
  try {
    await side.context.api.patch(`/channels/${side.channel.id}`, { record });
  } catch (err) {
    side.context.toast(err.message, 'error');
  }
}

function toggleRecording(side) {
  if (!side.channel.record) {
    setRecording(side, true);
    return;
  }
  confirmDialog({ title: STOP_TITLE, message: STOP_MESSAGE, confirmLabel: STOP_LABEL,
    onConfirm: () => setRecording(side, false) });
}

function edit(side) {
  const { api, toast } = side.context;
  openChannelSheet({ api, toast, channel: side.channel, admin: side.isAdmin, onSaved: () => {} });
}

/** Start or stop, unless mediamtx.yml records the camera: the channel's switch cannot stop that. */
function recordControl(side) {
  const { channel } = side;
  if (side.recording && !channel.record) {
    return h('p', { class: 'sub' }, RECORDED_ELSEWHERE_TEXT);
  }
  return h('button', { type: 'button', class: `btn ${channel.record ? 'btn-danger' : 'btn-primary'}`,
    onClick: () => toggleRecording(side) }, channel.record ? STOP_LABEL : START_LABEL);
}

function controls(side) {
  const { channel } = side;
  if (!channel) {
    return [h('p', { class: 'sub' }, NO_CHANNEL_TEXT)];
  }
  const buttons = h('div', { class: 'tools' },
    recordControl(side),
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => edit(side) }, EDIT_LABEL));
  return channel.managed ? [buttons, monitoringControl({ api: side.context.api, channel })] : [buttons];
}

/** Redraws the controls only when something they show has changed, so a switch is not reset. */
function drawControls(side) {
  const { channel, recording } = side;
  const key = channel ? [channel.id, channel.record, channel.managed, channel.monitored, recording].join('|') : '';
  if (key !== side.controlsKey) {
    side.controlsKey = key;
    side.controls.replaceChildren(...controls(side));
  }
}

function clientEntry(side, first) {
  let client = first;
  const text = h('span', { class: 'mono side-text' });
  const element = h('li', { class: 'side-row' }, text,
    h('button', { type: 'button', class: 'btn btn-danger', onClick: () => confirmKick({
      api: side.context.api, toast: side.context.toast, client, onDone: () => load(side) }) }, DROP_LABEL));
  return { element, update: (item) => { client = item; text.textContent = `${item.remoteAddr} · ${item.kind}`; } };
}

function eventRow(item) {
  return h('li', { class: 'side-row' }, h('span', {}, item.event),
    h('span', { class: 'sub' }, formatRelative(item.at)));
}

async function loadClients(side) {
  const { items } = await side.context.api.get('/clients');
  const here = items.filter((client) => client.path === side.path);
  side.clients.update(here);
  side.noClients.hidden = here.length > 0;
}

async function loadEvents(side) {
  const { items } = await side.context.api.get(activityQuery({ path: side.path }));
  side.events.replaceChildren(...items.slice(0, EVENT_COUNT).map(eventRow));
  side.noEvents.hidden = items.length > 0;
}

/** Refreshes both lists. A failure is left quiet here: the page's banner reports a lost server. */
function load(side) {
  if (document.visibilityState === 'visible') {
    loadClients(side).catch(() => {});
    loadEvents(side).catch(() => {});
  }
}

function buildColumn(side) {
  const list = h('ul', { class: 'side-list', 'aria-label': CLIENTS_TITLE });
  side.clients = createKeyedList({ container: list, keyOf: (client) => `${client.kind}:${client.id}`,
    create: (client) => clientEntry(side, client) });
  side.noClients = h('p', { class: 'sub', hidden: true }, NO_CLIENTS_TEXT);
  side.events = h('ul', { class: 'side-list', 'aria-label': EVENTS_TITLE });
  side.noEvents = h('p', { class: 'sub', hidden: true }, NO_EVENTS_TEXT);
  side.controls = h('div', { class: 'stack' });
  return h('aside', { class: 'watch-side', 'aria-label': 'Camera details' },
    card(CONTROLS_TITLE, side.controls),
    card(CLIENTS_TITLE, list, side.noClients),
    card(EVENTS_TITLE, side.events, side.noEvents,
      h('a', { href: activityLink({ path: side.path }) }, ALL_EVENTS_LABEL)));
}

const NO_SIDE = Object.freeze({ element: null, update: () => {}, start: () => {}, stop: () => {} });

/**
 * Creates the side column for the selected path. update(pathItem) follows the paths stream;
 * start() and stop() run the refresh of the lists.
 */
export function createSidePanel({ context, canOperate, isAdmin }) {
  if (!canOperate) {
    return NO_SIDE;
  }
  const side = { context, isAdmin, path: context.params.path, channel: null, recording: false, controlsKey: null };
  const element = buildColumn(side);
  let timer = null;
  return {
    element,
    update: (item) => {
      side.channel = item?.channel ?? null;
      side.recording = item?.recording === true;
      drawControls(side);
    },
    start: () => {
      load(side);
      timer = setInterval(() => load(side), REFRESH_MS);
    },
    stop: () => clearInterval(timer),
  };
}
