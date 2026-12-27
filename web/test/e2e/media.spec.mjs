import { test, expect } from '@playwright/test';
import { resetFake, watchForProblems } from './support.mjs';

const DESKTOP = { width: 1440, height: 900 };
const PHONE = { width: 390, height: 844 };
const DAY = '2026-06-15';
const RECORDINGS_HASH = `#/watch?path=cam%2Ffront&mode=recordings&day=${DAY}`;
const LIVE_HASH = '#/watch?path=cam%2Ffront&mode=live';

test.beforeEach(async ({ request, page }) => {
  await resetFake(request, { auth: 'signed-in' });
  await page.setViewportSize(DESKTOP);
});

test('watch lists the paths and adds a path when a paths event arrives', async ({ page, request }) => {
  await page.goto('/#/watch');
  const list = page.getByRole('list', { name: 'Channel list' });
  await expect(list).toContainText('Front door');
  await expect(list).toContainText('Backyard');

  const state = await (await request.get('/__test')).json();
  const attic = { ...state.paths[0], name: 'cam/attic', channel: null, online: true };
  await request.post('/__test/paths', { data: { items: [...state.paths, attic] } });

  await expect(list).toContainText('cam/attic');
});

test('a path without a channel shows its path once, in the list and in the caption', async ({ page, request }) => {
  const state = await (await request.get('/__test')).json();
  const attic = { ...state.paths[0], name: 'cam/attic', channel: null, online: true };
  await request.post('/__test/paths', { data: { items: [attic] } });
  await page.goto('/#/watch?path=cam%2Fattic&mode=live');

  const row = page.getByRole('list', { name: 'Channel list' }).getByRole('link');
  await expect(row).toHaveText(/cam\/attic/);
  expect((await row.innerText()).match(/cam\/attic/g)).toHaveLength(1);
  await expect(page.locator('.caption-name')).toHaveText('cam/attic');
  await expect(page.locator('.caption-path')).toHaveCount(0);
});

test('recordings draw one bar per span and a click requests playback from the clicked moment', async ({ page }) => {
  const spansResponse = page.waitForResponse((r) => r.url().includes('/api/v1/spans/cam/front'));
  await page.route('**/api/v1/playback**', (route) => route.fulfill({ status: 204 }));
  await page.goto(RECORDINGS_HASH);
  const { spans } = await (await spansResponse).json();

  const bars = page.locator('.tl-bar');
  await expect(bars).toHaveCount(spans.length);
  const playback = page.waitForRequest((req) => req.url().includes('/api/v1/playback'));
  await bars.first().click();
  const url = new URL((await playback).url());

  const clicked = Date.parse(url.searchParams.get('start'));
  expect(clicked).toBeGreaterThanOrEqual(Date.parse(spans[0].start));
  expect(clicked).toBeLessThanOrEqual(Date.parse(spans[0].end));
  expect(url.searchParams.get('format')).toBe('fmp4');
  expect(Number(url.searchParams.get('duration'))).toBeGreaterThan(0);
});

test('a moment with no recording says so instead of playing', async ({ page }) => {
  await page.goto(RECORDINGS_HASH);
  await expect(page.locator('.tl-bar')).toHaveCount(3);

  await page.locator('.tl-track').click({ position: { x: 2, y: 20 } });

  await expect(page.getByRole('status').filter({ hasText: /^No recording at \d{2}:\d{2}:\d{2}$/ })).toBeVisible();
});

test('a click on the widened bar of a short recording plays inside that recording', async ({ page }) => {
  const shortSeconds = 22;
  let span = null;
  await page.route('**/api/v1/spans/**', (route) => {
    const start = new Date(Date.parse(new URL(route.request().url()).searchParams.get('start')) + 12 * 3600_000);
    span = { start: start.toISOString(), end: new Date(start.getTime() + shortSeconds * 1000).toISOString(), duration: shortSeconds, segments: 1 };
    return route.fulfill({ json: { tolerance: 1, spans: [span] } });
  });
  await page.route('**/api/v1/playback**', (route) => route.fulfill({ status: 204 }));
  await page.goto(RECORDINGS_HASH);
  const bar = page.locator('.tl-bar');
  await expect(bar).toHaveCount(1);
  const box = await bar.boundingBox();
  const playback = page.waitForRequest((req) => req.url().includes('/api/v1/playback'));

  await bar.click({ position: { x: box.width - 1, y: box.height / 2 } });

  const clicked = Date.parse(new URL((await playback).url()).searchParams.get('start'));
  expect(clicked).toBeGreaterThanOrEqual(Date.parse(span.start));
  expect(clicked).toBeLessThan(Date.parse(span.end));
});

test('the download link asks the server for mp4 as a download', async ({ page }) => {
  await page.goto(RECORDINGS_HASH);

  const link = page.getByRole('link', { name: /^Download / }).first();
  const href = new URL(await link.getAttribute('href'), 'http://x');
  expect(href.searchParams.get('format')).toBe('mp4');
  expect(href.searchParams.get('download')).toBe('1');
  await expect(link).toHaveAttribute('download', '');
});

