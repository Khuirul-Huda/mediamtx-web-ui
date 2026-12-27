// Kiosk: a full-window wall of live cameras for a screen on a desk or a wall. Everything that
// is shown is in the address, so a reload or a copied link gives the same wall.
import { h, copyText } from '../lib/dom.js';
import { createEventStream } from '../lib/events.js';
import { createFeedPool } from '../lib/feeds.js';
import { formatShortClock } from '../lib/clock.js';
import { channelName } from './watch/channelList.js';
import { EVENTS_PATH, BANNER_TEXT } from './watch/home.js';
import { GRIDS, kioskHash, pagesOf, parseSettings } from './kiosk/settings.js';
import { saveHash, savedParams } from './kiosk/memory.js';
import { createWall } from './kiosk/wall.js';
import { createToolbar } from './kiosk/toolbar.js';
import { openPicker } from './kiosk/picker.js';
import { autoHide } from './kiosk/autoHide.js';

const TITLE = 'Kiosk';
const CLOCK_MS = 1000;
const MS_PER_SECOND = 1000;
const MOST_TILES = Math.max(...GRIDS);
const EMPTY_TEXT = 'No cameras to show.';
const STUDIO_CLASS = 'studio';

/** The names on the wall: the chosen ones, or every path. */
function wanted(view) {
  return view.settings.cams.length > 0 ? view.settings.cams : view.paths.map((path) => path.name);
}

/** The path item for a name; a chosen camera that is gone shows as offline. */
function itemFor(view, name) {
  return view.paths.find((path) => path.name === name) ?? { name, online: false };
}

function draw(view) {
  const { settings } = view;
  const pages = pagesOf(wanted(view), settings.grid);
  view.page %= pages.length;
  const names = settings.solo ? [settings.solo] : pages[view.page];
  const grid = settings.solo ? 1 : settings.grid;
  view.wall.update(view.loaded ? names.map((name) => itemFor(view, name)) : [], { grid });
  view.root.classList.toggle('no-names', !settings.names);
  view.empty.hidden = !view.loaded || names.length > 0;
  view.toolbar.update(settings, pages.length > 1 ? `Page ${view.page + 1} of ${pages.length}` : '');
}

function startRotation(view) {
  clearInterval(view.rotation);
  view.rotation = null;
  if (view.settings.rotate > 0) {
    view.rotation = setInterval(() => {
      if (!view.settings.solo && !document.querySelector('dialog[open]')) {
        view.page += 1;
        draw(view);
      }
    }, view.settings.rotate * MS_PER_SECOND);
  }
}

/** Writes the settings to the address (without a new history entry) and to this browser. */
function remember(view) {
  const hash = kioskHash(view.settings);
  history.replaceState(null, '', hash);
  saveHash(hash);
}

function change(view, patch) {
  view.settings = { ...view.settings, ...patch };
  remember(view);
  if ('rotate' in patch) {
    startRotation(view);
  }
  draw(view);
}

function pickCameras(view) {
  const cameras = view.paths.map((path) => ({ name: path.name, label: channelName(path) }));
  view.picker = openPicker({ cameras, chosen: wanted(view), onDone: (cams) => {
    view.page = 0;
    change(view, { cams, solo: '' });
  } });
}

function toggleFullScreen() {
  if (document.fullscreenElement) {
    document.exitFullscreen();
  } else {
    document.documentElement.requestFullscreen();
  }
}

function toolbarFor(view) {
  return createToolbar({
    onGrid: (grid) => { view.page = 0; change(view, { grid, solo: '' }); },
    onRotate: (rotate) => change(view, { rotate }),
    onNames: () => change(view, { names: !view.settings.names }),
    onCameras: () => pickCameras(view),
    onCopy: async () => view.context.toast(await copyText(window.location.href)),
    onFullScreen: toggleFullScreen,
  });
}

/** A request that needs the session: a signed-out kiosk then goes to sign-in and comes back. */
function checkSession(view) {
  view.context.api.get('/paths').catch(() => {});
}

function buildView(context) {
  const params = Object.keys(context.params).length > 0 ? context.params : savedParams();
  const view = { context, settings: parseSettings(params), paths: [], page: 0, loaded: false, rotation: null };
  view.pool = createFeedPool({ limit: MOST_TILES });
  view.wall = createWall({
    pool: view.pool,
    onSelect: (name) => change(view, { solo: view.settings.solo ? '' : name }),
    onFailed: () => checkSession(view),
  });
  view.toolbar = toolbarFor(view);
  view.clock = h('span', { class: 'kiosk-clock' });
  view.banner = h('p', { class: 'banner', role: 'status', hidden: true }, BANNER_TEXT);
  view.empty = h('p', { class: 'sub kiosk-empty', hidden: true }, EMPTY_TEXT);
  view.events = createEventStream({
    url: EVENTS_PATH,
    onPaths: (items) => {
      view.paths = items;
      view.loaded = true;
      view.banner.hidden = true;
      draw(view);
    },
    onOpen: () => { view.banner.hidden = true; },
    onError: () => { view.banner.hidden = false; checkSession(view); },
  });
  return view;
}

/** Renders the kiosk. Returns the cleanup that releases the pictures and timers. */
export function render(container, context) {
  document.documentElement.classList.add(STUDIO_CLASS);
  const view = buildView(context);
  view.root = h('div', { class: 'kiosk' },
    h('h1', { class: 'sr-only' }, TITLE),
    view.banner, view.wall.element, view.empty, view.clock, view.toolbar.element);
  container.replaceChildren(view.root);
  remember(view);
  draw(view);
  startRotation(view);
  const tick = () => { view.clock.textContent = formatShortClock(Date.now()); };
  tick();
  const clock = setInterval(tick, CLOCK_MS);
  const stopHiding = autoHide(view.root);
  view.events.start();
  return () => {
    clearInterval(clock);
    clearInterval(view.rotation);
    stopHiding();
    view.events.stop();
    view.wall.destroy();
    view.pool.stop();
    view.picker?.close();
  };
}
