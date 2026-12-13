// Element builder and small DOM helpers. Text is always set with textContent (or a
// text node), never with innerHTML, so server data cannot inject markup.

const PROPERTY_KEYS = new Set(['value', 'checked', 'selected']);
const CLASS_KEY = 'class';
const EVENT_PREFIX = 'on';
const DIALOG_CLASS = 'dialog';
const COPY_FAILED_MESSAGE = 'Copy failed. Select the text and copy it by hand.';
const COPIED_MESSAGE = 'Copied';

function applyEvent(el, key, handler) {
  el.addEventListener(key.slice(EVENT_PREFIX.length).toLowerCase(), handler);
}

function applyAttribute(el, key, value) {
  if (value === false || value === null || value === undefined) {
    el.removeAttribute(key);
    return;
  }
  el.setAttribute(key, value === true ? '' : String(value));
}

function applyProp(el, key, value) {
  if (key === CLASS_KEY) {
    el.className = value;
    return;
  }
  if (key.startsWith(EVENT_PREFIX) && typeof value === 'function') {
    applyEvent(el, key, value);
    return;
  }
  if (PROPERTY_KEYS.has(key)) {
    el[key] = value;
    return;
  }
  applyAttribute(el, key, value);
}

function toNode(child) {
  return child instanceof Node ? child : document.createTextNode(String(child));
}

function isRenderable(child) {
  return child !== null && child !== undefined && child !== false;
}

/** Builds an element: h('button', {class: 'btn', onClick: fn}, 'Save'). Props: attributes, properties, on* listeners. */
export function h(tag, props = {}, ...children) {
  const el = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    applyProp(el, key, value);
  }
  el.append(...children.flat(Infinity).filter(isRenderable).map(toNode));
  return el;
}

/** Removes all children of el. */
export function clear(el) {
  el.replaceChildren();
}

/** A label above an input, linked by id. Extra props go to the input. */
export function field(id, labelText, inputProps = {}) {
  return h('div', { class: 'field' }, h('label', { for: id }, labelText), h('input', { id, ...inputProps }));
}

/** A labelled select: choices is an array of [value, text]; selected is the initial value. */
export function selectField({ id, labelText, choices, selected }) {
  const options = choices.map(([value, text]) => h('option', { value, selected: value === selected }, text));
  return h('div', { class: 'field' }, h('label', { for: id }, labelText), h('select', { id }, ...options));
}

/** Copies text to the clipboard. Resolves with a message for the user. */
export async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return COPIED_MESSAGE;
  } catch {
    return COPY_FAILED_MESSAGE;
  }
}

/**
 * Opens a modal confirm dialog. The dialog is removed when it closes.
 * options: {title, message, confirmLabel, onConfirm}.
 */
export function confirmDialog({ title, message, confirmLabel, onConfirm }) {
  const titleId = `dialog-title-${Date.now()}`;
  const dialog = h('dialog', { class: DIALOG_CLASS, 'aria-labelledby': titleId },
    h('h2', { id: titleId }, title),
    h('p', {}, message),
    h('div', { class: 'row-end' },
      h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => dialog.close() }, 'Cancel'),
      h('button', { type: 'button', class: 'btn btn-danger', onClick: () => { dialog.close(); onConfirm(); } }, confirmLabel),
    ),
  );
  dialog.addEventListener('close', () => dialog.remove());
  document.body.append(dialog);
  dialog.showModal();
  return dialog;
}

/** A button that copies value to the clipboard and reports the result through onResult(message). */
export function copyButton(value, onResult) {
  const button = h('button', { type: 'button', class: 'btn btn-tonal' }, 'Copy');
  button.addEventListener('click', async () => onResult(await copyText(value)));
  return button;
}

/** A read-only value (an input, so it can be labelled) with a copy button. */
export function copyRow({ label, value, onResult }) {
  const input = h('input', { type: 'text', readonly: true, value, 'aria-label': label, class: 'copy-input mono' });
  return h('div', { class: 'copy-row' }, input, copyButton(value, onResult));
}

/** A small inline spinner with a text label, used while Argon2id or the network works. */
export function busyIndicator(text) {
  return h('span', { class: 'busy', role: 'status' }, h('span', { class: 'preloader active', 'aria-hidden': 'true' }), text);
}

/** An inline error line. role=alert so screen readers announce it. */
export function alertLine(message) {
  return h('p', { class: 'alert', role: 'alert' }, message);
}

/** Shows message in slot as an alert, or clears the slot when message is null. */
export function showError(slot, message) {
  slot.replaceChildren(message ? alertLine(message) : '');
}

/**
 * Runs action with the button disabled and showing busyText. A failure is shown in
 * errorSlot. Resolves true when action succeeded, false when it failed.
 */
export async function attempt({ button, label, busyText, errorSlot }, action) {
  showError(errorSlot, null);
  button.disabled = true;
  button.replaceChildren(busyIndicator(busyText));
  try {
    await action();
    return true;
  } catch (err) {
    showError(errorSlot, err.message);
    return false;
  } finally {
    button.disabled = false;
    button.replaceChildren(label);
  }
}

/**
 * Adds a stylesheet link to the document head once and resolves when it has loaded (or failed,
 * so a missing file never blocks a page). `doc` is injectable for tests.
 */
export function ensureStylesheet(href, doc = document) {
  if (doc.head.querySelector(`link[rel="stylesheet"][href="${href}"]`)) {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    const link = doc.createElement('link');
    link.rel = 'stylesheet';
    link.href = href;
    link.addEventListener('load', resolve, { once: true });
    link.addEventListener('error', resolve, { once: true });
    doc.head.append(link);
  });
}
