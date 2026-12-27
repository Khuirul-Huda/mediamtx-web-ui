// App chrome: the desktop rail, the phone tab bar, the sign-in banner, page headers
// and the toast region. Navigation comes from the route table in router.js.
import { h, clear } from './lib/dom.js';
import { ROUTES, roleAtLeast } from './router.js';
import { toggleTheme } from './lib/theme.js';

const TOAST_LIFETIME_MS = 5000;
const BANNER_TEXT = 'Sign-in is turned off on this server. Anyone who can reach it is an admin.';
const ICON_CLASS = 'f7-icons';
const WORDMARK = 'mtx·ui';
const THEME_LABEL = 'Switch light or dark';
const BACK_LABEL = 'Back';

function navEntries(role) {
  return Object.entries(ROUTES)
    .filter(([, entry]) => entry.label && roleAtLeast(role, entry.minRole))
    .map(([name, entry]) => ({ name, ...entry }));
}

/** An icon from the vendored icon font. */
export function icon(name) {
  return h('i', { class: ICON_CLASS, 'aria-hidden': 'true' }, name);
}

function navLink(entry, { activeName, labelClass }) {
  const active = entry.name === activeName;
  return h('a', {
    href: `#/${entry.name}`,
    class: active ? 'on' : '',
    'aria-current': active ? 'page' : false,
    title: entry.label,
  }, icon(entry.icon), h('span', { class: labelClass }, entry.label));
}

function rail(role, activeName) {
  return h('nav', { class: 'rail', 'aria-label': 'Sections' },
    h('div', { class: 'wordmark', 'aria-hidden': 'true' }, WORDMARK),
    navEntries(role).map((entry) => navLink(entry, { activeName, labelClass: '' })));
}

/** The floating dock on phones shows icons only; the names stay for screen readers. */
function tabBar(role, activeName) {
  const tabs = navEntries(role).filter((entry) => entry.tab);
  return h('nav', { class: 'tabbar', 'aria-label': 'Main sections' },
    tabs.map((entry) => navLink(entry, { activeName, labelClass: 'sr-only' })));
}

function banner() {
  return h('div', { class: 'banner', role: 'status' },
    h('i', { class: ICON_CLASS, 'aria-hidden': 'true' }, 'exclamationmark_shield_fill'), BANNER_TEXT);
}

function frameClass(user, bare) {
  if (bare) {
    return 'bare';
  }
  return user ? 'app' : 'public';
}

/**
 * Replaces the children of root with the app frame for the current route and
 * returns the element pages render into. user null means signed out (no chrome).
 */
export function renderFrame({ root, route, user, authEnabled }) {
  const content = h('div', { class: 'page-host' });
  const bare = ROUTES[route]?.bare === true;
  const chrome = user && !bare ? [rail(user.role, route), tabBar(user.role, route)] : [];
  const frame = h('div', { class: 'frame' },
    authEnabled ? null : banner(),
    h('div', { class: frameClass(user, bare) }, ...chrome, content));
  clear(root);
  root.append(frame);
  return content;
}

function themeButton() {
  return h('button', { type: 'button', class: 'btn btn-round', 'aria-label': THEME_LABEL, title: THEME_LABEL,
    onClick: () => toggleTheme() }, icon('moon_fill'));
}

/**
 * The title row at the top of a page. actions are buttons or other elements. back is a hash to
 * return to. themeSwitch is false on screens that are always dark.
 */
export function pageHeader({ title, subtitle = '', actions = [], back = '', themeSwitch = true }) {
  return h('header', { class: 'page-h' },
    back ? h('a', { class: 'btn btn-round', href: back, 'aria-label': BACK_LABEL }, icon('chevron_left')) : null,
    h('div', { class: 'page-title' }, h('h1', { tabindex: '-1' }, title),
      subtitle ? h('span', { class: 'sub' }, subtitle) : null),
    actions,
    themeSwitch ? themeButton() : null);
}

/** Creates the toast function. toast(message, kind) with kind 'info' or 'error'. */
export function createToaster(region) {
  return (message, kind = 'info') => {
    const item = h('div', { class: `toast toast-${kind}` }, message);
    region.append(item);
    setTimeout(() => item.remove(), TOAST_LIFETIME_MS);
  };
}
