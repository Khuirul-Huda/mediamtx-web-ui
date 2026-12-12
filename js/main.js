// ============================================
// MediaMTX Web Playlist - Main Entry Point
// ============================================

import DOM from './config/domElements.js';
import channelStore from './state/channels.js';
import { updateStatusUI, startClock, copyLink } from './utils/uiUtils.js';
import { renderChannels, measureAllLatencies, measureSelectedLatency } from './services/channelService.js';
import { fetchRecordings } from './services/recordingService.js';
import { triggerDownload } from './services/playerService.js';
import { setToday, renderCalendar, initCalendar } from './components/calendarComponent.js';
import { initChannelModal } from './components/channelModal.js';
import { initMobileNav } from './components/mobileNav.js';
import { initPrivacyMode } from './components/privacyComponent.js';

// Initialize application
function initApp() {
    // Render channels list
    renderChannels();
    
    // Measure latencies for all channels
    measureAllLatencies();
    
    // Set today's date
    setToday();
    
    // Initialize calendar
    renderCalendar();
    initCalendar();
    
    // Initialize components
    initChannelModal();
    initMobileNav();
    initPrivacyMode();
    bindActions();
    bindChannelStore();

    // Update UI
    updateStatusUI();
    startClock();
    
    // Auto-fetch recordings if channel is configured
    if (channelStore.current) {
        fetchRecordings();
    }

    // Every listener is attached: lets the end-to-end tests wait for this instead of guessing.
    document.documentElement.dataset.appReady = 'true';
}

// Connect the buttons that no component owns to what they trigger
function bindActions() {
    DOM.resetTodayBtn.addEventListener('click', setToday);
    DOM.applyFilterBtn.addEventListener('click', fetchRecordings);
    DOM.refreshBtn.addEventListener('click', fetchRecordings);
    DOM.copyUrlBtn.addEventListener('click', copyLink);
    DOM.downloadBtn.addEventListener('click', triggerDownload);
}

// What a change of the saved channels means for the screen: the list and the header follow every
// change, and a different connection also needs its own recordings and latency
function bindChannelStore() {
    channelStore.subscribe(({ connectionChanged }) => {
        renderChannels();
        updateStatusUI();
        if (!connectionChanged) return;

        fetchRecordings();
        measureSelectedLatency();
    });
}

// Wait for DOM to be ready
window.addEventListener('DOMContentLoaded', initApp);
