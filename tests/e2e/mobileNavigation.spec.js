import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const PHONE = { width: 390, height: 844 };
const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };

test.use({ viewport: PHONE });

const frontDoor = (mock) => channelRecord({ id: '1', name: 'Front door', host: mock.url, path: 'cam1' });

test.describe('the menu on a small screen', () => {
    test('starts out closed', async ({ app }) => {
        await app.open();

        await app.mobile.expectMenuClosed();
    });

    test('slides the channels in with the menu button, and out with the same button', async ({ app }) => {
        await app.open();

        await app.mobile.menuButton.click();
        await app.mobile.expectMenuOpen();

        await app.mobile.menuButton.click();
        await app.mobile.expectMenuClosed();
    });

    test('slides out when the dimmed backdrop is tapped', async ({ app }) => {
        await app.open();
        await app.mobile.menuButton.click();
        await app.mobile.expectMenuOpen();

        await app.mobile.tapOverlay();

        await app.mobile.expectMenuClosed();
    });

    test('can be opened again after it was closed', async ({ app }) => {
        await app.open();
        await app.mobile.menuButton.click();
        await app.mobile.tapOverlay();
        await app.mobile.expectMenuClosed();

        await app.mobile.menuButton.click();

        await app.mobile.expectMenuOpen();
    });
});

test.describe('the recordings sheet on a small screen', () => {
    test('starts out closed', async ({ app }) => {
        await app.open();

        await app.mobile.expectSheetClosed();
    });

    test('slides up with its button, and down with the close button', async ({ app }) => {
        await app.open();

        await app.mobile.recordingsButton.click();
        await app.mobile.expectSheetOpen();

        await app.mobile.sheetCloseButton.click();
        await app.mobile.expectSheetClosed();
    });

    test('slides down on Escape', async ({ app }) => {
        await app.open();
        await app.mobile.recordingsButton.click();
        await app.mobile.expectSheetOpen();

        await app.page.keyboard.press('Escape');

        await app.mobile.expectSheetClosed();
    });

    test('slides down by itself when a clip is chosen, and the clip plays', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await app.mobile.recordingsButton.click();
        await app.mobile.expectSheetOpen();

        await app.recordings.clipStartingAt(CLIP.start).click();

        await app.mobile.expectSheetClosed();
        await expect(app.recordings.streamUrl).toContainText('/get?path=cam1');
    });

    test('stays up when something else than a clip is touched', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);
        await app.open({ channels: [frontDoor(mock)] });
        await app.mobile.recordingsButton.click();

        await app.recordings.refreshButton.click();

        await expect(app.recordings.lastUpdated).toHaveText(/Updated: \d\d:\d\d:\d\d/);
        await app.mobile.expectSheetOpen();
    });

    test('is closed by Escape only after the channel dialog that is on top of it', async ({ app }) => {
        await app.open();
        await app.mobile.recordingsButton.click();
        await app.channels.addButton.click();
        await expect(app.channels.modal.root).toBeVisible();

        await app.page.keyboard.press('Escape');
        await expect(app.channels.modal.root).toBeHidden();
        await app.mobile.expectSheetOpen();

        await app.page.keyboard.press('Escape');
        await app.mobile.expectSheetClosed();
    });
});
