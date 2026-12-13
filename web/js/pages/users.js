// Users page (admin): list with status, create, role, turn off or on, reset invite, delete.
import { h, field, selectField, copyRow, confirmDialog } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { formatAbsolute } from '../lib/format.js';

const ROLE_OPTIONS = [['viewer', 'Viewer'], ['operator', 'Operator'], ['admin', 'Admin']];
const DEFAULT_ROLE = 'viewer';
const ENROLL_LINK_LABEL = 'Enroll link';
const NO_CLEANUP = () => {};

/** The invite URL as an absolute link: the server answers with a path such as "/#/enroll?token=...". */
export function absoluteEnrollUrl(enrollUrl, origin) {
  return new URL(enrollUrl, origin).href;
}

/** Human status for the list: turned off, locked until a time, invite pending, or enrolled. */
export function userStatus(user, nowMs = Date.now()) {
  if (user.disabled) {
    return 'Turned off';
  }
  if (user.lockedUntil && Date.parse(user.lockedUntil) > nowMs) {
    return `Locked until ${formatAbsolute(user.lockedUntil)}`;
  }
  return user.enrolled ? 'Enrolled' : 'Invite pending';
}

function roleLabel(role) {
  return ROLE_OPTIONS.find(([value]) => value === role)?.[1] ?? role;
}

/** Runs a change, then reloads the list. Failures are shown as a toast with the server message. */
async function mutate(view, action) {
  try {
    await action();
    await loadUsers(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function showEnrollLink(view, name, enrollUrl) {
  const link = absoluteEnrollUrl(enrollUrl, window.location.origin);
  view.result.replaceChildren(h('section', { class: 'card enroll-box', 'aria-labelledby': 'enroll-h' },
    h('h2', { id: 'enroll-h' }, `Invite for ${name}`),
    h('p', {}, 'Send this link to the user. It opens the page where they choose their password.'),
    copyRow({ label: ENROLL_LINK_LABEL, value: link, onResult: view.context.toast })));
}

async function submitCreate(event, view) {
  event.preventDefault();
  const form = event.currentTarget;
  const name = new FormData(form).get('name')?.trim() ?? '';
  const role = form.querySelector('select').value;
  try {
    const { user, enrollUrl } = await view.context.api.post('/users', { name, role });
    form.reset();
    showEnrollLink(view, user.name, enrollUrl);
    await loadUsers(view);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function createForm(view) {
  const form = h('form', { class: 'card toolbar-form', 'aria-labelledby': 'create-h' },
    h('h2', { id: 'create-h' }, 'Add a user'),
    field('new-user-name', 'Name', { name: 'name', type: 'text', autocomplete: 'off', required: true }),
    selectField({ id: 'new-user-role', labelText: 'Role', choices: ROLE_OPTIONS, selected: DEFAULT_ROLE }),
    h('button', { type: 'submit', class: 'btn btn-primary' }, 'Create user'));
  form.addEventListener('submit', (event) => submitCreate(event, view));
  return form;
}

function changeRole(view, userId, role) {
  return mutate(view, () => view.context.api.patch(`/users/${userId}`, { role }));
}

function setDisabled(view, user, disabled) {
  return mutate(view, () => view.context.api.patch(`/users/${user.id}`, { disabled }));
}

async function resetInvite(view, user) {
  try {
    const { enrollUrl } = await view.context.api.post(`/users/${user.id}/reset`);
    showEnrollLink(view, user.name, enrollUrl);
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

function confirmDelete(view, user) {
  confirmDialog({
    title: `Delete ${user.name}?`,
    message: 'This user can no longer sign in. This cannot be undone.',
    confirmLabel: 'Delete user',
    onConfirm: () => mutate(view, () => view.context.api.del(`/users/${user.id}`)),
  });
}

function actionButton(label, onClick) {
  return h('button', { type: 'button', class: 'btn btn-tonal', onClick }, label);
}

function roleSelect(view, user) {
  const options = ROLE_OPTIONS.map(([value, text]) => h('option', { value, selected: value === user.role }, text));
  return h('select', {
    'aria-label': `Role for ${user.name}`,
    onChange: (event) => changeRole(view, user.id, event.currentTarget.value),
  }, ...options);
}

/** Buttons for one row. Disable and Delete are left out on the signed-in admin's own row: the server refuses both. */
function rowActions(view, user) {
  const isSelf = user.name === view.context.user?.name;
  const reset = actionButton('Reset password', () => resetInvite(view, user));
  if (isSelf) {
    return [roleSelect(view, user), reset];
  }
  return [
    roleSelect(view, user),
    actionButton(user.disabled ? 'Enable' : 'Disable', () => setDisabled(view, user, !user.disabled)),
    reset,
    actionButton('Delete', () => confirmDelete(view, user)),
  ];
}

function userRow(user, view) {
  return h('li', { class: 'user-row' },
    h('div', { class: 'user-id' },
      h('strong', {}, user.name),
      h('span', { class: `pill pill-role-${user.role}` }, roleLabel(user.role)),
      h('span', { class: 'sub' }, userStatus(user))),
    h('div', { class: 'user-actions' }, rowActions(view, user)));
}

async function loadUsers(view) {
  try {
    const { items } = await view.context.api.get('/users');
    view.list.replaceChildren(...items.map((user) => userRow(user, view)));
  } catch (err) {
    view.context.toast(err.message, 'error');
  }
}

/** Renders the users page. Only admins reach it; the router checks the role. */
export function render(container, context) {
  const view = { context, list: h('ul', { class: 'user-list', 'aria-label': 'Users' }), result: h('div', {}) };
  container.replaceChildren(
    pageHeader({ title: 'Users', subtitle: 'Local sign-in accounts' }),
    h('div', { class: 'page-body stack' }, createForm(view), view.result, view.list));
  loadUsers(view);
  return NO_CLEANUP;
}

