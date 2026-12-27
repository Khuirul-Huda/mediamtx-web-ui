// Disconnecting one client, after a confirmation. Used by the clients page and the studio.
import { confirmDialog } from '../../lib/dom.js';

const KICK_TITLE = (addr) => `Disconnect ${addr}?`;
const KICK_MESSAGE = 'The client stops now. It can connect again unless its access is removed.';
const KICK_CONFIRM = 'Disconnect client';

/** Asks, then disconnects client. onDone runs after the server has dropped it. */
export function confirmKick({ api, toast, client, onDone }) {
  confirmDialog({
    title: KICK_TITLE(client.remoteAddr),
    message: KICK_MESSAGE,
    confirmLabel: KICK_CONFIRM,
    onConfirm: async () => {
      try {
        await api.post(`/clients/${client.kind}/${client.id}/kick`);
        await onDone();
      } catch (err) {
        toast(err.message, 'error');
      }
    },
  });
}
