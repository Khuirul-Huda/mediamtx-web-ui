import { test } from 'node:test';
import assert from 'node:assert/strict';
import { layoutSpans, zoomWindow, tickMarks, seekTimeInSpan, MIN_VISIBLE_PERCENT } from '../../js/lib/timeline.js';

const HOUR_MS = 3600_000;
const DAY_START = Date.UTC(2026, 5, 15, 0, 0, 0);
const DAY_END = DAY_START + 24 * HOUR_MS;
const at = (hours) => new Date(DAY_START + hours * HOUR_MS).toISOString();

test('a span inside the window is placed by its share of the window', () => {
  const spans = [{ start: at(0.5), end: at(1) }];

  const [bar] = layoutSpans({ spans, windowStart: DAY_START, windowEnd: DAY_START + 2 * HOUR_MS });

  assert.equal(bar.left, 25);
  assert.equal(bar.width, 25);
  assert.deepEqual(bar.span, spans[0]);
});

test('a span that starts before the window is clipped to the window edge', () => {
  const spans = [{ start: at(-0.5), end: at(0.5) }];

  const [bar] = layoutSpans({ spans, windowStart: DAY_START, windowEnd: DAY_START + HOUR_MS });

  assert.equal(bar.left, 0);
  assert.equal(bar.width, 50);
});

test('a span that runs past the window end is clipped at the end', () => {
  const spans = [{ start: at(0.5), end: at(3) }];

  const [bar] = layoutSpans({ spans, windowStart: DAY_START, windowEnd: DAY_START + HOUR_MS });

  assert.equal(bar.left, 50);
  assert.equal(bar.width, 50);
});

test('spans entirely outside the window are left out', () => {
  const spans = [{ start: at(5), end: at(6) }, { start: at(-3), end: at(-2) }];

  const layout = layoutSpans({ spans, windowStart: DAY_START, windowEnd: DAY_START + HOUR_MS });

  assert.deepEqual(layout, []);
});

test('a very short span still gets the minimum visible width', () => {
  const spans = [{ start: at(12), end: new Date(DAY_START + 12 * HOUR_MS + 1000).toISOString() }];

  const [bar] = layoutSpans({ spans, windowStart: DAY_START, windowEnd: DAY_END });

  assert.equal(bar.width, MIN_VISIBLE_PERCENT);
});

test('an empty span list gives an empty layout', () => {
  assert.deepEqual(layoutSpans({ spans: [], windowStart: DAY_START, windowEnd: DAY_END }), []);
});

test('zoomWindow centres a window on the given time', () => {
  const centre = DAY_START + 12 * HOUR_MS;

  const window = zoomWindow({ centre, hours: 6, dayStart: DAY_START, dayEnd: DAY_END });

  assert.deepEqual(window, { windowStart: DAY_START + 9 * HOUR_MS, windowEnd: DAY_START + 15 * HOUR_MS });
});

test('zoomWindow keeps a window inside the day near midnight', () => {
  const centre = DAY_START + 10 * 60_000;

  const window = zoomWindow({ centre, hours: 6, dayStart: DAY_START, dayEnd: DAY_END });

  assert.deepEqual(window, { windowStart: DAY_START, windowEnd: DAY_START + 6 * HOUR_MS });
});

test('zoomWindow keeps a window inside the day near the end of the day', () => {
  const centre = DAY_START + 23.9 * HOUR_MS;

  const window = zoomWindow({ centre, hours: 6, dayStart: DAY_START, dayEnd: DAY_END });

  assert.deepEqual(window, { windowStart: DAY_START + 18 * HOUR_MS, windowEnd: DAY_END });
});

test('the 24 hour zoom covers the whole day', () => {
  const window = zoomWindow({ centre: DAY_START + 3 * HOUR_MS, hours: 24, dayStart: DAY_START, dayEnd: DAY_END });

  assert.deepEqual(window, { windowStart: DAY_START, windowEnd: DAY_END });
});

test('tickMarks put a tick at each step inside the window', () => {
  const windowStart = DAY_START + 8 * HOUR_MS;
  const windowEnd = DAY_START + 14 * HOUR_MS;

  const ticks = tickMarks({ windowStart, windowEnd, stepMs: 2 * HOUR_MS });

  assert.deepEqual(ticks.map((t) => t.at), [8, 10, 12, 14].map((h) => DAY_START + h * HOUR_MS));
  assert.deepEqual(ticks.map((t) => Math.round(t.left)), [0, 33, 67, 100]);
});

test('tickMarks give no ticks for an empty window', () => {
  assert.deepEqual(tickMarks({ windowStart: DAY_START, windowEnd: DAY_START, stepMs: HOUR_MS }), []);
});

const SHORT_SPAN = Object.freeze({ start: '2026-05-01T05:44:00.000Z', end: '2026-05-01T05:44:22.000Z' });

test('seekTimeInSpan keeps a time that is inside the span', () => {
  const inside = Date.parse('2026-05-01T05:44:10.000Z');

  assert.equal(seekTimeInSpan(inside, SHORT_SPAN), inside);
});

test('seekTimeInSpan moves a click left of a short span to its start', () => {
  const before = Date.parse('2026-05-01T05:42:51.000Z');

  assert.equal(seekTimeInSpan(before, SHORT_SPAN), Date.parse(SHORT_SPAN.start));
});

test('seekTimeInSpan moves a click right of a short span to one second before its end', () => {
  const after = Date.parse('2026-05-01T05:45:47.000Z');

  assert.equal(seekTimeInSpan(after, SHORT_SPAN), Date.parse(SHORT_SPAN.end) - 1000);
});

test('seekTimeInSpan uses the start of a span shorter than one second', () => {
  const tiny = { start: '2026-05-01T05:44:00.000Z', end: '2026-05-01T05:44:00.400Z' };

  assert.equal(seekTimeInSpan(Date.parse('2026-05-01T06:00:00.000Z'), tiny), Date.parse(tiny.start));
});
