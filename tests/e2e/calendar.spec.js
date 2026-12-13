import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const TODAY_CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const TENTH_CLIP = { start: '2026-06-10T21:00:00Z', duration: 45 };
const FOURTEENTH_CLIP = { start: '2026-06-14T12:00:00Z', duration: 30 };

async function openWithClips(app, mock, clips) {
    mock.setRecordings('cam1', clips);
    await app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' })] });
}

test.describe('the calendar', () => {
    test('highlights today and the selected day, which start out the same', async ({ app, mock }) => {
        await openWithClips(app, mock, [TODAY_CLIP]);

        await expect(app.calendar.monthLabel).toHaveText('June 2026');
        await expect(app.calendar.day(15)).toHaveClass(/\btoday\b/);
        await expect(app.calendar.day(15)).toHaveClass(/\bactive\b/);
    });

    test('loads the recordings of a clicked day and shows that day as the range', async ({ app, mock }) => {
        await openWithClips(app, mock, [TODAY_CLIP, TENTH_CLIP]);
        await expect(app.recordings.clips).toHaveCount(1);

        await app.calendar.day(10).click();

        await expect(app.calendar.day(10)).toHaveClass(/\bactive\b/);
        await expect(app.calendar.day(15)).not.toHaveClass(/\bactive\b/);
        await expect(app.calendar.rangeStart).toHaveValue('2026-06-10T00:00');
        await expect(app.calendar.rangeEnd).toHaveValue('2026-06-10T23:59');
        await expect(app.recordings.clips).toHaveCount(1);
        await expect(app.recordings.clips.first()).toHaveAttribute('data-start', TENTH_CLIP.start);
    });

    test('moves between months without changing the selected day', async ({ app, mock }) => {
        await openWithClips(app, mock, [TODAY_CLIP]);

        await app.calendar.previousMonthButton.click();
        await expect(app.calendar.monthLabel).toHaveText('May 2026');

        await app.calendar.nextMonthButton.click();
        await app.calendar.nextMonthButton.click();
        await expect(app.calendar.monthLabel).toHaveText('July 2026');

        await app.calendar.previousMonthButton.click();
        await expect(app.calendar.day(15)).toHaveClass(/\bactive\b/);
    });
});

// Months differ in length, so "today" being the 29th–31st must not change which month a step lands on.
test.describe('stepping between months from the end of a month', () => {
    test('goes January 31 -> February -> March, skipping none', async ({ app }) => {
        await app.open({ now: '2026-01-31T10:30:00Z' });
        await expect(app.calendar.monthLabel).toHaveText('January 2026');

        await app.calendar.nextMonthButton.click();
        await expect(app.calendar.monthLabel).toHaveText('February 2026');

        await app.calendar.nextMonthButton.click();
        await expect(app.calendar.monthLabel).toHaveText('March 2026');
    });

    test('goes March 31 -> February -> January, getting stuck nowhere', async ({ app }) => {
        await app.open({ now: '2026-03-31T10:30:00Z' });
        await expect(app.calendar.monthLabel).toHaveText('March 2026');

        await app.calendar.previousMonthButton.click();
        await expect(app.calendar.monthLabel).toHaveText('February 2026');

        await app.calendar.previousMonthButton.click();
        await expect(app.calendar.monthLabel).toHaveText('January 2026');
    });

    test('crosses into the next year from December 31', async ({ app }) => {
        await app.open({ now: '2026-12-31T10:30:00Z' });

        await app.calendar.nextMonthButton.click();

        await expect(app.calendar.monthLabel).toHaveText('January 2027');
    });

    test('crosses into the previous year from January 31', async ({ app }) => {
        await app.open({ now: '2026-01-31T10:30:00Z' });

        await app.calendar.previousMonthButton.click();

        await expect(app.calendar.monthLabel).toHaveText('December 2025');
    });
});

test.describe('the manual range', () => {
    test('is fetched by Apply Filter', async ({ app, mock }) => {
        await openWithClips(app, mock, [TODAY_CLIP, FOURTEENTH_CLIP, TENTH_CLIP]);
        await expect(app.recordings.clips).toHaveCount(1);

        await app.calendar.rangeStart.fill('2026-06-14T00:00');
        await app.calendar.rangeEnd.fill('2026-06-15T23:59');
        await app.calendar.applyFilterButton.click();

        await expect(app.recordings.clips).toHaveCount(2);
    });

    test('goes back to today with Reset to Today', async ({ app, mock }) => {
        await openWithClips(app, mock, [TODAY_CLIP, TENTH_CLIP]);
        await app.calendar.day(10).click();
        await expect(app.recordings.clips.first()).toHaveAttribute('data-start', TENTH_CLIP.start);

        await app.calendar.resetToTodayButton.click();

        await expect(app.calendar.rangeStart).toHaveValue('2026-06-15T00:00');
        await expect(app.recordings.clips.first()).toHaveAttribute('data-start', TODAY_CLIP.start);
    });
});
