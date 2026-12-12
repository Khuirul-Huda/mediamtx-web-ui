// A page object for the app: opens it in a known state and names the regions the specs look at.

// Specs run at a fixed instant, so "today" and every formatted time are the same on every machine.
export const DEFAULT_NOW = '2026-06-15T10:30:00Z';

const READY = 'html[data-app-ready]';
const STORAGE_KEYS = {
    channels: 'mmtx_channels',
    currentChannel: 'mmtx_current_channel',
};

export class AppPage {
    constructor(page) {
        this.page = page;
        this.channelList = page.locator('#channelsContainer');
        this.playlist = page.locator('#playlistContainer');
        this.headerStatus = page.locator('#currentConfigDisplay');
    }

    /**
     * Opens the app as a user with the given saved state would find it.
     * `storage` seeds raw localStorage entries (a string is stored as is, so a spec can seed corrupt JSON).
     */
    async open({ channels = [], current, storage = {}, now = DEFAULT_NOW } = {}) {
        const entries = { ...savedChannels(channels, current), ...storage };
        await this.page.clock.setFixedTime(now);
        await this.page.addInitScript(seedLocalStorage, serializeValues(entries));
        await this.page.goto('/');
        await this.waitUntilReady();
    }

    async reload() {
        await this.page.reload();
        await this.waitUntilReady();
    }

    waitUntilReady() {
        return this.page.locator(READY).waitFor({ state: 'attached' });
    }
}

function savedChannels(channels, current) {
    if (channels.length === 0) return {};
    return {
        [STORAGE_KEYS.channels]: channels,
        [STORAGE_KEYS.currentChannel]: current ?? channels[0].id,
    };
}

const serializeValues = (entries) =>
    Object.fromEntries(Object.entries(entries).map(([key, value]) => [key, typeof value === 'string' ? value : JSON.stringify(value)]));

/** Runs in the page before the app's scripts, once per tab, so a reload keeps what the app saved. */
function seedLocalStorage(entries) {
    const SEEDED_FLAG = 'e2e-seeded';
    if (sessionStorage.getItem(SEEDED_FLAG)) return;
    sessionStorage.setItem(SEEDED_FLAG, 'true');
    for (const [key, value] of Object.entries(entries)) localStorage.setItem(key, value);
}
