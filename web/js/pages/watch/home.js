// The home screen: a featured live camera, filter tabs, search and a poster for every camera.
import { h, clear } from '../../lib/dom.js';
import { icon, pageHeader } from '../../shell.js';
import { createEventStream } from '../../lib/events.js';
import { createFeedPool } from '../../lib/feeds.js';
import { previewLimit } from '../../lib/previewLimit.js';
import { matchesSearch } from './channelList.js';
import { createHero } from './hero.js';
import { createPosters } from './posters.js';
import { ALL_FILTER, FILTERS, featuredPath, filterPaths, neighbourName } from './filters.js';

export const EVENTS_PATH = '/api/v1/events';
export const BANNER_TEXT = 'MediaMTX is not reachable. The list may be out of date.';
const TITLE = 'Home';
const SEARCH_LABEL = 'Search channels';
const KIOSK_LABEL = 'Kiosk';
const MANAGE_LABEL = 'Manage';
const SECTION_TITLE = 'Cameras';
const FILTER_LABEL = 'Filter';
const EMPTY_TEXT = 'No channels match.';
const NO_CAMERAS_TEXT = 'No cameras yet. Add one on the Channels page, or publish a stream to MediaMTX.';

function filterTabs(view) {
  const buttons = FILTERS.map((filter) => h('button', {
    type: 'button',
    class: 'chip',
    'aria-pressed': String(filter === view.filter),
    onClick: () => {
      view.filter = filter;
      buttons.forEach((button, index) => button.setAttribute('aria-pressed', String(FILTERS[index] === filter)));
      draw(view);
    },
  }, filter.label));
  return h('div', { class: 'chiprow filter-tabs', role: 'group', 'aria-label': FILTER_LABEL }, buttons);
}

function drawHero(view) {
  const featured = featuredPath(view.paths, view.featuredName);
  view.hero.element.hidden = !featured;
  if (featured) {
    view.featuredName = featured.name;
    view.hero.show(featured);
  }
}

function draw(view) {
  drawHero(view);
  const shown = filterPaths(view.paths, view.filter).filter((path) => matchesSearch(path, view.query));
  view.posters.update(shown);
  view.empty.textContent = view.paths.length === 0 ? NO_CAMERAS_TEXT : EMPTY_TEXT;
  view.empty.hidden = !view.loaded || shown.length > 0;
}

function step(view, offset) {
  view.featuredName = neighbourName(view.paths, view.featuredName, offset);
  drawHero(view);
}

function searchBox(view) {
  return h('input', {
    type: 'search',
    class: 'list-search',
    placeholder: SEARCH_LABEL,
    'aria-label': SEARCH_LABEL,
    onInput: (event) => {
      view.query = event.currentTarget.value.trim();
      draw(view);
    },
  });
}

function buildView() {
  const pool = createFeedPool({ limit: previewLimit() });
  const view = { pool, paths: [], filter: ALL_FILTER, query: '', featuredName: '', loaded: false };
  view.hero = createHero({ pool, onStep: (offset) => step(view, offset) });
  view.posters = createPosters({ pool });
  view.banner = h('p', { class: 'banner', role: 'status', hidden: true }, BANNER_TEXT);
  view.empty = h('p', { class: 'sub', hidden: true }, EMPTY_TEXT);
  view.events = createEventStream({
    url: EVENTS_PATH,
    onPaths: (items) => {
      view.paths = items;
      view.loaded = true;
      view.banner.hidden = true;
      draw(view);
    },
    onOpen: () => { view.banner.hidden = true; },
    onError: () => { view.banner.hidden = false; },
  });
  return view;
}

function layout(view) {
  const sectionHead = h('div', { class: 'section-head' },
    h('h2', {}, SECTION_TITLE),
    h('a', { href: '#/paths' }, MANAGE_LABEL));
  return h('div', { class: 'page-body stack home' },
    view.banner, filterTabs(view), view.hero.element, sectionHead, view.posters.element, view.empty);
}

/** Renders the home screen. Returns the cleanup that releases the pictures and the event stream. */
export function renderHome(container) {
  const view = buildView();
  const kiosk = h('a', { class: 'btn btn-tonal', href: '#/kiosk' }, icon('rectangle_grid_2x2_fill'), KIOSK_LABEL);
  view.hero.element.hidden = true;
  clear(container);
  const header = pageHeader({ title: TITLE, actions: [searchBox(view), kiosk] });
  header.classList.add('home-header');
  container.append(header, layout(view));
  view.events.start();
  return () => {
    view.events.stop();
    view.hero.destroy();
    view.posters.destroy();
    view.pool.stop();
  };
}
