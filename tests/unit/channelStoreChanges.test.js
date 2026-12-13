import { test } from 'node:test';
import assert from 'node:assert/strict';
import { FRONT_DOOR, GARAGE, openStore, savedChannels } from './support/channelStoreFixtures.js';

const WORKSHOP = { name: 'Workshop', host: 'http://cam.local:9996', path: 'cam3', useMp4: false };

function listen(store) {
    const heard = [];
    store.subscribe((event) => heard.push(event));
    return heard;
}

function storeWithTwoChannels() {
    return openStore({ mmtx_channels: [FRONT_DOOR, GARAGE], mmtx_current_channel: 'a' });
}

test.describe('adding a channel', () => {
    test('saves it, and selects it when nothing was selected', () => {
        const { store, storage } = openStore();

        store.add(WORKSHOP);

        assert.deepEqual(store.channels, [{ id: 'c1', ...WORKSHOP }]);
        assert.equal(store.currentId, 'c1');
        assert.deepEqual(savedChannels(storage), store.channels);
        assert.equal(storage.getItem('mmtx_current_channel'), 'c1');
    });

    test('keeps the selection when a channel was already selected', () => {
        const { store } = storeWithTwoChannels();

        store.add(WORKSHOP);

        assert.deepEqual(store.channels.map((channel) => channel.id), ['a', 'b', 'c1']);
        assert.equal(store.currentId, 'a');
    });
});

test.describe('updating a channel', () => {
    test('changes the given values, and keeps the id and the others', () => {
        const { store, storage } = storeWithTwoChannels();

        store.update('b', { path: 'cam9', useMp4: true });

        assert.deepEqual(store.channels[1], { ...GARAGE, path: 'cam9', useMp4: true });
        assert.deepEqual(savedChannels(storage), store.channels);
    });

    test('does nothing, and tells no one, for an id that is not a channel', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.update('gone', { path: 'cam9' });

        assert.deepEqual(store.channels, [FRONT_DOOR, GARAGE]);
        assert.deepEqual(heard, []);
    });
});

test.describe('removing a channel', () => {
    test('takes it out of the saved list', () => {
        const { store, storage } = storeWithTwoChannels();

        store.remove('b');

        assert.deepEqual(store.channels, [FRONT_DOOR]);
        assert.deepEqual(savedChannels(storage), [FRONT_DOOR]);
    });

    test('keeps the selection when another channel goes', () => {
        const { store } = storeWithTwoChannels();

        store.remove('b');

        assert.equal(store.currentId, 'a');
    });

    test('selects the first channel that is left when the selected one goes', () => {
        const { store, storage } = storeWithTwoChannels();

        store.remove('a');

        assert.equal(store.currentId, 'b');
        assert.equal(storage.getItem('mmtx_current_channel'), 'b');
    });

    test('leaves nothing selected, and forgets the saved selection, when the last channel goes', () => {
        const { store, storage } = openStore({ mmtx_channels: [FRONT_DOOR], mmtx_current_channel: 'a' });

        store.remove('a');

        assert.equal(store.current, null);
        assert.equal(store.currentId, null);
        assert.equal(storage.getItem('mmtx_current_channel'), null);
    });

    test('does nothing, and tells no one, for an id that is not a channel', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.remove('gone');

        assert.deepEqual(store.channels, [FRONT_DOOR, GARAGE]);
        assert.deepEqual(heard, []);
    });
});

test.describe('selecting a channel', () => {
    test('remembers the choice', () => {
        const { store, storage } = storeWithTwoChannels();

        store.select('b');

        assert.deepEqual(store.current, GARAGE);
        assert.equal(storage.getItem('mmtx_current_channel'), 'b');
    });

    test('does nothing, and tells no one, for an id that is not a channel', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.select('gone');

        assert.equal(store.currentId, 'a');
        assert.deepEqual(heard, []);
    });

    test('tells no one when that channel is already selected', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.select('a');

        assert.deepEqual(heard, []);
    });
});

test.describe('telling listeners whether the connection of the selected channel changed', () => {
    test('is yes when the first channel is added, because something is selected now', () => {
        const { store } = openStore();
        const heard = listen(store);

        store.add(WORKSHOP);

        assert.deepEqual(heard, [{ connectionChanged: true }]);
    });

    test('is no when another channel is added', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.add(WORKSHOP);

        assert.deepEqual(heard, [{ connectionChanged: false }]);
    });

    for (const [field, change] of [
        ['host', { host: 'http://other.local:9996' }],
        ['path', { path: 'cam9' }],
        ['MP4 setting', { useMp4: true }],
    ]) {
        test(`is yes when the ${field} of the selected channel is edited`, () => {
            const { store } = storeWithTwoChannels();
            const heard = listen(store);

            store.update('a', change);

            assert.deepEqual(heard, [{ connectionChanged: true }]);
        });
    }

    test('is no when the selected channel is only renamed', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.update('a', { name: 'Porch' });

        assert.deepEqual(heard, [{ connectionChanged: false }]);
    });

    test('is no when a channel that is not selected is edited', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.update('b', { path: 'cam9' });

        assert.deepEqual(heard, [{ connectionChanged: false }]);
    });

    test('is yes when the selected channel is removed and another takes its place', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.remove('a');

        assert.deepEqual(heard, [{ connectionChanged: true }]);
    });

    test('is yes when the last channel is removed, because nothing is selected any more', () => {
        const { store } = openStore({ mmtx_channels: [FRONT_DOOR] });
        const heard = listen(store);

        store.remove('a');

        assert.deepEqual(heard, [{ connectionChanged: true }]);
    });

    test('is no when another channel is removed', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.remove('b');

        assert.deepEqual(heard, [{ connectionChanged: false }]);
    });

    test('is yes when another channel is selected', () => {
        const { store } = storeWithTwoChannels();
        const heard = listen(store);

        store.select('b');

        assert.deepEqual(heard, [{ connectionChanged: true }]);
    });

    test('is not heard by a listener that unsubscribed', () => {
        const { store } = storeWithTwoChannels();
        const heard = [];
        const unsubscribe = store.subscribe((event) => heard.push(event));

        unsubscribe();
        store.select('b');

        assert.deepEqual(heard, []);
    });
});
