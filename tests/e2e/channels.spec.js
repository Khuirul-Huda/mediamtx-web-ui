import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { closedPort } from './support/closedPort.js';

const FRONT_DOOR_CLIP = { start: '2026-06-15T08:15:30.250000Z', duration: 90 };
const GARAGE_CLIPS = [
    { start: '2026-06-15T09:00:00Z', duration: 30 },
    { start: '2026-06-15T09:30:00Z', duration: 45 },
];

test.describe('adding a channel', () => {
    test('selects the new channel and loads its recordings', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open();

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1' });

        await expect(app.channels.modal.root).toBeHidden();
        await expect(app.channels.row('Front door')).toContainText('cam1 @ 127.0.0.1');
        await expect(app.headerStatus).toHaveText('Front door (cam1 @ 127.0.0.1)');
        await expect(app.recordings.clips).toHaveCount(1);
    });

    test('is remembered, with the selection, after a reload', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open();
        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1' });
        await expect(app.recordings.clips).toHaveCount(1);

        await app.reload();

        await expect(app.channels.row('Front door')).toBeVisible();
        await expect(app.headerStatus).toHaveText('Front door (cam1 @ 127.0.0.1)');
        await expect(app.recordings.clips).toHaveCount(1);
    });

    test('is refused when another channel already has that name', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url })] });

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam2' });

        await expect(app.toastTitle).toHaveText('Check the channel');
        await expect(app.toastMessage).toContainText('already exists');
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.rows).toHaveCount(1);
    });
});

test.describe('switching channels', () => {
    test('shows the recordings of the channel that was clicked', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({
            channels: [
                channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' }),
                channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' }),
            ],
        });
        await expect(app.recordings.clips).toHaveCount(1);

        await app.channels.select('Garage');

        await expect(app.headerStatus).toContainText('Garage');
        await expect(app.recordings.clips).toHaveCount(2);
    });
});

test.describe('editing a channel', () => {
    test('opens the dialog filled in, and lists the renamed channel', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        mock.setRecordings('cam2', GARAGE_CLIPS);
        await app.open({
            channels: [
                channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' }),
                channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' }),
            ],
        });

        await app.channels.edit('Garage');
        await expect(app.channels.modal.title).toHaveText('Edit Channel');
        await expect(app.channels.modal.name).toHaveValue('Garage');
        await app.channels.modal.name.fill('Workshop');
        await app.channels.modal.saveButton.click();

        await expect(app.channels.row('Workshop')).toBeVisible();
        await expect(app.channels.row('Garage')).toHaveCount(0);
    });

    test('is refused when it is renamed to the name another channel has, in any letter case', async ({ app, mock }) => {
        await app.open({
            channels: [
                channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' }),
                channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' }),
            ],
        });

        await app.channels.edit('Garage');
        await app.channels.modal.name.fill('front DOOR');
        await app.channels.modal.saveButton.click();

        await expect(app.toastMessage).toContainText('already exists');
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.row('Garage')).toBeVisible();
    });

    test('may keep its own name while another field changes', async ({ app, mock }) => {
        await app.open({
            channels: [
                channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' }),
                channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' }),
            ],
        });

        await app.channels.edit('Garage');
        await app.channels.modal.path.fill('cam2-sub');
        await app.channels.modal.saveButton.click();

        await expect(app.channels.modal.root).toBeHidden();
        await expect(app.channels.row('Garage')).toContainText('cam2-sub @');
    });
});

test.describe('deleting a channel', () => {
    test('removes it once the user confirms', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({
            channels: [
                channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' }),
                channelRecord({ id: '2', name: 'Garage', host: mock.url, path: 'cam2' }),
            ],
        });

        app.confirmNextDialog();
        await app.channels.remove('Garage');

        await expect(app.channels.row('Garage')).toHaveCount(0);
        await expect(app.channels.row('Front door')).toBeVisible();
    });

    test('keeps it when the user cancels the confirmation', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open({ channels: [channelRecord({ id: '1', name: 'Front door', host: mock.url })] });

        app.dismissNextDialog();
        await app.channels.remove('Front door');

        await expect(app.channels.row('Front door')).toBeVisible();
    });
});

test.describe('the channel dialog', () => {
    for (const [how, close] of [
        ['Escape', (app) => app.page.keyboard.press('Escape')],
        ['a click on the backdrop', (app) => app.channels.modal.root.click({ position: { x: 4, y: 4 } })],
        ['Cancel', (app) => app.channels.modal.cancelButton.click()],
    ]) {
        test(`closes without saving on ${how}`, async ({ app }) => {
            await app.open();
            await app.channels.addButton.click();
            await app.channels.modal.name.fill('Never saved');

            await close(app);

            await expect(app.channels.modal.root).toBeHidden();
            await expect(app.channels.rows).toHaveCount(0);
        });
    }
});

test.describe('testing a connection', () => {
    test('reports how many recordings were found today', async ({ app, mock }) => {
        mock.setRecordings('cam1', [FRONT_DOOR_CLIP]);
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });

        await app.channels.modal.testConnectionButton.click();

        await expect(app.channels.modal.connectionStatus).toContainText('Connection successful');
        await expect(app.channels.modal.connectionStatus).toContainText('Found 1 recordings');
    });

    test('counts a path without recordings today as a working connection', async ({ app, mock }) => {
        mock.setRecordings('cam1', []);
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });

        await app.channels.modal.testConnectionButton.click();

        await expect(app.channels.modal.connectionStatus).toContainText('Connection successful');
        await expect(app.channels.modal.connectionStatus).toContainText('No recordings found for today');
    });

    test('reports a failure when nothing answers on the host', async ({ app }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: `http://127.0.0.1:${await closedPort()}`, path: 'cam1' });

        await app.channels.modal.testConnectionButton.click();

        await expect(app.channels.modal.connectionStatus).toContainText('Connection failed');
    });
});
