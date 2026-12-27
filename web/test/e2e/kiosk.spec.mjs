// The kiosk wall: what it shows stays in the address, so a reload gives the same wall.
import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

test.beforeEach(async ({ request }) => {
  await resetFake(request, { auth: 'signed-in' });
});

const tiles = (page) => page.getByRole('list', { name: 'Cameras on screen' }).getByRole('listitem');

test('the address chooses the cameras, their order and the layout', async ({ page }) => {
  await page.goto('/#/kiosk?cams=cam/yard,cam/front&grid=4');

  await expect(tiles(page)).toHaveCount(2);
  await expect(tiles(page).first()).toContainText('Backyard');
  await expect(tiles(page).first()).toContainText('Offline');
  await expect(page.getByRole('navigation')).toHaveCount(0);
});

test('a layout chosen on the toolbar is written to the address and survives a reload', async ({ page }) => {
  await page.goto('/#/kiosk');
  await expect(tiles(page)).toHaveCount(3);

  await page.getByRole('button', { name: 'Layout 1' }).click();
  await page.getByRole('combobox', { name: 'Rotate' }).selectOption('10');
  await expect(page).toHaveURL(/grid=1&rotate=10/);
  await page.reload();

  await expect(tiles(page)).toHaveCount(1);
  await expect(page.getByRole('status').filter({ hasText: /^Page \d of 3$/ })).toBeVisible();
  await expect(page.getByRole('combobox', { name: 'Rotate' })).toHaveValue('10');
});

test('a tapped tile fills the wall and a second tap brings the grid back', async ({ page }) => {
  await page.goto('/#/kiosk');
  await tiles(page).filter({ hasText: 'Garage' }).getByRole('button').click();

  await expect(tiles(page)).toHaveCount(1);
  await expect(page).toHaveURL(/solo=cam\/garage/);
  await tiles(page).getByRole('button').click();
  await expect(tiles(page)).toHaveCount(3);
});

test('the camera picker changes which cameras are shown', async ({ page }) => {
  await page.goto('/#/kiosk');
  await expect(tiles(page)).toHaveCount(3);

  await page.getByRole('button', { name: 'Cameras', exact: true }).click();
  await page.getByRole('dialog').getByRole('checkbox', { name: 'Garage' }).uncheck();
  await page.getByRole('dialog').getByRole('button', { name: 'Done' }).click();

  await expect(tiles(page)).toHaveCount(2);
  await expect(page).toHaveURL(/cams=cam\/front,cam\/yard/);
});

test('leaving the kiosk closes the camera picker', async ({ page }) => {
  await page.goto('/#/kiosk');
  await page.getByRole('button', { name: 'Cameras', exact: true }).click();
  await expect(page.getByRole('dialog')).toBeVisible();

  await page.evaluate(() => { window.location.hash = '#/watch'; });
  await expect(page.getByRole('dialog')).toHaveCount(0);
});

test('a signed-out kiosk address is opened again after signing in', async ({ page, request }) => {
  await resetFake(request, { auth: 'signed-out' });
  await page.goto('/#/kiosk?grid=9');

  await expect(page).toHaveURL(/#\/login$/);
  expect(await page.evaluate(() => sessionStorage.getItem('mtxui.return'))).toBe('#/kiosk?grid=9');
});

test('the kiosk has no console errors on a phone', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/#/kiosk?grid=6');
  await expect(tiles(page)).toHaveCount(3);

  expect(problems).toEqual([]);
});

test.describe('on a touch screen', () => {
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } });

  test('a tap on a wall with hidden controls only brings them back', async ({ page }) => {
    await page.goto('/#/kiosk');
    await expect(tiles(page)).toHaveCount(3);
    await expect(page.locator('.kiosk')).toHaveClass(/idle/, { timeout: 8_000 });

    await tiles(page).filter({ hasText: 'Garage' }).tap();

    await expect(page.locator('.kiosk')).not.toHaveClass(/idle/);
    await expect(tiles(page)).toHaveCount(3);
    await tiles(page).filter({ hasText: 'Garage' }).tap();
    await expect(tiles(page)).toHaveCount(1);
  });
});
