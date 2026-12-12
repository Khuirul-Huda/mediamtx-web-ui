import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const FRONT_DOOR_CLIP = { start: '2026-06-15T08:15:30Z', duration: 90 };
const GARAGE_CLIPS = [
    { start: '2026-06-15T09:00:00Z', duration: 30 },
    { start: '2026-06-15T09:30:00Z', duration: 45 },
];

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });
const garage = (mock) => channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' });

test.describe('editing the selected channel', () => {
    test('shows its new name in the header and loads the recordings of its new path', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({ channels: [frontDoor(mock), garage(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);

        await app.channels.edit('Front door');
        await app.channels.modal.name.fill('Porch');
        await app.channels.modal.path.fill('cam2');
        await app.channels.modal.saveButton.click();

        await expect(app.headerStatus).toHaveText('Porch (cam2 @ 127.0.0.1)');
        await expect(app.recordings.clips).toHaveCount(2);
    });

    test('does not fetch the recordings again when it is only renamed', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({ channels: [frontDoor(mock), garage(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);
        // A fetch that started now would replace the clips with a loader and never finish.
        mock.hang('cam1');

        await app.channels.edit('Front door');
        await app.channels.modal.name.fill('Porch');
        await app.channels.modal.saveButton.click();

        await expect(app.headerStatus).toHaveText('Porch (cam1 @ 127.0.0.1)');
        await expect(app.recordings.clips).toHaveCount(1);
    });
});

test.describe('the first channel that is added', () => {
    test('has its latency measured, because it becomes the selected one', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open();

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1' });

        await expect(app.channels.row('Front door')).toContainText(/\d+ms/);
    });
});

test.describe('adding a channel while another one is selected', () => {
    test('keeps the selection and its recordings', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);

        await app.channels.add({ name: 'Garage', host: mock.url, path: 'cam2' });

        await expect(app.channels.rows).toHaveCount(2);
        await expect(app.headerStatus).toHaveText('Front door (cam1 @ 127.0.0.1)');
        await expect(app.recordings.clips).toHaveCount(1);
    });
});

test.describe('deleting the selected channel', () => {
    test('selects the first channel that is left and shows its recordings', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({ channels: [frontDoor(mock), garage(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);

        app.confirmNextDialog();
        await app.channels.remove('Front door');

        await expect(app.headerStatus).toHaveText('Garage (cam2 @ 127.0.0.1)');
        await expect(app.recordings.clips).toHaveCount(2);
    });

    test('stops the clip that was playing', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({ channels: [frontDoor(mock), garage(mock)] });
        await app.recordings.clipStartingAt(FRONT_DOOR_CLIP.start).click();
        await expect(app.recordings.streamUrl).toContainText('/get?path=cam1');

        app.confirmNextDialog();
        await app.channels.remove('Front door');

        await expect(app.recordings.playerPlaceholder).toBeVisible();
        await expect(app.recordings.player).not.toHaveAttribute('src', /./);
        await expect(app.recordings.title).toHaveText('Waiting for selection...');
        await expect(app.recordings.duration).toHaveText('00s');
        await expect(app.recordings.streamUrl).toHaveText('--');
        await expect(app.recordings.downloadButton).toHaveClass(/pointer-events-none/);
    });
});

test.describe('deleting a channel that is not selected', () => {
    test('keeps the clip that is playing', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({ channels: [frontDoor(mock), garage(mock)] });
        await app.recordings.clipStartingAt(FRONT_DOOR_CLIP.start).click();
        await expect(app.recordings.streamUrl).toContainText('/get?path=cam1');

        app.confirmNextDialog();
        await app.channels.remove('Garage');

        await expect(app.channels.row('Garage')).toHaveCount(0);
        await expect(app.recordings.streamUrl).toContainText('/get?path=cam1');
        await expect(app.recordings.playerPlaceholder).toBeHidden();
    });
});

test.describe('deleting the last channel', () => {
    test('clears the clips and their count, and says no channel is selected', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);

        app.confirmNextDialog();
        await app.channels.remove('Front door');

        await expect(app.channels.rows).toHaveCount(0);
        await expect(app.headerStatus).toHaveText('No channel selected');
        await expect(app.recordings.list).toContainText('No channel selected');
        await expect(app.recordings.clips).toHaveCount(0);
        await expect(app.recordings.clipCount).toHaveText('0 Clips');
    });

    test('is not undone when privacy mode is switched afterwards', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await expect(app.recordings.clips).toHaveCount(1);
        app.confirmNextDialog();
        await app.channels.remove('Front door');
        await expect(app.recordings.list).toContainText('No channel selected');

        await app.privacyToggle.click();

        await expect(app.recordings.list).toContainText('No channel selected');
        await expect(app.recordings.clips).toHaveCount(0);
    });
});
