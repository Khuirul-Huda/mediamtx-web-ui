// ============================================
// Player Service
// ============================================

import DOM from '../config/domElements.js';
import appState from '../state/appState.js';
import channelStore from '../state/channels.js';
import { buildStreamUrl } from '../core/mediamtxUrls.js';
import { PRIVACY_BLUR_CLASS } from '../core/privacy.js';
import { showToast } from '../components/toast.js';

// What the player shows before anything is playing (the same texts index.html starts with)
const IDLE_TITLE = 'Waiting for selection...';
const IDLE_DURATION = '00s';
const IDLE_STREAM_URL = '--';
const DOWNLOAD_DISABLED_CLASSES = ['pointer-events-none', 'opacity-50', 'grayscale'];

// The address of the clip is blurred along with the rest while privacy mode is on
export function applyPrivacyToStreamUrl() {
    DOM.videoUrlDisplay.classList.toggle(PRIVACY_BLUR_CLASS, appState.privacyMode);
}

// Play a video recording
export function playVideo(item) {
    const channel = channelStore.current;
    if (!channel) return;
    
    DOM.playerPlaceholder.style.display = 'none';
    
    const streamUrl = buildStreamUrl(channel, item);
    appState.setCurrentStreamUrl(streamUrl);
    
    const recordingDate = new Date(item.start).toLocaleString();
    DOM.videoTitle.innerText = `Recording: ${recordingDate}`;
    DOM.videoDuration.innerText = `${parseFloat(item.duration).toFixed(1)}s`;
    
    // The class goes on before the address does, so it is never on screen unblurred
    applyPrivacyToStreamUrl();
    DOM.videoUrlDisplay.innerText = streamUrl;
    
    DOM.downloadBtn.classList.remove(...DOWNLOAD_DISABLED_CLASSES);

    DOM.mainPlayer.src = streamUrl;
    DOM.mainPlayer.play().catch(console.warn);

    if (window.innerWidth < 1024) {
        window.scrollTo({
            top: 0,
            behavior: 'smooth'
        });
    }
}

// Stop the clip and return to the state the page starts in: nothing is loaded, so nothing can be
// copied or downloaded
export function resetPlayer() {
    DOM.mainPlayer.pause();
    DOM.mainPlayer.removeAttribute('src');
    DOM.mainPlayer.load();

    DOM.playerPlaceholder.style.display = '';
    DOM.videoTitle.innerText = IDLE_TITLE;
    DOM.videoDuration.innerText = IDLE_DURATION;
    DOM.videoUrlDisplay.innerText = IDLE_STREAM_URL;
    DOM.videoUrlDisplay.classList.remove(PRIVACY_BLUR_CLASS);
    DOM.downloadBtn.classList.add(...DOWNLOAD_DISABLED_CLASSES);
    appState.setCurrentStreamUrl('');
}

// Put the address of the clip being played on the clipboard
export function copyStreamUrl() {
    const streamUrl = appState.currentStreamUrl;
    if (!streamUrl) return;

    navigator.clipboard.writeText(streamUrl).then(() => {
        showToast('Copied', 'Stream URL copied to clipboard', 'info');
    });
}

// Download current video
export async function triggerDownload() {
    const currentStreamUrl = appState.currentStreamUrl;
    if (!currentStreamUrl) return;
    
    const btn = DOM.downloadBtn;
    const txt = DOM.downloadText;
    const originalText = "Download";
    
    try {
        btn.disabled = true;
        btn.classList.add('opacity-75', 'cursor-not-allowed');
        txt.innerText = "Connecting...";
        
        const response = await fetch(currentStreamUrl);
        if (!response.ok) throw new Error("Download failed");
        
        const contentLength = response.headers.get('Content-Length');
        const total = contentLength ? parseInt(contentLength, 10) : 0;
        let loaded = 0;
        
        const reader = response.body.getReader();
        const chunks = [];
        
        while (true) {
            const { done, value } = await reader.read();
            if (done) break;
            
            chunks.push(value);
            loaded += value.length;
            
            if (total > 0) {
                const progress = Math.round((loaded / total) * 100);
                txt.innerText = `${progress}%`;
            } else {
                const mb = (loaded / (1024 * 1024)).toFixed(1);
                txt.innerText = `${mb} MB`;
            }
        }
        
        txt.innerText = "Saving...";
        const blob = new Blob(chunks);
        const url = window.URL.createObjectURL(blob);
        
        const a = document.createElement('a');
        a.style.display = 'none';
        a.href = url;
        const timestamp = new Date().toISOString().replace(/[:.]/g, '-');
        a.download = `recording-${timestamp}.mp4`;
        
        document.body.appendChild(a);
        a.click();
        
        window.URL.revokeObjectURL(url);
        document.body.removeChild(a);
        showToast('Success', 'Download complete', 'success');
        
    } catch (error) {
        console.error("Download error:", error);
        showToast('Error', 'Failed to download directly. Opening in new tab.', 'error');
        window.open(currentStreamUrl, '_blank');
    } finally {
        txt.innerText = originalText;
        btn.disabled = false;
        btn.classList.remove('opacity-75', 'cursor-not-allowed');
    }
}
