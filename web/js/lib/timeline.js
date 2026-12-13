// Geometry for recording spans on a day timeline. Times are epoch milliseconds, except
// span start and end, which are the RFC 3339 strings the API sends. Pure functions only.

export const MIN_VISIBLE_PERCENT = 0.5;
export const ZOOM_HOURS = Object.freeze([24, 6, 1]);
const HOUR_MS = 3600_000;
const SECOND_MS = 1000;
const PERCENT = 100;

const TICK_STEP_MS = Object.freeze({ 24: 3 * HOUR_MS, 6: HOUR_MS, 1: 10 * 60_000 });

/** Tick spacing for a zoom level in hours: 24 h ticks every 3 h, 6 h every hour, 1 h every 10 min. */
export function tickStepMs(hours) {
  return TICK_STEP_MS[hours];
}

/** The window of `hours` centred on `centre`, moved inside [dayStart, dayEnd] when it would overrun. */
export function zoomWindow({ centre, hours, dayStart, dayEnd }) {
  const width = Math.min(hours * HOUR_MS, dayEnd - dayStart);
  const latest = dayEnd - width;
  const windowStart = Math.min(Math.max(centre - width / 2, dayStart), latest);
  return { windowStart, windowEnd: windowStart + width };
}

function toPercentOfWindow(time, windowStart, windowWidth) {
  return ((time - windowStart) / windowWidth) * PERCENT;
}

function barFor({ span, windowStart, windowEnd }) {
  const start = Math.max(Date.parse(span.start), windowStart);
  const end = Math.min(Date.parse(span.end), windowEnd);
  const windowWidth = windowEnd - windowStart;
  const width = toPercentOfWindow(end, windowStart, windowWidth) - toPercentOfWindow(start, windowStart, windowWidth);
  return {
    left: toPercentOfWindow(start, windowStart, windowWidth),
    width: Math.max(width, MIN_VISIBLE_PERCENT),
    span,
  };
}

function overlapsWindow(span, windowStart, windowEnd) {
  return Date.parse(span.end) > windowStart && Date.parse(span.start) < windowEnd;
}

/**
 * Places each span that overlaps the window as {left, width, span} in percent of the window,
 * clipped to its edges, with a minimum visible width. Spans outside the window are left out.
 */
export function layoutSpans({ spans, windowStart, windowEnd }) {
  return spans
    .filter((span) => overlapsWindow(span, windowStart, windowEnd))
    .map((span) => barFor({ span, windowStart, windowEnd }));
}

/**
 * The time to play when a click lands on a span's bar. Bars have a minimum width, so a click can
 * fall outside the span it shows; such a time moves to the span's start, or one second before its end.
 */
export function seekTimeInSpan(ms, span) {
  const start = Date.parse(span.start);
  const lastSecond = Math.max(start, Date.parse(span.end) - SECOND_MS);
  return Math.min(Math.max(ms, start), lastSecond);
}

/** Ticks every stepMs inside the window: {left (percent), at (epoch ms)}. */
export function tickMarks({ windowStart, windowEnd, stepMs }) {
  const windowWidth = windowEnd - windowStart;
  if (windowWidth <= 0) {
    return [];
  }
  const ticks = [];
  for (let at = Math.ceil(windowStart / stepMs) * stepMs; at <= windowEnd; at += stepMs) {
    ticks.push({ left: toPercentOfWindow(at, windowStart, windowWidth), at });
  }
  return ticks;
}
