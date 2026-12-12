// Fixtures shared by the specs: a static server for the app and a mock MediaMTX per worker, and an
// `app` page object that fails the test if the page throws or tries to reach the internet.
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { test as base, expect } from '@playwright/test';
import { createStaticServer } from '../../dev/staticServer.js';
import { createMockMediamtx } from '../../dev/mockMediamtx.js';
import { AppPage } from './support/appPage.js';
import { stubExternalAssets } from './support/externalAssets.js';

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');

export const test = base.extend({
    // One of each per worker, on free ports; tests inside a worker run one after another.
    appUrl: [
        // eslint-disable-next-line no-empty-pattern -- Playwright requires destructuring for fixture arguments
        async ({}, use) => {
            const server = createStaticServer({ root: REPO_ROOT });
            const { url } = await server.start();
            await use(url);
            await server.close();
        },
        { scope: 'worker' },
    ],
    mockServer: [
        // eslint-disable-next-line no-empty-pattern -- Playwright requires destructuring for fixture arguments
        async ({}, use) => {
            const mock = createMockMediamtx();
            await mock.start();
            await use(mock);
            await mock.close();
        },
        { scope: 'worker' },
    ],

    baseURL: ({ appUrl }, use) => use(appUrl),

    /** The mock MediaMTX, emptied before each test: a spec sets up exactly the recordings it needs. */
    mock: async ({ mockServer }, use) => {
        mockServer.reset();
        await use(mockServer);
    },

    app: async ({ page, context, mock }, use) => {
        const refusedRequests = await stubExternalAssets(context);
        const pageErrors = [];
        page.on('pageerror', (error) => pageErrors.push(error.message));

        await use(new AppPage(page));

        expect(pageErrors, 'uncaught exceptions in the page').toEqual([]);
        expect(refusedRequests, 'requests that would have left the machine').toEqual([]);
    },
});

export { expect };
