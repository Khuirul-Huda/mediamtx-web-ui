import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const withoutScheme = (url) => url.replace('http://', '');

test.describe('the server host of a channel', () => {
    test('may be typed without http://, which is added for the user', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open();

        await app.channels.add({ name: 'Front door', host: withoutScheme(mock.url), path: 'cam1' });

        await expect(app.channels.row('Front door')).toContainText('cam1 @ 127.0.0.1');
        await expect(app.recordings.clips).toHaveCount(1);
    });

    test('is refused, with the reason, when it is not an http(s) address', async ({ app }) => {
        await app.open();

        await app.channels.add({ name: 'Front door', host: 'javascript:alert(1)', path: 'cam1' });

        await expect(app.toastTitle).toHaveText('Check the channel');
        await expect(app.toastMessage).toContainText('http');
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.rows).toHaveCount(0);
    });

    test('is refused when it contains a space', async ({ app }) => {
        await app.open();

        await app.channels.add({ name: 'Front door', host: 'http://cam local:9996', path: 'cam1' });

        await expect(app.toastTitle).toHaveText('Check the channel');
        await expect(app.toastMessage).toContainText('not a valid address');
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.rows).toHaveCount(0);
    });

    test('may also be typed without http:// when testing the connection', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: withoutScheme(mock.url), path: 'cam1' });

        await app.channels.modal.testConnectionButton.click();

        await expect(app.channels.modal.connectionStatus).toContainText('Found 1 recordings');
    });

    test('is checked before a connection test, which names what is missing', async ({ app }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: 'http://127.0.0.1:9996', path: '' });

        await app.channels.modal.testConnectionButton.click();

        await expect(app.toastTitle).toHaveText('Check the channel');
        await expect(app.toastMessage).toContainText('path');
    });

    test('is repaired in a saved channel, which is then listed and loads its recordings', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await app.open({ channels: [channelRecord({ id: '1', name: 'Old entry', host: withoutScheme(mock.url) })] });

        await expect(app.channels.row('Old entry')).toContainText('cam1 @ 127.0.0.1');
        await expect(app.headerStatus).toContainText('Old entry');
        await expect(app.recordings.clips).toHaveCount(1);
    });

    test('is shown as it was saved, for the user to correct, when it cannot be repaired', async ({ app }) => {
        await app.open({ channels: [channelRecord({ id: '1', name: 'Old entry', host: 'not a host!' })] });

        await expect(app.channels.row('Old entry')).toContainText('cam1 @ not a host!');
        await app.channels.edit('Old entry');
        await expect(app.channels.modal.host).toHaveValue('not a host!');
    });
});
