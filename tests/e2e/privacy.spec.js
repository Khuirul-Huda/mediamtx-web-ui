import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };

// A whole class name: `\b` would also match inside `fa-eye-slash` and `hover:text-brand-400`
const hasClass = (name) => new RegExp(`(^|\\s)${name}(\\s|$)`);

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

    test('blurs the path and host in the header too', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);
        await expect(app.headerStatus).toHaveText('Front door (cam1 @ 127.0.0.1)');
        await expect(app.headerStatus.locator('.privacy-blur')).toHaveCount(0);

        await app.privacyToggle.click();

        await expect(app.headerStatus).toHaveText('Front door (cam1 @ 127.0.0.1)');
        await expect(app.headerStatus.locator('.privacy-blur')).toHaveCount(2);
        await expect(app.headerStatus.locator('.privacy-blur').nth(0)).toHaveText('cam1');
        await expect(app.headerStatus.locator('.privacy-blur').nth(1)).toHaveText('127.0.0.1');
    });

    test('also blurs the address of the clip being played', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);
        await app.privacyToggle.click();

        await app.recordings.clips.first().click();

        await expect(app.recordings.streamUrl).toHaveClass(/privacy-blur/);
    });

    test('shows its state on the toggle: a crossed-out eye and a highlight while on', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);
        const eye = app.privacyToggle.locator('i');
        await expect(eye).toHaveClass(hasClass('fa-eye'));
        await expect(app.privacyToggle).not.toHaveClass(hasClass('text-brand-400'));

        await app.privacyToggle.click();

        await expect(eye).toHaveClass(hasClass('fa-eye-slash'));
        await expect(app.privacyToggle).toHaveClass(hasClass('text-brand-400'));

        await app.reload();

        await expect(eye).toHaveClass(hasClass('fa-eye-slash'));
        await expect(app.privacyToggle).toHaveClass(hasClass('text-brand-400'));

        await app.privacyToggle.click();

        await expect(eye).toHaveClass(hasClass('fa-eye'));
        await expect(app.privacyToggle).not.toHaveClass(hasClass('text-brand-400'));
    });

    test('can be switched off again', async ({ app, mock }) => {
        await openWithOneChannel(app, mock);

        await app.privacyToggle.click();
        await app.privacyToggle.click();

        await expect(app.privacyToggle).toHaveAttribute('title', 'Privacy Mode: OFF');
        await expect(app.channels.row('Front door').locator('.privacy-blur')).toHaveCount(0);
    });
});
