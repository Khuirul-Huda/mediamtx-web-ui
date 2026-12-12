import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const MARKUP_IN_NAME = '<img src=x onerror="window.__injected = true">';
const MARKUP_IN_PATH = 'cam"><b>1';

test('shows channel names and paths that look like markup as plain text', async ({ app, mock }) => {
    mock.setRecordings(MARKUP_IN_PATH, []);
    const channel = channelRecord({ id: '1', name: MARKUP_IN_NAME, host: mock.url, path: MARKUP_IN_PATH });

    await app.open({ channels: [channel] });

    await expect(app.channels.list).toContainText(MARKUP_IN_NAME);
    await expect(app.channels.list).toContainText(MARKUP_IN_PATH);
    await expect(app.headerStatus).toContainText(MARKUP_IN_NAME);
    await expect(app.page.locator('#channelsContainer img, #channelsContainer b, #currentConfigDisplay img, #currentConfigDisplay b')).toHaveCount(0);
    expect(await app.page.evaluate(() => window.__injected)).toBeUndefined();
});