test('an empty day shows the no recordings state with a way back to today', async ({ page }) => {
  await page.goto('#/watch?path=cam%2Fyard&mode=recordings&day=2026-06-11');

  await expect(page.getByRole('heading', { name: 'No recordings' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Go to today' })).toBeVisible();
});

test('live mode posts the offer as application/sdp to the WHEP endpoint and shows the connection state', async ({ page }) => {
  const problems = watchForProblems(page);
  const offer = page.waitForRequest((req) => req.method() === 'POST' && req.url().endsWith('/api/v1/live/cam/front/whep'));
  await page.goto(LIVE_HASH);

  const request = await offer;
  expect(request.headers()['content-type']).toBe('application/sdp');
  expect(request.headers()['x-mtxui']).toBe('1');
  await expect(page.getByRole('status').filter({ hasText: /Connecting…|Could not play this stream/ })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Retry' })).toBeVisible();

  expect(problems).toEqual([]);
});

test('operator adds a channel and sees it in the paths list', async ({ page }) => {
  await page.goto('/#/paths');
  await page.getByRole('button', { name: 'Add channel' }).click();
  const sheet = page.getByRole('dialog');
  await sheet.getByLabel('Name').fill('Attic');
  await sheet.getByLabel('Path').fill('cam/attic');
  await sheet.getByRole('button', { name: 'Save' }).click();

  await expect(page.getByRole('list', { name: 'Channels' })).toContainText('Attic');
});

test('server error on add channel is shown verbatim in a toast', async ({ page }) => {
  await page.goto('/#/paths');
  await page.getByRole('button', { name: 'Add channel' }).click();
  const sheet = page.getByRole('dialog');
  await sheet.getByLabel('Name').fill('Second front');
  await sheet.getByLabel('Path').fill('cam/front');
  await sheet.getByRole('button', { name: 'Save' }).click();

  await expect(page.getByRole('status').filter({ hasText: 'a channel already uses this path' })).toBeVisible();
});

test('editing only the name sends a PATCH without the source', async ({ page }) => {
  await page.goto('/#/paths');
  const row = page.getByRole('listitem').filter({ hasText: 'Front door' });
  await row.getByRole('button', { name: 'Edit' }).click();
  const sheet = page.getByRole('dialog');
  await sheet.getByLabel('Name').fill('Front porch');

  const patch = page.waitForRequest((req) => req.method() === 'PATCH' && req.url().includes('/api/v1/channels/c1'));
  await sheet.getByRole('button', { name: 'Save' }).click();
  const body = (await patch).postDataJSON();

  expect(body).toEqual({ name: 'Front porch' });
  expect('source' in body).toBe(false);
});

test('the masked source is shown as saved in the paths list', async ({ page }) => {
  await page.goto('/#/paths');

  await expect(page.getByRole('list', { name: 'Channels' })).toContainText('rtsp://admin:********@192.168.1.20/front');
});

test('operator disconnects a client after confirming and the row goes', async ({ page }) => {
  await page.goto('/#/clients');
  const row = page.getByRole('row').filter({ hasText: '192.168.1.50:51000' });
  await expect(row).toBeVisible();

  await row.getByRole('button', { name: 'Disconnect' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Disconnect client' }).click();

  await expect(page.getByRole('row').filter({ hasText: '192.168.1.50:51000' })).toHaveCount(0);
});

test('operator deletes a recorded segment after confirming and the count drops', async ({ page }) => {
  await page.goto('/#/storage');
  const frontRow = page.getByRole('row').filter({ hasText: 'cam/front' });
  await expect(frontRow).toContainText('3');

  await frontRow.getByRole('button', { name: 'Show segments' }).click();
  const deleteRequest = page.waitForRequest((req) => req.method() === 'DELETE' && req.url().includes('/api/v1/segments/cam/front'));
  await page.getByRole('button', { name: 'Delete' }).first().click();
  await page.getByRole('dialog').getByRole('button', { name: 'Delete segment' }).click();

  expect((await deleteRequest).url()).toContain('start=');
  await expect(page.getByRole('row').filter({ hasText: 'cam/front' }).first()).toContainText('2');
});

test('a viewer sees the paths list without any edit controls', async ({ page, request }) => {
  await resetFake(request, { auth: 'signed-in', overrides: { role: 'viewer', name: 'lobby-tv' } });
  await page.goto('/#/paths');

  await expect(page.getByRole('list', { name: 'Channels' })).toContainText('Front door');
  await expect(page.getByRole('button', { name: 'Add channel' })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Edit' })).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Delete' })).toHaveCount(0);
});

test('phone watch page has the Live and Recordings switch and the timeline', async ({ page }) => {
  await page.setViewportSize(PHONE);
  await page.goto(RECORDINGS_HASH);

  await expect(page.getByRole('group', { name: 'View' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Recordings' })).toBeVisible();
  await expect(page.locator('.timeline')).toBeVisible();
});

test('recordings mode on the watch page has no console errors or CSP violations', async ({ page }) => {
  const problems = watchForProblems(page);
  await page.goto(RECORDINGS_HASH);
  await expect(page.locator('.tl-bar').first()).toBeVisible();

  expect(problems).toEqual([]);
});

test('watch screenshots are saved for desktop and phone in both modes', async ({ page }, testInfo) => {
  for (const [name, viewport, hash] of [
    ['watch-live-desktop', DESKTOP, LIVE_HASH],
    ['watch-recordings-desktop', DESKTOP, RECORDINGS_HASH],
    ['watch-live-phone', PHONE, LIVE_HASH],
    ['watch-recordings-phone', PHONE, RECORDINGS_HASH],
  ]) {
    await page.setViewportSize(viewport);
    await page.goto(hash);
    await expect(page.getByRole('list', { name: 'Channel list' })).toContainText('Front door');
    await page.screenshot({ path: testInfo.outputPath(`${name}.png`), fullPage: false });
  }
});

test('media styles load with the first media page, not before', async ({ page }) => {
  const mediaStyles = page.locator('link[rel="stylesheet"][href="/css/media.css"]');
  await page.goto('/#/account');
  await expect(page.getByRole('heading', { name: 'Account' })).toBeVisible();
  await expect(mediaStyles).toHaveCount(0);

  await page.goto('/#/watch');

  await expect(page.getByRole('list', { name: 'Channel list' })).toBeVisible();
  await expect(mediaStyles).toHaveCount(1);
});
