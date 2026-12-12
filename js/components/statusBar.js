// ============================================
// Status Bar: the selected channel, the time of the last update and the clock
// ============================================

import DOM from '../config/domElements.js';
import appState from '../state/appState.js';
import channelStore from '../state/channels.js';
import { html } from '../core/html.js';
import { hostLabel } from '../core/channelValidation.js';
import { blurClassFor } from '../core/privacy.js';

const CLOCK_TICK_MS = 1000;

// Name the selected channel in the header, or say there is none
export function showSelectedChannel() {
    const channel = channelStore.current;

    if (!channel || !channel.host || !channel.path) {
        DOM.currentConfigDisplay.innerText = 'No channel selected';
        return;
    }

    const blur = blurClassFor(appState.privacyMode);
    DOM.currentConfigDisplay.innerHTML = html`${channel.name} (<span class="${blur}">${channel.path}</span> @ <span class="${blur}">${hostLabel(channel.host)}</span>)`;
}

export function updateLastRefreshedTime() {
    if (!DOM.lastUpdatedDisplay) return;

    DOM.lastUpdatedDisplay.innerText = `Updated: ${new Date().toLocaleTimeString()}`;
}

export function startClock() {
    if (!DOM.clock) return;

    setInterval(() => {
        DOM.clock.innerText = new Date().toLocaleTimeString();
    }, CLOCK_TICK_MS);
}
