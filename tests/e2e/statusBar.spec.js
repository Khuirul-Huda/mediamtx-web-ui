import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const ONE_SECOND_MS = 1000;

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

test.describe('the clock', () => {
    test('shows the time of day and moves on every second', async ({ app }) => {
        await app.open({ pausedClock: true });
        await expect(app.clock).toHaveText('00:00:00');

        await app.advanceClock(ONE_SECOND_MS);
        await expect(app.clock).toHaveText('10:30:02 AM');

        await app.advanceClock(ONE_SECOND_MS);
        await expect(app.clock).toHaveText('10:30:03 AM');
    });
});

test.describe('the time of the last update', () => {
    test('is not known before any recordings were listed', async ({ app }) => {
        await app.open();

        await expect(app.recordings.lastUpdated).toHaveText('Updated: --:--');
    });

    test('is the time the recordings were listed', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.recordings.lastUpdated).toHaveText('Updated: 10:30:00 AM');
    });

    test('is also the time of a listing that failed', async ({ app, mock }) => {
        mock.failWith('cam1', { status: 500 });

        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.list).toContainText('The server failed (500)');

        await expect(app.recordings.lastUpdated).toHaveText('Updated: 10:30:00 AM');
    });
});
