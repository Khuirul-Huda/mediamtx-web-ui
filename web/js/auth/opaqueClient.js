// Main-thread client for the OPAQUE worker. Each method posts a message to the
// worker and resolves with the object the Go module returned.

const DEFAULT_WORKER_URL = '/js/auth/opaqueWorker.js';
const WORKER_FAILED_MESSAGE = 'opaque worker failed';
const TERMINATED_MESSAGE = 'opaque client terminated';

export function createOpaqueClient(workerUrl = DEFAULT_WORKER_URL) {
  const worker = new Worker(workerUrl);
  const pending = new Map();
  let nextId = 1;

  function settle(message) {
    const request = pending.get(message.id);
    if (!request) {
      return;
    }
    pending.delete(message.id);
    if (message.result && 'error' in message.result) {
      request.reject(new Error(message.result.error));
      return;
    }
    request.resolve(message.result);
  }

  function rejectAll(reason) {
    for (const request of pending.values()) {
      request.reject(new Error(reason));
    }
    pending.clear();
  }

  function call(op, args) {
    const id = nextId;
    nextId += 1;
    return new Promise((resolve, reject) => {
      pending.set(id, { resolve, reject });
      worker.postMessage({ id, op, args });
    });
  }

  worker.onmessage = (event) => settle(event.data);
  worker.onerror = () => rejectAll(WORKER_FAILED_MESSAGE);

  return {
    registrationStart: (password) => call('registrationStart', [password]),
    registrationFinish: (handle, response, username) =>
      call('registrationFinish', [handle, response, username]),
    loginStart: (password) => call('loginStart', [password]),
    loginFinish: (handle, ke2, username) => call('loginFinish', [handle, ke2, username]),
    terminate() {
      worker.terminate();
      rejectAll(TERMINATED_MESSAGE);
    },
  };
}
