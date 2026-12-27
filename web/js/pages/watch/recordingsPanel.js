// Recordings mode of the watch page: a day picker, zoomable timeline, spans list and the
// playback of a chosen moment. The shared video element plays fragmented MP4 from the API.
import { h, clear } from '../../lib/dom.js';
import { zoomWindow, tickStepMs } from '../../lib/timeline.js';
import { dayBounds, localRfc3339, playbackUrl, spansUrl } from '../../lib/mediaUrls.js';
import { formatClock, formatDayTitle, todayDay } from '../../lib/clock.js';
import { createTimeline } from './timelineView.js';
import { drawSpansList, spansListElement } from './spansList.js';
import { buildDayBar, buildZoomBar } from './dayBar.js';
import { createClipBar } from './clipBar.js';

const DEFAULT_ZOOM_HOURS = 24;
const MS_PER_SECOND = 1000;
const MIN_PLAY_SECONDS = 1;
const NO_RECORDING_PREFIX = 'No recording at ';
const PLAYING_PREFIX = 'Playing from ';
const LOAD_FAILED = 'Could not load the recordings for this day.';
const EMPTY_TITLE = 'No recordings';
const EMPTY_TEXT_PREFIX = 'Nothing was saved on ';
const TODAY_LABEL = 'Go to today';
const EMPTY_ICON = 'tray';

/** A span with its start and end also as epoch milliseconds. */
export function toSpan(raw) {
  return { ...raw, startMs: Date.parse(raw.start), endMs: Date.parse(raw.end) };
}

/** The span that contains a moment, or null when nothing was recorded then. */
export function spanAt(spans, ms) {
  return spans.find((span) => ms >= span.startMs && ms < span.endMs) ?? null;
}

/** The playback URL for a moment inside a span: from that moment to the span end. */
export function playbackFor({ path, ms, span }) {
  const seconds = Math.max(MIN_PLAY_SECONDS, Math.round((span.endMs - ms) / MS_PER_SECOND));
  return playbackUrl({ path, start: localRfc3339(new Date(ms)), duration: seconds });
}

function currentWindow(ctx) {
  const { model, bounds } = ctx;
  return zoomWindow({ centre: model.selectedMs, hours: model.zoomHours, dayStart: bounds.startMs, dayEnd: bounds.endMs });
}

function playheadTime(model) {
  if (model.playingOriginMs === null) {
    return model.selectedMs;
  }
  return model.playingOriginMs + model.videoSeconds * MS_PER_SECOND;
}

/** The moment the player is at now: read from the video, so a pause or a seek is counted. */
function currentMoment(ctx) {
  const { model, video } = ctx;
  if (model.playingOriginMs === null) {
    return model.selectedMs;
  }
  return model.playingOriginMs + Math.round(video.currentTime * MS_PER_SECOND);
}

function drawTimeline(ctx) {
  const { model, view } = ctx;
  view.timelineHost.hidden = model.spans.length === 0;
  view.timeline.update({
    spans: model.spans,
    window: currentWindow(ctx),
    stepMs: tickStepMs(model.zoomHours),
    playheadMs: playheadTime(model),
  });
}

function drawList(ctx) {
  const { model, view } = ctx;
  view.listHost.hidden = model.spans.length === 0;
  drawSpansList(view.list, model.spans, { path: ctx.path, onPlay: (span) => playAt(ctx, span.startMs) });
}

function drawPage(ctx) {
  const { model, view } = ctx;
  view.zoomBar.update(model.zoomHours);
  view.emptyHost.hidden = !model.loaded || model.spans.length > 0;
  ctx.view.clipBar.hidden = model.spans.length === 0;
  drawTimeline(ctx);
  drawList(ctx);
}

function setStatus(ctx, text) {
  ctx.view.status.textContent = text;
}

function startPlayback(ctx, { ms, span }) {
  ctx.model.playingOriginMs = ms;
  ctx.model.videoSeconds = 0;
  ctx.video.src = playbackFor({ path: ctx.path, ms, span });
  ctx.video.play?.().catch(() => {});
  setStatus(ctx, `${PLAYING_PREFIX}${formatClock(ms)}`);
}

