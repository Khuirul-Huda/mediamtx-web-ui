// One notification card on the Notifications page: its switch, settings, events, channel list and buttons.
// The card reads its form into a payload (see model.js) and shows what the server answers.
import { h, attempt, showError } from '../../lib/dom.js';
import { EVENT_OPTIONS, buildPayload, sentText } from './model.js';

const SAVE_LABEL = 'Save';
const SAVING_TEXT = 'Saving…';
const TEST_LABEL = 'Send test';
const TESTING_TEXT = 'Sending…';
const SAVED_TOAST = 'Notification settings saved';
const TEST_SENT_TOAST = 'Test message sent';
const CHANNELS_HINT = 'Channels: leave empty for every monitored channel, or list paths separated by commas';

/** The form controls of one card, keyed so that the values can be read back. */
function makeControls(description) {
  const fields = new Map(description.fields.map((field) => [field.key, controlFor(description.name, field)]));
  const events = new Map(EVENT_OPTIONS.map(([name]) => [name, h('input', { type: 'checkbox', value: name })]));
  return {
    enabled: h('input', { type: 'checkbox', role: 'switch', id: `${description.name}-enabled`, 'aria-label': `${description.title} on` }),
    channels: h('input', { type: 'text', id: `${description.name}-channels`, 'aria-describedby': `${description.name}-channels-hint` }),
    fields,
    events,
  };
}

/** The input for one field: a select, or an input of the field's type. */
function controlFor(cardName, field) {
  const id = `${cardName}-${field.key}`;
  if (field.type === 'select') {
    const options = field.choices.map(([value, text]) => h('option', { value }, text));
    return h('select', { id }, ...options);
  }
  return h('input', { id, type: field.type, autocomplete: 'off', spellcheck: 'false' });
}

/** One labelled field row with its hint. */
function fieldRow(cardName, field, control) {
  return h('div', { class: 'field' },
    h('label', { for: `${cardName}-${field.key}` }, field.label),
    control,
    h('span', { class: 'sub' }, field.hint));
}

/** The checkboxes for the events a card can send. */
function eventChecks(events) {
  return EVENT_OPTIONS.map(([name, text]) => h('label', { class: 'check' }, events.get(name), ` ${text}`));
}

/** Fills the controls from the settings the server answered. A secret arrives as the mask and is shown as it is. */
function fillControls(controls, settings) {
  controls.enabled.checked = Boolean(settings.enabled);
  controls.channels.value = (settings.paths ?? []).join(', ');
  for (const [name, box] of controls.events) {
    box.checked = (settings.events ?? []).includes(name);
  }
  for (const [key, control] of controls.fields) {
    control.value = settings[key] === undefined ? '' : String(settings[key]);
  }
}

/** Reads the controls into the values buildPayload takes. */
function readValues(controls) {
  const values = {
    enabled: controls.enabled.checked,
    events: [...controls.events].filter(([, box]) => box.checked).map(([name]) => name),
    channels: controls.channels.value,
  };
  for (const [key, control] of controls.fields) {
    values[key] = control.value;
  }
  return values;
}

/**
 * Builds one card. The returned show(view) fills it from GET /notifications and shows the card's status.
 * context gives api and toast, as for every page.
 */
export function cardElement(description, context) {
  const base = `/notifications/${description.name}`;
  const controls = makeControls(description);
  const message = h('p', { class: 'sub' });
  const status = h('p', { class: 'sub' });
  const lastError = h('p', { class: 'sub', role: 'status' });
  const save = h('button', { type: 'button', class: 'btn btn-primary' }, SAVE_LABEL);
  const test = h('button', { type: 'button', class: 'btn btn-tonal' }, TEST_LABEL);
  const apply = (view) => {
    fillControls(controls, view.settings);
    status.textContent = sentText(view.lastSentAt);
    lastError.textContent = view.lastError ? `Last error: ${view.lastError}` : '';
  };
  save.addEventListener('click', () => saveCard({ description, base, controls, save, message, context, apply }));
  test.addEventListener('click', () => sendTest({ base, button: test, message, context }));
  const el = h('section', { class: 'card stack', 'aria-labelledby': `${description.name}-h` },
    h('div', { class: 'toolbar-form' },
      h('h2', { id: `${description.name}-h` }, description.title),
      h('label', { class: 'check' }, controls.enabled, ' On')),
    ...description.fields.map((field) => fieldRow(description.name, field, controls.fields.get(field.key))),
    h('fieldset', { class: 'stack' },
      h('legend', {}, 'Send these events'),
      ...eventChecks(controls.events)),
    h('div', { class: 'field' },
      h('label', { for: `${description.name}-channels` }, 'Only these channels'),
      controls.channels,
      h('span', { class: 'sub', id: `${description.name}-channels-hint` }, CHANNELS_HINT)),
    h('div', { class: 'toolbar-form' }, save, test),
    message, status, lastError);
  return { el, show: apply };
}

/** Saves the card. The server's answer replaces the form, so a kept secret shows as the mask again. */
async function saveCard({ description, base, controls, save, message, context, apply }) {
  const payload = buildPayload(description.name, readValues(controls));
  let answer = null;
  const saved = await attempt({ button: save, label: SAVE_LABEL, busyText: SAVING_TEXT, errorSlot: message },
    async () => { answer = await context.api.put(base, payload); });
  if (saved) {
    apply(answer);
    context.toast(SAVED_TOAST, 'info');
  }
}

/** Sends the test message with the saved settings. A failure is shown in the card. */
async function sendTest({ base, button, message, context }) {
  const sent = await attempt({ button, label: TEST_LABEL, busyText: TESTING_TEXT, errorSlot: message },
    () => context.api.post(`${base}/test`));
  if (sent) {
    showError(message, null);
    context.toast(TEST_SENT_TOAST, 'info');
  }
}
