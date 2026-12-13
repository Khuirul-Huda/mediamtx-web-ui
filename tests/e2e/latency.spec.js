import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 90 };
// Longer than any timeout the app can sensibly have
const LONG_ENOUGH_MS = 60_000;

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });
const garage = (mock) => channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' });

test.describe('the latency badges', () => {
    test('show every channel that answers, even when another host never does', async ({ app, mock }) => {
        mock.setRecordings('cam2', [CLIP]);
        mock.hang('cam1');

        await app.open({ channels: [frontDoor(mock), garage(mock)] });

        await expect(app.channels.row('Garage')).toContainText(/\d+ms/);
    });

    test('show every channel when all of them answer, each measured on its own', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        mock.setRecordings('cam2', [CLIP]);

        await app.open({ channels: [frontDoor(mock), garage(mock)] });

        await expect(app.channels.row('Front door')).toContainText(/\d+ms/);
        await expect(app.channels.row('Garage')).toContainText(/\d+ms/);
    });

    test('mark a host that stays silent as N/A once the wait is over', async ({ app, mock }) => {
        mock.hang('cam1');
        await app.open({ channels: [frontDoor(mock)], pausedClock: true });
        await expect(app.channels.row('Front door')).toContainText('...');

        await app.advanceClock(LONG_ENOUGH_MS);

        await expect(app.channels.row('Front door')).toContainText('N/A');
    });

    test('show a latency of zero as 0ms, not as unknown', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        // With the clock stopped, an answer takes no time at all
        await app.open({ channels: [frontDoor(mock)], pausedClock: true });

        await expect(app.channels.row('Front door')).toContainText('0ms');
        await expect(app.channels.row('Front door')).not.toContainText('...');
    });

    test('look good for an answer that took no time, and unknown while still waiting or silent', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        mock.hang('cam2');
        await app.open({ channels: [frontDoor(mock), garage(mock)], pausedClock: true });
        const badge = (name) => app.channels.row(name).locator('.latency-badge');

        await expect(badge('Front door')).toHaveClass(/\blatency-good\b/);
        await expect(badge('Garage')).toHaveClass(/\blatency-unknown\b/);
        await expect(badge('Garage')).toHaveText('...');

        await app.advanceClock(LONG_ENOUGH_MS);

        await expect(badge('Garage')).toHaveClass(/\blatency-unknown\b/);
        await expect(badge('Garage')).toHaveText('N/A');
        await expect(badge('Front door')).toHaveClass(/\blatency-good\b/);
    });

    test('keep the new measurement of an edited channel when the old one gives up later', async ({ app, mock }) => {
        mock.setRecordings('cam2', [CLIP]);
        mock.hang('cam1');
        await app.open({ channels: [frontDoor(mock)], pausedClock: true });
        await app.channels.edit('Front door');
        await app.channels.modal.path.fill('cam2');
        await app.channels.modal.saveButton.click();
        await expect(app.channels.row('Front door')).toContainText('0ms');

        await app.advanceClock(LONG_ENOUGH_MS);

        await expect(app.channels.row('Front door')).toContainText('0ms');
        await expect(app.channels.row('Front door')).not.toContainText('N/A');
    });

    test('are measured again when the selected channel changes its address', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        mock.setRecordings('cam2', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.channels.row('Front door')).toContainText(/\d+ms/);
        const probesBefore = mock.requests.filter((request) => request.kind === 'probe').length;

        await app.channels.edit('Front door');
        await app.channels.modal.path.fill('cam2');
        await app.channels.modal.saveButton.click();

        await expect.poll(() => mock.requests.filter((request) => request.kind === 'probe').length).toBeGreaterThan(probesBefore);
    });
});
