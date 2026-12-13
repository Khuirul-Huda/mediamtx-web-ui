import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

const STREAM_TOKEN = 'fake-stream-token-0001';
const STREAM_HINT = 'Use it as the password for RTSP, WebRTC or HLS with your user name';

test.beforeEach(async ({ request }) => {
  await resetFake(request, { auth: 'signed-in' });
});

test('streaming password is shown once after creating it', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.goto('/#/account');

  await page.getByRole('button', { name: 'Create streaming password' }).click();
  await expect(page.getByText(STREAM_TOKEN)).toBeVisible();
  await expect(page.getByText(STREAM_HINT)).toBeVisible();
  await expect(page.getByRole('button', { name: 'Copy' })).toBeVisible();

  await page.reload();
  await expect(page.getByText(STREAM_TOKEN)).toHaveCount(0);
  expect(problems).toEqual([]);
});

test('short new password is refused before any request is sent', async ({ page }) => {
  const requests = [];
  page.on('request', (req) => requests.push(req.url()));
  await page.goto('/#/account');

  await page.getByLabel('New password', { exact: true }).fill('short');
  await page.getByLabel('Confirm new password').fill('short');
  await page.getByRole('button', { name: 'Change password' }).click();

  await expect(page.getByText('Use at least 12 characters.')).toBeVisible();
  expect(requests.filter((url) => url.includes('/me/password/'))).toEqual([]);
});

test('sign out returns to the sign-in page', async ({ page }) => {
  await page.goto('/#/account');

  await page.getByRole('button', { name: 'Sign out' }).click();
  await expect(page).toHaveURL(/#\/login$/);
});
