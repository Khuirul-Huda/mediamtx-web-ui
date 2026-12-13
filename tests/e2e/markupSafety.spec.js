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

// The text of an error comes from whatever answers on the host, so it is as untrusted as a channel name.
const MARKUP_IN_REASON = '<img src=x onerror="window.__injected = true"> <b>bold</b>';
const failingWithMarkup = (mock) => mock.failWith('cam1', { status: 400, body: { status: 'error', error: MARKUP_IN_REASON } });

test('shows a reason the server gives for a failed listing as plain text', async ({ app, mock }) => {
    failingWithMarkup(mock);

    await app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' })] });

    await expect(app.recordings.list).toContainText(MARKUP_IN_REASON);
    await expect(app.recordings.list.locator('img, b')).toHaveCount(0);
    expect(await app.page.evaluate(() => window.__injected)).toBeUndefined();
});

test('shows a reason the server gives for a failed connection test as plain text', async ({ app, mock }) => {
    failingWithMarkup(mock);
    await app.open();
    await app.channels.addButton.click();
    await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });

    await app.channels.modal.testConnectionButton.click();

    await expect(app.channels.modal.connectionStatus).toContainText(MARKUP_IN_REASON);
    await expect(app.channels.modal.connectionStatus.locator('img, b')).toHaveCount(0);
    expect(await app.page.evaluate(() => window.__injected)).toBeUndefined();
});
