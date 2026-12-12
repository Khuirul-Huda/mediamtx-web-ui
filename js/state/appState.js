// ============================================
// State Management
// ============================================

// The latency stored for a channel whose server did not answer
export const LATENCY_UNREACHABLE = -1;

// What the screen shows right now. The saved channels are in state/channels.js.
class AppState {
    constructor() {
        // Channel State
        this.editingChannelId = null;
        this.channelLatencies = {}; // Store latency per channel

        // Privacy Mode
        this.privacyMode = localStorage.getItem('mmtx_privacy_mode') === 'true' || false;

        // Calendar State
        this.currentCalendarDate = new Date();
        this.selectedDate = new Date();

        // Recording State
        this.currentStreamUrl = "";
        this.cachedRecordings = []; // Store last fetched recordings for re-rendering
    }

    savePrivacyMode() {
        localStorage.setItem('mmtx_privacy_mode', this.privacyMode.toString());
    }

    setChannelLatency(channelId, latency) {
        this.channelLatencies[channelId] = latency;
    }

    getChannelLatency(channelId) {
        return this.channelLatencies[channelId] ?? null;
    }

    clearChannelLatency(channelId) {
        delete this.channelLatencies[channelId];
    }

    togglePrivacyMode() {
        this.privacyMode = !this.privacyMode;
        this.savePrivacyMode();
    }

    setCurrentStreamUrl(url) {
        this.currentStreamUrl = url;
    }

    setCachedRecordings(recordings) {
        this.cachedRecordings = recordings;
    }
}

// Create singleton instance
const appState = new AppState();

export default appState;
