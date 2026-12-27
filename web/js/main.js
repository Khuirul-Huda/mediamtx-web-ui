// Boot: load the auth state, route the hash, and render each page with a shared context.
// Pages receive context = {api, user, route, params, navigate, toast, refresh}.
import { createApi, SIGNED_OUT_EVENT } from './api.js';
import { createRouter, loadPage, navigate, parseHash, resolveRoute } from './router.js';
import { createToaster, renderFrame } from './shell.js';
import { h } from './lib/dom.js';
import { applyTheme } from './lib/theme.js';
import { rememberReturn, takeReturn } from './lib/returnTo.js';

const AUTH_STATE_PATH = '/auth/state';
const AUTH_OFF_USER = Object.freeze({ name: 'admin', role: 'admin' });
const SIGNED_OUT_HASH = '#/login';
const SIGN_IN_ROUTE = 'login';
const STUDIO_CLASS = 'studio';
const LOAD_FAILED_MESSAGE = 'Could not reach the server. Reload the page to try again.';
const LOAD_ERROR_KIND = 'error';
const NO_CLEANUP = () => {};

/** The signed-in user; with sign-in turned off every visitor is an admin. */
export function sessionUser(auth) {
  if (auth.user) {
    return auth.user;
  }
  return auth.authEnabled ? null : AUTH_OFF_USER;
}

function pageContext({ api, route, user, navigate: go, toast, refresh }) {
  return { api, user, route, params: route.params, navigate: go, toast, refresh };
}

/** Creates the app controller. All mutable state lives in this closure. */
export function createApp({ root, toastRegion, api, win = window }) {
  const toast = createToaster(toastRegion);
  const state = { auth: null, cleanup: NO_CLEANUP, renderCount: 0 };

  async function loadAuth() {
    state.auth = await api.get(AUTH_STATE_PATH);
  }

  async function renderPage(route, user) {
    state.renderCount += 1;
    const renderId = state.renderCount;
    state.cleanup();
    state.cleanup = NO_CLEANUP;
    win.document?.documentElement.classList.remove(STUDIO_CLASS);
    const content = renderFrame({ root, route: route.name, user, authEnabled: state.auth.authEnabled });
    const render = await loadPage(route.name);
    if (renderId !== state.renderCount) {
      return;
    }
    state.cleanup = render(content, pageContext({ api, route, user, navigate, toast, refresh })) ?? NO_CLEANUP;
  }

  async function showRoute(parsed) {
    if (!state.auth) {
      return;
    }
    const user = sessionUser(state.auth);
    const decision = resolveRoute(parsed, { setupRequired: state.auth.setupRequired, user });
    if (decision.redirect) {
      redirect(parsed, { user, to: decision.redirect });
      return;
    }
    await renderPage(decision, user);
  }

  /** A signed-out kiosk is remembered, and signing in goes back to it. */
  function redirect(parsed, { user, to }) {
    if (!user) {
      rememberReturn(win.location.hash);
    }
    const back = user && parsed.name === SIGN_IN_ROUTE ? takeReturn() : null;
    navigate(back ?? to);
  }

  /**
   * Reloads the auth state, then shows hash (the current one by default). Pages call this after
   * sign-in, sign-out or setup, so routing never decides on a stale state.
   */
  async function refresh(hash = win.location.hash) {
    await loadAuth();
    if (hash !== win.location.hash) {
      navigate(hash);
      return;
    }
    await showRoute(parseHash(hash));
  }

  function onSignedOut() {
    rememberReturn(win.location.hash);
    if (state.auth) {
      state.auth = { ...state.auth, user: null };
    }
    navigate(SIGNED_OUT_HASH);
  }

  const router = createRouter({ win, onRoute: showRoute });

  async function start() {
    try {
      await loadAuth();
    } catch {
      root.replaceChildren(h('p', { class: 'banner', role: 'alert' }, LOAD_FAILED_MESSAGE));
      toast(LOAD_FAILED_MESSAGE, LOAD_ERROR_KIND);
      return;
    }
    api.events.addEventListener(SIGNED_OUT_EVENT, onSignedOut);
    router.start();
  }

  return { start };
}

applyTheme();
const app = createApp({
  root: document.getElementById('app'),
  toastRegion: document.getElementById('toasts'),
  api: createApi(),
});
app.start();
