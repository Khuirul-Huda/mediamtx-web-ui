// ============================================
// Privacy Component
// ============================================

import DOM from '../config/domElements.js';
import appState from '../state/appState.js';
import { showSelectedChannel } from './statusBar.js';
import { renderChannels } from '../services/channelService.js';
import { renderRecordings } from '../services/recordingService.js';

// Show on the toggle whether privacy mode is on
function updatePrivacyIcon() {
    if (!DOM.privacyIcon || !DOM.privacyToggle) return;

    if (appState.privacyMode) {
        DOM.privacyIcon.className = 'fa-solid fa-eye-slash';
        DOM.privacyToggle.classList.add('text-brand-400');
        DOM.privacyToggle.title = 'Privacy Mode: ON';
    } else {
        DOM.privacyIcon.className = 'fa-solid fa-eye';
        DOM.privacyToggle.classList.remove('text-brand-400');
        DOM.privacyToggle.title = 'Privacy Mode: OFF';
    }
}

// Toggle privacy mode
export function togglePrivacyMode() {
    appState.togglePrivacyMode();
    updatePrivacyIcon();
    renderChannels();
    renderRecordings();
    showSelectedChannel();
}

// Initialize privacy toggle
export function initPrivacyMode() {
    if (DOM.privacyToggle) {
        DOM.privacyToggle.addEventListener('click', togglePrivacyMode);
    }
    
    // Set initial icon state
    updatePrivacyIcon();
}
