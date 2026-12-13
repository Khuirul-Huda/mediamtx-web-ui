// The day timeline: spans drawn as bars on a zoomed window, hour ticks and a playhead.
// Positions are set through element.style (allowed by the CSP), never through style attributes.
import { h, clear } from '../../lib/dom.js';
import { layoutSpans, seekTimeInSpan, tickMarks } from '../../lib/timeline.js';
import { formatShortClock } from '../../lib/clock.js';

const PERCENT_SUFFIX = '%';
const SEEK_HINT = 'Click a bar to play from that moment';
const LEGEND = Object.freeze([['Recorded', 'tl-swatch-recorded']]);
const MS_PER_SECOND = 1000;
const BAR_SELECTOR = '.tl-bar';
// The span each drawn bar shows, so a click on a bar can stay inside that span.
const spanOfBar = new WeakMap();

function place(element, { left, width }) {
  element.style.left = `${left}${PERCENT_SUFFIX}`;
  if (width !== undefined) {
    element.style.width = `${width}${PERCENT_SUFFIX}`;
  }
}

function barNode(bar) {
  const title = `${formatShortClock(Date.parse(bar.span.start))} to ${formatShortClock(Date.parse(bar.span.end))}`;
  const node = h('span', { class: 'tl-bar', title });
  place(node, bar);
  spanOfBar.set(node, bar.span);
  return node;
}

function tickNode(tick) {
  const node = h('span', { class: 'tl-tick' }, formatShortClock(tick.at));
  place(node, { left: tick.left });
  return node;
}

/** The playhead's position inside the window as a percentage, or null when it is outside. */
export function playheadPercent(ms, { windowStart, windowEnd }) {
  if (ms < windowStart || ms > windowEnd) {
    return null;
  }
  return ((ms - windowStart) / (windowEnd - windowStart)) * 100;
}

/** The time under a pointer x position on the track, rounded to the second. */
export function timeAtPointer({ clientX, rect, windowStart, windowEnd }) {
  const fraction = (clientX - rect.left) / rect.width;
  const ms = windowStart + fraction * (windowEnd - windowStart);
  return Math.round(ms / MS_PER_SECOND) * MS_PER_SECOND;
}

function legendItem([text, swatchClass]) {
  return h('span', { class: 'tl-key' }, h('span', { class: `tl-swatch ${swatchClass}`, 'aria-hidden': 'true' }), text);
}

/**
 * Creates the timeline. update({spans, window, stepMs, playheadMs}) redraws it; a click on the
 * track calls onSeek(ms) with the time under the pointer.
 */
export function createTimeline({ onSeek }) {
  const state = { window: null };
  const track = h('div', { class: 'tl-track', 'aria-hidden': 'true' });
  const playhead = h('span', { class: 'tl-playhead', hidden: true });
  const ticks = h('div', { class: 'tl-ticks' });
  track.append(playhead);
  track.addEventListener('click', (event) => {
    const { windowStart, windowEnd } = state.window;
    const ms = timeAtPointer({ clientX: event.clientX, rect: track.getBoundingClientRect(), windowStart, windowEnd });
    const span = spanOfBar.get(event.target.closest?.(BAR_SELECTOR));
    onSeek(span ? seekTimeInSpan(ms, span) : ms);
  });
  const legend = h('div', { class: 'tl-legend' }, ...LEGEND.map(legendItem), h('span', { class: 'tl-hint' }, SEEK_HINT));
  const element = h('div', { class: 'timeline' }, track, ticks, legend);

  function drawBars(spans) {
    track.querySelectorAll('.tl-bar').forEach((node) => node.remove());
    const bars = layoutSpans({ spans, ...state.window });
    track.append(...bars.map(barNode));
  }

  function drawTicks(stepMs) {
    clear(ticks);
    ticks.append(...tickMarks({ ...state.window, stepMs }).map(tickNode));
  }

  function drawPlayhead(playheadMs) {
    const left = playheadPercent(playheadMs, state.window);
    playhead.hidden = left === null;
    if (left !== null) {
      place(playhead, { left });
    }
  }

  return {
    element,
    update({ spans, window: windowRange, stepMs, playheadMs }) {
      state.window = windowRange;
      drawBars(spans);
      drawTicks(stepMs);
      drawPlayhead(playheadMs);
    },
  };
}
