import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

test.beforeEach(async ({ request, page }) => {
  await resetFake(request, { auth: 'signed-in' });
  await page.setViewportSize({ width: 1440, height: 900 });
});

test('a setting mtx-ui changed is marked and restored to its mediamtx.yml value', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.goto('/#/server');

  await expect(page.getByText('Changed in mtx-ui').first()).toBeVisible();
  await page.getByRole('button', { name: 'Restore mediamtx.yml value' }).click();

  await expect(page.getByText('logLevel restored.')).toBeVisible();
  await expect(page.getByText('Changed in mtx-ui')).toHaveCount(0);
  expect(problems).toEqual([]);
});

test('an admin adds an extra MediaMTX setting to a channel and sees it on the next edit', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.goto('/#/paths');

  await page.getByRole('button', { name: 'Add channel' }).click();
  const dialog = page.getByRole('dialog');
  await dialog.getByLabel('Name').fill('Garage');
  await dialog.getByLabel('Path').fill('cam/garage2');
  await dialog.getByLabel('Source URL').fill('rtsp://cam.local/garage');
  await dialog.getByRole('button', { name: 'Add setting' }).click();
  await dialog.getByLabel('Setting name').fill('maxReaders');
  await dialog.getByLabel('Setting value').fill('4');
  await dialog.getByRole('button', { name: 'Save' }).click();
  await expect(dialog).toHaveCount(0);

  const row = page.getByRole('listitem').filter({ hasText: 'cam/garage2' });
  await row.getByRole('button', { name: 'Edit' }).click();
  await expect(page.getByLabel('Setting name')).toHaveValue('maxReaders');
  await expect(page.getByLabel('Setting value')).toHaveValue('4');
  expect(problems).toEqual([]);
});
