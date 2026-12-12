// ============================================
// Channel Service
// ============================================

import DOM from '../config/domElements.js';
import appState, { LATENCY_UNREACHABLE } from '../state/appState.js';
import channelStore from '../state/channels.js';
import { ApiError } from '../core/apiError.js';
import { html } from '../core/html.js';
import { hostLabel } from '../core/channelValidation.js';
import { LatestOnly } from '../core/latestOnly.js';
import { probeLatency } from '../core/mediamtxApi.js';
import { showToast, getBlurClass, getLatencyBadgeClass, getLatencyText } from '../utils/uiUtils.js';
import { openChannelModal } from '../components/channelModal.js';
import { resetPlayer } from './playerService.js';

// A channel is measured by one probe at a time: measuring it again (it was edited) drops the older probe
const probes = new Map(); // channel id -> LatestOnly

function probeOf(channelId) {
    if (!probes.has(channelId)) probes.set(channelId, new LatestOnly());
    return probes.get(channelId);
}

// A server that does not answer is a latency of its own kind; anything else that goes wrong is a bug
const probeOrReportUnreachable = (channel) => async (signal) => {
    try {
        return await probeLatency(channel, { signal });
    } catch (error) {
        if (error instanceof ApiError) return LATENCY_UNREACHABLE;
        throw error;
    }
};

// Measure the latency of a channel and remember it
async function measureLatency(channelId) {
    const channel = channelStore.channels.find(ch => ch.id === channelId);
    if (!channel) return;

    const outcome = await probeOf(channelId).run(probeOrReportUnreachable(channel));
    if (outcome.stale) return;

    appState.setChannelLatency(channelId, outcome.value);
}

async function measureAndShow(channelId) {
    await measureLatency(channelId);
    renderChannels();
}

// Measure every channel at once and show each result as it comes in, so a server that does not answer
// holds back no other badge
export async function measureAllLatencies() {
    await Promise.all(channelStore.channels.map(channel => measureAndShow(channel.id)));
}

// Measure the latency for the selected channel
export async function measureSelectedLatency() {
    const channelId = channelStore.currentId;
    if (channelId === null) return;

    await measureAndShow(channelId);
}

// Delete a channel, after the user confirms
export function deleteChannel(channelId) {
    const channel = channelStore.channels.find(ch => ch.id === channelId);
    if (!channel) return;

    if (!confirm(`Delete channel "${channel.name}"?\n\nThis action cannot be undone.`)) return;

    // Its clip must not keep playing once the channel it belongs to is gone
    const wasSelected = channelStore.currentId === channelId;
    channelStore.remove(channelId);
    appState.clearChannelLatency(channelId);
    if (wasSelected) resetPlayer();

    showToast('Channel Deleted', `${channel.name} has been removed`, 'info');
}

// Render channels list
export function renderChannels() {
    if (!DOM.channelsContainer) return;
    
    DOM.channelsContainer.innerHTML = '';

    const channels = channelStore.channels;
    if (channels.length === 0) {
        DOM.channelsContainer.innerHTML = `
            <div class="text-center py-6 text-gray-500 text-xs">
                <i class="fa-solid fa-tower-broadcast mb-2 text-2xl block"></i>
                <p>No channels yet</p>
                <p class="text-[10px] mt-1">Click "Add New Channel" to get started</p>
            </div>
        `;
        return;
    }
    
    channels.forEach(channel => {
        const isActive = channel.id === channelStore.currentId;
        const latency = appState.getChannelLatency(channel.id);
        const latencyClass = latency !== null ? getLatencyBadgeClass(latency) : 'latency-unknown';
        const latencyText = latency !== null ? getLatencyText(latency) : '...';
        
        const el = document.createElement('div');
        el.className = `channel-item p-3 rounded-lg mb-2 ${isActive ? 'active' : ''}`;
        el.dataset.testid = 'channel';
        
        el.innerHTML = html`
            <div class="flex items-start justify-between gap-2">
                <div class="flex-1 min-w-0 cursor-pointer" data-channel-id="${channel.id}">
                    <div class="flex items-center gap-2 mb-1">
                        <i class="fa-solid fa-tower-broadcast text-xs ${isActive ? 'text-brand-400' : 'text-gray-500'}"></i>
                        <span class="text-sm font-medium ${isActive ? 'text-white' : 'text-gray-300'} truncate">
                            ${channel.name}
                        </span>
                        <span class="latency-badge ${latencyClass}">
                            ${latencyText}
                        </span>
                    </div>
                    <div class="text-[10px] text-gray-500 font-mono truncate pl-5">
                        <span class="${getBlurClass()}">${channel.path}</span> @ <span class="${getBlurClass()}">${hostLabel(channel.host)}</span>
                    </div>
                </div>
                <div class="flex gap-1 flex-shrink-0">
                    <button class="edit-channel-btn p-1.5 text-gray-500 hover:text-blue-400 hover:bg-blue-500/10 rounded transition-colors" data-channel-id="${channel.id}" title="Edit channel">
                        <i class="fa-solid fa-pen text-xs"></i>
                    </button>
                    <button class="delete-channel-btn p-1.5 text-gray-500 hover:text-red-400 hover:bg-red-500/10 rounded transition-colors" data-channel-id="${channel.id}" title="Delete channel">
                        <i class="fa-solid fa-trash text-xs"></i>
                    </button>
                </div>
            </div>
        `;
        
        // Click to select channel
        const selectArea = el.querySelector('[data-channel-id]');
        selectArea.addEventListener('click', () => {
            channelStore.select(channel.id);
        });

        // Edit button
        const editBtn = el.querySelector('.edit-channel-btn');
        editBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            openChannelModal(channel.id);
        });
        
        // Delete button
        const deleteBtn = el.querySelector('.delete-channel-btn');
        deleteBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            deleteChannel(channel.id);
        });
        
        DOM.channelsContainer.appendChild(el);
    });
}
