// Browser helpers for the real-stack specs: sign-in, the watch page, playback checks and the
// request capture that the password-privacy spec reads.
import { expect } from '@playwright/test';
import { RATE_REFILL_MS, SETUP_LINK_ENV, STREAM_PATH, UI_URL_ENV } from './constants.mjs';

const VIDEO_SELECTOR = 'video.player-video';
const CHANNEL_ROW_SELECTOR = '.chan-row';
const TIMELINE_BAR_SELECTOR = '.tl-bar';
const HTTP_ERROR_FLOOR = 400;
const LIVE_STATUS_SELECTOR = '.live-status';
const LIVE_STATUS_TEXT = 'Live';
const RECORDINGS_PATH = '/api/v1/recordings';

function requiredEnv(name) {
  const value = process.env[name];
  if (!value) {
    throw new Error(`${name} is not set: the real stack did not start`);
  }
  return value;
}

export const uiUrl = () => requiredEnv(UI_URL_ENV);
export const setupLink = () => requiredEnv(SETUP_LINK_ENV);
export const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

/**
 * Waits until the per-IP budget can pay for `calls` rate-limited calls made back to back. Each
 * sign-in is two such calls (start and finish); the wait is explicit so no call is retried.
 */
export function waitForSignInBudget(calls) {
  return sleep(calls * RATE_REFILL_MS);
}

export async function signIn(page, { username, password }) {
  await page.goto(`${uiUrl()}/#/login`);
  await page.getByLabel('Username').fill(username);
  await page.getByLabel('Password', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
}

/** Signs in and waits for the Watch page, which every signed-in role lands on. */
export async function signInToWatch(page, credentials) {
  await signIn(page, credentials);
  await expectWatchPage(page);
}

export async function signOut(page) {
  await page.goto(`${uiUrl()}/#/account`);
  await page.getByRole('button', { name: 'Sign out' }).click();
  await expect(page.getByLabel('Username')).toBeVisible();
}

/** The Watch page is the landing page for every signed-in role: its channel list is the signature. */
export async function expectWatchPage(page) {
  await expect(page.getByRole('list', { name: 'Channel list' })).toBeVisible();
}

/** Passes once the live player shows its Live status. */
export async function expectLiveConnected(page) {
  await expect(page.locator(LIVE_STATUS_SELECTOR)).toContainText(LIVE_STATUS_TEXT);
}

/** Opens the watch page and selects cam/test, which opens in Live mode by default. */
export async function openLiveChannel(page) {
  await page.goto(`${uiUrl()}/#/watch`);
  await page.locator(CHANNEL_ROW_SELECTOR).filter({ hasText: STREAM_PATH }).click();
  await expect(page).toHaveURL(/path=cam%2Ftest/);
}

/** Passes once the shared video has decoded frames and its clock has moved by at least minSeconds. */
export async function expectVideoPlaying(page, { minSeconds }) {
  const video = page.locator(VIDEO_SELECTOR);
  await expect.poll(() => video.evaluate((element) => element.videoWidth)).toBeGreaterThan(0);
  const startedAt = await video.evaluate((element) => element.currentTime);
  await expect.poll(() => video.evaluate((element, start) => element.currentTime - start, startedAt))
    .toBeGreaterThanOrEqual(minSeconds);
}

export function timelineBars(page) {
  return page.locator(TIMELINE_BAR_SELECTOR);
}

/**
 * How many recorded segments mtx-ui lists for cam/test. The request runs in the page so it carries
 * the browser's session cookie; Playwright's API client does not send Secure cookies over plain HTTP.
 */
export async function recordedSegmentCount(page) {
  const { items } = await page.evaluate(async (url) => {
    const response = await fetch(url);
    if (!response.ok) {
      throw new Error(`recordings request failed with HTTP ${response.status}`);
    }
    return response.json();
  }, RECORDINGS_PATH);
  return items.find((item) => item.name === STREAM_PATH)?.segments.length ?? 0;
}

/** Records every request of a context: URL, headers and body, as text, for the privacy check. */
export function recordRequests(context, log) {
  context.on('request', (request) => {
    const body = request.postDataBuffer()?.toString('utf8') ?? '';
    log.push({
      method: request.method(),
      url: request.url(),
      body,
      text: [request.url(), JSON.stringify(request.headers()), body].join('\n'),
    });
  });
}

/** Collects the error responses (status 400 and up) that a page receives: method, path and status. */
export function recordErrorResponses(page) {
  const failures = [];
  page.on('response', (response) => {
    if (response.status() >= HTTP_ERROR_FLOOR) {
      failures.push({ method: response.request().method(), path: new URL(response.url()).pathname, status: response.status() });
    }
  });
  return failures;
}
