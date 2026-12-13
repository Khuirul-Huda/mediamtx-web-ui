// The add and edit channel dialog. Save sends a POST for a new channel, or a PATCH with only
// the changed fields for an existing one. Server errors are shown in a toast, or under the extra
// settings when the server refuses one of them. Only an admin sees the extra settings.
import { h, field } from '../../lib/dom.js';
import { channelValues, changedFields, createBody } from './channelPayload.js';
import { rowsFromExtras, extrasFromRows } from './extraRows.js';
import { monitoringControl } from './monitoringControl.js';

const NAME_ID = 'channel-name';
const PATH_ID = 'channel-path';
const SOURCE_ID = 'channel-source';
const DESCRIPTION_ID = 'channel-description';
const RECORD_ID = 'channel-record';
const KEYS_LIST_ID = 'path-default-keys';
const PATH_DEFAULTS_PATH = '/server/config/path-defaults';
const ADD_TITLE = 'Add channel';
const EDIT_TITLE = 'Edit channel';
const SAVE_LABEL = 'Save';
const CANCEL_LABEL = 'Cancel';
const ADD_SETTING_LABEL = 'Add setting';
const REMOVE_SETTING_LABEL = 'Remove';
const EXTRA_TITLE = 'Extra MediaMTX settings';
const SOURCE_HINT = 'Leave the password masked to keep the saved one.';
const EXTRA_HINT = 'Key and value of a MediaMTX path setting. A value is read as JSON when it parses (5, true), '
  + 'otherwise as text. Only admins can add a runOn command.';
const REFUSED_STATUSES = [400, 403];

function readValues(form) {
  const { elements } = form;
  return {
    name: elements.name.value.trim(),
    path: elements.path.value.trim(),
    source: elements.source.value.trim(),
    description: elements.description.value.trim(),
    record: elements.record.checked,
  };
}

function formFields(values) {
  return [
    field(NAME_ID, 'Name', { name: 'name', type: 'text', required: true, value: values.name, autocomplete: 'off' }),
    field(PATH_ID, 'Path', { name: 'path', type: 'text', required: true, value: values.path, autocomplete: 'off' }),
    field(SOURCE_ID, 'Source URL', { name: 'source', type: 'text', value: values.source, autocomplete: 'off' }),
    h('p', { class: 'hint' }, SOURCE_HINT),
    h('div', { class: 'field' },
      h('label', { for: DESCRIPTION_ID }, 'Description'),
      h('textarea', { id: DESCRIPTION_ID, name: 'description', rows: 2 }, values.description)),
    h('label', { class: 'check', for: RECORD_ID },
      h('input', { id: RECORD_ID, name: 'record', type: 'checkbox', checked: values.record }), 'Record'),
  ];
}

async function save({ api, channel, initial, values }) {
  if (channel) {
    const changes = changedFields(initial, values);
    return Object.keys(changes).length === 0 ? null : api.patch(`/channels/${channel.id}`, changes);
  }
  return api.post('/channels', createBody(values));
}

/** One editable row of the extra settings: a setting name and its value text. */
function extraRow(row, onRemove) {
  const key = h('input', { type: 'text', class: 'mono', list: KEYS_LIST_ID, value: row.key, autocomplete: 'off', 'aria-label': 'Setting name' });
  const text = h('input', { type: 'text', class: 'mono', value: row.text, autocomplete: 'off', 'aria-label': 'Setting value' });
  key.addEventListener('input', () => { row.key = key.value; });
  text.addEventListener('input', () => { row.text = text.value; });
  return h('div', { class: 'extra-row' }, key, text,
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: onRemove }, REMOVE_SETTING_LABEL));
}

/** The admin-only section for extra MediaMTX settings. It returns its rows and the box for server refusals. */
function extrasSection(initialExtra, api) {
  const rows = rowsFromExtras(initialExtra);
  const list = h('div', { class: 'stack' });
  const error = h('p', { class: 'hint error', role: 'alert' });
  const draw = () => list.replaceChildren(...rows.map((row, index) => extraRow(row, () => {
    rows.splice(index, 1);
    draw();
  })));
  draw();
  const add = h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => { rows.push({ key: '', text: '' }); draw(); } },
    ADD_SETTING_LABEL);
  const datalist = h('datalist', { id: KEYS_LIST_ID });
  loadSettingNames(api, datalist);
  const element = h('fieldset', { class: 'stack extras' }, h('legend', {}, EXTRA_TITLE),
    h('p', { class: 'hint' }, EXTRA_HINT), list, add, datalist, error);
  return { element, rows, error };
}

/** Fills the suggestions with the MediaMTX path setting names. Without them the field still works. */
async function loadSettingNames(api, datalist) {
  try {
    const defaults = await api.get(PATH_DEFAULTS_PATH);
    datalist.replaceChildren(...Object.keys(defaults).map((name) => h('option', { value: name })));
  } catch {
    datalist.replaceChildren();
  }
}

/** True when the server refused the extra settings of a save, so the message belongs under the section. */
function isExtraRefusal(err, extra) {
  return REFUSED_STATUSES.includes(err.status) && Object.keys(extra).length > 0;
}

/** Opens the channel dialog. channel is the channel to edit, or null to add one. admin shows the extra settings. */
export function openChannelSheet({ api, toast, channel = null, admin = false, onSaved }) {
  const initial = channelValues(channel);
  const section = admin ? extrasSection(initial.extra, api) : null;
  const form = h('form', { class: 'stack', 'aria-label': channel ? EDIT_TITLE : ADD_TITLE }, ...formFields(initial),
    ...(section ? [section.element] : []),
    ...(channel?.managed ? [monitoringControl({ api, channel })] : []),
    h('div', { class: 'row-end' },
      h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => dialog.close() }, CANCEL_LABEL),
      h('button', { type: 'submit', class: 'btn btn-primary' }, SAVE_LABEL)));
  const dialog = h('dialog', { class: 'dialog sheet' },
    h('h2', {}, channel ? EDIT_TITLE : ADD_TITLE), form);
  dialog.addEventListener('close', () => dialog.remove());
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const values = { ...readValues(form), extra: section ? extrasFromRows(section.rows) : initial.extra };
    if (section) section.error.textContent = '';
    try {
      await save({ api, channel, initial, values });
      dialog.close();
      onSaved();
    } catch (err) {
      if (section && isExtraRefusal(err, values.extra)) {
        section.error.textContent = err.message;
      } else {
        toast(err.message, 'error');
      }
    }
  });
  document.body.append(dialog);
  dialog.showModal();
  return dialog;
}
