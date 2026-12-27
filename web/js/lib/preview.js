// A muted live picture of one path, with the initials of its name while there is no picture.
import { h } from './dom.js';
import { STATUS } from './whep.js';

const PICTURE_CLASS = 'has-picture';

/**
 * Creates the picture. update({online, initials}) connects through the pool while the path is
 * online; destroy() releases the connection. onState(state) reports the player state.
 */
export function createPreview({ pool, path, onState = () => {} }) {
  const video = h('video', { class: 'preview-video', muted: true, playsinline: true, autoplay: true, tabindex: '-1', 'aria-hidden': 'true' });
  video.muted = true;
  const initials = h('span', { class: 'preview-initials', 'aria-hidden': 'true' });
  const element = h('span', { class: 'preview' }, initials, video);
  let feed = null;

  function release() {
    feed?.detach();
    feed = null;
    element.classList.remove(PICTURE_CLASS);
  }

  function report(state) {
    element.classList.toggle(PICTURE_CLASS, state.status === STATUS.LIVE);
    onState(state);
  }

  function update({ online, initials: text }) {
    initials.textContent = text;
    if (!online) {
      release();
    } else if (!feed) {
      feed = pool.attach({ path, video, onState: report });
    }
  }

  return { element, update, retry: () => feed?.retry(), destroy: release };
}
