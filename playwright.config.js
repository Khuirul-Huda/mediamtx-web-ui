import { defineConfig, devices } from '@playwright/test';

// PW_CHROMIUM_PATH lets a local run use a Chromium the Playwright download does not provide.
// CI does not set it and uses the browser it installs.
function chromiumLaunchOptions() {
  const executablePath = process.env.PW_CHROMIUM_PATH;
  return executablePath ? { executablePath } : {};
}

export default defineConfig({
    testDir: 'tests/e2e',
    testMatch: '**/*.spec.js',
    fullyParallel: true,
    forbidOnly: Boolean(process.env.CI),
    retries: process.env.CI ? 1 : 0,
    workers: process.env.CI ? 2 : undefined,
    timeout: 20_000,
    expect: { timeout: 5_000 },
    reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
    use: {
        locale: 'en-US',
        timezoneId: 'UTC',
        trace: 'off',
        // Everything runs on localhost, so a wait that lasts this long means something is wrong.
        actionTimeout: 5_000,
        navigationTimeout: 10_000,
        launchOptions: chromiumLaunchOptions(),
    },
    projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
});
