import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ChannelStore } from '../../js/core/channelStore.js';
import { FakeStorage, FRONT_DOOR, GARAGE, openStore, savedChannels } from './support/channelStoreFixtures.js';

const SET_ASIDE_KEY = 'mmtx_channels_corrupt';

test.describe('a store opened over saved channels', () => {
    test('is empty when nothing was saved', () => {
        const { store } = openStore();

        assert.deepEqual(store.channels, []);
        assert.equal(store.current, null);
        assert.equal(store.currentId, null);
    });

    test('restores the channels and the selection that were saved', () => {
        const { store } = openStore({ mmtx_channels: [FRONT_DOOR, GARAGE], mmtx_current_channel: 'b' });

        assert.deepEqual(store.channels, [FRONT_DOOR, GARAGE]);
        assert.deepEqual(store.current, GARAGE);
    });

    test('selects the first channel when no selection was saved', () => {
        const { store } = openStore({ mmtx_channels: [FRONT_DOOR, GARAGE] });

        assert.equal(store.currentId, 'a');
    });

    test('selects the first channel when the saved selection is not a channel any more', () => {
        const { store } = openStore({ mmtx_channels: [FRONT_DOOR, GARAGE], mmtx_current_channel: 'gone' });

        assert.equal(store.currentId, 'a');
    });

    test('hands out a copy of the list, so a caller cannot change it behind the store', () => {
        const { store } = openStore({ mmtx_channels: [FRONT_DOOR] });

        store.channels.push(GARAGE);

        assert.deepEqual(store.channels, [FRONT_DOOR]);
    });
});

test.describe('saved channels that cannot be read', () => {
    test('are set aside, leaving the store empty, when the text is not valid JSON', () => {
        const { store, storage } = openStore({ mmtx_channels: '{"broken":' });

        assert.deepEqual(store.channels, []);
        assert.equal(storage.getItem(SET_ASIDE_KEY), '{"broken":');
    });

    test('are set aside, leaving the store empty, when they are not a list', () => {
        for (const text of ['{"id":"a"}', '"text"', '42', 'null']) {
            const { store, storage } = openStore({ mmtx_channels: text });

            assert.deepEqual(store.channels, [], text);
            assert.equal(storage.getItem(SET_ASIDE_KEY), text, text);
        }
    });

    test('cost only the entries that cannot be used, and the original text is set aside', () => {
        const unusable = [null, 'text', { id: 'x' }, { ...GARAGE, name: '  ' }, { ...GARAGE, path: 7 }];
        const text = JSON.stringify([FRONT_DOOR, ...unusable]);
        const { store, storage } = openStore({ mmtx_channels: text });

        assert.deepEqual(store.channels, [FRONT_DOOR]);
        assert.equal(storage.getItem(SET_ASIDE_KEY), text);
    });

    test('are not set aside when every entry can be used', () => {
        const { storage } = openStore({ mmtx_channels: [FRONT_DOOR, GARAGE] });

        assert.equal(storage.getItem(SET_ASIDE_KEY), null);
    });
});

test.describe('a saved channel from an older version', () => {
    test('gets http:// on a host that has none', () => {
        const { store } = openStore({ mmtx_channels: [{ ...FRONT_DOOR, host: '192.168.1.5:9996' }] });

        assert.equal(store.channels[0].host, 'http://192.168.1.5:9996');
    });

    test('keeps a host that cannot be repaired, so that the user can see and correct it', () => {
        const { store } = openStore({ mmtx_channels: [{ ...FRONT_DOOR, host: 'ftp://nvr.local' }] });

        assert.equal(store.channels[0].host, 'ftp://nvr.local');
    });

    test('without the MP4 setting is read as not forcing MP4', () => {
        const { useMp4, ...withoutSetting } = FRONT_DOOR;
        const { store } = openStore({ mmtx_channels: [withoutSetting] });

        assert.equal(store.channels[0].useMp4, false);
    });
});

test.describe('the settings of the first version, which kept a single channel', () => {
    const FIRST_VERSION = { mmtx_host: 'http://cam.local:9996', mmtx_path: 'cam1', mmtx_mp4: 'true' };

    test('become a selected channel named after the path, and are saved as one', () => {
        const { store, storage } = openStore(FIRST_VERSION);

        const migrated = { id: 'c1', name: 'cam1', host: 'http://cam.local:9996', path: 'cam1', useMp4: true };
        assert.deepEqual(store.channels, [migrated]);
        assert.equal(store.currentId, 'c1');
        assert.deepEqual(savedChannels(storage), [migrated]);
    });

    test('are forgotten once saved as a channel, so that deleting that channel is final', () => {
        const { store, storage } = openStore(FIRST_VERSION);
        store.remove('c1');

        const nextVisit = new ChannelStore({ storage });

        assert.deepEqual(nextVisit.channels, []);
        for (const key of Object.keys(FIRST_VERSION)) assert.equal(storage.getItem(key), null, key);
    });

    test('are saved as a channel before they are forgotten, so a failure in between loses nothing', () => {
        const storage = new FakeStorage();
        for (const [key, value] of Object.entries(FIRST_VERSION)) storage.setItem(key, value);
        storage.removeItem = () => {
            throw new Error('storage failed');
        };

        assert.throws(() => new ChannelStore({ storage }), /storage failed/);

        assert.ok(storage.getItem('mmtx_channels'), 'the channel was not saved');
        assert.equal(savedChannels(storage)[0].path, 'cam1');
    });

    test('have their host repaired like any saved host', () => {
        const { store } = openStore({ ...FIRST_VERSION, mmtx_host: 'cam.local:9996' });

        assert.equal(store.channels[0].host, 'http://cam.local:9996');
    });

    test('are ignored when channels were saved', () => {
        const { store } = openStore({ ...FIRST_VERSION, mmtx_channels: [FRONT_DOOR] });

        assert.deepEqual(store.channels, [FRONT_DOOR]);
    });

    test('are ignored when the path is missing', () => {
        const { store } = openStore({ mmtx_host: 'http://cam.local:9996' });

        assert.deepEqual(store.channels, []);
    });
});
