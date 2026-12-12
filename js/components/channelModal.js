// ============================================
// Channel Modal Component
// ============================================

import DOM from '../config/domElements.js';
import appState from '../state/appState.js';
import channelStore from '../state/channels.js';
import { validateChannelInput, validateConnectionInput } from '../core/channelValidation.js';
import { html } from '../core/html.js';
import { listRecordings } from '../core/mediamtxApi.js';
import { describeError } from '../core/errorMessages.js';
import { showToast } from '../utils/uiUtils.js';

const VALIDATION_TOAST_TITLE = 'Check the channel';
const CONNECTION_FAILED_TOAST_TITLE = 'Connection test failed';

// Open channel modal
export function openChannelModal(channelId = null) {
    appState.editingChannelId = channelId;
    
    if (channelId) {
        // Edit mode
        const channel = channelStore.channels.find(ch => ch.id === channelId);
        if (!channel) return;
        
        DOM.modalTitle.textContent = 'Edit Channel';
        DOM.modalSubtitle.textContent = 'Update your MediaMTX stream configuration';
        DOM.modalChannelName.value = channel.name;
        DOM.modalHost.value = channel.host;
        DOM.modalPath.value = channel.path;
        DOM.modalFormatToggle.checked = channel.useMp4;
        DOM.saveChannelBtn.innerHTML = '<i class="fa-solid fa-check"></i> Update Channel';
    } else {
        // Add mode
        DOM.modalTitle.textContent = 'Add New Channel';
        DOM.modalSubtitle.textContent = 'Configure your MediaMTX stream';
        DOM.modalChannelName.value = '';
        DOM.modalHost.value = 'http://localhost:9996';
        DOM.modalPath.value = '';
        DOM.modalFormatToggle.checked = false;
        DOM.saveChannelBtn.innerHTML = '<i class="fa-solid fa-check"></i> Save Channel';
    }
    
    DOM.connectionStatus.classList.add('hidden');
    DOM.channelModal.classList.remove('hidden');
}

// Close channel modal
export function closeChannelModal() {
    DOM.channelModal.classList.add('hidden');
    appState.editingChannelId = null;
}

// What the status box under the form looks like in each state of a connection test
const CONNECTION_STATUS_STYLES = {
    testing: 'p-3 rounded-lg border border-blue-500/20 bg-blue-500/10',
    success: 'p-3 rounded-lg border border-emerald-500/20 bg-emerald-500/10',
    failure: 'p-3 rounded-lg border border-red-500/20 bg-red-500/10',
};

function showConnectionStatus(style, markup) {
    DOM.connectionStatus.className = style;
    DOM.connectionStatusText.innerHTML = markup;
}

// Today, from midnight to the last millisecond
function todayRange() {
    const start = new Date();
    start.setHours(0, 0, 0, 0);
    const end = new Date(start);
    end.setHours(23, 59, 59, 999);
    return { start, end };
}

// Test connection to MediaMTX server
export async function testConnection() {
    const checked = validateConnectionInput({ host: DOM.modalHost.value, path: DOM.modalPath.value });
    if (checked.error) {
        showToast(VALIDATION_TOAST_TITLE, checked.error, 'error');
        return;
    }

    showConnectionStatus(CONNECTION_STATUS_STYLES.testing, '<div class="loader-small inline-block mr-2"></div>Testing connection...');
    DOM.testConnectionBtn.disabled = true;

    const startTime = performance.now();

    try {
        const recordings = await listRecordings(checked.values, todayRange());
        const latency = Math.round(performance.now() - startTime);

        const found = recordings.length === 0 ? 'No recordings found for today' : `Found ${recordings.length} recordings`;
        showConnectionStatus(
            CONNECTION_STATUS_STYLES.success,
            `<i class="fa-solid fa-check text-emerald-400 mr-2"></i>Connection successful! (${latency}ms) - ${found}`,
        );
        showToast('Connection Test', `Server responded in ${latency}ms`, 'success');
    } catch (error) {
        console.error(error);
        const { title, hint } = describeError(error);
        showConnectionStatus(
            CONNECTION_STATUS_STYLES.failure,
            html`<i class="fa-solid fa-triangle-exclamation text-red-400 mr-2"></i><span class="font-medium">${title}</span> ${hint}`,
        );
        showToast(CONNECTION_FAILED_TOAST_TITLE, title, 'error');
    } finally {
        DOM.testConnectionBtn.disabled = false;
    }
}

// Save channel (add or update)
export function saveChannel(e) {
    e.preventDefault();
    
    const otherChannels = channelStore.channels.filter(ch => ch.id !== appState.editingChannelId);
    const checked = validateChannelInput({
        name: DOM.modalChannelName.value,
        host: DOM.modalHost.value,
        path: DOM.modalPath.value
    }, otherChannels);
    if (checked.error) {
        showToast(VALIDATION_TOAST_TITLE, checked.error, 'error');
        return;
    }

    const { name, host, path } = checked.values;
    const useMp4 = DOM.modalFormatToggle.checked;

    if (appState.editingChannelId) {
        // Update existing channel
        channelStore.update(appState.editingChannelId, { name, host, path, useMp4 });
        showToast('Channel Updated', `${name} has been updated`, 'success');
    } else {
        channelStore.add({ name, host, path, useMp4 });
        showToast('Channel Added', `${name} has been created`, 'success');
    }

    closeChannelModal();
}

// Initialize modal event listeners
export function initChannelModal() {
    if (DOM.addChannelBtn) {
        DOM.addChannelBtn.addEventListener('click', () => {
            openChannelModal();
        });
    }
    
    if (DOM.closeModalBtn) {
        DOM.closeModalBtn.addEventListener('click', closeChannelModal);
    }
    
    if (DOM.cancelModalBtn) {
        DOM.cancelModalBtn.addEventListener('click', closeChannelModal);
    }
    
    if (DOM.channelModal) {
        DOM.channelModal.addEventListener('click', (e) => {
            if (e.target === DOM.channelModal) {
                closeChannelModal();
            }
        });
    }
    
    if (DOM.testConnectionBtn) {
        DOM.testConnectionBtn.addEventListener('click', testConnection);
    }
    
    if (DOM.channelForm) {
        DOM.channelForm.addEventListener('submit', saveChannel);
    }
    
    // ESC key to close modal
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && !DOM.channelModal.classList.contains('hidden')) {
            closeChannelModal();
        }
    });
}
