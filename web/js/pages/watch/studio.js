// The studio: one camera, live or recorded, with the camera list beside it and, for operators,
// its controls, who is connected and what happened. Always dark.
import { h } from '../../lib/dom.js';
import { pageHeader } from '../../shell.js';
import { createEventStream } from '../../lib/events.js';
import { roleAtLeast } from '../../router.js';
import { channelName, renderChannelList } from './channelList.js';
import { mountLive } from './livePanel.js';
import { mountRecordings } from './recordingsPanel.js';
import { createSidePanel } from './studioSide.js';
import { HOME_HASH, MODE_LIVE, MODE_RECORDINGS, watchHash } from './selection.js';
import { BANNER_TEXT, EVENTS_PATH } from './home.js';

const TITLE = 'Watch';
const STUDIO_CLASS = 'studio';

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

function mountPanel(view) {
  const { selection, context, video, panelHost: host } = view;
  if (selection.mode === MODE_LIVE) {
    return mountLive({ video, path: selection.path, host });
  }
  return mountRecordings({ video, path: selection.path, day: selection.day, host, go: view.go,
    toast: context.toast, api: context.api });
}

function captionFor(current, path) {
  const name = current?.channel?.name ?? path;
  const heading = h('h2', { class: 'caption-name' }, name);
  return name === path ? [heading] : [heading, h('span', { class: 'caption-path mono' }, path)];
}

function onPathsArrived(view, items) {
  const { path } = view.selection;
  const current = items.find((item) => item.name === path);
  view.list.update({ paths: items, selectedPath: path });
  view.caption.replaceChildren(...captionFor(current, path));
  view.side.update(current);
  view.banner.hidden = true;
  if (current) {
    view.video.setAttribute('aria-label', channelName(current));
  }
}

function buildView(context, selection) {
  const view = { context, selection, video: startVideo() };
  view.go = (patch) => context.navigate(watchHash({ ...selection, ...patch }));
  view.list = renderChannelList({ hrefFor: (name) => watchHash({ ...selection, path: name }) });
  view.banner = h('p', { class: 'banner', role: 'status', hidden: true }, BANNER_TEXT);
  view.panelHost = h('div', { class: 'panel-host' });
  view.caption = h('div', { class: 'player-caption' }, captionFor(null, selection.path));
  view.side = createSidePanel({ context, canOperate: roleAtLeast(context.user.role, 'operator'),
    isAdmin: roleAtLeast(context.user.role, 'admin') });
  view.events = createEventStream({
    url: EVENTS_PATH,
    onPaths: (items) => onPathsArrived(view, items),
    onOpen: () => { view.banner.hidden = true; },
    onError: () => { view.banner.hidden = false; },
  });
  return view;
}

function layout(view) {
  return h('div', { class: 'watch-layout' },
    h('aside', { class: 'watch-channels', 'aria-label': 'Channels' }, view.list.element),
    h('section', { class: 'watch-main', 'aria-label': 'Player' },
      h('div', { class: 'player-frame' }, view.video),
      view.caption,
      view.panelHost),
    view.side.element);
}

/** Renders the studio for selection.path. Returns the cleanup that stops playback and the event stream. */
export function renderStudio(container, context, selection) {
  container.ownerDocument.documentElement.classList.add(STUDIO_CLASS);
  const view = buildView(context, selection);
  const header = pageHeader({ title: TITLE, back: HOME_HASH, themeSwitch: false,
    actions: [modeSwitch(selection, view.go)] });
  container.replaceChildren(header, h('div', { class: 'page-body stack' }, view.banner, layout(view)));
  view.list.update({ paths: [], selectedPath: selection.path });
  view.panel = mountPanel(view);
  view.events.start();
  view.side.start();
  return () => {
    view.panel.stop();
    view.side.stop();
    view.events.stop();
    view.video.pause();
    view.video.removeAttribute('src');
    view.video.srcObject = null;
  };
}
