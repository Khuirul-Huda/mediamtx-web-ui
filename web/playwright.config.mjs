// Browser tests for the web UI. They run against the fake API (test/fakeApi.mjs),
// which serves web/ with the production CSP. Chromium only, one worker: the fake keeps
// its state in memory, and each test resets it.
import { defineConfig, devices } from '@playwright/test';

// PW_CHROMIUM_PATH lets a local run use a Chromium the Playwright download does not provide.
// CI does not set it and uses the browser it installs.
function chromiumLaunchOptions() {
  const executablePath = process.env.PW_CHROMIUM_PATH;
  return executablePath ? { executablePath } : {};
}

const FAKE_PORT = 4173;
const BASE_URL = `http://127.0.0.1:${FAKE_PORT}`;

export default defineConfig({
  testDir: './test/e2e',
  testMatch: '*.spec.mjs',
  fullyParallel: false,
  workers: 1,
  timeout: 30_000,
  expect: { timeout: 5_000 },
  reporter: 'list',
  use: {
    baseURL: BASE_URL,
    trace: 'off',
    actionTimeout: 5_000,
    navigationTimeout: 10_000,
    launchOptions: chromiumLaunchOptions(),
  },
  webServer: {
    command: 'node test/fakeApi.mjs',
    url: `${BASE_URL}/__test`,
    env: { PORT: String(FAKE_PORT), FAKE_AUTH: 'signed-in' },
    reuseExistingServer: !process.env.CI,
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
});
