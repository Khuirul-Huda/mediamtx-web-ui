import { test, expect } from './fixtures.js';

test('shows the empty states on a first visit, when no channel exists', async ({ app }) => {
    await app.open();

    await expect(app.channels.list).toContainText('No channels yet');
    await expect(app.headerStatus).toHaveText('No channel selected');
    await expect(app.recordings.list).toContainText('List empty');
});
