// Spec 3: live video over WHEP, signed in as the admin the first spec created.
import { test, expect } from './fixtures.mjs';
import { watchForProblems } from '../e2e/support.mjs';
import { ADMIN_NAME, ADMIN_PASSWORD, SKIP_REASON } from './constants.mjs';
import {
  expectVideoPlaying, openLiveChannel, signInToWatch, waitForSignInBudget,
} from './helpers.mjs';

const LIVE_MIN_SECONDS = 1;
const SIGN_IN_CALLS = 2;

test.skip(!process.env.MTXUI_MEDIAMTX_BIN, SKIP_REASON);

test('live mode plays cam/test over WHEP with no console errors', async ({ browser }) => {
  const context = await browser.newContext();
  const page = await context.newPage();
  const problems = watchForProblems(page);
  await waitForSignInBudget(SIGN_IN_CALLS);
  await signInToWatch(page, { username: ADMIN_NAME, password: ADMIN_PASSWORD });

  await openLiveChannel(page);
  await expect(page.getByRole('button', { name: 'Live' })).toHaveAttribute('aria-pressed', 'true');
  await expectVideoPlaying(page, { minSeconds: LIVE_MIN_SECONDS });

  await context.close();
  expect(problems).toEqual([]);
});
