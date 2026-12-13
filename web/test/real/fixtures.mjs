// Worker-scoped request log shared by the first-run specs: the first spec records the requests
// of setup and sign-in, the password-privacy spec reads them. The suite runs serially in one worker.
import { test as base, expect } from '@playwright/test';

export { expect };

export const test = base.extend({
  session: [async ({}, use) => {
    await use({ requests: [] });
  }, { scope: 'worker' }],
});
