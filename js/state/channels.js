// ============================================
// Saved channels
// ============================================

import { ChannelStore } from '../core/channelStore.js';

// The one store of the page, over the browser's localStorage.
const channelStore = new ChannelStore({ storage: window.localStorage });

export default channelStore;
