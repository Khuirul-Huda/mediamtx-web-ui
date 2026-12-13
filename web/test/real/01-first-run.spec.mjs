// Spec 1: first-run setup and sign-in through OPAQUE. Spec 2: the password never leaves the browser.
import { test, expect } from './fixtures.mjs';
import { watchForProblems } from '../e2e/support.mjs';
import { ADMIN_NAME, ADMIN_PASSWORD, SKIP_REASON, WRONG_PASSWORD } from './constants.mjs';
import {
  expectLiveConnected, expectWatchPage, recordErrorResponses, recordRequests, setupLink, signIn, signOut,
  waitForSignInBudget,
} from './helpers.mjs';
import { passwordLeaks } from './passwordLeaks.mjs';

// The two sign-in calls that follow the wrong password need the budget to refill first.
const SIGN_IN_CALLS_AFTER_WRONG_PASSWORD = 2;

test.skip(!process.env.MTXUI_MEDIAMTX_BIN, SKIP_REASON);
test.describe.configure({ mode: 'serial' });

test('first run creates the admin, signs in, rejects a wrong password and admits the right one', async ({ browser, session }) => {
  const context = await browser.newContext();
  recordRequests(context, session.requests);
  const page = await context.newPage();
  const problems = watchForProblems(page);
  const errorResponses = recordErrorResponses(page);

  await page.goto(setupLink());
  await page.getByLabel('Username').fill(ADMIN_NAME);
  await page.getByLabel('Password', { exact: true }).fill(ADMIN_PASSWORD);
  await page.getByLabel('Confirm password').fill(ADMIN_PASSWORD);
  await page.getByRole('button', { name: 'Create admin account' }).click();
  await expect(page.getByText('Admin account created. Sign in to continue.')).toBeVisible();

  await signIn(page, { username: ADMIN_NAME, password: ADMIN_PASSWORD });
  await expectWatchPage(page);
  // Sign out only once the live player has connected. whep.js does not cancel a connection that is
  // still gathering ICE candidates when the page stops it, so an earlier sign-out sends that request
  // after the session has ended.
  await expectLiveConnected(page);
  await signOut(page);

  await signIn(page, { username: ADMIN_NAME, password: WRONG_PASSWORD });
  await expect(page.getByText('Wrong username or password')).toBeVisible();

  // Setup and the first sign-in used the burst; the wrong password used the last of it.
  await waitForSignInBudget(SIGN_IN_CALLS_AFTER_WRONG_PASSWORD);
  await signIn(page, { username: ADMIN_NAME, password: ADMIN_PASSWORD });
  await expectWatchPage(page);

  await context.close();
  expect(errorResponses).toEqual([]);
  expect(problems).toEqual([]);
});

test('the password never leaves the browser during setup and sign-in', async ({ session }) => {
  const paths = session.requests.map((request) => new URL(request.url).pathname);
  expect(paths).toEqual(expect.arrayContaining([
    '/api/v1/auth/setup/start', '/api/v1/auth/setup/finish',
    '/api/v1/auth/login/start', '/api/v1/auth/login/finish',
  ]));
  const loginStart = session.requests.find((request) => request.url.endsWith('/api/v1/auth/login/start'));
  expect(loginStart.body).toContain('"ke1"');

  expect(passwordLeaks(session.requests, ADMIN_PASSWORD)).toEqual([]);
  expect(passwordLeaks(session.requests, WRONG_PASSWORD)).toEqual([]);
});
