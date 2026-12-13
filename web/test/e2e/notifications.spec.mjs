import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

test.beforeEach(async ({ request, page }) => {
  await resetFake(request, { auth: 'signed-in' });
  await page.setViewportSize({ width: 1440, height: 900 });
});

test('admin turns on email, saves, and the password stays masked', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.goto('/#/notifications');
  const email = page.getByRole('region', { name: 'Email' });

  await email.getByRole('switch', { name: 'Email on' }).check();
  await email.getByLabel('SMTP server').fill('smtp.example.com');
  await email.getByLabel('Port').fill('587');
  await email.getByLabel('Username').fill('mtx');
  await email.getByLabel('Password').fill('app-password-123');
  await email.getByLabel('From').fill('alerts@example.com');
  await email.getByLabel('To', { exact: true }).fill('ops@example.com');
  await email.getByRole('button', { name: 'Save' }).click();

  await expect(page.getByRole('status').filter({ hasText: 'Notification settings saved' })).toBeVisible();
  await expect(email.getByLabel('Password')).toHaveValue('********');
  expect(problems).toEqual([]);
});

test('the event checkboxes choose what the card sends', async ({ page }) => {
  await page.goto('/#/notifications');
  const discord = page.getByRole('region', { name: 'Discord' });

  await expect(discord.getByRole('checkbox', { name: 'Source connected' })).toBeChecked();
  await expect(discord.getByRole('checkbox', { name: 'Viewer started' })).not.toBeChecked();
  await discord.getByRole('checkbox', { name: 'Source connected' }).uncheck();
  await discord.getByRole('checkbox', { name: 'Source disconnected' }).uncheck();
  await discord.getByRole('button', { name: 'Save' }).click();

  await expect(discord.getByRole('alert')).toHaveText('choose at least one event');
});

test('a Telegram token that is not a bot token is refused with the reason', async ({ page }) => {
  await page.goto('/#/notifications');
  const telegram = page.getByRole('region', { name: 'Telegram' });

  await telegram.getByLabel('Bot token').fill('not-a-token');
  await telegram.getByLabel('Chat id').fill('-10042');
  await telegram.getByRole('button', { name: 'Save' }).click();

  await expect(telegram.getByRole('alert')).toContainText('bot token must look like');
});

test('a successful test send says so', async ({ page }) => {
  await page.goto('/#/notifications');
  const telegram = page.getByRole('region', { name: 'Telegram' });
  await telegram.getByLabel('Bot token').fill('123456:ABC-def');
  await telegram.getByLabel('Chat id').fill('-10042');
  await telegram.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByRole('status').filter({ hasText: 'Notification settings saved' })).toBeVisible();

  await telegram.getByRole('button', { name: 'Send test' }).click();

  await expect(page.getByRole('status').filter({ hasText: 'Test message sent' })).toBeVisible();
});

test('a failed test send shows the provider error in the card', async ({ page }) => {
  await page.goto('/#/notifications');
  const email = page.getByRole('region', { name: 'Email' });
  await email.getByLabel('SMTP server').fill('fail.example');
  await email.getByLabel('Port').fill('587');
  await email.getByLabel('From').fill('alerts@example.com');
  await email.getByLabel('To', { exact: true }).fill('ops@example.com');
  await email.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByRole('status').filter({ hasText: 'Notification settings saved' })).toBeVisible();

  await email.getByRole('button', { name: 'Send test' }).click();

  await expect(email.getByRole('alert')).toHaveText('provider answered HTTP 535: authentication failed');
});
