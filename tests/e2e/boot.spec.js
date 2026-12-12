import { test, expect } from './fixtures.js';

test('shows the empty states on a first visit, when no channel exists', async ({ app }) => {
    await app.open();

    await expect(app.channelList).toContainText('No channels yet');
    await expect(app.headerStatus).toHaveText('No channel selected');
    await expect(app.playlist).toContainText('List empty');
});
