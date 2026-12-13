import { readFile } from 'node:fs/promises';
import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { hasClass } from './support/classNames.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
// What the mock server sends for every clip, and the instant every spec runs at (see appPage.js)
const CLIP_BYTES = 'mock-mp4-stream-end';
const FILE_NAME_AT_DEFAULT_NOW = 'recording-2026-06-15T10-30-00-000Z.mp4';
const SLOW_SERVER_MS = 1500;
// Long enough for a download that nobody should have started to show up: a local fetch takes milliseconds
const QUIET_WINDOW_MS = 500;
const IS_CLIP_REQUEST = (entry) => entry.endpoint === '/get';

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

async function playTheClip(app, mock) {
    mock.setRecordings('cam1', [CLIP]);
    await app.open({ channels: [frontDoor(mock)] });
    await app.recordings.clipStartingAt(CLIP.start).click();
}

test.describe('the Download button', () => {
    test('saves the clip being played as an MP4 named after the moment of saving', async ({ app, mock }) => {
        await playTheClip(app, mock);

        const [download] = await Promise.all([app.page.waitForEvent('download'), app.recordings.downloadButton.click()]);

        expect(download.suggestedFilename()).toBe(FILE_NAME_AT_DEFAULT_NOW);
        expect(await readFile(await download.path(), 'utf8')).toBe(CLIP_BYTES);
        await expect(app.toastTitle).toHaveText('Success');
        await expect(app.toastMessage).toHaveText('Download complete');
        await expect(app.toast).toHaveClass(/\bborder-emerald-500\b/);
    });

    test('is busy, and says it is connecting, until the server starts to answer', async ({ app, mock }) => {
        await playTheClip(app, mock);
        mock.delay((entry) => (IS_CLIP_REQUEST(entry) ? SLOW_SERVER_MS : 0));

        const saved = app.page.waitForEvent('download');
        await app.recordings.downloadButton.click();

        await expect(app.recordings.downloadLabel).toHaveText('Connecting...');
        await expect(app.recordings.downloadButton).toBeDisabled();
        await saved;
        await expect(app.recordings.downloadLabel).toHaveText('Download');
        await expect(app.recordings.downloadButton).toBeEnabled();
    });

    test('opens the clip in a new tab, and says why, when it cannot be fetched', async ({ app, mock }) => {
        await playTheClip(app, mock);
        // The list was fine, but the recording is gone from the server by the time it is downloaded
        mock.failWith('cam1', { status: 404, body: { status: 'error', error: 'no recording segments found' } });

        const [tab] = await Promise.all([app.page.waitForEvent('popup'), app.recordings.downloadButton.click()]);

        await expect(tab).toHaveURL(/\/get\?path=cam1&start=2026-06-15T08%3A15%3A30Z&duration=60$/);
        await expect(app.toastTitle).toHaveText('Error');
        await expect(app.toastMessage).toHaveText('Failed to download directly. Opening in new tab.');
        await expect(app.toast).toHaveClass(/\bborder-red-500\b/);
        await expect(app.recordings.downloadLabel).toHaveText('Download');
        await expect(app.recordings.downloadButton).toBeEnabled();
    });

    test('does nothing while no clip has been chosen', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });

        // The button is dimmed and inert for the user; the click is sent by hand to reach the handler anyway
        const saved = app.page.waitForEvent('download', { timeout: QUIET_WINDOW_MS });
        await app.recordings.downloadButton.dispatchEvent('click');

        await expect(saved).rejects.toThrow(/Timeout/);
        await expect(app.toast).toHaveClass(hasClass('opacity-0'));
        await expect(app.recordings.downloadLabel).toHaveText('Download');
        expect(mock.requests.filter(IS_CLIP_REQUEST)).toEqual([]);
    });
});
