// Child processes for the real stack: output kept in memory, polling helpers, and orderly shutdown.
import { spawn } from 'node:child_process';

const POLL_MS = 200;
const HTTP_TIMEOUT_MS = 2_000;
const STOP_GRACE_MS = 10_000;

/** Starts a child whose output is kept in memory and never printed, since it can hold credentials. */
export function startChild({ command, args, cwd, env }) {
  const child = spawn(command, args, { cwd, env: { ...process.env, ...env }, stdio: ['ignore', 'pipe', 'pipe'] });
  let text = '';
  const keep = (chunk) => { text += chunk; };
  child.stdout.setEncoding('utf8').on('data', keep);
  child.stderr.setEncoding('utf8').on('data', keep);
  return { child, output: () => text };
}

/** Sends SIGTERM, then SIGKILL after the grace period, and resolves once the child has exited. */
export function stopChild(child) {
  if (child.exitCode !== null || child.signalCode !== null) {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    const forceTimer = setTimeout(() => child.kill('SIGKILL'), STOP_GRACE_MS);
    child.once('exit', () => {
      clearTimeout(forceTimer);
      resolve();
    });
    child.kill('SIGTERM');
  });
}

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

/** Polls check until it returns a truthy value, which is then returned. Throws after timeoutMs. */
export async function waitUntil({ check, timeoutMs, description }) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const value = await check();
    if (value) {
      return value;
    }
    await sleep(POLL_MS);
  }
  throw new Error(`timed out after ${timeoutMs} ms waiting for ${description}`);
}

/** Returns the HTTP status of a GET, or 0 when the server does not answer. */
export async function httpStatus(url, headers = {}) {
  try {
    const response = await fetch(url, { headers, signal: AbortSignal.timeout(HTTP_TIMEOUT_MS) });
    await response.arrayBuffer();
    return response.status;
  } catch {
    return 0;
  }
}
