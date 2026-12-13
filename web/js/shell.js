// App chrome: the desktop rail, the phone tab bar, the sign-in banner, page headers
// and the toast region. Navigation comes from the route table in router.js.
import { h, clear } from './lib/dom.js';
import { ROUTES, roleAtLeast } from './router.js';

const TOAST_LIFETIME_MS = 5000;
const BANNER_TEXT = 'Sign-in is turned off on this server. Anyone who can reach it is an admin.';
const ICON_CLASS = 'f7-icons';

function navEntries(role) {
  return Object.entries(ROUTES)
    .filter(([, entry]) => entry.label && roleAtLeast(role, entry.minRole))
    .map(([name, entry]) => ({ name, ...entry }));
}

function navLink({ name, label, icon }, activeName) {
  const active = name === activeName;
  return h('a', {
    href: `#/${name}`,
    class: active ? 'on' : '',
    'aria-current': active ? 'page' : false,
  }, h('i', { class: ICON_CLASS, 'aria-hidden': 'true' }, icon), label);
}

function rail(role, activeName) {
  return h('nav', { class: 'rail', 'aria-label': 'Sections' },
    navEntries(role).map((entry) => navLink(entry, activeName)));
}

function tabBar(role, activeName) {
  const tabs = navEntries(role).filter((entry) => entry.tab);
  return h('nav', { class: 'tabbar', 'aria-label': 'Main sections' },
    tabs.map((entry) => navLink(entry, activeName)));
}

function banner() {
  return h('div', { class: 'banner', role: 'status' },
    h('i', { class: ICON_CLASS, 'aria-hidden': 'true' }, 'exclamationmark_shield_fill'), BANNER_TEXT);
}

/**
 * Replaces the children of root with the app frame for the current route and
 * returns the element pages render into. user null means signed out (no chrome).
 */
export function renderFrame({ root, route, user, authEnabled }) {
  const content = h('div', { class: 'page-host' });
  const chrome = user ? [rail(user.role, route), tabBar(user.role, route)] : [];
  const frame = h('div', { class: 'frame' },
    authEnabled ? null : banner(),
    h('div', { class: user ? 'app' : 'public' }, ...chrome, content));
  clear(root);
  root.append(frame);
  return content;
}

/** The title row at the top of a page. actions are buttons or other elements. */
export function pageHeader({ title, subtitle = '', actions = [] }) {
  return h('header', { class: 'page-h' },
    h('div', { class: 'page-title' }, h('h1', { tabindex: '-1' }, title),
      subtitle ? h('span', { class: 'sub' }, subtitle) : null),
    actions);
}

/** Creates the toast function. toast(message, kind) with kind 'info' or 'error'. */
export function createToaster(region) {
  return (message, kind = 'info') => {
    const item = h('div', { class: `toast toast-${kind}` }, message);
    region.append(item);
    setTimeout(() => item.remove(), TOAST_LIFETIME_MS);
  };
}
