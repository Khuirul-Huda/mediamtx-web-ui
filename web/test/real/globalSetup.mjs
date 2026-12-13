// Runs once before the real-stack specs. Without MTXUI_MEDIAMTX_BIN it starts nothing and the specs skip.
import {
  MEDIAMTX_BIN_ENV, SETUP_LINK_ENV, SKIP_REASON, UI_URL_ENV,
} from './constants.mjs';
import { startStack } from './stack.mjs';

/** Starts the stack, publishes its address for the specs, and returns the teardown that stops it. */
export default async function globalSetup() {
  const mediaMtxBinary = process.env[MEDIAMTX_BIN_ENV];
  if (!mediaMtxBinary) {
    console.log(`Real-stack browser suite skipped: ${SKIP_REASON}.`);
    return undefined;
  }
  const stack = await startStack({ mediaMtxBinary });
  process.env[UI_URL_ENV] = stack.uiUrl;
  process.env[SETUP_LINK_ENV] = stack.setupLink;
  return () => stack.stop();
}
