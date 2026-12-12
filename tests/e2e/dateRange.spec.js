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

// The fields have a precision of one minute, so the minute that is shown has to be included whole.
test.describe('the last minute of a range', () => {
    const LATE_CLIP = { start: '2026-06-15T23:59:30Z', duration: 20 };
    const open = (app, mock, clips) => {
        mock.setRecordings('cam1', clips);
        return app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' })] });
    };

    test('is part of today, which ends at 23:59', async ({ app, mock }) => {
        await open(app, mock, [LATE_CLIP]);

        await expect(app.recordings.clipStartingAt(LATE_CLIP.start)).toBeVisible();
        expect(mock.listQueries()[0].end).toBe('2026-06-15T23:59:59.999Z');
    });

    test('is part of a day chosen in the calendar', async ({ app, mock }) => {
        const lateOnTheTenth = { start: '2026-06-10T23:59:45Z', duration: 10 };
        await open(app, mock, [TODAY_CLIP, lateOnTheTenth]);

        await app.calendar.day(10).click();

        await expect(app.recordings.clipStartingAt(lateOnTheTenth.start)).toBeVisible();
    });

    test('is included for a range that ends at any minute, and nothing after it', async ({ app, mock }) => {
        const insideLastMinute = { start: '2026-06-15T09:30:20Z', duration: 5 };
        const afterIt = { start: '2026-06-15T09:31:00Z', duration: 5 };
        await open(app, mock, [insideLastMinute, afterIt]);

        await app.calendar.rangeStart.fill('2026-06-15T09:00');
        await app.calendar.rangeEnd.fill('2026-06-15T09:30');
        await app.calendar.applyFilterButton.click();

        await expect(app.recordings.clips).toHaveCount(1);
        await expect(app.recordings.clipStartingAt(insideLastMinute.start)).toBeVisible();
    });

    test('also reaches the connection test, which asks for the whole of today', async ({ app, mock }) => {
        mock.setRecordings('cam1', [LATE_CLIP]);
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });

        await app.channels.modal.testConnectionButton.click();

        await expect(app.channels.modal.connectionStatus).toHaveText(/Found 1 recording\s*$/);
    });
});
