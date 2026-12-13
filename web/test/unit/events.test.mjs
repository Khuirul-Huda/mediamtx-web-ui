import { test, mock } from 'node:test';
import assert from 'node:assert/strict';
import { createEventStream, RECONNECT_DELAY_MS } from '../../js/lib/events.js';

/** A stand-in EventSource: tests fire its events and read which URLs were opened. */
class FakeEventSource {
  static opened = [];
  constructor(url) {
    this.url = url;
    this.listeners = {};
    this.closed = false;
    FakeEventSource.opened.push(this);
  }
  addEventListener(type, listener) { this.listeners[type] = listener; }
  emit(type, event = {}) { this.listeners[type]?.(event); }
  close() { this.closed = true; }
}

function setup() {
  FakeEventSource.opened = [];
  const calls = { paths: [], opens: 0, errors: 0 };
  const stream = createEventStream({
    url: '/api/v1/events',
    EventSourceImpl: FakeEventSource,
    onPaths: (items) => calls.paths.push(items),
    onOpen: () => { calls.opens += 1; },
    onError: () => { calls.errors += 1; },
  });
  return { stream, calls };
}

test('a paths event hands its items to the page', () => {
  mock.timers.enable({ apis: ['setTimeout'] });
  const { stream, calls } = setup();
  stream.start();

  FakeEventSource.opened[0].emit('paths', { data: JSON.stringify({ items: [{ name: 'cam/front' }] }) });

  assert.deepEqual(calls.paths, [[{ name: 'cam/front' }]]);
  stream.stop();
  mock.timers.reset();
});

test('the stream opens the events URL and reports open', () => {
  mock.timers.enable({ apis: ['setTimeout'] });
  const { stream, calls } = setup();
  stream.start();

  FakeEventSource.opened[0].emit('open');

  assert.equal(FakeEventSource.opened[0].url, '/api/v1/events');
  assert.equal(calls.opens, 1);
  stream.stop();
  mock.timers.reset();
});

test('a dropped connection reports an error and reconnects after the delay', () => {
  mock.timers.enable({ apis: ['setTimeout'] });
  const { stream, calls } = setup();
  stream.start();

  FakeEventSource.opened[0].emit('error');
  assert.equal(calls.errors, 1);
  assert.equal(FakeEventSource.opened[0].closed, true);
  assert.equal(FakeEventSource.opened.length, 1);

  mock.timers.tick(RECONNECT_DELAY_MS);

  assert.equal(FakeEventSource.opened.length, 2);
  stream.stop();
  mock.timers.reset();
});

test('stop closes the source and cancels a pending reconnect', () => {
  mock.timers.enable({ apis: ['setTimeout'] });
  const { stream } = setup();
  stream.start();
  FakeEventSource.opened[0].emit('error');

  stream.stop();
  mock.timers.tick(RECONNECT_DELAY_MS);

  assert.equal(FakeEventSource.opened.length, 1);
  mock.timers.reset();
});