/** Plays from a moment when it is inside a span; otherwise says that nothing was recorded then. */
export function playAt(ctx, ms) {
  const { model } = ctx;
  const span = spanAt(model.spans, ms);
  model.selectedMs = ms;
  if (span) {
    startPlayback(ctx, { ms, span });
  } else {
    model.playingOriginMs = null;
    setStatus(ctx, `${NO_RECORDING_PREFIX}${formatClock(ms)}`);
  }
  drawTimeline(ctx);
}

function followPlayhead(ctx) {
  const { model, video } = ctx;
  if (model.frame !== null) {
    return;
  }
  const step = () => {
    model.videoSeconds = video.currentTime;
    drawTimeline(ctx);
    model.frame = video.paused ? null : requestAnimationFrame(step);
  };
  model.frame = requestAnimationFrame(step);
}

function stopFollowing(model) {
  if (model.frame !== null) {
    cancelAnimationFrame(model.frame);
  }
  model.frame = null;
}

function applySpans(model, spans, bounds) {
  model.spans = spans.map(toSpan).sort((a, b) => a.startMs - b.startMs);
  model.selectedMs = model.spans[0]?.startMs ?? bounds.startMs;
}

async function loadSpans(ctx) {
  const { path, bounds, model } = ctx;
  try {
    const { spans } = await ctx.api.get(spansUrl({ path, start: bounds.start, end: bounds.end }));
    applySpans(model, spans, bounds);
  } catch (err) {
    ctx.toast(err.message || LOAD_FAILED, 'error');
  }
  model.loaded = true;
  drawPage(ctx);
}

function emptyState(ctx) {
  return h('section', { class: 'empty-state', 'aria-labelledby': 'empty-h' },
    h('span', { class: 'empty-icon', 'aria-hidden': 'true' }, h('i', { class: 'f7-icons' }, EMPTY_ICON)),
    h('h2', { id: 'empty-h' }, EMPTY_TITLE),
    h('p', { class: 'sub' }, `${EMPTY_TEXT_PREFIX}${ctx.dayLabel}.`),
    h('button', { type: 'button', class: 'btn btn-tonal', onClick: () => ctx.go({ day: todayDay() }) }, TODAY_LABEL));
}

function buildView(ctx) {
  const timeline = createTimeline({ onSeek: (ms) => playAt(ctx, ms) });
  const list = spansListElement();
  return {
    timeline,
    timelineHost: h('div', { class: 'timeline-host' }, timeline.element),
    list,
    listHost: h('div', { class: 'span-host' }, list),
    status: h('p', { class: 'rec-status', role: 'status', 'aria-live': 'polite' }),
    emptyHost: h('div', { class: 'empty-host', hidden: true }, emptyState(ctx)),
    clipBar: createClipBar({ path: ctx.path, now: () => currentMoment(ctx), spans: () => ctx.model.spans }),
    zoomBar: buildZoomBar({ onPick: (hours) => { ctx.model.zoomHours = hours; drawPage(ctx); } }),
  };
}

/**
 * Mounts the recordings view for path and day into host and starts loading its spans.
 * go(patch) changes the page selection. Returns {stop}.
 */
export function mountRecordings({ video, path, day, host, go, toast, api }) {
  const bounds = dayBounds(day);
  const model = {
    spans: [], zoomHours: DEFAULT_ZOOM_HOURS, selectedMs: bounds.startMs, loaded: false,
    playingOriginMs: null, videoSeconds: 0, frame: null,
  };
  const ctx = { path, day, video, bounds, api, toast, go, model, dayLabel: formatDayTitle(day) };
  ctx.view = buildView(ctx);
  clear(host);
  host.append(buildDayBar({ day, go }), ctx.view.zoomBar.element, ctx.view.status,
    ctx.view.timelineHost, ctx.view.clipBar, ctx.view.emptyHost, ctx.view.listHost);
  ctx.view.clipBar.hidden = true;
  const onPlay = () => followPlayhead(ctx);
  video.addEventListener('play', onPlay);
  loadSpans(ctx);
  return {
    stop: () => {
      stopFollowing(model);
      video.removeEventListener('play', onPlay);
    },
  };
}
