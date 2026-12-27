// Cutting a clip from a recording: mark its start and end at the playhead, then download it.
// Both marks have to fall inside one recording, so the file has no gap in it.
import { h } from '../../lib/dom.js';
import { downloadUrl, localRfc3339 } from '../../lib/mediaUrls.js';
import { formatClock } from '../../lib/clock.js';
import { formatDuration } from '../../lib/format.js';

const MS_PER_SECOND = 1000;
const START_LABEL = 'Set start';
const END_LABEL = 'Set end';
const EXPORT_LABEL = 'Export clip';
const CLEAR_LABEL = 'Clear';
const GROUP_LABEL = 'Clip';
const HINT_TEXT = 'Play to a moment, then set the start and the end of a clip.';
const NO_END_TEXT = 'Now set the end.';
const NO_START_TEXT = 'Now set the start.';
const ORDER_TEXT = 'The end has to be after the start.';
const GAP_TEXT = 'Start and end have to be inside the same recording.';

/** The clip between two marks as {startMs, seconds}, or {problem} saying why there is none. */
export function clipBetween({ startMs, endMs, spans }) {
  if (startMs === null && endMs === null) {
    return { problem: HINT_TEXT };
  }
  if (startMs === null || endMs === null) {
    return { problem: startMs === null ? NO_START_TEXT : NO_END_TEXT };
  }
  const seconds = Math.round((endMs - startMs) / MS_PER_SECOND);
  if (seconds <= 0) {
    return { problem: ORDER_TEXT };
  }
  const whole = spans.some((span) => startMs >= span.startMs && endMs <= span.endMs);
  return whole ? { startMs, seconds } : { problem: GAP_TEXT };
}

/** Creates the clip controls. now() is the playhead time and spans() the day's recordings. */
export function createClipBar({ path, now, spans }) {
  const marks = { startMs: null, endMs: null };
  const text = h('p', { class: 'hint clip-text', role: 'status' });
  const link = h('a', { class: 'btn btn-primary', download: true, hidden: true }, EXPORT_LABEL);
  const button = (label, onClick) => h('button', { type: 'button', class: 'btn btn-tonal', onClick }, label);

  function draw() {
    const clip = clipBetween({ ...marks, spans: spans() });
    link.hidden = Boolean(clip.problem);
    if (clip.problem) {
      link.removeAttribute('href');
      text.textContent = clip.problem;
      return;
    }
    link.href = downloadUrl({ path, start: localRfc3339(new Date(clip.startMs)), duration: clip.seconds });
    const end = clip.startMs + clip.seconds * MS_PER_SECOND;
    text.textContent = `${formatClock(clip.startMs)} to ${formatClock(end)} · ${formatDuration(clip.seconds)}`;
  }

  function mark(patch) {
    Object.assign(marks, patch);
    draw();
  }

  draw();
  return h('div', { class: 'clip-bar', role: 'group', 'aria-label': GROUP_LABEL },
    h('div', { class: 'tools' },
      button(START_LABEL, () => mark({ startMs: now() })),
      button(END_LABEL, () => mark({ endMs: now() })),
      button(CLEAR_LABEL, () => mark({ startMs: null, endMs: null })),
      link),
    text);
}
