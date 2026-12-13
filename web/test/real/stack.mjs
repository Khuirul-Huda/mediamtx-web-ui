// Brings up the real stack for one run: mtx-ui, MediaMTX and a VP9/Opus publisher on cam/test.
// Every process started is recorded so teardown can stop them in reverse order.
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { randomBytes } from 'node:crypto';
import { freeLoopbackPorts } from './ports.mjs';
import { mediaMtxConfig } from './mediamtxConfig.mjs';
import { httpStatus, startChild, stopChild, waitUntil } from './processes.mjs';
import { STREAM_PATH } from './constants.mjs';

const REPO_ROOT = new URL('../../../', import.meta.url);
const PORT_NAMES = ['ui', 'uiCallback', 'mtxApi', 'mtxPlayback', 'mtxMetrics', 'mtxRtsp', 'mtxRtp', 'mtxRtcp', 'mtxWebRtc', 'mtxWebRtcUdp'];
const SETUP_LINK_PATTERN = /open (\S+) to create the admin account/;
const STARTUP_TIMEOUT_MS = 60_000;
const RANDOM_BYTES = 16;
const ERROR_TAIL_CHARS = 2_000;
// H.264, not VP9: MediaMTX v1.22.1 writes reserved colour values into the VP9 MP4 it plays back,
// and Chromium decodes no frames from it. docs/guide/codecs.md says so for users.
const PUBLISH_ARGS = [
  '-hide_banner', '-loglevel', 'error', '-re',
  '-f', 'lavfi', '-i', 'testsrc2=size=640x360:rate=25',
  '-f', 'lavfi', '-i', 'sine=frequency=440:sample_rate=48000',
  '-c:v', 'libx264', '-profile:v', 'baseline', '-preset', 'veryfast', '-tune', 'zerolatency', '-pix_fmt', 'yuv420p', '-g', '30',
  '-c:a', 'libopus',
  '-f', 'rtsp', '-rtsp_transport', 'tcp',
];

function runOrThrow(command, args, cwd) {
  const result = spawnSync(command, args, { cwd, encoding: 'utf8' });
  if (result.status !== 0) {
    const tail = `${result.stdout ?? ''}${result.stderr ?? ''}`.slice(-ERROR_TAIL_CHARS);
    throw new Error(`${command} ${args.join(' ')} failed:\n${tail}`);
  }
}

/** Builds the WebAssembly client and the mtx-ui binary into outDir, and returns the binary's path. */
function buildMtxUi(outDir) {
  const root = REPO_ROOT.pathname;
  runOrThrow('sh', ['scripts/build-wasm.sh'], root);
  const binary = join(outDir, 'mtx-ui');
  runOrThrow('go', ['build', '-o', binary, './cmd/mtx-ui'], root);
  return binary;
}

function randomSecret() {
  return randomBytes(RANDOM_BYTES).toString('hex');
}

/** Starts mtx-ui with its MediaMTX endpoints and resolves with the first-run setup link. */
async function startMtxUi({ binary, workDir, ports, service }) {
  const env = { MTXUI_MTX_USER: service.user, MTXUI_MTX_PASS: service.pass };
  const local = (port) => `http://127.0.0.1:${port}`;
  const args = [
    '--listen', `127.0.0.1:${ports.ui}`,
    '--callback-listen', `127.0.0.1:${ports.uiCallback}`,
    '--data', join(workDir, 'data'),
    '--mtx-api', local(ports.mtxApi),
    '--mtx-playback', local(ports.mtxPlayback),
    '--mtx-webrtc', local(ports.mtxWebRtc),
    '--mtx-metrics', local(ports.mtxMetrics),
  ];
  const ui = startChild({ command: binary, args, cwd: workDir, env });
  const setupLink = await waitUntil({
    check: () => ui.output().match(SETUP_LINK_PATTERN)?.[1] ?? null,
    timeoutMs: STARTUP_TIMEOUT_MS,
    description: 'the mtx-ui setup link',
  });
  await waitUntil({
    check: async () => (await httpStatus(`${local(ports.ui)}/api/v1/health`)) === 200,
    timeoutMs: STARTUP_TIMEOUT_MS,
    description: 'mtx-ui health',
  });
  return { ...ui, setupLink };
}

