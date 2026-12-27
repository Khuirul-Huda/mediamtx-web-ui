// One connection per path, shared by every video that shows it, and no more than the limit.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createFeedPool } from '../../js/lib/feeds.js';

function fakePlayers() {
  const players = [];
  const createPlayer = (options) => {
    const player = { ...options, starts: 0, stops: 0 };
    player.start = () => { player.starts += 1; };
    player.stop = () => { player.stops += 1; };
    players.push(player);
    return player;
  };
  return { players, createPlayer };
}

const fakeVideo = () => ({ srcObject: null });

test('two videos of one path share one connection and both get the stream', () => {
  const { players, createPlayer } = fakePlayers();
  const pool = createFeedPool({ limit: 4, createPlayer });
  const first = fakeVideo();
  const second = fakeVideo();

  pool.attach({ path: 'cam', video: first });
  players[0].video.srcObject = 'stream';
  pool.attach({ path: 'cam', video: second });

  assert.equal(players.length, 1);
  assert.equal(players[0].starts, 1);
  assert.equal(first.srcObject, 'stream');
  assert.equal(second.srcObject, 'stream');
});

test('the connection ends when its last video leaves', () => {
  const { players, createPlayer } = fakePlayers();
  const pool = createFeedPool({ limit: 4, createPlayer });
  const first = pool.attach({ path: 'cam', video: fakeVideo() });
  const second = pool.attach({ path: 'cam', video: fakeVideo() });

  first.detach();
  assert.equal(players[0].stops, 0);
  second.detach();
  second.detach();
  assert.equal(players[0].stops, 1);
});

test('a path beyond the limit gets no connection until another one is released', () => {
  const { players, createPlayer } = fakePlayers();
  const pool = createFeedPool({ limit: 1, createPlayer });
  const first = pool.attach({ path: 'a', video: fakeVideo() });

  assert.equal(pool.attach({ path: 'b', video: fakeVideo() }), null);
  first.detach();
  assert.notEqual(pool.attach({ path: 'b', video: fakeVideo() }), null);
  assert.equal(players.length, 2);
});
