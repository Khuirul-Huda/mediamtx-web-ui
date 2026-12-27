import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

const DESKTOP = { width: 1440, height: 900 };
const PHONE = { width: 390, height: 844 };
const ADMIN_ONLY = ['Users', 'Audit log', 'Notifications', 'Server'];
// A ligature icon is about as wide as it is tall; an unknown name renders as several glyphs side by side.
const MAX_ICON_ASPECT = 1.5;

test.beforeEach(async ({ request }) => {
  await resetFake(request, { auth: 'signed-in' });
});

test('admin sees every section in the desktop rail', async ({ page }) => {
  await page.setViewportSize(DESKTOP);
  await page.goto('/#/watch');

  const rail = page.getByRole('navigation', { name: 'Sections', exact: true });
  for (const label of ['Home', 'Channels', 'Kiosk', 'Clients', 'Storage', ...ADMIN_ONLY, 'Account']) {
    await expect(rail.getByRole('link', { name: label })).toBeVisible();
  }
});

test('every rail icon is one glyph of the icon font, not a run of fallback glyphs', async ({ page }) => {
  await page.setViewportSize(DESKTOP);
  await page.goto('/#/watch');
  await page.evaluate(() => document.fonts.ready);

  const rail = page.getByRole('navigation', { name: 'Sections', exact: true });
  const icons = await rail.locator('i.f7-icons').evaluateAll((nodes) => nodes.map((node) => {
    // Measure the rendered text, not the element: the element may have a fixed width.
    const range = document.createRange();
    range.selectNodeContents(node);
    const box = range.getBoundingClientRect();
    return { name: node.textContent, ratio: box.width / box.height };
  }));
  expect(icons.length).toBeGreaterThan(0);
  const wide = icons.filter((icon) => icon.ratio > MAX_ICON_ASPECT).map((icon) => icon.name);
  expect(wide).toEqual([]);
});

test('viewer sees no admin or operator section in the rail', async ({ page, request }) => {
  await resetFake(request, { auth: 'signed-in', overrides: { role: 'viewer', name: 'lobby-tv' } });
  await page.setViewportSize(DESKTOP);
  await page.goto('/#/watch');

  const rail = page.getByRole('navigation', { name: 'Sections', exact: true });
  for (const label of ['Clients', ...ADMIN_ONLY]) {
    await expect(rail.getByRole('link', { name: label })).toHaveCount(0);
  }
  await expect(rail.getByRole('link', { name: 'Home' })).toBeVisible();
});

test('viewer opening the users page is sent to watch', async ({ page, request }) => {
  await resetFake(request, { auth: 'signed-in', overrides: { role: 'viewer' } });
  await page.goto('/#/users');

  await expect(page).toHaveURL(/#\/watch$/);
});

test('current section is marked with aria-current', async ({ page }) => {
  await page.setViewportSize(DESKTOP);
  await page.goto('/#/audit');

  const rail = page.getByRole('navigation', { name: 'Sections', exact: true });
  await expect(rail.getByRole('link', { name: 'Audit log' })).toHaveAttribute('aria-current', 'page');
});

test('auth-off server shows the yellow sign-in banner', async ({ page, request }) => {
  await resetFake(request, { auth: 'off' });
  await page.goto('/#/watch');

  await expect(page.getByRole('status').filter({ hasText: 'Sign-in is turned off on this server' })).toBeVisible();
});

test('phone viewport shows the bottom tab bar and hides the rail', async ({ page }) => {
  await page.setViewportSize(PHONE);
  await page.goto('/#/watch');

  const tabs = page.getByRole('navigation', { name: 'Main sections' });
  await expect(tabs).toBeVisible();
  for (const label of ['Home', 'Channels', 'Kiosk', 'Clients', 'Account']) {
    await expect(tabs.getByRole('link', { name: label })).toBeVisible();
  }
  await expect(page.getByRole('navigation', { name: 'Sections', exact: true })).toBeHidden();
});

test('shell renders without console errors or CSP violations', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.setViewportSize(DESKTOP);
  await page.goto('/#/watch');
  await expect(page.getByRole('navigation', { name: 'Sections', exact: true })).toBeVisible();

  expect(problems).toEqual([]);
});
