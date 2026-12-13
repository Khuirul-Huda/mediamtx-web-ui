// Spec 4: recorded playback. Waits for recorded segments, then plays a span of today from the list.
import { test, expect } from './fixtures.mjs';
import { watchForProblems } from '../e2e/support.mjs';
import {
  ADMIN_NAME, ADMIN_PASSWORD, RECORDING_SEGMENTS_NEEDED, SKIP_REASON, STREAM_PATH,
} from './constants.mjs';
import {
  expectVideoPlaying, recordedSegmentCount, signInToWatch, timelineBars, uiUrl, waitForSignInBudget,
} from './helpers.mjs';

const RECORDING_TIMEOUT_MS = 90_000;
const RECORDING_POLL_MS = 1_000;
const PLAYBACK_MIN_SECONDS = 1;
const PLAY_BUTTON_NAME = /^Play /;
const SIGN_IN_CALLS = 2;

test.skip(!process.env.MTXUI_MEDIAMTX_BIN, SKIP_REASON);

// MediaMTX 1.22.1 writes zero colour fields into the VP9 configuration of the MP4 it serves for
// playback. Chromium then decodes no frames (videoWidth stays 0), so this spec fails until that is
// fixed upstream or the recording codec changes; the assertion is not relaxed to hide it.
// The timeline draws a short span at a minimum width, so a click on the bar's centre can land past
// a span of a few seconds and report "No recording". The span list's Play starts playback from the
// span start, the same path a timeline click takes, so the spec plays from there.
test('recordings show a span for today and playing it starts the video', async ({ browser }) => {
  const context = await browser.newContext();
  const page = await context.newPage();
  const problems = watchForProblems(page);
  await waitForSignInBudget(SIGN_IN_CALLS);
  await signInToWatch(page, { username: ADMIN_NAME, password: ADMIN_PASSWORD });

  await page.goto(`${uiUrl()}/#/watch`);
  await expect.poll(() => recordedSegmentCount(page), {
    timeout: RECORDING_TIMEOUT_MS,
    intervals: [RECORDING_POLL_MS],
  }).toBeGreaterThanOrEqual(RECORDING_SEGMENTS_NEEDED);

  await page.goto(`${uiUrl()}/#/watch?path=${encodeURIComponent(STREAM_PATH)}&mode=recordings`);
  await expect(timelineBars(page).first()).toBeVisible();
  await page.getByRole('button', { name: PLAY_BUTTON_NAME }).first().click();
  await expectVideoPlaying(page, { minSeconds: PLAYBACK_MIN_SECONDS });

  await context.close();
  expect(problems).toEqual([]);
});
