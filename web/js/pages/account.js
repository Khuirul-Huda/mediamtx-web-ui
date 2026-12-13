// Account page: name and role, password change, streaming password, sign out,
// and on phones the links to the sections that do not fit in the tab bar.
import { h, attempt, copyButton, showError } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { ROUTES, roleAtLeast } from '../router.js';
import { passwordFields } from '../auth/passwordFields.js';
import { passwordProblem, setPassword, withOpaqueClient } from '../auth/flows.js';

const CHANGE_LABEL = 'Change password';
const CHANGING_TEXT = 'Checking password…';
const CREATE_TOKEN_LABEL = 'Create streaming password';
const CREATING_TEXT = 'Creating…';
const SIGN_OUT_LABEL = 'Sign out';
const SIGNING_OUT_TEXT = 'Signing out…';
const TOKEN_HINT = 'Use it as the password for RTSP, WebRTC or HLS with your user name';
const TOKEN_ONCE_TEXT = 'It is shown once. Copy it now.';
const HAS_TOKEN_TEXT = 'A streaming password exists. Creating a new one replaces it.';
const NO_TOKEN_TEXT = 'No streaming password yet.';
const CHANGED_TOAST = 'Password changed.';
const NO_CLEANUP = () => {};

function section(title, ...children) {
  return h('section', { class: 'section' }, h('h2', {}, title), ...children);
}

function passwordSection(context) {
  const errorSlot = h('div', { class: 'error-slot' });
  const button = h('button', { type: 'submit', class: 'btn btn-primary' }, CHANGE_LABEL);
  const form = h('form', { class: 'stack' },
    passwordFields({ idPrefix: 'account', passwordLabel: 'New password', confirmLabel: 'Confirm new password' }),
    errorSlot,
    button);
  form.addEventListener('submit', (event) => submitPassword(event, { context, button, errorSlot }));
  return section('Change password', form);
}

async function submitPassword(event, { context, button, errorSlot }) {
  event.preventDefault();
  const form = event.currentTarget;
  const data = new FormData(form);
  const problem = passwordProblem(data.get('password') ?? '', data.get('confirm') ?? '');
  if (problem) {
    showError(errorSlot, problem);
    return;
  }
  const changed = await attempt({ button, label: CHANGE_LABEL, busyText: CHANGING_TEXT, errorSlot }, () =>
    withOpaqueClient((opaque) => setPassword({
      api: context.api,
      opaque,
      password: data.get('password'),
      finishPath: '/me/password/finish',
      begin: async (request) => ({ username: context.user.name, ...(await context.api.post('/me/password/start', { request })) }),
    })));
  if (changed) {
    form.reset();
    context.toast(CHANGED_TOAST);
  }
}

function tokenView(token, toast) {
  return h('div', { class: 'stack' },
    h('p', {}, TOKEN_ONCE_TEXT),
    h('div', { class: 'copy-row' }, h('code', { class: 'mono token' }, token), copyButton(token, toast)),
    h('p', { class: 'hint' }, TOKEN_HINT));
}

async function createToken({ context, button, slot, errorSlot }) {
  await attempt({ button, label: CREATE_TOKEN_LABEL, busyText: CREATING_TEXT, errorSlot }, async () => {
    const { token } = await context.api.post('/me/stream-token');
    slot.replaceChildren(tokenView(token, context.toast));
  });
}

async function loadTokenStatus(context, status) {
  try {
    const me = await context.api.get('/me');
    status.textContent = me.streamToken ? HAS_TOKEN_TEXT : NO_TOKEN_TEXT;
  } catch (err) {
    status.textContent = err.message;
  }
}

function streamSection(context) {
  const status = h('p', { class: 'sub' }, '…');
  const slot = h('div', {});
  const errorSlot = h('div', { class: 'error-slot' });
  const button = h('button', { type: 'button', class: 'btn btn-primary' }, CREATE_TOKEN_LABEL);
  button.addEventListener('click', () => createToken({ context, button, slot, errorSlot }));
  loadTokenStatus(context, status);
  return section('Streaming password', status, button, errorSlot, slot);
}

function signOutSection(context) {
  const errorSlot = h('div', { class: 'error-slot' });
  const button = h('button', { type: 'button', class: 'btn btn-danger' }, SIGN_OUT_LABEL);
  button.addEventListener('click', async () => {
    const done = await attempt({ button, label: SIGN_OUT_LABEL, busyText: SIGNING_OUT_TEXT, errorSlot }, () =>
      context.api.post('/auth/logout'));
    if (done) {
      await context.refresh();
    }
  });
  return section('Sign out', errorSlot, button);
}

function moreLinks(role) {
  const items = Object.entries(ROUTES)
    .filter(([, entry]) => entry.label && !entry.tab && roleAtLeast(role, entry.minRole))
    .map(([name, entry]) => h('li', {}, h('a', { href: `#/${name}` }, entry.label)));
  return h('section', { class: 'section phone-only', 'aria-labelledby': 'more-h' },
    h('h2', { id: 'more-h' }, 'More'),
    h('ul', { class: 'link-list' }, items));
}

/** Renders the account page for the signed-in user. */
export function render(container, context) {
  const { user } = context;
  container.replaceChildren(
    pageHeader({ title: 'Account', subtitle: `${user.name} · ${user.role}` }),
    section('Sign-in', h('p', {}, `Signed in as ${user.name}, role ${user.role}.`)),
    passwordSection(context),
    streamSection(context),
    moreLinks(user.role),
    signOutSection(context),
  );
  return NO_CLEANUP;
}
