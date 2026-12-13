import { test, expect } from './fixtures.js';
import { channelRecord } from './support/channelRecord.js';

const CLIP = { start: '2026-06-15T08:15:30Z', duration: 60 };
const SET_ASIDE_KEY = 'mmtx_channels_corrupt';

test.describe('saved channels that cannot be read', () => {
    test('are set aside, and the app starts empty, when they are not valid JSON', async ({ app }) => {
        const damaged = '{"broken":';

        await app.open({ storage: { mmtx_channels: damaged } });

        await expect(app.channels.list).toContainText('No channels yet');
        expect(await app.savedValue(SET_ASIDE_KEY)).toBe(damaged);
    });

    test('are set aside, and the app starts empty, when they are not a list', async ({ app }) => {
        const notAList = '{"id":"1"}';

        await app.open({ storage: { mmtx_channels: notAList } });

        await expect(app.channels.list).toContainText('No channels yet');
        expect(await app.savedValue(SET_ASIDE_KEY)).toBe(notAList);
    });

    test('cost only the entries that cannot be used', async ({ app, mock }) => {
        const saved = JSON.stringify([channelRecord({ id: '1', name: 'Front door', host: mock.url }), { id: '2' }, null]);

        await app.open({ storage: { mmtx_channels: saved } });

        await expect(app.channels.rows).toHaveCount(1);
        await expect(app.channels.row('Front door')).toBeVisible();
        expect(await app.savedValue(SET_ASIDE_KEY)).toBe(saved);
    });
});

test.describe('the single-channel settings of the first version', () => {
    const legacySettings = (mock) => ({ mmtx_host: mock.url, mmtx_path: 'cam1', mmtx_mp4: 'false' });

    test('become a channel named after the path, which is selected', async ({ app, mock }) => {
        mock.setRecordings('cam1', [CLIP]);

        await app.open({ storage: legacySettings(mock) });

        await expect(app.channels.row('cam1')).toBeVisible();
        await expect(app.recordings.clips).toHaveCount(1);
    });

    test('do not bring a deleted channel back on the next visit', async ({ app, mock }) => {
        await app.open({ storage: legacySettings(mock) });
        app.confirmNextDialog();
        await app.channels.remove('cam1');
        await expect(app.channels.rows).toHaveCount(0);

        await app.reload();

        await expect(app.channels.rows).toHaveCount(0);
    });
});
