// WHEP client: sends a WebRTC offer to mtx-ui, applies the answer and plays the live
// video in a <video> element. The browser's RTCPeerConnection is injected for tests.
import { liveWhepUrl } from './mediaUrls.js';

const CSRF_HEADER = 'X-MTXUI';
const CSRF_VALUE = '1';
const SDP_TYPE = 'application/sdp';
const ICE_GATHER_TIMEOUT_MS = 2000;
const STATS_INTERVAL_MS = 1000;
const MS_PER_SECOND = 1000;
const NOOP = () => {};

export const STATUS = Object.freeze({ CONNECTING: 'connecting', LIVE: 'live', FAILED: 'failed', STOPPED: 'stopped' });

/** Thrown inside a start() that stop() or a newer start() has replaced; it is never reported. */
class ReplacedError extends Error {}

function waitForIceGathering(peer) {
  if (peer.iceGatheringState === 'complete') {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    const done = () => {
      peer.removeEventListener('icegatheringstatechange', onChange);
      clearTimeout(timer);
      resolve();
    };
    const onChange = () => {
      if (peer.iceGatheringState === 'complete') {
        done();
      }
    };
    const timer = setTimeout(done, ICE_GATHER_TIMEOUT_MS);
    peer.addEventListener('icegatheringstatechange', onChange);
  });
}

function sessionLocation(response) {
  return response.headers.get('Location');
}

function defaultPeer(config) {
  return new RTCPeerConnection(config);
}

function sendDelete(fetchImpl, location) {
  return fetchImpl(location, { method: 'DELETE', headers: { [CSRF_HEADER]: CSRF_VALUE }, credentials: 'same-origin' })
    .catch(NOOP);
}

async function readRoundTripMs(peer) {
  const stats = await peer.getStats();
  for (const report of stats.values()) {
    if (report.type === 'candidate-pair' && report.nominated && report.currentRoundTripTime !== undefined) {
      return Math.round(report.currentRoundTripTime * MS_PER_SECOND);
    }
  }
  return null;
}

/**
 * Creates a WHEP player for a live path. start() connects and plays; stop() ends the session.
 * onState({status, message?, rttMs?}) reports progress. Options: video, path, fetchImpl,
 * createPeer(config), onState.
 */
export function createWhepPlayer({ video, path, fetchImpl = fetch, createPeer = defaultPeer, onState = NOOP }) {
  const endpoint = liveWhepUrl(path);
  let peer = null;
  let location = null;
  let statsTimer = null;
  let attempt = 0;

  const report = (status, extra = {}) => onState({ status, ...extra });

  function stopStats() {
    clearInterval(statsTimer);
    statsTimer = null;
  }

  function watchStats() {
    statsTimer = setInterval(async () => {
      if (peer) {
        report(STATUS.LIVE, { rttMs: await readRoundTripMs(peer) });
      }
    }, STATS_INTERVAL_MS);
  }

  function postOffer(current) {
    return fetchImpl(endpoint, {
      method: 'POST',
      headers: { 'Content-Type': SDP_TYPE, [CSRF_HEADER]: CSRF_VALUE },
      body: current.localDescription.sdp,
      credentials: 'same-origin',
    });
  }

  async function discardLateSession(response) {
    const late = response.ok ? sessionLocation(response) : null;
    if (late) {
      await sendDelete(fetchImpl, late);
    }
  }

  // isCurrent() turns false once stop() or a newer start() replaces this attempt. A session the
  // server created for a replaced attempt is deleted at once, so none is left behind.
  async function negotiate(current, isCurrent) {
    current.addTransceiver('video', { direction: 'recvonly' });
    current.addTransceiver('audio', { direction: 'recvonly' });
    const offer = await current.createOffer();
    await current.setLocalDescription(offer);
    await waitForIceGathering(current);
    if (!isCurrent()) {
      throw new ReplacedError();
    }
    const response = await postOffer(current);
    if (!isCurrent()) {
      await discardLateSession(response);
      throw new ReplacedError();
    }
    if (!response.ok) {
      throw new Error(`the server refused the connection (HTTP ${response.status})`);
    }
    location = sessionLocation(response);
    await current.setRemoteDescription({ type: 'answer', sdp: await response.text() });
  }

  function attachStream(current) {
    current.addEventListener('track', (event) => {
      video.srcObject = event.streams[0] ?? new MediaStream([event.track]);
    });
    current.addEventListener('connectionstatechange', () => {
      if (current.connectionState === 'failed') {
        // Otherwise the next round-trip reading would report the stream as live again.
        stopStats();
        report(STATUS.FAILED, { message: 'the connection failed' });
      }
    });
  }

  function closePeer() {
    peer?.close();
    peer = null;
  }

  async function start() {
    attempt += 1;
    const mine = attempt;
    const isCurrent = () => mine === attempt;
    report(STATUS.CONNECTING);
    closePeer();
    try {
      peer = createPeer({});
      attachStream(peer);
      await negotiate(peer, isCurrent);
      if (!isCurrent()) {
        return;
      }
      report(STATUS.LIVE, { rttMs: null });
      watchStats();
      await video.play?.().catch(NOOP);
    } catch (err) {
      if (!(err instanceof ReplacedError)) {
        report(STATUS.FAILED, { message: err.message });
      }
    }
  }

  async function stop() {
    attempt += 1;
    stopStats();
    if (location) {
      await sendDelete(fetchImpl, location);
    }
    location = null;
    closePeer();
    video.srcObject = null;
    report(STATUS.STOPPED);
  }

  return { start, stop };
}

