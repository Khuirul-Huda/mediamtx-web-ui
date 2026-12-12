import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const TODAY_CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };

async function openWithTodayClip(app, mock) {
    mock.setRecordings('cam1', [TODAY_CLIP]);
    await app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' })] });
    await expect(app.recordings.clips).toHaveCount(1);
}

test.describe('a range with a date missing', () => {
    test('asks for the start date, and does not bother the server', async ({ app, mock }) => {
        await openWithTodayClip(app, mock);
        const queriesSoFar = mock.listQueries().length;

        await app.calendar.rangeStart.fill('');
        await app.calendar.applyFilterButton.click();

        await expect(app.recordings.list).toContainText('Pick a start date and time.');
        await expect(app.recordings.list).not.toContainText('Cannot reach');
        await expect(app.recordings.list).not.toContainText('Something went wrong');
        await expect(app.recordings.clips).toHaveCount(0);
        await expect(app.recordings.clipCount).toHaveText('0 Clips');
        expect(mock.listQueries()).toHaveLength(queriesSoFar);
    });

    test('asks for the end date, and does not bother the server', async ({ app, mock }) => {
        await openWithTodayClip(app, mock);
        const queriesSoFar = mock.listQueries().length;

        await app.calendar.rangeEnd.fill('');
        await app.calendar.applyFilterButton.click();

        await expect(app.recordings.list).toContainText('Pick an end date and time.');
        expect(mock.listQueries()).toHaveLength(queriesSoFar);
    });

    test('is also caught by the refresh button, which reads the same two fields', async ({ app, mock }) => {
        await openWithTodayClip(app, mock);

        await app.calendar.rangeStart.fill('');
        await app.recordings.refreshButton.click();

        await expect(app.recordings.list).toContainText('Pick a start date and time.');
    });

    test('does not list the clips of the last range again when privacy mode is switched', async ({ app, mock }) => {
        await openWithTodayClip(app, mock);
        await app.calendar.rangeStart.fill('');
        await app.calendar.applyFilterButton.click();
        await expect(app.recordings.list).toContainText('Pick a start date and time.');

        await app.privacyToggle.click();

        await expect(app.recordings.list).toContainText('Pick a start date and time.');
        await expect(app.recordings.clips).toHaveCount(0);
    });

    test('lists the clips again once the date is filled in', async ({ app, mock }) => {
        await openWithTodayClip(app, mock);
        await app.calendar.rangeStart.fill('');
        await app.calendar.applyFilterButton.click();
        await expect(app.recordings.list).toContainText('Pick a start date and time.');

        await app.calendar.rangeStart.fill('2026-06-15T00:00');
        await app.calendar.applyFilterButton.click();

        await expect(app.recordings.clips).toHaveCount(1);
    });
});
