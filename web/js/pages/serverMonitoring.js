// The server-wide connections switch (admin): global connect and disconnect events through MediaMTX hooks.
// It reads and writes GET and PUT /server/monitoring, and shows the server's reason when it refuses.
import { h } from '../lib/dom.js';

const MONITORING_PATH = '/server/monitoring';

/** Builds the card. The switch loads its state from the server first. */
export function connectionsCard(api) {
  const message = h('p', { class: 'sub', role: 'alert' });
  const input = h('input', { type: 'checkbox', role: 'switch', 'aria-label': 'Connection events' });
  input.addEventListener('change', async () => {
    message.textContent = '';
    try {
      const state = await api.put(MONITORING_PATH, { connections: input.checked });
      input.checked = state.connections;
    } catch (err) {
      input.checked = !input.checked;
      message.textContent = err.message;
    }
  });
  api.get(MONITORING_PATH).then((state) => {
    input.checked = state.connections;
  }).catch((err) => {
    message.textContent = err.message;
  });
  return h('div', { class: 'card setting-list stack' },
    h('label', {}, input, ' Connection events (every connect and disconnect, server-wide)'),
    h('p', { class: 'sub' }, 'Turning this on reloads MediaMTX, so every connection drops for a moment.'),
    message);
}
