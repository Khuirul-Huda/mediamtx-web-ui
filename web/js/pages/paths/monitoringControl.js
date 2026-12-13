// The Monitoring switch of a managed channel (operator and up). It turns the MediaMTX hooks on or off through
// PUT /channels/{id}/monitoring, and shows the server's reason under the switch when it refuses.
import { h } from '../../lib/dom.js';

/** The path that puts a channel's switch under the server's answer. */
export function monitoringPath(channel) {
  return `/channels/${channel.id}/monitoring`;
}

/** The link from the switch to the Activity page of the channel. */
export function activityLink(channel) {
  return `#/activity?${new URLSearchParams({ path: channel.path })}`;
}

/** Builds the switch for one channel. It reverts the switch and shows the refusal when the server says no. */
export function monitoringControl({ api, channel }) {
  const message = h('p', { class: 'sub', role: 'alert' });
  const input = h('input', { type: 'checkbox', role: 'switch', checked: Boolean(channel.monitored) });
  input.addEventListener('change', async () => {
    message.textContent = '';
    try {
      await api.put(monitoringPath(channel), { enabled: input.checked });
    } catch (err) {
      input.checked = !input.checked;
      message.textContent = err.message;
    }
  });
  return h('div', { class: 'stack' },
    h('label', {}, input, ' Monitoring (connections, viewers and recording segments)'),
    message,
    h('a', { href: activityLink(channel) }, 'Open activity'));
}
