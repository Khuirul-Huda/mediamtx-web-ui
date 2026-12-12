// Shared by the channel store tests: an in-memory stand-in for localStorage, and ready-made channels.
import { ChannelStore } from '../../../js/core/channelStore.js';

export class FakeStorage {
    #items = new Map();

    getItem(key) {
        return this.#items.has(key) ? this.#items.get(key) : null;
    }

    setItem(key, value) {
        this.#items.set(key, String(value));
    }

    removeItem(key) {
        this.#items.delete(key);
    }
}

export const FRONT_DOOR = { id: 'a', name: 'Front door', host: 'http://cam.local:9996', path: 'cam1', useMp4: false };
export const GARAGE = { id: 'b', name: 'Garage', host: 'http://cam.local:9996', path: 'cam2', useMp4: false };

/**
 * A store over fake storage that already holds `saved` (a string is stored as it is, so a test can
 * seed damaged text). Channels the store creates get the ids c1, c2, ...
 */
export function openStore(saved = {}) {
    const storage = new FakeStorage();
    for (const [key, value] of Object.entries(saved)) {
        storage.setItem(key, typeof value === 'string' ? value : JSON.stringify(value));
    }
    return { storage, store: new ChannelStore({ storage, createId: sequentialIds() }) };
}

export function savedChannels(storage) {
    return JSON.parse(storage.getItem('mmtx_channels'));
}

function sequentialIds() {
    let count = 0;
    return () => {
        count += 1;
        return `c${count}`;
    };
}
