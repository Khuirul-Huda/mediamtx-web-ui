// ============================================
// Toast: a short notice that slides in and goes away by itself
// ============================================

import DOM from '../config/domElements.js';

const VISIBLE_MS = 3000;

const BASE_CLASSES = 'fixed bottom-6 right-6 glass-panel px-5 py-4 rounded-xl shadow-2xl transform transition-all duration-500 z-50 flex items-center gap-4 border-l-4';
const HIDDEN_CLASSES = ['translate-y-32', 'opacity-0'];
const SHOWN_CLASSES = ['translate-y-0', 'opacity-100'];

// What each kind of notice looks like
const LOOKS = {
    success: { border: 'border-emerald-500', icon: 'fa-solid fa-check text-emerald-400 text-sm' },
    error: { border: 'border-red-500', icon: 'fa-solid fa-triangle-exclamation text-red-400 text-sm' },
    info: { border: 'border-brand-500', icon: 'fa-solid fa-bell text-brand-400 text-sm' },
};

// Only one toast is on screen: a newer one takes over the timer of the one it replaces
let hideTimer = null;

function hideNow() {
    DOM.toast.classList.remove(...SHOWN_CLASSES);
    DOM.toast.classList.add(...HIDDEN_CLASSES);
    hideTimer = null;
}

// `type` is 'success', 'error' or 'info'
export function showToast(title, message, type) {
    if (!DOM.toast) return;

    clearTimeout(hideTimer);

    const look = LOOKS[type];
    DOM.toastTitle.innerText = title;
    DOM.toastMessage.innerText = message;
    DOM.toast.className = `${BASE_CLASSES} ${look.border}`;
    DOM.toastIcon.className = look.icon;

    DOM.toast.classList.add(...SHOWN_CLASSES);

    hideTimer = setTimeout(hideNow, VISIBLE_MS);
}
