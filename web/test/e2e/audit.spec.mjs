import { test, expect } from '@playwright/test';
import { resetFake } from './support.mjs';

const FIRST_PAGE_ROWS = 50;
const ALL_ROWS = 60;

test.beforeEach(async ({ request }) => {
  await resetFake(request, { auth: 'signed-in' });
});

test('audit log loads the first page and Load more adds the rest', async ({ page }) => {
  await page.goto('/#/audit');

  const rows = page.locator('table tbody tr');
  await expect(rows).toHaveCount(FIRST_PAGE_ROWS);
  await page.getByRole('button', { name: 'Load more' }).click();
  await expect(rows).toHaveCount(ALL_ROWS);
  await expect(page.getByRole('button', { name: 'Load more' })).toHaveCount(0);
});

test('sign-in filter chip shows only auth actions', async ({ page }) => {
  await page.goto('/#/audit');

  await page.getByRole('button', { name: 'Sign-in' }).click();
  await expect(page.getByRole('button', { name: 'Sign-in' })).toHaveAttribute('aria-pressed', 'true');
  const actions = page.locator('table tbody tr td:nth-child(3)');
  await expect(actions.first()).toBeVisible();
  const texts = await actions.allTextContents();
  expect(texts.length).toBeGreaterThan(0);
  for (const text of texts) {
    expect(text.startsWith('auth.')).toBe(true);
  }
});

test('outcome is shown as a coloured pill with its word', async ({ page }) => {
  await page.goto('/#/audit');

  await expect(page.locator('table tbody .pill').filter({ hasText: 'ok' }).first()).toBeVisible();
  await expect(page.locator('table tbody .pill').filter({ hasText: 'denied' }).first()).toBeVisible();
});
