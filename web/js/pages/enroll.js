// Enrollment: a user opens the invite link from an admin and chooses a password.
import { h, field, attempt, alertLine, showError } from '../lib/dom.js';
import { passwordProblem, setPassword, withOpaqueClient } from '../auth/flows.js';
import { passwordFields } from '../auth/passwordFields.js';

const SET_LABEL = 'Set password';
const SAVING_TEXT = 'Checking password…';
const INCOMPLETE_TEXT = 'This link is not complete. Ask an admin for a new invite link.';
const SAVED_TOAST = 'Password set. Sign in to continue.';
const NO_CLEANUP = () => {};

async function fetchUsername(api, token) {
  const answer = await api.get(`/auth/enroll?token=${encodeURIComponent(token)}`);
  return answer.username;
}

async function submitEnroll(event, { context, token, username, button, errorSlot }) {
  event.preventDefault();
  const data = new FormData(event.currentTarget);
  const problem = passwordProblem(data.get('password') ?? '', data.get('confirm') ?? '');
  if (problem) {
    showError(errorSlot, problem);
    return;
  }
  const saved = await attempt({ button, label: SET_LABEL, busyText: SAVING_TEXT, errorSlot }, () =>
    withOpaqueClient((opaque) => setPassword({
      api: context.api,
      opaque,
      password: data.get('password'),
      finishPath: '/auth/enroll/finish',
      begin: (request) => context.api.post('/auth/enroll/start', { token, request }),
    })));
  if (saved) {
    context.toast(SAVED_TOAST);
    context.navigate(`#/login?username=${encodeURIComponent(username)}`);
  }
}

function enrollForm(context, token, username) {
  const errorSlot = h('div', { class: 'error-slot' });
  const button = h('button', { type: 'submit', class: 'btn btn-primary btn-lg' }, SET_LABEL);
  const form = h('form', { class: 'stack', 'aria-labelledby': 'enroll-h' },
    passwordFields({ idPrefix: 'enroll' }),
    errorSlot,
    button);
  form.addEventListener('submit', (event) => submitEnroll(event, { context, token, username, button, errorSlot }));
  return h('div', { class: 'stack' }, h('p', { class: 'sub' }, `Choose a password for ${username}.`), form);
}

async function fillForm(container, context, token) {
  try {
    const username = await fetchUsername(context.api, token);
    container.replaceChildren(enrollForm(context, token, username));
  } catch (err) {
    container.replaceChildren(alertLine(err.message));
  }
}

/** Renders the enrollment page for the invite token in the link. */
export function render(container, context) {
  const token = context.params.token;
  const body = h('div', {}, h('p', { class: 'sub' }, 'Loading…'));
  container.replaceChildren(h('section', { class: 'auth-card' }, h('h1', { id: 'enroll-h' }, 'Set your password'), body));
  if (!token) {
    body.replaceChildren(h('p', { class: 'sub', role: 'status' }, INCOMPLETE_TEXT));
    return NO_CLEANUP;
  }
  fillForm(body, context, token);
  return NO_CLEANUP;
}
