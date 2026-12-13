import { readFile } from 'node:fs/promises';
import { test, expect } from './fixtures.js';
import { hasClass } from './support/classNames.js';

const LAST_NIGHT = { start: '2026-06-14T22:10:00Z', duration: 45 };
const CLIP_BYTES = 'mock-mp4-stream-end';

// The whole use of the app in one go, from the first visit to a saved file, by clicking and typing
// only. The other specs take it apart; this one shows the pieces fit together.
test('from the first visit to a downloaded clip of yesterday', async ({ app, mock, context }) => {
    await context.grantPermissions(['clipboard-read', 'clipboard-write']);
    mock.setRecordings('cam1', [LAST_NIGHT]);
    await app.open();
    await expect(app.headerStatus).toHaveText('No channel selected');

    await app.channels.addButton.click();
    await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });
    await app.channels.modal.testConnectionButton.click();
    await expect(app.channels.modal.connectionStatus).toContainText('Connection successful');
    await app.channels.modal.saveButton.click();

    await expect(app.channels.row('Front door')).toBeVisible();
    await expect(app.headerStatus).toContainText('Front door');
    await expect(app.recordings.list).toContainText('Recording not found on selected date');

    await app.calendar.day(14).click();
    await expect(app.recordings.clipCount).toHaveText('1 Clip');
    await app.recordings.clipStartingAt(LAST_NIGHT.start).click();
    await expect(app.recordings.title).toHaveText('Recording: 6/14/2026, 10:10:00 PM');

    await app.recordings.copyUrlButton.click();
    await expect(app.toastTitle).toHaveText('Copied');
    const copied = await app.page.evaluate(() => navigator.clipboard.readText());
    expect(copied).toBe(`${mock.url}/get?path=cam1&start=2026-06-14T22%3A10%3A00Z&duration=45`);

    await app.privacyToggle.click();
    await expect(app.recordings.streamUrl).toHaveClass(hasClass('privacy-blur'));

    const [download] = await Promise.all([app.page.waitForEvent('download'), app.recordings.downloadButton.click()]);
    expect(await readFile(await download.path(), 'utf8')).toBe(CLIP_BYTES);

    await app.reload();
    await expect(app.channels.row('Front door')).toBeVisible();
    await expect(app.headerStatus).toContainText('Front door');
});
