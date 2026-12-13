import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

const SETUP_TOKEN = 'setup-token-for-tests';

test.beforeEach(async ({ request }) => {
  await resetFake(request, { auth: 'signed-out', overrides: { setupRequired: true } });
});

test('setup without a link tells the operator to open the link from the server log', async ({ page }) => {
  await page.goto('/#/setup');

  await expect(page.getByText('Open the setup link printed in the server log')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Create admin account' })).toHaveCount(0);
});

test('setup refuses a password shorter than 12 characters', async ({ page }) => {
  await page.goto(`/#/setup?token=${SETUP_TOKEN}`);

  await page.getByLabel('Username').fill('admin');
  await page.getByLabel('Password', { exact: true }).fill('short');
  await page.getByLabel('Confirm password').fill('short');
  await page.getByRole('button', { name: 'Create admin account' }).click();

  await expect(page.getByText('Use at least 12 characters.')).toBeVisible();
});

test('setup refuses a confirmation that does not match', async ({ page }) => {
  await page.goto(`/#/setup?token=${SETUP_TOKEN}`);

  await page.getByLabel('Username').fill('admin');
  await page.getByLabel('Password', { exact: true }).fill('a long enough password');
  await page.getByLabel('Confirm password').fill('a different password');
  await page.getByRole('button', { name: 'Create admin account' }).click();

  await expect(page.getByText('The passwords do not match.')).toBeVisible();
});

test('signed-out visitor sees the sign-in page with labelled fields and no problems', async ({ page }) => {
  const problems = watchForProblems(page);
  await resetFake(page.request, { auth: 'signed-out' });
  await page.goto('/#/login');

  await expect(page.getByLabel('Username')).toBeVisible();
  await expect(page.getByLabel('Password', { exact: true })).toBeVisible();
  expect(problems).toEqual([]);
});
