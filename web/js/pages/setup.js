// First-admin setup. Opened from the setup link printed in the server log (#/setup?token=...).
import { h, field, attempt, showError } from '../lib/dom.js';
import { normalizeUsername, passwordProblem, setPassword, withOpaqueClient } from '../auth/flows.js';
import { passwordFields } from '../auth/passwordFields.js';

const CREATE_LABEL = 'Create admin account';
const CREATING_TEXT = 'Checking password…';
const NO_TOKEN_TEXT = 'Open the setup link printed in the server log to create the first admin account.';
const EMPTY_USERNAME_TEXT = 'Enter a username.';
const CREATED_TOAST = 'Admin account created. Sign in to continue.';
const NO_CLEANUP = () => {};

function checkInput(data) {
  if (normalizeUsername(data.get('username')) === '') {
    return EMPTY_USERNAME_TEXT;
  }
  return passwordProblem(data.get('password') ?? '', data.get('confirm') ?? '');
}

async function submitSetup(event, { context, token, button, errorSlot }) {
  event.preventDefault();
  const data = new FormData(event.currentTarget);
  const problem = checkInput(data);
  if (problem) {
    showError(errorSlot, problem);
    return;
  }
  const username = normalizeUsername(data.get('username'));
  const created = await attempt({ button, label: CREATE_LABEL, busyText: CREATING_TEXT, errorSlot }, () =>
    withOpaqueClient((opaque) => setPassword({
      api: context.api,
      opaque,
      password: data.get('password'),
      finishPath: '/auth/setup/finish',
      begin: async (request) => ({ username, ...(await context.api.post('/auth/setup/start', { token, username, request })) }),
    })));
  if (created) {
    context.toast(CREATED_TOAST);
    await context.refresh(`#/login?username=${encodeURIComponent(username)}`);
  }
}

function setupForm(context, token) {
  const errorSlot = h('div', { class: 'error-slot' });
  const button = h('button', { type: 'submit', class: 'btn btn-primary btn-lg' }, CREATE_LABEL);
  const form = h('form', { class: 'stack', 'aria-labelledby': 'setup-h' },
    field('setup-user', 'Username', { name: 'username', type: 'text', autocomplete: 'username', required: true }),
    passwordFields({ idPrefix: 'setup' }),
    errorSlot,
    button);
  form.addEventListener('submit', (event) => submitSetup(event, { context, token, button, errorSlot }));
  return form;
}

/** Renders the setup page: instructions without a token, otherwise the account form. */
export function render(container, context) {
  const token = context.params.token;
  const body = token
    ? setupForm(context, token)
    : h('p', { class: 'sub', role: 'status' }, NO_TOKEN_TEXT);
  container.replaceChildren(h('section', { class: 'auth-card' }, h('h1', { id: 'setup-h' }, 'Create the admin account'), body));
  return NO_CLEANUP;
}
