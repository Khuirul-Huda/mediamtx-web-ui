// The dialog that chooses which cameras are on the wall and in which order.
import { h } from '../../lib/dom.js';
import { icon } from '../../shell.js';
import { moved } from './settings.js';

const TITLE = 'Cameras on the wall';
const DONE_LABEL = 'Done';
const ALL_LABEL = 'Show all';
const UP_LABEL = 'Move up';
const DOWN_LABEL = 'Move down';

function moveButton({ label, iconName, disabled, onClick }) {
  return h('button', { type: 'button', class: 'btn btn-round', 'aria-label': label, disabled, onClick }, icon(iconName));
}

function row(state, camera) {
  const index = state.chosen.indexOf(camera.name);
  const picked = index >= 0;
  const toggle = () => {
    state.chosen = picked ? state.chosen.filter((name) => name !== camera.name) : [...state.chosen, camera.name];
    state.draw();
  };
  const move = (step) => () => {
    state.chosen = moved(state.chosen, index, step);
    state.draw();
  };
  return h('li', { class: 'picker-row' },
    h('label', { class: 'check' }, h('input', { type: 'checkbox', checked: picked, onChange: toggle }), camera.label),
    picked ? h('div', { class: 'tools' },
      moveButton({ label: `${UP_LABEL}: ${camera.label}`, iconName: 'chevron_up', disabled: index === 0, onClick: move(-1) }),
      moveButton({ label: `${DOWN_LABEL}: ${camera.label}`, iconName: 'chevron_down',
        disabled: index === state.chosen.length - 1, onClick: move(1) })) : null);
}

/** The chosen cameras first, in their order, then the rest. */
function ordered(cameras, chosen) {
  const rank = (camera) => (chosen.includes(camera.name) ? chosen.indexOf(camera.name) : chosen.length);
  return [...cameras].sort((a, b) => rank(a) - rank(b));
}

/**
 * Opens the picker. cameras is [{name, label}], chosen the names now on the wall. onDone(names)
 * gets the new list; an empty list means every camera. Returns the dialog, so a page that goes away can close it.
 */
export function openPicker({ cameras, chosen, onDone }) {
  const list = h('ul', { class: 'picker-list' });
  const state = { chosen: [...chosen] };
  state.draw = () => list.replaceChildren(...ordered(cameras, state.chosen).map((camera) => row(state, camera)));
  const finish = (names) => {
    dialog.close();
    onDone(names);
  };
  const dialog = h('dialog', { class: 'dialog picker', 'aria-label': TITLE },
    h('h2', {}, TITLE),
    list,
    h('div', { class: 'row-end' },
      h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => finish([]) }, ALL_LABEL),
      h('button', { type: 'button', class: 'btn btn-primary', onClick: () => finish(state.chosen) }, DONE_LABEL)));
  dialog.addEventListener('close', () => dialog.remove());
  state.draw();
  document.body.append(dialog);
  dialog.showModal();
  return dialog;
}
