// Watch page: a channel list beside a player. Live plays WebRTC; Recordings plays saved
// spans on a day timeline. The selection lives in the URL: #/watch?path=&mode=&day=.
import { h, clear } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { createEventStream } from '../lib/events.js';
import { isDayKey, todayDay } from '../lib/clock.js';
import { renderChannelList } from './watch/channelList.js';
import { mountLive } from './watch/livePanel.js';
import { mountRecordings } from './watch/recordingsPanel.js';

export const MODE_LIVE = 'live';
export const MODE_RECORDINGS = 'recordings';
const EVENTS_PATH = '/api/v1/events';
const NO_CLEANUP = () => {};
const BANNER_TEXT = 'MediaMTX is not reachable. The list may be out of date.';
const CHOOSE_TEXT = 'Choose a channel to watch.';

/** The page selection from the URL parameters: a path, a mode (live by default) and a day. */
export function selectionFrom(params, nowMs = Date.now()) {
  return {
    path: params.path ?? '',
    mode: params.mode === MODE_RECORDINGS ? MODE_RECORDINGS : MODE_LIVE,
    day: isDayKey(params.day) ? params.day : todayDay(nowMs),
  };
}

/** The hash for a selection. */
export function watchHash(selection) {
  const query = new URLSearchParams({ path: selection.path, mode: selection.mode, day: selection.day });
  return `#/watch?${query}`;
}

function startVideo() {
  return h('video', { class: 'player-video', muted: true, playsinline: true, autoplay: true, controls: true,
    'aria-label': 'Video' });
}

function modeSwitch(selection, go) {
  const choice = (mode, label) => h('button', {
    type: 'button',
    class: 'mode-choice',
    'aria-pressed': selection.mode === mode ? 'true' : 'false',
    onClick: () => go({ mode }),
  }, label);
  return h('div', { class: 'mode-switch', role: 'group', 'aria-label': 'View' },
    choice(MODE_LIVE, 'Live'), choice(MODE_RECORDINGS, 'Recordings'));
}

const NO_PANEL = Object.freeze({ stop: NO_CLEANUP });

function mountPanel(view) {
  const { selection, context } = view;
  if (!selection.path) {
    view.panelHost.replaceChildren(h('p', { class: 'sub' }, CHOOSE_TEXT));
    return NO_PANEL;
  }
  if (selection.mode === MODE_LIVE) {
    return mountLive({ video: view.video, path: selection.path, host: view.panelHost });
  }
  return mountRecordings({ video: view.video, path: selection.path, day: selection.day,
    host: view.panelHost, go: view.go, toast: context.toast, api: context.api });
}

function onPathsArrived(view, items) {
  view.paths = items;
  view.list.update({ paths: items, selectedPath: view.selection.path });
  view.caption.replaceChildren(...captionFor(items, view.selection));
  view.banner.hidden = true;
  const first = items[0];
  if (!view.selection.path && first) {
    view.context.navigate(watchHash({ ...view.selection, path: first.name }));
  }
}

function captionFor(paths, selection) {
  const current = paths.find((item) => item.name === selection.path);
  const name = current?.channel?.name ?? selection.path;
  if (!name) {
    return [];
  }
  const heading = h('h2', { class: 'caption-name' }, name);
  return name === selection.path ? [heading] : [heading, h('span', { class: 'caption-path mono' }, selection.path)];
}

function buildLayout(view) {
  const { selection, context } = view;
  const go = (patch) => context.navigate(watchHash({ ...selection, ...patch }));
  view.list = renderChannelList({ hrefFor: (name) => watchHash({ ...selection, path: name }) });
  view.banner = h('p', { class: 'banner', role: 'status', hidden: true }, BANNER_TEXT);
  view.panelHost = h('div', { class: 'panel-host' });
  view.caption = h('div', { class: 'player-caption' });
  view.go = go;
  return h('div', { class: 'watch-layout' },
    h('aside', { class: 'watch-channels', 'aria-label': 'Channels' }, view.list.element),
    h('section', { class: 'watch-main', 'aria-label': 'Player' },
      view.caption,
      h('div', { class: 'player-frame' }, view.video),
      view.panelHost));
}

function stopPlayback(view) {
  view.panel?.stop();
  view.events.stop();
  view.video.pause();
  view.video.removeAttribute('src');
  view.video.srcObject = null;
}

/** Renders the watch page into container. Returns the cleanup that stops playback and the event stream. */
export function render(container, context) {
  const selection = selectionFrom(context.params);
  const view = { context, selection, video: startVideo(), paths: [] };
  view.events = createEventStream({
    url: EVENTS_PATH,
    onPaths: (items) => onPathsArrived(view, items),
    onOpen: () => { view.banner.hidden = true; },
    onError: () => { view.banner.hidden = false; },
  });
  const layout = buildLayout(view);
  view.list.update({ paths: [], selectedPath: selection.path });
  const header = pageHeader({ title: 'Watch', actions: [modeSwitch(selection, view.go)] });
  clear(container);
  container.append(header, h('div', { class: 'page-body' }, view.banner, layout));
  view.panel = mountPanel(view);
  view.events.start();
  return () => stopPlayback(view);
}
