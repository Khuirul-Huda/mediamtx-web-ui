// Hash router and the route table. A route is "#/name" or "#/name?key=value".
// Each page module exports render(container, context) returning a cleanup function.
import { ensureStylesheet } from './lib/dom.js';

export const ROLE_ORDER = Object.freeze(['viewer', 'operator', 'admin']);
export const DEFAULT_ROUTE = 'watch';
const SETUP_HASH = '#/setup';
const LOGIN_HASH = '#/login';
const HOME_HASH = '#/watch';
const HASH_PREFIX = /^#?\/?/;
// Loaded with the first page that needs them instead of in index.html, so sign-in renders sooner.
const MEDIA_STYLESHEET = '/css/media.css';
const WATCH_STYLESHEET = '/css/watch.css';
const KIOSK_STYLESHEET = '/css/kiosk.css';

// minRole: the lowest role that may open the page. tab: shown in the phone tab bar.
// styles: the stylesheets the page needs. public: reachable while signed out. bare: shown without the
// navigation. Routes without a label are not in the navigation.
export const ROUTES = Object.freeze({
  watch: { label: 'Home', icon: 'house_fill', minRole: 'viewer', tab: true, styles: [MEDIA_STYLESHEET, WATCH_STYLESHEET], load: () => import('./pages/watch.js') },
  paths: { label: 'Channels', icon: 'videocam_fill', minRole: 'viewer', tab: true, styles: [MEDIA_STYLESHEET], load: () => import('./pages/paths.js') },
  kiosk: { label: 'Kiosk', icon: 'rectangle_grid_2x2_fill', minRole: 'viewer', tab: true, bare: true, styles: [KIOSK_STYLESHEET], load: () => import('./pages/kiosk.js') },
  clients: { label: 'Clients', icon: 'person_2_fill', minRole: 'operator', tab: true, styles: [MEDIA_STYLESHEET], load: () => import('./pages/clients.js') },
  storage: { label: 'Storage', icon: 'archivebox_fill', minRole: 'operator', styles: [MEDIA_STYLESHEET], load: () => import('./pages/storage.js') },
  users: { label: 'Users', icon: 'person_crop_circle_fill', minRole: 'admin', load: () => import('./pages/users.js') },
  audit: { label: 'Audit log', icon: 'doc_text_search', minRole: 'admin', load: () => import('./pages/audit.js') },
  notifications: { label: 'Notifications', icon: 'bell_fill', minRole: 'admin', load: () => import('./pages/notifications.js') },
  server: { label: 'Server', icon: 'gear_alt_fill', minRole: 'admin', load: () => import('./pages/server.js') },
  activity: { label: 'Activity', icon: 'waveform_path_ecg', minRole: 'operator', load: () => import('./pages/activity.js') },
  account: { label: 'Account', icon: 'person_crop_circle', minRole: 'viewer', tab: true, load: () => import('./pages/account.js') },
  login: { public: true, load: () => import('./pages/login.js') },
  setup: { public: true, load: () => import('./pages/setup.js') },
  enroll: { public: true, load: () => import('./pages/enroll.js') },
});

/** True when role is at least minRole in ROLE_ORDER. */
export function roleAtLeast(role, minRole) {
  const have = ROLE_ORDER.indexOf(role);
  return have !== -1 && have >= ROLE_ORDER.indexOf(minRole);
}

/** Splits "#/name?a=b" into {name, params}. Unknown names become the default route. */
export function parseHash(hash) {
  const [path = '', query = ''] = String(hash).replace(HASH_PREFIX, '').split('?');
  const name = Object.hasOwn(ROUTES, path) ? path : DEFAULT_ROUTE;
  return { name, params: Object.fromEntries(new URLSearchParams(query)) };
}

function signedOutDecision(route, auth) {
  if (route.name === 'login' && auth.setupRequired) {
    return { redirect: SETUP_HASH };
  }
  if (ROUTES[route.name].public) {
    return route;
  }
  return { redirect: auth.setupRequired ? SETUP_HASH : LOGIN_HASH };
}

function signedInDecision(route, user) {
  const entry = ROUTES[route.name];
  if (entry.public || !roleAtLeast(user.role, entry.minRole)) {
    return { redirect: HOME_HASH };
  }
  return route;
}

/**
 * Decides what to show for a parsed route. Returns {redirect: "#/..."} to send the
 * user elsewhere, or the route itself to render it. auth = {setupRequired, user}.
 */
export function resolveRoute(route, auth) {
  if (!auth.user) {
    return signedOutDecision(route, auth);
  }
  return signedInDecision(route, auth.user);
}

/** Loads the page module and its stylesheet for a route name and returns its render function. */
export async function loadPage(name) {
  const entry = ROUTES[name];
  const styles = (entry.styles ?? []).map((href) => ensureStylesheet(href));
  const [module] = await Promise.all([entry.load(), ...styles]);
  return module.render;
}

/** Sets the location hash, which the router then handles like a link click. */
export function navigate(hash) {
  window.location.hash = hash;
}

/**
 * Calls onRoute(parsedRoute) now and on every hash change until stop() is called.
 * `win` is injectable for tests.
 */
export function createRouter({ win = window, onRoute }) {
  const handler = () => onRoute(parseHash(win.location.hash));
  return {
    start() {
      win.addEventListener('hashchange', handler);
      handler();
    },
    stop() {
      win.removeEventListener('hashchange', handler);
    },
  };
}
