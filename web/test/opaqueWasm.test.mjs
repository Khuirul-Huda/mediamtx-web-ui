// Tests for the OPAQUE WebAssembly module built from cmd/opaque-wasm.
// Run `npm run build:wasm` first, then `npm run test:wasm`.
import { test, before } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';

const WASM_PATH = new URL('../wasm/opaque.wasm', import.meta.url);
const WASM_EXEC_PATH = new URL('../wasm/wasm_exec.js', import.meta.url);
const KE1_BYTES = 96;
const REQUEST_BYTES = 32;
const UNKNOWN_HANDLE = 999;
const BAD_ARGUMENTS = 'bad arguments';

let mtx;

before(async () => {
  if (!existsSync(WASM_PATH)) {
    throw new Error('web/wasm/opaque.wasm is missing: run `npm run build:wasm` first');
  }
  await import(WASM_EXEC_PATH.href);
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(readFileSync(WASM_PATH), go.importObject);
  go.run(instance);
  mtx = globalThis.mtxOpaque;
  assert.ok(mtx, 'globalThis.mtxOpaque was not set by the WebAssembly module');
});

function decodedLength(base64url) {
  return Buffer.from(base64url, 'base64url').length;
}

test('loginStart returns a handle and a KE1 of 96 bytes', () => {
  const result = mtx.loginStart('pw');

  assert.equal(typeof result.handle, 'number');
  assert.equal(decodedLength(result.ke1), KE1_BYTES);
  mtx.dispose(result.handle);
});

test('registrationStart returns a request of 32 bytes', () => {
  const result = mtx.registrationStart('pw');

  assert.equal(decodedLength(result.request), REQUEST_BYTES);
  mtx.dispose(result.handle);
});

test('loginFinish for an unknown handle returns an error object', () => {
  const result = mtx.loginFinish(UNKNOWN_HANDLE, 'AA', 'x');

  assert.equal(typeof result.error, 'string');
  assert.notEqual(result.error, '');
});

test('wrong argument types return bad arguments', () => {
  assert.deepEqual(mtx.loginStart(42), { error: BAD_ARGUMENTS });
  assert.deepEqual(mtx.loginFinish('not-a-handle', 'AA', 'x'), { error: BAD_ARGUMENTS });
});

test('wrong argument count returns bad arguments', () => {
  assert.deepEqual(mtx.loginStart(), { error: BAD_ARGUMENTS });
  assert.deepEqual(mtx.registrationFinish(1, 'AA'), { error: BAD_ARGUMENTS });
});

test('dispose returns an empty object', () => {
  const { handle } = mtx.loginStart('pw');

  assert.deepEqual(mtx.dispose(handle), {});
});

test('one loginStart is timed; Argon2id runs at loginFinish and is not included', () => {
  const started = performance.now();
  const { handle } = mtx.loginStart('pw');
  const elapsedMs = performance.now() - started;
  mtx.dispose(handle);

  console.log(`loginStart took ${elapsedMs.toFixed(2)} ms (excludes Argon2id, which runs at loginFinish)`);
  assert.ok(elapsedMs >= 0);
});
