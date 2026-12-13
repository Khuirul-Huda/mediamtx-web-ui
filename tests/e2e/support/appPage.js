// A page object for the app: opens it in a known state and groups what the specs look at by region.
import { CalendarPanel } from './calendarPanel.js';
import { ChannelsPanel } from './channelsPanel.js';
import { MobileNav } from './mobileNav.js';
import { RecordingsPanel } from './recordingsPanel.js';

// Specs run at a fixed instant, so "today" and every formatted time are the same on every machine.
export const DEFAULT_NOW = '2026-06-15T10:30:00Z';
const ONE_SECOND_MS = 1000;

const READY = 'html[data-app-ready]';
const STORAGE_KEYS = {
    channels: 'mmtx_channels',
    currentChannel: 'mmtx_current_channel',
};

export class AppPage {
    constructor(page) {
        this.page = page;
        this.channels = new ChannelsPanel(page);
        this.recordings = new RecordingsPanel(page);
        this.calendar = new CalendarPanel(page);
        this.mobile = new MobileNav(page);
        this.headerStatus = page.locator('#currentConfigDisplay');
        this.privacyToggle = page.locator('#privacyToggle');
        this.clock = page.locator('#clock');
        this.toast = page.locator('#toast');
        this.toastIcon = page.locator('#toastIcon');
        this.toastTitle = page.locator('#toastTitle');
        this.toastMessage = page.locator('#toastMessage');
    }

    /**
     * Opens the app as a user with the given saved state would find it.
     * `storage` seeds raw localStorage entries (a string is stored as is, so a spec can seed corrupt JSON).
     * With `pausedClock`, no timer fires and performance.now() stands still until advanceClock() moves
     * them: for specs about timeouts and about how long something took.
     */
    async open({ channels = [], current, storage = {}, now = DEFAULT_NOW, pausedClock = false } = {}) {
        const entries = { ...savedChannels(channels, current), ...storage };
        await this.freezeClock(now, pausedClock);
        await this.page.addInitScript(seedLocalStorage, serializeValues(entries));
        await this.page.goto('/');
        await this.waitUntilReady();
    }

    /** Moves a paused clock forward, running every timer that falls due on the way. */
    advanceClock(milliseconds) {
        return this.page.clock.runFor(milliseconds);
    }

    async freezeClock(now, paused) {
        if (!paused) return this.page.clock.setFixedTime(now);

        await this.page.clock.install({ time: now });
        return this.page.clock.pauseAt(new Date(new Date(now).getTime() + ONE_SECOND_MS));
    }

    async reload() {
        await this.page.reload();
        await this.waitUntilReady();
    }

    waitUntilReady() {
        return this.page.locator(READY).waitFor({ state: 'attached' });
    }

    /** What the app saved under a localStorage key, or null when it saved nothing there. */
    savedValue(key) {
        return this.page.evaluate((name) => localStorage.getItem(name), key);
    }

    /** The app asks with window.confirm(); answer the next one "OK". */
    confirmNextDialog() {
        this.page.once('dialog', (dialog) => dialog.accept());
    }

    /** The app asks with window.confirm(); answer the next one "Cancel". */
    dismissNextDialog() {
        this.page.once('dialog', (dialog) => dialog.dismiss());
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
