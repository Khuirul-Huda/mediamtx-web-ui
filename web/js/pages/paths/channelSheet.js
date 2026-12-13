// The add and edit channel dialog. Save sends a POST for a new channel, or a PATCH with only
// the changed fields for an existing one. Server errors are shown in a toast.
import { h, field } from '../../lib/dom.js';
import { channelValues, changedFields, createBody } from './channelPayload.js';

const NAME_ID = 'channel-name';
const PATH_ID = 'channel-path';
const SOURCE_ID = 'channel-source';
const DESCRIPTION_ID = 'channel-description';
const RECORD_ID = 'channel-record';
const ADD_TITLE = 'Add channel';
const EDIT_TITLE = 'Edit channel';
const SAVE_LABEL = 'Save';
const CANCEL_LABEL = 'Cancel';
const SOURCE_HINT = 'Leave the password masked to keep the saved one.';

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

/** Opens the channel dialog. channel is the channel to edit, or null to add one. */
export function openChannelSheet({ api, toast, channel = null, onSaved }) {
  const initial = channelValues(channel);
  const form = h('form', { class: 'stack', 'aria-label': channel ? EDIT_TITLE : ADD_TITLE }, ...formFields(initial),
    h('div', { class: 'row-end' },
      h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => dialog.close() }, CANCEL_LABEL),
      h('button', { type: 'submit', class: 'btn btn-primary' }, SAVE_LABEL)));
  const dialog = h('dialog', { class: 'dialog sheet' },
    h('h2', {}, channel ? EDIT_TITLE : ADD_TITLE), form);
  dialog.addEventListener('close', () => dialog.remove());
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    try {
      await save({ api, channel, initial, values: readValues(form) });
      dialog.close();
      onSaved();
    } catch (err) {
      toast(err.message, 'error');
    }
  });
  document.body.append(dialog);
  dialog.showModal();
  return dialog;
}
