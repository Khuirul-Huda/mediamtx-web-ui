// Sign-in page. Signed-out only; the router sends signed-in users away from it.
import { h, field, attempt } from '../lib/dom.js';
import { logIn, withOpaqueClient } from '../auth/flows.js';

const SIGN_IN_LABEL = 'Sign in';
const CHECKING_TEXT = 'Checking password…';
const FORGOT_TEXT = 'Forgot your password? Ask an admin to reset it.';
const NO_CLEANUP = () => {};

async function submitLogin(event, { context, button, errorSlot }) {
  event.preventDefault();
  const data = new FormData(event.currentTarget);
  const signedIn = await attempt({ button, label: SIGN_IN_LABEL, busyText: CHECKING_TEXT, errorSlot }, () =>
    withOpaqueClient((opaque) => logIn({
      api: context.api, opaque, username: data.get('username'), password: data.get('password'),
    })));
  if (signedIn) {
    await context.refresh();
  }
}

function loginForm(context) {
  const errorSlot = h('div', { class: 'error-slot' });
  const button = h('button', { type: 'submit', class: 'btn btn-primary btn-lg' }, SIGN_IN_LABEL);
  const form = h('form', { class: 'stack', 'aria-labelledby': 'login-h' },
    field('login-user', 'Username', {
      name: 'username', type: 'text', autocomplete: 'username', required: true,
      value: context.params.username ?? '',
    }),
    field('login-pass', 'Password', { name: 'password', type: 'password', autocomplete: 'current-password', required: true }),
    errorSlot,
    button,
    h('p', { class: 'hint' }, FORGOT_TEXT));
  form.addEventListener('submit', (event) => submitLogin(event, { context, button, errorSlot }));
  return form;
}

/** Renders the sign-in form into container. */
export function render(container, context) {
  container.replaceChildren(h('section', { class: 'auth-card' },
    h('h1', { id: 'login-h' }, 'Sign in'),
    loginForm(context)));
  return NO_CLEANUP;
}
