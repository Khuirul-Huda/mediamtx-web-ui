import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { closedPort } from './support/closedPort.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };

const channelOn = (host, path = 'cam1') => channelRecord({ id: '1', name: 'Front door', host, path });

test.describe('when the recordings cannot be listed', () => {
    test('says which path the server does not know, instead of blaming CORS', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await app.open({ channels: [channelOn(mock.url, 'cam9')] });

        await expect(app.recordings.list).toContainText('The server rejected the request (400)');
        await expect(app.recordings.list).toContainText("path 'cam9' is not configured");
        await expect(app.recordings.list).not.toContainText('CORS');
    });

    test('says the server failed when it answers with a 5xx', async ({ app, mock }) => {
        mock.failWith('cam1', { status: 500 });

        await app.open({ channels: [channelOn(mock.url)] });

        await expect(app.recordings.list).toContainText('The server failed (500)');
        await expect(app.recordings.list).not.toContainText('CORS');
    });

    test('says the server asked for credentials when it answers 401', async ({ app, mock }) => {
        mock.failWith('cam1', { status: 401 });

        await app.open({ channels: [channelOn(mock.url)] });

        await expect(app.recordings.list).toContainText('The server asked for credentials (401)');
    });

    test('says the answer was not a list of recordings when the server sends something else', async ({ app, mock }) => {
        mock.failWith('cam1', { status: 200, body: { hello: 'world' } });

        await app.open({ channels: [channelOn(mock.url)] });

        await expect(app.recordings.list).toContainText('does not look like a MediaMTX playback server');
    });

    test('names the address and CORS only when the server cannot be reached at all', async ({ app }) => {
        await app.open({ channels: [channelOn(`http://127.0.0.1:${await closedPort()}`)] });

        await expect(app.recordings.list).toContainText('Cannot reach the server');
        await expect(app.recordings.list).toContainText('CORS');
    });

    test('puts the reason in the notification too, not "Check console"', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await app.open({ channels: [channelOn(mock.url, 'cam9')] });

        await expect(app.toastTitle).toHaveText('Could not load recordings');
        await expect(app.toastMessage).toHaveText('The server rejected the request (400)');
    });

    test('does not list the clips that were there before when privacy mode is switched afterwards', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [channelOn(mock.url)] });
        await expect(app.recordings.clips).toHaveCount(1);
        mock.failWith('cam1', { status: 500 });
        await app.recordings.refreshButton.click();
        await expect(app.recordings.list).toContainText('The server failed (500)');

        await app.privacyToggle.click();

        await expect(app.recordings.list).toContainText('The server failed (500)');
        await expect(app.recordings.clips).toHaveCount(0);
        await expect(app.recordings.clipCount).toHaveText('0 Clips');
    });
});

test.describe('when a connection test fails', () => {
    async function testConnectionTo(app, { host, path }) {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host, path });
        await app.channels.modal.testConnectionButton.click();
    }

    test('says which path the server does not know, so the user fixes the path, not the host', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await testConnectionTo(app, { host: mock.url, path: 'cam9' });

        await expect(app.channels.modal.connectionStatus).toContainText('The server rejected the request (400)');
        await expect(app.channels.modal.connectionStatus).toContainText("path 'cam9' is not configured");
        await expect(app.channels.modal.connectionStatus).not.toContainText('Connection successful');
    });

    test('says the server cannot be reached when nothing answers on the host', async ({ app }) => {
        await testConnectionTo(app, { host: `http://127.0.0.1:${await closedPort()}`, path: 'cam1' });

        await expect(app.channels.modal.connectionStatus).toContainText('Cannot reach the server');
        await expect(app.channels.modal.connectionStatus).toHaveClass(/border-red-500/);
        await expect(app.channels.modal.testConnectionButton).toBeEnabled();
        await expect(app.toastTitle).toHaveText('Connection test failed');
    });
});
