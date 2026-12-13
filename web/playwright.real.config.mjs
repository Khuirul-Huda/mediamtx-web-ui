// Browser tests against the real mtx-ui binary and a real MediaMTX, with a real ffmpeg publisher.
// They run only when MTXUI_MEDIAMTX_BIN names a MediaMTX binary; globalSetup starts the stack.
import { defineConfig, devices } from '@playwright/test';

// PW_CHROMIUM_PATH lets a local run use a Chromium the Playwright download does not provide.
// CI does not set it and uses the browser it installs.
function chromiumLaunchOptions() {
  const executablePath = process.env.PW_CHROMIUM_PATH;
  return executablePath ? { executablePath } : {};
}

const TEST_TIMEOUT_MS = 180_000;
const EXPECT_TIMEOUT_MS = 30_000;
const VIEWPORT = { width: 1440, height: 900 };

export default defineConfig({
  testDir: './test/real',
  testMatch: '*.spec.mjs',
  globalSetup: './test/real/globalSetup.mjs',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  timeout: TEST_TIMEOUT_MS,
  expect: { timeout: EXPECT_TIMEOUT_MS },
  reporter: 'list',
  use: {
    trace: 'off',
    actionTimeout: EXPECT_TIMEOUT_MS,
    navigationTimeout: 15_000,
    launchOptions: chromiumLaunchOptions(),
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: VIEWPORT } }],
});
