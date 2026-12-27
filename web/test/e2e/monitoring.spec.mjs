import { test, expect } from '@playwright/test';
import { resetFake } from './support.mjs';

const CONFLICT = 'runOnRead already runs another command; mtx-ui will not replace it';
const UNREACHABLE = 'MediaMTX could not reach mtx-ui at http://127.0.0.1:9180, or curl is not installed where MediaMTX runs';

test.beforeEach(async ({ request }) => {
  await resetFake(request, { auth: 'signed-in' });
});

test('activity page lists the events of one path, newest first', async ({ page }) => {
  await page.goto('/#/activity?path=cam%2Ffront');

  const rows = page.locator('table tbody tr');
  await expect(rows).toHaveCount(2);
  await expect(rows.first()).toContainText('online');
  await expect(rows.first()).toContainText('sourceId=src-1');
  await expect(page.getByText('cam/garage')).toHaveCount(0);
});

test('a refused channel monitoring switch shows the conflict under it', async ({ page }) => {
  await page.goto('/#/paths');

  await page.getByRole('listitem').filter({ hasText: /cam\/garage/ }).getByRole('button', { name: 'Edit' }).click();
  const monitoring = page.getByRole('switch', { name: /Monitoring/ });
  await monitoring.click();

  await expect(page.getByRole('alert').filter({ hasText: CONFLICT })).toBeVisible();
  await expect(monitoring).not.toBeChecked();
});

test('a channel monitoring switch that cannot reach mtx-ui shows the reason', async ({ page }) => {
  await page.goto('/#/paths');

  await page.getByRole('listitem').filter({ hasText: /cam\/front/ }).getByRole('button', { name: 'Edit' }).click();
  await page.getByRole('switch', { name: /Monitoring/ }).click();

  await expect(page.getByRole('alert').filter({ hasText: UNREACHABLE })).toBeVisible();
});

test('the connection events switch shows the reason the server refuses it', async ({ page }) => {
  await page.goto('/#/server');

  await page.getByRole('switch', { name: 'Connection events' }).click();

  await expect(page.getByRole('alert').filter({ hasText: 'runOnConnect already runs another command' })).toBeVisible();
});
