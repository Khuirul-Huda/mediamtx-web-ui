// Wraps the server-sent events stream of GET /api/v1/events. The stream reconnects by
// itself after a dropped connection, so pages only see the paths list and the status.

export const RECONNECT_DELAY_MS = 2000;
const PATHS_EVENT = 'paths';
const NOOP = () => {};

/**
 * Creates the events stream. Options: url, onPaths(items), onOpen(), onError(),
 * EventSourceImpl (the browser's EventSource by default, injected for tests).
 * start() connects; stop() closes and cancels any pending reconnect.
 */
export function createEventStream({
  url,
  onPaths = NOOP,
  onOpen = NOOP,
  onError = NOOP,
  EventSourceImpl = EventSource,
}) {
  let source = null;
  let reconnectTimer = null;
  let running = false;

  function closeSource() {
    source?.close();
    source = null;
  }

  function handleError() {
    closeSource();
    onError();
    if (running) {
      reconnectTimer = setTimeout(connect, RECONNECT_DELAY_MS);
    }
  }

  function handlePaths(event) {
    onPaths(JSON.parse(event.data).items ?? []);
  }

  function connect() {
    reconnectTimer = null;
    source = new EventSourceImpl(url);
    source.addEventListener('open', onOpen);
    source.addEventListener(PATHS_EVENT, handlePaths);
    source.addEventListener('error', handleError);
  }

  return {
    start() {
      running = true;
      connect();
    },
    stop() {
      running = false;
      clearTimeout(reconnectTimer);
      reconnectTimer = null;
      closeSource();
    },
  };
}
