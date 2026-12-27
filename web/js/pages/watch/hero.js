// The big live picture at the top of the home screen, with the arrows that change the camera.
import { h, clear } from '../../lib/dom.js';
import { icon } from '../../shell.js';
import { STATUS } from '../../lib/whep.js';
import { channelName, initialsOf } from './channelList.js';
import { liveStatusText } from './livePanel.js';
import { MODE_RECORDINGS, studioHash } from './selection.js';

const SECTION_LABEL = 'Featured camera';
const PREVIOUS_LABEL = 'Previous camera';
const NEXT_LABEL = 'Next camera';
const WATCH_LABEL = 'Watch';
const RECORDINGS_LABEL = 'Recordings';
const RETRY_TEXT = 'Retry';
const OFFLINE_TEXT = 'This camera is offline.';
const LIMITED_TEXT = 'Too many live pictures are open. Choose this camera to watch it.';
const RECORDING_TEXT = 'Recording';

function arrow(label, iconName, onClick) {
  return h('button', { type: 'button', class: 'hero-arrow', 'aria-label': label, title: label, onClick }, icon(iconName));
}

function caption(path) {
  return h('div', { class: 'hero-caption' },
    path.recording ? h('span', { class: 'pill pill-rec' }, RECORDING_TEXT) : null,
    h('h2', { class: 'hero-name' }, channelName(path)),
    h('p', { class: 'hero-sub' }, path.channel?.description || path.name),
    h('div', { class: 'hero-actions' },
      h('a', { class: 'btn btn-primary', href: studioHash(path.name) }, icon('play_fill'), WATCH_LABEL),
      h('a', { class: 'btn btn-glass', href: studioHash(path.name, MODE_RECORDINGS) }, RECORDINGS_LABEL)));
}

/**
 * Creates the hero. show(path) switches it to a camera (or updates the same one), destroy()
 * releases its picture. onStep(-1|1) is called by the arrows.
 */
export function createHero({ pool, onStep }) {
  const video = h('video', { class: 'player-video', muted: true, playsinline: true, autoplay: true, 'aria-label': 'Video' });
  video.muted = true;
  const initials = h('span', { class: 'preview-initials', 'aria-hidden': 'true' });
  const status = h('p', { class: 'live-status', role: 'status', 'aria-live': 'polite' });
  const retry = h('button', { type: 'button', class: 'btn btn-glass', hidden: true, onClick: () => feed?.retry() }, RETRY_TEXT);
  const captionSlot = h('div', {});
  const element = h('section', { class: 'hero', 'aria-label': SECTION_LABEL },
    initials, video,
    h('div', { class: 'hero-status' }, status, retry),
    h('div', { class: 'hero-arrows' },
      arrow(PREVIOUS_LABEL, 'chevron_up', () => onStep(-1)), arrow(NEXT_LABEL, 'chevron_down', () => onStep(1))),
    captionSlot);
  let feed = null;
  let shownName = null;

  function report(state) {
    element.classList.toggle('has-picture', state.status === STATUS.LIVE);
    status.textContent = liveStatusText(state);
    retry.hidden = state.status !== STATUS.FAILED;
  }

  function release() {
    feed?.detach();
    feed = null;
    element.classList.remove('has-picture');
    retry.hidden = true;
  }

  function connect(path) {
    if (!path.online) {
      release();
      status.textContent = OFFLINE_TEXT;
    } else if (!feed) {
      feed = pool.attach({ path: path.name, video, onState: report });
      if (!feed) {
        status.textContent = LIMITED_TEXT;
      }
    }
  }

  return {
    element,
    show(path) {
      if (path.name !== shownName) {
        release();
        shownName = path.name;
      }
      initials.textContent = initialsOf(channelName(path));
      clear(captionSlot);
      captionSlot.append(caption(path));
      connect(path);
    },
    destroy: release,
  };
}
