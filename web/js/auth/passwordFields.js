// The new-password fields shared by setup, enrollment and the account page.
// Named "password" and "confirm" so the form reads them with FormData.
import { h } from '../lib/dom.js';
import { passwordHint } from './flows.js';

function labelled(id, text, input) {
  return h('div', { class: 'field' }, h('label', { for: id }, text), input);
}

/** Two password inputs and a live length hint. ids are prefixed so pages can share the markup. */
export function passwordFields({ idPrefix, passwordLabel = 'Password', confirmLabel = 'Confirm password' }) {
  const passwordId = `${idPrefix}-password`;
  const confirmId = `${idPrefix}-confirm`;
  const hint = h('p', { class: 'hint', id: `${idPrefix}-hint` }, passwordHint(''));
  const password = h('input', {
    id: passwordId,
    name: 'password',
    type: 'password',
    autocomplete: 'new-password',
    required: true,
    'aria-describedby': hint.id,
    onInput: (event) => { hint.textContent = passwordHint(event.currentTarget.value); },
  });
  const confirm = h('input', { id: confirmId, name: 'confirm', type: 'password', autocomplete: 'new-password', required: true });
  return h('div', { class: 'stack' },
    labelled(passwordId, passwordLabel, password),
    hint,
    labelled(confirmId, confirmLabel, confirm));
}
