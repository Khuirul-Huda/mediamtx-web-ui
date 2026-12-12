import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const OTHER_CLIP = { start: '2026-06-15T09:15:30Z', duration: 60 };

const TOAST_VISIBLE_MS = 3000;
// A toast is out of sight when it is slid down and transparent; these classes are all there is to look at
const SHOWN = /\bopacity-100\b/;
const HIDDEN = /\bopacity-0\b/;

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

test.describe('a toast', () => {
    test('is out of sight until something is announced', async ({ app }) => {
        await app.open();

        await expect(app.toast).toHaveClass(HIDDEN);
    });

    test('goes away by itself after three seconds, not before', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)], pausedClock: true });
        await expect(app.toast).toHaveClass(SHOWN);

        await app.advanceClock(TOAST_VISIBLE_MS - 1);
        await expect(app.toast).toHaveClass(SHOWN);

        await app.advanceClock(1);
        await expect(app.toast).toHaveClass(HIDDEN);
    });

    test('is replaced by a newer one, which gets its own three seconds', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)], pausedClock: true });
        await expect(app.toastMessage).toHaveText('Found 1 recording');
        await app.advanceClock(TOAST_VISIBLE_MS - 1000);

        mock.setRecordings('cam1', [CLIP, OTHER_CLIP]);
        await app.recordings.refreshButton.click();
        await expect(app.toastMessage).toHaveText('Found 2 recordings');

        // The first toast's own three seconds are over, which must not hide the second
        await app.advanceClock(TOAST_VISIBLE_MS - 1);
        await expect(app.toast).toHaveClass(SHOWN);

        await app.advanceClock(1);
        await expect(app.toast).toHaveClass(HIDDEN);
    });

    test('has the look of good news after a success', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.toast).toHaveClass(/\bborder-emerald-500\b/);
        await expect(app.toastIcon).toHaveClass(/\bfa-check\b/);
    });

    test('has the look of a problem after an error, and none of the good news left over', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.toast).toHaveClass(/\bborder-emerald-500\b/);

        mock.failWith('cam1', { status: 500 });
        await app.recordings.refreshButton.click();

        await expect(app.toastTitle).toHaveText('Could not load recordings');
        await expect(app.toast).toHaveClass(/\bborder-red-500\b/);
        await expect(app.toast).not.toHaveClass(/\bborder-emerald-500\b/);
        await expect(app.toastIcon).toHaveClass(/\bfa-triangle-exclamation\b/);
        await expect(app.toastIcon).not.toHaveClass(/\bfa-check\b/);
    });
});