/** Starts MediaMTX from a config in workDir and waits until it accepts the service credential. */
async function startMediaMtx({ binary, workDir, ports, service }) {
  const recordDir = join(workDir, 'recordings');
  const configPath = join(workDir, 'mediamtx.yml');
  writeFileSync(configPath, mediaMtxConfig({ ports, callbackPort: ports.uiCallback, recordDir }), { mode: 0o600 });
  const mediaMtx = startChild({ command: binary, args: [configPath], cwd: workDir });
  const infoUrl = `http://127.0.0.1:${ports.mtxApi}/v3/info`;
  await waitUntil({
    check: async () => (await httpStatus(infoUrl, basicAuth(service))) === 200,
    timeoutMs: STARTUP_TIMEOUT_MS,
    description: 'MediaMTX to accept the service credential',
  });
  return mediaMtx;
}

function basicAuth({ user, pass }) {
  return { Authorization: `Basic ${Buffer.from(`${user}:${pass}`).toString('base64')}` };
}

/** Starts the publisher and waits until MediaMTX reports cam/test ready. Output is redacted on failure. */
async function startPublisher({ ports, service }) {
  const rtspUrl = `rtsp://${service.user}:${service.pass}@127.0.0.1:${ports.mtxRtsp}/${STREAM_PATH}`;
  const publisher = startChild({ command: 'ffmpeg', args: [...PUBLISH_ARGS, rtspUrl], cwd: tmpdir() });
  await waitUntil({
    check: () => streamReady(ports, service, publisher),
    timeoutMs: STARTUP_TIMEOUT_MS,
    description: `${STREAM_PATH} to come online`,
  });
  return publisher;
}

async function streamReady(ports, service, publisher) {
  if (publisher.child.exitCode !== null) {
    throw new Error(`publisher exited early: ${redact(publisher.output(), service.pass)}`);
  }
  const response = await fetch(`http://127.0.0.1:${ports.mtxApi}/v3/paths/list`, { headers: basicAuth(service) })
    .then((res) => (res.ok ? res.json() : { items: [] }))
    .catch(() => ({ items: [] }));
  return response.items.some((item) => item.name === STREAM_PATH && item.ready);
}

function redact(text, secret) {
  return text.split(secret).join('***').slice(-ERROR_TAIL_CHARS);
}

async function stopAll(children) {
  for (const { child } of [...children].reverse()) {
    await stopChild(child);
  }
}

/** Starts the whole stack and resolves with its UI address, setup link and a stop function. */
export async function startStack({ mediaMtxBinary }) {
  const workDir = mkdtempSync(join(tmpdir(), 'mtxui-e2e-'));
  const started = [];
  try {
    return await bringUp({ workDir, started, mediaMtxBinary });
  } catch (err) {
    await stopAll(started);
    rmSync(workDir, { recursive: true, force: true });
    throw err;
  }
}

async function bringUp({ workDir, started, mediaMtxBinary }) {
  const mtxUiBinary = buildMtxUi(workDir);
  const portList = await freeLoopbackPorts(PORT_NAMES.length);
  const ports = Object.fromEntries(PORT_NAMES.map((name, index) => [name, portList[index]]));
  const service = { user: randomSecret(), pass: randomSecret() };
  const ui = await startMtxUi({ binary: mtxUiBinary, workDir, ports, service });
  started.push(ui);
  started.push(await startMediaMtx({ binary: mediaMtxBinary, workDir, ports, service }));
  started.push(await startPublisher({ ports, service }));
  return {
    uiUrl: `http://127.0.0.1:${ports.ui}`,
    setupLink: ui.setupLink,
    stop: async () => {
      await stopAll(started);
      rmSync(workDir, { recursive: true, force: true });
    },
  };
}
