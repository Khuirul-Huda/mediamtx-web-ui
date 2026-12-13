import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { hasClass } from './support/classNames.js';

const MORNING = { start: '2026-06-15T08:15:30Z', duration: 90 };
const AFTERNOON = { start: '2026-06-15T14:05:00Z', duration: 120.5 };
const DIMMED = ['pointer-events-none', 'opacity-50', 'grayscale'];

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

async function openWithBothClips(app, mock) {
    mock.setRecordings('cam1', [MORNING, AFTERNOON]);
    await app.open({ channels: [frontDoor(mock)] });
}

test.describe('the player before a clip is chosen', () => {
    test('waits for a selection, with nothing to play, copy or download', async ({ app, mock }) => {
        await openWithBothClips(app, mock);

        await expect(app.recordings.playerPlaceholder).toBeVisible();
        await expect(app.recordings.title).toHaveText('Waiting for selection...');
        await expect(app.recordings.duration).toHaveText('00s');
        await expect(app.recordings.streamUrl).toHaveText('--');
        await expect(app.recordings.player).not.toHaveAttribute('src');
        for (const name of DIMMED) await expect(app.recordings.downloadButton).toHaveClass(hasClass(name));
    });
});

test.describe('choosing a clip', () => {
    test('puts it in the player, with its date, duration and address', async ({ app, mock }) => {
        await openWithBothClips(app, mock);

        await app.recordings.clipStartingAt(MORNING.start).click();

        const address = `${mock.url}/get?path=cam1&start=2026-06-15T08%3A15%3A30Z&duration=90`;
        await expect(app.recordings.playerPlaceholder).toBeHidden();
        await expect(app.recordings.title).toHaveText('Recording: 6/15/2026, 8:15:30 AM');
        await expect(app.recordings.duration).toHaveText('90.0s');
        await expect(app.recordings.streamUrl).toHaveText(address);
        await expect(app.recordings.player).toHaveAttribute('src', address);
    });

    test('lets the user download it, which was not possible before', async ({ app, mock }) => {
        await openWithBothClips(app, mock);

        await app.recordings.clipStartingAt(MORNING.start).click();

        for (const name of DIMMED) await expect(app.recordings.downloadButton).not.toHaveClass(hasClass(name));
    });

    test('replaces the clip that was playing', async ({ app, mock }) => {
        await openWithBothClips(app, mock);
        await app.recordings.clipStartingAt(MORNING.start).click();

        await app.recordings.clipStartingAt(AFTERNOON.start).click();

        await expect(app.recordings.title).toHaveText('Recording: 6/15/2026, 2:05:00 PM');
        await expect(app.recordings.duration).toHaveText('120.5s');
        await expect(app.recordings.streamUrl).toContainText('start=2026-06-15T14%3A05%3A00Z');
    });

    test('highlights that clip in the list, and only that one', async ({ app, mock }) => {
        await openWithBothClips(app, mock);
        const morning = app.recordings.clipStartingAt(MORNING.start);
        const afternoon = app.recordings.clipStartingAt(AFTERNOON.start);

        await morning.click();
        await expect(morning).toHaveClass(hasClass('active-item'));
        await expect(morning).not.toHaveClass(hasClass('glass-card'));
        await expect(afternoon).toHaveClass(hasClass('glass-card'));
        await expect(afternoon).not.toHaveClass(hasClass('active-item'));

        await afternoon.click();
        await expect(afternoon).toHaveClass(hasClass('active-item'));
        await expect(morning).toHaveClass(hasClass('glass-card'));
        await expect(morning).not.toHaveClass(hasClass('active-item'));
    });
});
