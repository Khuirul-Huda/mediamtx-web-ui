import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const LEFT_ON_THE_CLIPBOARD = 'something the user copied earlier';

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

const clipboardText = (page) => page.evaluate(() => navigator.clipboard.readText());
const putOnClipboard = (page, text) => page.evaluate((value) => navigator.clipboard.writeText(value), text);

test.describe('the Copy URL button', () => {
    test.beforeEach(async ({ context }) => {
        await context.grantPermissions(['clipboard-read', 'clipboard-write']);
    });

    test('copies the address of the clip being played, and says so', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await app.recordings.clips.first().click();
        const address = await app.recordings.streamUrl.innerText();

        await app.recordings.copyUrlButton.click();

        await expect(app.toastTitle).toHaveText('Copied');
        await expect(app.toastMessage).toHaveText('Stream URL copied to clipboard');
        expect(await clipboardText(app.page)).toBe(address);
        expect(address).toContain('/get?');
    });

    test('has the look of a plain notice, not of good news or of a problem', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.toast).toHaveClass(/\bborder-emerald-500\b/);
        await app.recordings.clips.first().click();

        await app.recordings.copyUrlButton.click();

        await expect(app.toastTitle).toHaveText('Copied');
        await expect(app.toast).toHaveClass(/\bborder-brand-500\b/);
        await expect(app.toast).not.toHaveClass(/\bborder-emerald-500\b/);
        await expect(app.toastIcon).toHaveClass(/\bfa-bell\b/);
    });

    test('copies nothing while no clip has been chosen', async ({ app }) => {
        await app.open();
        await putOnClipboard(app.page, LEFT_ON_THE_CLIPBOARD);

        await app.recordings.copyUrlButton.click();

        await expect(app.toast).toHaveClass(/\bopacity-0\b/);
        expect(await clipboardText(app.page)).toBe(LEFT_ON_THE_CLIPBOARD);
    });
});
