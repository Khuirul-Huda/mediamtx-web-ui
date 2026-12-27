import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createWhepPlayer } from '../../js/lib/whep.js';

/** A hand-written stand-in for RTCPeerConnection that records what the player did. */
function fakePeer(log) {
  return {
    iceGatheringState: 'complete',
    localDescription: { sdp: 'v=0 offer' },
    connectionState: 'new',
    addTransceiver(kind, init) { log.push(['transceiver', kind, init.direction]); },
    async createOffer() { return { type: 'offer', sdp: 'v=0 offer' }; },
    async setLocalDescription() {},
    async setRemoteDescription(description) { log.push(['remote', description.type]); },
    async getStats() { return new Map(); },
    addEventListener() {},
    close() { log.push(['close']); },
  };
}

function fakeVideo() {
  return { srcObject: null, play: async () => {} };
}

function responding(status, { body = 'v=0 answer', location = '/api/v1/live/cam/front/whep/s1' } = {}) {
  const calls = [];
  const fetchImpl = async (url, init) => {
    calls.push({ url, init });
    const headers = new Headers(location ? { Location: location } : {});
    return new Response(init.method === 'DELETE' ? null : body, { status, headers });
  };
  return { calls, fetchImpl };
}

test('start posts the offer as application/sdp with the CSRF header to the escaped path', async () => {
  const log = [];
  const { calls, fetchImpl } = responding(201);
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front door', fetchImpl, createPeer: () => fakePeer(log) });

  await player.start();
  await player.stop();

  const post = calls.find((call) => call.init.method === 'POST');
  assert.equal(post.url, '/api/v1/live/cam/front%20door/whep');
  assert.equal(post.init.method, 'POST');
  assert.equal(post.init.headers['Content-Type'], 'application/sdp');
  assert.equal(post.init.headers['X-MTXUI'], '1');
  assert.equal(post.init.body, 'v=0 offer');
});

test('start asks for recvonly video and audio and applies the answer', async () => {
  const log = [];
  const { fetchImpl } = responding(201);
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl, createPeer: () => fakePeer(log) });

  await player.start();
  await player.stop();

  assert.deepEqual(log.slice(0, 3), [['transceiver', 'video', 'recvonly'], ['transceiver', 'audio', 'recvonly'], ['remote', 'answer']]);
});

test('stop sends DELETE to the session location and closes the connection', async () => {
  const log = [];
  const { calls, fetchImpl } = responding(201);
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl, createPeer: () => fakePeer(log) });
  await player.start();

  await player.stop();

  const del = calls.at(-1);
  assert.equal(del.url, '/api/v1/live/cam/front/whep/s1');
  assert.equal(del.init.method, 'DELETE');
  assert.deepEqual(log.at(-1), ['close']);
});

test('a refused offer reports the failed state with the server message', async () => {
  const states = [];
  const { fetchImpl } = responding(502, { body: '' });
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl, createPeer: () => fakePeer([]), onState: (s) => states.push(s) });

  await player.start();

  assert.equal(states.at(-1).status, 'failed');
  assert.match(states.at(-1).message, /502/);
});

test('start reports connecting before the answer arrives', async () => {
  const states = [];
  const { fetchImpl } = responding(201);
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl, createPeer: () => fakePeer([]), onState: (s) => states.push(s.status) });

  await player.start();
  await player.stop();

  assert.equal(states[0], 'connecting');
});

/** A fake peer still gathering ICE candidates; finishGathering() completes it. */
function gatheringPeer(log) {
  const listeners = new Map();
  const peer = {
    ...fakePeer(log),
    iceGatheringState: 'gathering',
    addEventListener(type, listener) { listeners.set(type, listener); },
    removeEventListener(type) { listeners.delete(type); },
    finishGathering() {
      peer.iceGatheringState = 'complete';
      listeners.get('icegatheringstatechange')?.();
    },
  };
  return peer;
}

test('stop during ICE gathering sends no offer and never reports live', async () => {
  const log = [];
  const states = [];
  const { calls, fetchImpl } = responding(201);
  const peer = gatheringPeer(log);
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl, createPeer: () => peer, onState: (s) => states.push(s.status) });

  const starting = player.start();
  await new Promise((resolve) => setTimeout(resolve, 0));
  await player.stop();
  peer.finishGathering();
  await starting;

  assert.equal(calls.filter((call) => call.init.method === 'POST').length, 0);
  assert.deepEqual(states, ['connecting', 'stopped']);
});

test('stop while the offer is in flight deletes the session the server then creates', async () => {
  const log = [];
  const states = [];
  const calls = [];
  let answerPost = null;
  const fetchImpl = (url, init) => {
    calls.push({ url, init });
    if (init.method === 'POST') {
      return new Promise((resolve) => { answerPost = resolve; });
    }
    return Promise.resolve(new Response(null, { status: 200 }));
  };
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl, createPeer: () => fakePeer(log), onState: (s) => states.push(s.status) });

  const starting = player.start();
  while (!answerPost) {
    await new Promise((resolve) => setTimeout(resolve, 0));
  }
  await player.stop();
  answerPost(new Response('v=0 answer', { status: 201, headers: { Location: '/api/v1/live/cam/front/whep/late' } }));
  await starting;

  assert.deepEqual(calls.filter((call) => call.init.method === 'DELETE').map((call) => call.url), ['/api/v1/live/cam/front/whep/late']);
  assert.deepEqual(states, ['connecting', 'stopped']);
});

test('a connection that fails stays failed: the round-trip readings stop with it', async (t) => {
  t.mock.timers.enable({ apis: ['setInterval'] });
  const states = [];
  const listeners = {};
  const peer = { ...fakePeer([]), addEventListener: (name, handler) => { listeners[name] = handler; } };
  const player = createWhepPlayer({ video: fakeVideo(), path: 'cam/front', fetchImpl: responding(201).fetchImpl, createPeer: () => peer, onState: (s) => states.push(s.status) });
  await player.start();

  peer.connectionState = 'failed';
  listeners.connectionstatechange();
  t.mock.timers.tick(5_000);
  await new Promise((resolve) => setImmediate(resolve));

  assert.equal(states.at(-1), 'failed');
});
