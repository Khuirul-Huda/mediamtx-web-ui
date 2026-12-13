// The day picker above the timeline: previous and next day buttons, a date input and the
// zoom choice (24 h, 6 h, 1 h). Changing the day goes through go(); zoom is local.
import { h } from '../../lib/dom.js';
import { ZOOM_HOURS } from '../../lib/timeline.js';
import { formatDayTitle, isDayKey, shiftDay } from '../../lib/clock.js';

const PREVIOUS_LABEL = 'Previous day';
const NEXT_LABEL = 'Next day';
const DAY_LABEL = 'Day';
const ZOOM_LABEL = 'Zoom';
const ZOOM_TEXT = (hours) => `${hours} h`;
const ICON_CLASS = 'f7-icons';
const PREVIOUS_DAY = -1;
const NEXT_DAY = 1;

function dayButton(label, icon, onClick) {
  return h('button', { type: 'button', class: 'icon-btn', 'aria-label': label, onClick },
    h('i', { class: ICON_CLASS, 'aria-hidden': 'true' }, icon));
}

/** The previous/next buttons, the date input and the day title. go({day}) moves to another day. */
export function buildDayBar({ day, go }) {
  const dateInput = h('input', {
    type: 'date',
    class: 'day-input',
    value: day,
    'aria-label': DAY_LABEL,
    onChange: (event) => {
      const chosen = event.currentTarget.value;
      if (isDayKey(chosen)) {
        go({ day: chosen });
      }
    },
  });
  return h('div', { class: 'day-bar' },
    dayButton(PREVIOUS_LABEL, 'chevron_left', () => go({ day: shiftDay(day, PREVIOUS_DAY) })),
    h('h2', { class: 'day-title' }, formatDayTitle(day)),
    dateInput,
    dayButton(NEXT_LABEL, 'chevron_right', () => go({ day: shiftDay(day, NEXT_DAY) })));
}

/** The 24 h / 6 h / 1 h zoom choice. onPick(hours) is called with the chosen zoom. */
export function buildZoomBar({ onPick }) {
  const buttons = new Map(ZOOM_HOURS.map((hours) => [hours, h('button', {
    type: 'button',
    class: 'chip',
    'aria-pressed': 'false',
    onClick: () => onPick(hours),
  }, ZOOM_TEXT(hours))]));
  const element = h('div', { class: 'zoom-bar', role: 'group', 'aria-label': ZOOM_LABEL }, ...buttons.values());
  return {
    element,
    update(activeHours) {
      for (const [hours, button] of buttons) {
        button.setAttribute('aria-pressed', String(hours === activeHours));
      }
    },
  };
}
