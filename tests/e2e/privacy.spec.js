import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };

async function openWithOneChannel(app, mock) {
    mock.setRecordings('cam1', [CLIP]);
    await app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' })] });
}

test.describe('privacy mode', () => {
    test('blurs the path and host of every channel, and stays on after a reload', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);
        await expect(app.channels.row('Front door').locator('.privacy-blur')).toHaveCount(0);

        await app.privacyToggle.click();

        await expect(app.privacyToggle).toHaveAttribute('title', 'Privacy Mode: ON');
        await expect(app.channels.row('Front door').locator('.privacy-blur')).toHaveCount(2);

        await app.reload();

        await expect(app.privacyToggle).toHaveAttribute('title', 'Privacy Mode: ON');
        await expect(app.channels.row('Front door').locator('.privacy-blur')).toHaveCount(2);
    });

    test('also blurs the address of the clip being played', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);
        await app.privacyToggle.click();

        await app.recordings.clips.first().click();

        await expect(app.recordings.streamUrl).toHaveClass(/privacy-blur/);
    });

    test('can be switched off again', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);

        await app.privacyToggle.click();
        await app.privacyToggle.click();

        await expect(app.privacyToggle).toHaveAttribute('title', 'Privacy Mode: OFF');
        await expect(app.channels.row('Front door').locator('.privacy-blur')).toHaveCount(0);
    });
});
