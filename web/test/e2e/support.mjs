// Shared helpers for the browser tests: reset the fake server, and collect console
// errors, CSP violations and uncaught exceptions so every test can fail on them.
import { expect } from '@playwright/test';

const PROBLEM_TYPES = new Set(['error', 'warning']);

export async function resetFake(request, { auth = 'signed-in', overrides = {} } = {}) {
  const response = await request.post('/__test', { data: { auth, overrides } });
  expect(response.ok()).toBe(true);
}

export function watchForProblems(page) {
  const problems = [];
  page.on('console', (message) => {
    if (PROBLEM_TYPES.has(message.type())) {
      problems.push(`${message.type()}: ${message.text()}`);
    }
  });
  page.on('pageerror', (error) => problems.push(`pageerror: ${error.message}`));
  return problems;
}
