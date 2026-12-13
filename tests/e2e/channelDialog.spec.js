import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';
import { hasClass } from './support/classNames.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const SLOW_SERVER_MS = 1500;
const DEFAULT_HOST = 'http://localhost:9996';

const frontDoor = (mock, overrides) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1', ...overrides });

test.describe('opening the dialog to add a channel', () => {
    test('starts with an empty form and the host of a local MediaMTX server', async ({ app }) => {
        await app.open();

        await app.channels.addButton.click();

        const dialog = app.channels.modal;
        await expect(dialog.title).toHaveText('Add New Channel');
        await expect(dialog.subtitle).toHaveText('Configure your MediaMTX stream');
        await expect(dialog.name).toHaveValue('');
        await expect(dialog.host).toHaveValue(DEFAULT_HOST);
        await expect(dialog.path).toHaveValue('');
        await expect(dialog.forceMp4).not.toBeChecked();
        await expect(dialog.saveButton).toHaveText('Save Channel');
        await expect(dialog.connectionStatus).toBeHidden();
    });

    test('does not keep what was typed in a dialog that was closed without saving', async ({ app, mock }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Abandoned', host: mock.url, path: 'cam9', forceMp4: true });
        await app.channels.modal.cancelButton.click();

        await app.channels.addButton.click();

        await expect(app.channels.modal.name).toHaveValue('');
        await expect(app.channels.modal.host).toHaveValue(DEFAULT_HOST);
        await expect(app.channels.modal.path).toHaveValue('');
        await expect(app.channels.modal.forceMp4).not.toBeChecked();
    });

    test('does not keep the result of an earlier connection test', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });
        await app.channels.modal.testConnectionButton.click();
        await expect(app.channels.modal.connectionStatus).toContainText('Connection successful');
        await app.channels.modal.cancelButton.click();

        await app.channels.addButton.click();

        await expect(app.channels.modal.connectionStatus).toBeHidden();
    });
});

test.describe('opening the dialog to edit a channel', () => {
    test('offers to update, with the saved Force MP4 choice', async ({ app, mock }) => {
        await app.open({ channels: [frontDoor(mock, { useMp4: true })] });

        await app.channels.edit('Front door');

        await expect(app.channels.modal.subtitle).toHaveText('Update your MediaMTX stream configuration');
        await expect(app.channels.modal.saveButton).toHaveText('Update Channel');
        await expect(app.channels.modal.forceMp4).toBeChecked();
    });
});

test.describe('the Force MP4 switch', () => {
    test('makes the clips of a new channel be asked for as MP4', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open();

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1', forceMp4: true });
        await app.recordings.clipStartingAt(CLIP.start).click();

        await expect(app.recordings.streamUrl).toContainText('&format=mp4');
    });

    test('leaves the clips of a new channel as the server stores them when it is off', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open();

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1' });
        await app.recordings.clipStartingAt(CLIP.start).click();

        await expect(app.recordings.streamUrl).not.toContainText('format=');
    });

    test('can be switched off in an existing channel, which then asks for the stored format', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock, { useMp4: true })] });
        await app.channels.edit('Front door');
        await app.channels.modal.forceMp4.uncheck();
        await app.channels.modal.saveButton.click();

        await app.recordings.clipStartingAt(CLIP.start).click();

        await expect(app.recordings.streamUrl).not.toContainText('format=');
    });
});

test.describe('saving a channel', () => {
    test('is done by pressing Enter in a field of the form', async ({ app, mock }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.name.fill('Front door');
        await app.channels.modal.host.fill(mock.url);
        await app.channels.modal.path.fill('cam1');

        await app.channels.modal.path.press('Enter');

        await expect(app.channels.modal.root).toBeHidden();
        await expect(app.channels.row('Front door')).toBeVisible();
    });

    test('says the channel was added, and later that it was updated', async ({ app, mock }) => {
        await app.open();

        await app.channels.add({ name: 'Front door', host: mock.url, path: 'cam1' });
        await expect(app.toastTitle).toHaveText('Channel Added');
        await expect(app.toastMessage).toHaveText('Front door has been created');
        await expect(app.toast).toHaveClass(/\bborder-emerald-500\b/);

        await app.channels.edit('Front door');
        await app.channels.modal.name.fill('Porch');
        await app.channels.modal.saveButton.click();
        await expect(app.toastTitle).toHaveText('Channel Updated');
        await expect(app.toastMessage).toHaveText('Porch has been updated');
    });

    test('is refused without a name, and the dialog stays open for the user to fix it', async ({ app, mock }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: '   ', host: mock.url, path: 'cam1' });

        await app.channels.modal.saveButton.click();

        await expect(app.toastTitle).toHaveText('Check the channel');
        await expect(app.toastMessage).toHaveText('Enter a name for the channel.');
        await expect(app.toast).toHaveClass(/\bborder-red-500\b/);
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.rows).toHaveCount(0);
    });

    test('is stopped by the browser, before the app is asked, when a field is left empty', async ({ app, mock }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: '' });

        await app.channels.modal.saveButton.click();

        const pathIsMissing = await app.channels.modal.path.evaluate((input) => input.validity.valueMissing);
        expect(pathIsMissing).toBe(true);
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.rows).toHaveCount(0);
        await expect(app.toast).toHaveClass(hasClass('opacity-0'));
    });

    test('is refused when the path is only spaces, which the browser lets through', async ({ app, mock }) => {
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: '   ' });

        await app.channels.modal.saveButton.click();

        await expect(app.toastMessage).toHaveText('Enter the stream path that is configured in MediaMTX.');
        await expect(app.channels.modal.root).toBeVisible();
        await expect(app.channels.rows).toHaveCount(0);
    });
});

test.describe('while a connection is being tested', () => {
    test('says so, and cannot be started a second time, until the server answers', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open();
        await app.channels.addButton.click();
        await app.channels.modal.fill({ name: 'Front door', host: mock.url, path: 'cam1' });
        mock.delay(() => SLOW_SERVER_MS);

        await app.channels.modal.testConnectionButton.click();

        await expect(app.channels.modal.connectionStatus).toContainText('Testing connection...');
        await expect(app.channels.modal.connectionStatus).toHaveClass(/border-blue-500/);
        await expect(app.channels.modal.testConnectionButton).toBeDisabled();
        await expect(app.channels.modal.connectionStatus).toContainText('Connection successful');
        await expect(app.channels.modal.testConnectionButton).toBeEnabled();
    });
});
