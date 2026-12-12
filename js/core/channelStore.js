// The saved channels and which one is selected.
//
// It works on anything shaped like localStorage, so the rules for loading, repairing and changing
// channels are tested without a browser. Listeners hear every change and are told whether the
// connection of the selected channel changed, because only then must the recordings be fetched again.
//
// Opening a store can repair what was saved: unusable entries and damaged text are set aside under
// their own key (never deleted), and the settings of the first version become a channel.

import { normalizeHost } from './channelValidation.js';

const CHANNELS_KEY = 'mmtx_channels';
const CURRENT_KEY = 'mmtx_current_channel';
const SET_ASIDE_KEY = 'mmtx_channels_corrupt';
const FIRST_VERSION_KEYS = { host: 'mmtx_host', path: 'mmtx_path', mp4: 'mmtx_mp4' };

const REQUIRED_TEXT_FIELDS = ['id', 'name', 'host', 'path'];
// What the recordings of a channel depend on: when one of these changes, the list is stale.
const CONNECTION_FIELDS = ['id', 'host', 'path', 'useMp4'];
const ID_RADIX = 36;

let idSequence = 0;

// Not crypto.randomUUID(): it is missing on plain-http pages that are not localhost, which is how a LAN install is served.
function nextId() {
    idSequence += 1;
    return `${Date.now().toString(ID_RADIX)}-${idSequence.toString(ID_RADIX)}`;
}

function hasText(value) {
    return typeof value === 'string' && value.trim() !== '';
}

function isUsableRecord(entry) {
    return entry !== null && typeof entry === 'object' && REQUIRED_TEXT_FIELDS.every((field) => hasText(entry[field]));
}

function toChannel({ id, name, host, path, useMp4 }) {
    return { id, name, host, path, useMp4: useMp4 === true };
}

// A host that cannot be repaired is kept as it was saved, so that the user can see it and correct it.
function withRepairedHost(channel) {
    const { host } = normalizeHost(channel.host);
    return toChannel({ ...channel, host: host ?? channel.host });
}

function parseJson(text) {
    try {
        return { value: JSON.parse(text) };
    } catch (error) {
        if (error instanceof SyntaxError) return { failed: true };
        throw error;
    }
}

function readSavedChannels(text) {
    if (text === null) return { channels: [], damaged: false };

    const parsed = parseJson(text);
    if (parsed.failed || !Array.isArray(parsed.value)) return { channels: [], damaged: true };

    const channels = parsed.value.filter(isUsableRecord).map(withRepairedHost);
    return { channels, damaged: channels.length < parsed.value.length };
}

function firstId(channels) {
    return channels.length > 0 ? channels[0].id : null;
}

function chooseCurrentId(preferredId, channels) {
    return channels.some((channel) => channel.id === preferredId) ? preferredId : firstId(channels);
}

function readFirstVersionSettings(storage) {
    const host = storage.getItem(FIRST_VERSION_KEYS.host);
    const path = storage.getItem(FIRST_VERSION_KEYS.path);
    if (!host || !path) return null;

    return { host, path, useMp4: storage.getItem(FIRST_VERSION_KEYS.mp4) === 'true' };
}

function forgetFirstVersionSettings(storage) {
    for (const key of Object.values(FIRST_VERSION_KEYS)) storage.removeItem(key);
}

function isSameConnection(a, b) {
    if (a === null || b === null) return a === b;
    return CONNECTION_FIELDS.every((field) => a[field] === b[field]);
}

export class ChannelStore {
    #storage;
    #createId;
    #channels;
    #currentId;
    #listeners = new Set();

    constructor({ storage, createId = nextId }) {
        this.#storage = storage;
        this.#createId = createId;

        const text = storage.getItem(CHANNELS_KEY);
        const saved = readSavedChannels(text);
        if (saved.damaged) storage.setItem(SET_ASIDE_KEY, text);

        this.#channels = saved.channels;
        this.#currentId = chooseCurrentId(storage.getItem(CURRENT_KEY), saved.channels);
        if (saved.channels.length === 0) this.#adoptFirstVersionSettings();
    }

    get channels() {
        return [...this.#channels];
    }

    get currentId() {
        return this.#currentId;
    }

    get current() {
        return this.#channels.find((channel) => channel.id === this.#currentId) ?? null;
    }

    add({ name, host, path, useMp4 }) {
        const selectedBefore = this.current;
        const channel = toChannel({ id: this.#createId(), name, host, path, useMp4 });

        this.#channels = [...this.#channels, channel];
        if (this.#currentId === null) this.#currentId = channel.id;
        this.#changed(selectedBefore);
    }

    update(id, changes) {
        if (!this.#has(id)) return;

        const selectedBefore = this.current;
        this.#channels = this.#channels.map((channel) => (channel.id === id ? toChannel({ ...channel, ...changes }) : channel));
        this.#changed(selectedBefore);
    }

    remove(id) {
        if (!this.#has(id)) return;

        const selectedBefore = this.current;
        this.#channels = this.#channels.filter((channel) => channel.id !== id);
        if (this.#currentId === id) this.#currentId = firstId(this.#channels);
        this.#changed(selectedBefore);
    }

    select(id) {
        if (id === this.#currentId || !this.#has(id)) return;

        const selectedBefore = this.current;
        this.#currentId = id;
        this.#changed(selectedBefore);
    }

    /** Calls listener({ connectionChanged }) after every change. Returns the function that stops it. */
    subscribe(listener) {
        this.#listeners.add(listener);
        return () => {
            this.#listeners.delete(listener);
        };
    }

    #has(id) {
        return this.#channels.some((channel) => channel.id === id);
    }

    #adoptFirstVersionSettings() {
        const settings = readFirstVersionSettings(this.#storage);
        if (settings === null) return;

        const channel = withRepairedHost(toChannel({ id: this.#createId(), name: settings.path, ...settings }));
        this.#channels = [channel];
        this.#currentId = channel.id;

        // Saved before the old keys go, so that a failure in between cannot lose the channel.
        this.#save();
        forgetFirstVersionSettings(this.#storage);
    }

    #changed(selectedBefore) {
        this.#save();

        const connectionChanged = !isSameConnection(selectedBefore, this.current);
        for (const listener of this.#listeners) listener({ connectionChanged });
    }

    #save() {
        this.#storage.setItem(CHANNELS_KEY, JSON.stringify(this.#channels));
        if (this.#currentId === null) {
            this.#storage.removeItem(CURRENT_KEY);
        } else {
            this.#storage.setItem(CURRENT_KEY, this.#currentId);
        }
    }
}
