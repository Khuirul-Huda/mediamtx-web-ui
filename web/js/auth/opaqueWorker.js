// Classic Web Worker that runs the OPAQUE WebAssembly module off the main
// thread. Messages in: {id, op, args}. Messages out: {id, result}.

const WASM_EXEC_URL = '/wasm/wasm_exec.js';
const WASM_URL = '/wasm/opaque.wasm';
const OPERATIONS = ['registrationStart', 'registrationFinish', 'loginStart', 'loginFinish', 'dispose'];
const LOAD_FAILED_MESSAGE = 'opaque module failed to load';

let mtx = null;
let loadFailed = false;
const waiting = [];

function reply(id, result) {
  self.postMessage({ id, result });
}

async function loadModule() {
  importScripts(WASM_EXEC_URL);
  const go = new self.Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch(WASM_URL), go.importObject);
  // go.run resolves only when the Go program exits, which it never does, so it is not awaited.
  go.run(instance);
  if (!self.mtxOpaque) {
    throw new Error('the WebAssembly module did not register mtxOpaque');
  }
  return self.mtxOpaque;
}

function runOperation(message) {
  const { id, op, args } = message;
  if (!OPERATIONS.includes(op)) {
    reply(id, { error: 'unknown operation' });
    return;
  }
  reply(id, mtx[op](...(Array.isArray(args) ? args : [])));
}

function dispatch(message) {
  if (loadFailed) {
    reply(message.id, { error: LOAD_FAILED_MESSAGE });
    return;
  }
  if (mtx === null) {
    waiting.push(message);
    return;
  }
  runOperation(message);
}

self.onmessage = (event) => dispatch(event.data);

loadModule().then(
  (module) => {
    mtx = module;
    waiting.splice(0).forEach(runOperation);
  },
  () => {
    loadFailed = true;
    waiting.splice(0).forEach((message) => reply(message.id, { error: LOAD_FAILED_MESSAGE }));
  },
);
