import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

test.beforeEach(async ({ request, page }) => {
  await resetFake(request, { auth: 'signed-in' });
  await page.setViewportSize({ width: 1440, height: 900 });
});

test('admin creates a user, sees the enroll link, disables then deletes the user', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.goto('/#/users');

  await page.getByLabel('Name').fill('newbie');
  await page.getByLabel('Role', { exact: true }).selectOption('viewer');
  await page.getByRole('button', { name: 'Create user' }).click();

  const enrollLink = page.getByLabel('Enroll link');
  await expect(enrollLink).toHaveValue(/\/#\/enroll\?token=fake-enroll-u5$/);
  const row = page.getByRole('listitem').filter({ hasText: 'newbie' });
  await expect(row).toContainText('Invite pending');

  await row.getByRole('button', { name: 'Disable' }).click();
  await expect(row).toContainText('Turned off');

  await row.getByRole('button', { name: 'Delete' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Delete user' }).click();
  await expect(page.getByRole('listitem').filter({ hasText: 'newbie' })).toHaveCount(0);
  expect(problems).toEqual([]);
});

test('server error on create user is shown as a toast with the server message', async ({ page }) => {
  await page.goto('/#/users');

  await page.getByLabel('Name').fill('admin');
  await page.getByRole('button', { name: 'Create user' }).click();

  await expect(page.getByRole('status').filter({ hasText: 'a user with this name already exists' })).toBeVisible();
});

test('page subtitle keeps normal letter spacing under the heading', async ({ page }) => {
  await page.goto('/#/users');

  await expect(page.getByText('Local sign-in accounts')).toHaveCSS('letter-spacing', 'normal');
});

test('the add form and the users list share the same left and right edges', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/#/users');

  const form = await page.locator('form.toolbar-form').boundingBox();
  const list = await page.locator('.user-list').boundingBox();
  expect(form.x).toBeCloseTo(list.x, 0);
  expect(form.x + form.width).toBeCloseTo(list.x + list.width, 0);
});

test('admin sees no disable or delete button on their own row', async ({ page }) => {
  await page.goto('/#/users');

  const ownRow = page.getByRole('listitem').filter({ has: page.getByText('admin', { exact: true }) });
  await expect(ownRow.getByRole('button', { name: 'Disable' })).toHaveCount(0);
  await expect(ownRow.getByRole('button', { name: 'Delete' })).toHaveCount(0);
  await expect(page.getByRole('listitem').filter({ hasText: 'ops' }).getByRole('button', { name: 'Delete' })).toHaveCount(1);
});
