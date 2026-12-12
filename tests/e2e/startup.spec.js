import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { logRecordingsQueries } from './support/queryLog.js';

const TODAY_CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const TENTH_CLIP = { start: '2026-06-10T21:00:00Z', duration: 45 };

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

test.describe('asking the server for the recordings', () => {
    test('happens once when the page opens on a saved channel', async ({ app, mock }) => {
        mock.setRecordings('cam1', [TODAY_CLIP]);
        const queries = logRecordingsQueries(app.page);

        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);

        expect(queries).toHaveLength(1);
        expect(queries[0]).toMatchObject({ path: 'cam1', start: '2026-06-15T00:00:00.000Z', end: '2026-06-15T23:59:59.999Z' });
    });

    test('does not happen when the page opens with no channel', async ({ app }) => {
        const queries = logRecordingsQueries(app.page);

        await app.open();

        expect(queries).toHaveLength(0);
    });

    test('does not happen for a day chosen while there is no channel, which leaves the empty list as it was', async ({ app }) => {
        const queries = logRecordingsQueries(app.page);
        await app.open();

        await app.calendar.day(10).click();

        await expect(app.calendar.rangeStart).toHaveValue('2026-06-10T00:00');
        await expect(app.recordings.list).toContainText('List empty');
        expect(queries).toHaveLength(0);
    });

    test('happens once when a day is clicked in the calendar', async ({ app, mock }) => {
        mock.setRecordings('cam1', [TODAY_CLIP, TENTH_CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);
        const queries = logRecordingsQueries(app.page);

        await app.calendar.day(10).click();
        await expect(app.recordings.clipStartingAt(TENTH_CLIP.start)).toBeVisible();

        expect(queries).toHaveLength(1);
    });

    test('happens once when Reset to Today is pressed', async ({ app, mock }) => {
        mock.setRecordings('cam1', [TODAY_CLIP, TENTH_CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await app.calendar.day(10).click();
        await expect(app.recordings.clipStartingAt(TENTH_CLIP.start)).toBeVisible();
        const queries = logRecordingsQueries(app.page);

        await app.calendar.resetToTodayButton.click();
        await expect(app.recordings.clipStartingAt(TODAY_CLIP.start)).toBeVisible();

        expect(queries).toHaveLength(1);
    });

    test('happens once when the first channel is added', async ({ app, mock }) => {
        mock.setRecordings('cam1', [TODAY_CLIP]);
        await app.open();
        const queries = logRecordingsQueries(app.page);

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1' });
        await expect(app.recordings.clips).toHaveCount(1);

        expect(queries).toHaveLength(1);
    });
});
