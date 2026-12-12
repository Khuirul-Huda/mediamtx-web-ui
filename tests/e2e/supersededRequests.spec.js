import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { holdNextQuery, waitForPageToReact } from './support/heldQuery.js';

const FRONT_DOOR_CLIP = { start: '2026-06-15T08:15:30Z', duration: 90 };
const GARAGE_CLIPS = [
    { start: '2026-06-15T09:00:00Z', duration: 30 },
    { start: '2026-06-15T09:30:00Z', duration: 45 },
];
const TENTH_CLIP = { start: '2026-06-10T21:00:00Z', duration: 45 };
const ABANDON_TIMEOUT_MS = 5_000;

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });
const garage = (mock) => channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' });

// A recordings query, as opposed to a latency probe, which asks for an empty range
function isRecordingsQuery(requestUrl, path) {
    const { searchParams } = new URL(requestUrl);
    return searchParams.get('path') === path && searchParams.get('start') !== searchParams.get('end');
}

/**
 * Opens the app on the channels, waits until the first channel's clips are listed, then refreshes
 * with an answer that is held back. The refresh is the "old" request of each spec: the slow one that
 * the user then makes obsolete.
 */
async function openAndStartSlowRefresh(app, { channels, clipsListed }) {
    await app.open({ channels });
    await expect(app.recordings.clips).toHaveCount(clipsListed);
    const slowRefresh = await holdNextQuery(app.page, 'cam1');
    await app.recordings.refreshButton.click();
    await slowRefresh.held;
    return slowRefresh;
}

// A slow answer must not win just because it arrives last: what the list shows is what was asked for last.
test.describe('an answer that arrives after a newer request was made', () => {
    test('does not replace the clips of the channel selected in the meantime', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        const slowRefresh = await openAndStartSlowRefresh(app, { channels: [frontDoor(mock), garage(mock)], clipsListed: 1 });
        await app.channels.select('Garage');
        await expect(app.recordings.clips).toHaveCount(2);

        await slowRefresh.deliver([FRONT_DOOR_CLIP]);

        await expect(app.recordings.clips).toHaveCount(2);
        await expect(app.recordings.clipCount).toHaveText('2 Clips');
    });

    test('does not replace the clips with an error when the old request fails late', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        const slowRefresh = await openAndStartSlowRefresh(app, { channels: [frontDoor(mock), garage(mock)], clipsListed: 1 });
        await app.channels.select('Garage');
        await expect(app.recordings.clips).toHaveCount(2);

        await slowRefresh.cutOff();

        await expect(app.recordings.clips).toHaveCount(2);
        await expect(app.recordings.list).not.toContainText('Cannot reach the server');
    });

    test('does not replace the clips of a day chosen in the meantime on the same channel', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP, TENTH_CLIP]);
        const slowRefresh = await openAndStartSlowRefresh(app, { channels: [frontDoor(mock)], clipsListed: 1 });
        await app.calendar.day(10).click();
        await expect(app.recordings.clipStartingAt(TENTH_CLIP.start)).toBeVisible();

        await slowRefresh.deliver([FRONT_DOOR_CLIP]);

        await expect(app.recordings.clips).toHaveCount(1);
        await expect(app.recordings.clipStartingAt(TENTH_CLIP.start)).toBeVisible();
    });

    test('does not bring back the clips of a channel that was deleted while they loaded', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        const slowRefresh = await openAndStartSlowRefresh(app, { channels: [frontDoor(mock)], clipsListed: 1 });
        app.confirmNextDialog();
        await app.channels.remove('Front door');
        await expect(app.recordings.list).toContainText('No channel selected');

        await slowRefresh.deliver([FRONT_DOOR_CLIP]);

        await expect(app.recordings.list).toContainText('No channel selected');
        await expect(app.recordings.clips).toHaveCount(0);
        await expect(app.recordings.clipCount).toHaveText('0 Clips');
    });

    test('does not replace the message about a missing date', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        const slowRefresh = await openAndStartSlowRefresh(app, { channels: [frontDoor(mock)], clipsListed: 1 });
        await app.calendar.rangeStart.fill('');
        await app.calendar.applyFilterButton.click();
        await expect(app.recordings.list).toContainText('Pick a start date and time.');

        await slowRefresh.deliver([FRONT_DOOR_CLIP]);

        await expect(app.recordings.list).toContainText('Pick a start date and time.');
        await expect(app.recordings.clips).toHaveCount(0);
    });

    test('leaves the loader up for the newest request, and draws nothing for the old one', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await openAndStartSlowRefresh(app, { channels: [frontDoor(mock), garage(mock)], clipsListed: 1 });
        const slowGarage = await holdNextQuery(app.page, 'cam2');

        await app.channels.select('Garage');
        await slowGarage.held;
        await waitForPageToReact(app.page);

        await expect(app.recordings.list.locator('.loader')).toBeVisible();
        await expect(app.recordings.list).not.toContainText('Recording not found');
        await expect(app.recordings.list).not.toContainText('Something went wrong');
        await slowGarage.deliver(GARAGE_CLIPS);
        await expect(app.recordings.clips).toHaveCount(2);
    });

    test('abandons the request it replaces, instead of leaving it open on the server', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({ channels: [frontDoor(mock), garage(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);
        mock.hang('cam1');
        const queriesBeforeRefresh = mock.listQueries().length;
        await app.recordings.refreshButton.click();
        await expect.poll(() => mock.listQueries().length).toBeGreaterThan(queriesBeforeRefresh);
        const abandoned = app.page.waitForEvent('requestfailed', {
            predicate: (request) => isRecordingsQuery(request.url(), 'cam1'),
            timeout: ABANDON_TIMEOUT_MS,
        });

        await app.channels.select('Garage');

        await abandoned;
    });
});
