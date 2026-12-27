// Shares live WHEP connections between the videos on a screen: one connection per path, however
// many videos show it, and no more than `limit` connections at once.
import { createWhepPlayer, STATUS } from './whep.js';

const NOOP = () => {};

function show(video, stream) {
  video.srcObject = stream;
  if (stream) {
    video.play?.()?.catch(NOOP);
  }
}

/** A stand-in video element for the player: it hands the stream to every subscriber. */
function sinkFor(feed) {
  return {
    set srcObject(stream) {
      feed.stream = stream;
      feed.subscribers.forEach(({ video }) => show(video, stream));
    },
    play: () => Promise.resolve(),
  };
}

function openFeed(path, createPlayer) {
  const feed = { stream: null, state: { status: STATUS.CONNECTING }, subscribers: new Set() };
  feed.player = createPlayer({
    video: sinkFor(feed),
    path,
    onState: (state) => {
      feed.state = state;
      feed.subscribers.forEach(({ onState }) => onState(state));
    },
  });
  return feed;
}

/**
 * Creates the pool. attach({path, video, onState}) returns {detach, retry}, or null when the
 * connection limit is reached. stop() ends every connection. createPlayer is injected for tests.
 */
export function createFeedPool({ limit, createPlayer = createWhepPlayer }) {
  const feeds = new Map();

  function detach(path, subscriber) {
    const feed = feeds.get(path);
    if (!feed?.subscribers.delete(subscriber)) {
      return;
    }
    subscriber.video.srcObject = null;
    if (feed.subscribers.size === 0) {
      feeds.delete(path);
      feed.player.stop();
    }
  }

  function attach({ path, video, onState = NOOP }) {
    const known = feeds.get(path);
    if (!known && feeds.size >= limit) {
      return null;
    }
    const feed = known ?? openFeed(path, createPlayer);
    const subscriber = { video, onState };
    feed.subscribers.add(subscriber);
    if (known) {
      show(video, feed.stream);
      onState(feed.state);
    } else {
      feeds.set(path, feed);
      feed.player.start();
    }
    return { detach: () => detach(path, subscriber), retry: () => feed.player.start() };
  }

  function stop() {
    feeds.forEach((feed) => feed.player.stop());
    feeds.clear();
  }

  return { attach, stop };
}
