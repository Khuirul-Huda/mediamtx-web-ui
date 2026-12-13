// The list of recording spans under the timeline: time range, length, segments, Play and Download.
import { h, clear } from '../../lib/dom.js';
import { formatDuration } from '../../lib/format.js';
import { formatSpanRange } from '../../lib/clock.js';
import { downloadUrl } from '../../lib/mediaUrls.js';

const PLAY_LABEL = 'Play';
const DOWNLOAD_LABEL = 'Download';
const SEGMENT_WORD = { one: 'segment', many: 'segments' };

function segmentsText(count) {
  return `${count} ${count === 1 ? SEGMENT_WORD.one : SEGMENT_WORD.many}`;
}

function spanRow(span, { path, onPlay }) {
  const range = formatSpanRange(span.startMs, span.endMs);
  return h('li', { class: 'span-row' },
    h('div', { class: 'span-info' },
      h('span', { class: 'span-range' }, range),
      h('span', { class: 'sub' }, `${formatDuration(span.duration)} · ${segmentsText(span.segments)}`)),
    h('div', { class: 'span-actions' },
      h('button', { type: 'button', class: 'btn btn-tonal', 'aria-label': `${PLAY_LABEL} ${range}`, onClick: () => onPlay(span) }, PLAY_LABEL),
      h('a', {
        class: 'btn btn-tonal',
        href: downloadUrl({ path, start: span.start, duration: span.duration }),
        download: true,
        'aria-label': `${DOWNLOAD_LABEL} ${range}`,
      }, DOWNLOAD_LABEL)));
}

/** Replaces the list with one row per span; onPlay(span) starts playback from the span start. */
export function drawSpansList(list, spans, { path, onPlay }) {
  clear(list);
  list.append(...spans.map((span) => spanRow(span, { path, onPlay })));
}

/** An empty list element for the spans. */
export function spansListElement() {
  return h('ul', { class: 'span-list', 'aria-label': 'Recording spans' });
}
