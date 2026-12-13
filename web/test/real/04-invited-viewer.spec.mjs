// Spec 5: an admin invites a viewer, the viewer enrols in a new browser context, then sees only
// the viewer pages and can play live.
import { test, expect } from './fixtures.mjs';
import { watchForProblems } from '../e2e/support.mjs';
import {
  ADMIN_NAME, ADMIN_PASSWORD, RATE_BURST, SKIP_REASON, VIEWER_NAME, VIEWER_PASSWORD,
} from './constants.mjs';
import {
  expectVideoPlaying, openLiveChannel, signInToWatch, uiUrl, waitForSignInBudget,
} from './helpers.mjs';

const ADMIN_SIGN_IN_CALLS = 2;
// The viewer's enrolment and sign-in make five rate-limited calls in a row: enrol GET, enrol
// start and finish, then sign-in start and finish. The budget must be full before they start.
const VIEWER_RATE_CALLS = RATE_BURST;
const ADMIN_ONLY_NAV = ['Users', 'Server', 'Audit log', 'Storage', 'Clients'];
const LIVE_MIN_SECONDS = 1;

test.skip(!process.env.MTXUI_MEDIAMTX_BIN, SKIP_REASON);

async function inviteViewer(browser) {
  const adminContext = await browser.newContext();
  const admin = await adminContext.newPage();
  await waitForSignInBudget(ADMIN_SIGN_IN_CALLS);
  await signInToWatch(admin, { username: ADMIN_NAME, password: ADMIN_PASSWORD });
  await admin.goto(`${uiUrl()}/#/users`);
  await admin.getByLabel('Name').fill(VIEWER_NAME);
  await admin.getByLabel('Role', { exact: true }).selectOption('viewer');
  await admin.getByRole('button', { name: 'Create user' }).click();
  const enrollLink = await admin.getByLabel('Enroll link').inputValue();
  await adminContext.close();
  return new URL(enrollLink, uiUrl()).toString();
}

async function enrolViewer(page, enrollLink) {
  await page.goto(enrollLink);
  await page.getByLabel('Password', { exact: true }).fill(VIEWER_PASSWORD);
  await page.getByLabel('Confirm password').fill(VIEWER_PASSWORD);
  await page.getByRole('button', { name: 'Set password' }).click();
  await expect(page.getByText('Password set. Sign in to continue.')).toBeVisible();
}

async function expectNoAdminPages(page) {
  const sections = page.getByRole('navigation', { name: 'Sections' });
  for (const label of ADMIN_ONLY_NAV) {
    await expect(sections.getByRole('link', { name: label, exact: true })).toHaveCount(0);
  }
  await page.goto(`${uiUrl()}/#/users`);
  await expect(page).toHaveURL(/#\/watch/);
  await expect(page.getByRole('list', { name: 'Users' })).toHaveCount(0);
}

test('an invited viewer sets a password, sees Watch, plays live and has no admin pages', async ({ browser }) => {
  const enrollLink = await inviteViewer(browser);

  const context = await browser.newContext();
  const page = await context.newPage();
  const problems = watchForProblems(page);
  await waitForSignInBudget(VIEWER_RATE_CALLS);
  await enrolViewer(page, enrollLink);
  await waitForSignInBudget(ADMIN_SIGN_IN_CALLS);
  await signInToWatch(page, { username: VIEWER_NAME, password: VIEWER_PASSWORD });

  await expectNoAdminPages(page);
  await openLiveChannel(page);
  await expectVideoPlaying(page, { minSeconds: LIVE_MIN_SECONDS });

  await context.close();
  expect(problems).toEqual([]);
});
