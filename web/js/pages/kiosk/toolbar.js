// The kiosk's controls. They hide after a few idle seconds (autoHide.js).
import { h } from '../../lib/dom.js';
import { icon } from '../../shell.js';
import { GRIDS, ROTATIONS } from './settings.js';
import { HOME_HASH } from '../watch/selection.js';

const LEAVE_LABEL = 'Leave';
const LAYOUT_LABEL = 'Layout';
const CAMERAS_LABEL = 'Cameras';
const ROTATE_LABEL = 'Rotate';
const ROTATE_OFF = 'Rotate off';
const NAMES_LABEL = 'Names';
const COPY_LABEL = 'Copy address';
const FULL_LABEL = 'Full screen';
const rotateText = (seconds) => (seconds === 0 ? ROTATE_OFF : `Every ${seconds} s`);

function button(label, iconName, onClick) {
  return h('button', { type: 'button', class: 'btn btn-glass', onClick }, icon(iconName), h('span', {}, label));
}

/**
 * Creates the toolbar. handlers: onGrid(n), onRotate(seconds), onNames(), onCameras(),
 * onCopy(), onFullScreen(). update(settings, pageText) reflects the current wall.
 */
export function createToolbar(handlers) {
  const grids = GRIDS.map((grid) => h('button', { type: 'button', class: 'chip', 'aria-label': `${LAYOUT_LABEL} ${grid}`,
    onClick: () => handlers.onGrid(grid) }, String(grid)));
  const rotate = h('select', { class: 'kiosk-select', 'aria-label': ROTATE_LABEL,
    onChange: (event) => handlers.onRotate(Number(event.currentTarget.value)) },
    ROTATIONS.map((seconds) => h('option', { value: String(seconds) }, rotateText(seconds))));
  const names = h('button', { type: 'button', class: 'chip', onClick: () => handlers.onNames() }, NAMES_LABEL);
  const page = h('span', { class: 'kiosk-page', role: 'status' });
  const element = h('div', { class: 'kiosk-bar', role: 'toolbar', 'aria-label': 'Kiosk' },
    h('a', { class: 'btn btn-glass', href: HOME_HASH }, icon('chevron_left'), h('span', {}, LEAVE_LABEL)),
    h('div', { class: 'chiprow', role: 'group', 'aria-label': LAYOUT_LABEL }, grids),
    button(CAMERAS_LABEL, 'videocam_fill', () => handlers.onCameras()),
    rotate, names,
    button(COPY_LABEL, 'link', () => handlers.onCopy()),
    document.fullscreenEnabled ? button(FULL_LABEL, 'arrow_up_left_arrow_down_right', () => handlers.onFullScreen()) : null,
    page);

  return {
    element,
    update(settings, pageText) {
      grids.forEach((chip, index) => chip.setAttribute('aria-pressed', String(GRIDS[index] === settings.grid)));
      rotate.value = String(settings.rotate);
      names.setAttribute('aria-pressed', String(settings.names));
      page.textContent = pageText;
    },
  };
}
