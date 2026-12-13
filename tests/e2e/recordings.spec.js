import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const MORNING = { start: '2026-06-15T08:15:30.250000Z', duration: 90 };
const AFTERNOON = { start: '2026-06-15T14:05:00.000001Z', duration: 120.5 };

const frontDoor = (mock, overrides) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1', ...overrides });

test.describe('the recordings list', () => {
    test('shows the day\'s clips newest first, with their times, durations and a count', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING, AFTERNOON]);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.recordings.clips).toHaveCount(2);
        await expect(app.recordings.clips.nth(0)).toContainText('02:05:00 PM');
        await expect(app.recordings.clips.nth(0)).toContainText('120.5s');
        await expect(app.recordings.clips.nth(1)).toContainText('08:15:30 AM');
        await expect(app.recordings.clips.nth(1)).toContainText('90.0s');
        await expect(app.recordings.clipCount).toHaveText('2 Clips');
    });

    test('counts a single clip in the singular', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING]);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.recordings.clipCount).toHaveText('1 Clip');
    });

    test('says nothing was recorded when the day has no clips', async ({ app, mock }) => {
        mock.setRecordings('cam1', []);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.recordings.list).toContainText('Recording not found on selected date');
        await expect(app.recordings.list).toContainText('6/15/2026');
        await expect(app.recordings.clipCount).toHaveText('0 Clips');
    });

    test('announces how many clips were found', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING, AFTERNOON]);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.toastTitle).toHaveText('Sync Complete');
        await expect(app.toastMessage).toHaveText('Found 2 recordings');
    });

    test('announces a single clip in the singular', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING]);

        await app.open({ channels: [frontDoor(mock)] });

        await expect(app.toastMessage).toHaveText('Found 1 recording');
    });

    test('announces nothing for a day without clips, which the list already says', async ({ app, mock }) => {
        mock.setRecordings('cam1', []);

        await app.open({ channels: [frontDoor(mock)] });

        // The list is drawn just before the announcement would be made
        await expect(app.recordings.list).toContainText('Recording not found on selected date');
        await expect(app.toastTitle).not.toHaveText('Sync Complete');
    });

    test('is refreshed with the refresh button', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);

        mock.setRecordings('cam1', [MORNING, AFTERNOON]);
        await app.recordings.refreshButton.click();

        await expect(app.recordings.clips).toHaveCount(2);
    });
});

test.describe('playing a clip', () => {
    test('asks the server for the clip by its exact start time and duration', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING, AFTERNOON]);
        await app.open({ channels: [frontDoor(mock)] });

        await app.recordings.clipStartingAt(AFTERNOON.start).click();

        await expect(app.recordings.streamUrl).toContainText('/get?path=cam1&start=2026-06-15T14%3A05%3A00.000001Z&duration=120.5');
        await expect(app.recordings.duration).toHaveText('120.5s');
        await expect(app.recordings.title).toContainText('Recording:');
        // MediaMTX answers 404 for a start even 136 microseconds early, so the microseconds must survive.
        await expect.poll(() => mock.requests.find((request) => request.kind === 'stream')?.start).toBe(AFTERNOON.start);
    });

    test('asks for MP4 when the channel has Force MP4 switched on', async ({ app, mock }) => {
        mock.setRecordings('cam1', [MORNING]);
        await app.open({ channels: [frontDoor(mock, { useMp4: true })] });

        await app.recordings.clipStartingAt(MORNING.start).click();

        await expect(app.recordings.streamUrl).toContainText('&format=mp4');
        await expect.poll(() => mock.requests.find((request) => request.kind === 'stream')?.format).toBe('mp4');
    });
});
