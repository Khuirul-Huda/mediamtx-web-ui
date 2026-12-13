// Pure helpers of the Notifications page: the fields of each card, the event names, and the payload
// that PUT /notifications/{card} takes. No DOM here, so the rules can be tested on their own.

/** The text the server answers in place of a saved secret. Sending it back keeps the stored value. */
export const MASK = '********';

/** The events a card can send, as the server names them, with the words shown on the page. */
export const EVENT_OPTIONS = Object.freeze([
  ['online', 'Source connected'],
  ['offline', 'Source disconnected'],
  ['read', 'Viewer started'],
  ['unread', 'Viewer stopped'],
  ['segment_complete', 'Recording segment complete'],
  ['connect', 'Server connection opened'],
  ['disconnect', 'Server connection closed'],
]);

/** The events a new card sends. */
export const DEFAULT_EVENTS = Object.freeze(['online', 'offline']);

const SECURITY_CHOICES = Object.freeze([
  ['starttls', 'STARTTLS on port 587 (recommended)'],
  ['tls', 'Implicit TLS on port 465'],
  ['none', 'Plain, to this machine only'],
]);

/** The cards in display order. Each names its title and the fields its form shows. */
export const CARDS = Object.freeze([
  {
    name: 'email', title: 'Email',
    fields: [
      { key: 'host', label: 'SMTP server', type: 'text', hint: 'For example smtp.gmail.com' },
      { key: 'port', label: 'Port', type: 'number', hint: '587 with STARTTLS, 465 with implicit TLS' },
      { key: 'security', label: 'Connection', type: 'select', choices: SECURITY_CHOICES },
      { key: 'username', label: 'Username', type: 'text', hint: 'Usually the full email address' },
      { key: 'password', label: 'Password', type: 'password', secret: true, hint: 'For Gmail, an app password' },
      { key: 'from', label: 'From', type: 'text', hint: 'For example mtx-ui <alerts@example.com>' },
      { key: 'to', label: 'To', type: 'text', list: true, hint: 'Separate addresses with commas (up to 10)' },
    ],
  },
  {
    name: 'telegram', title: 'Telegram',
    fields: [
      { key: 'token', label: 'Bot token', type: 'password', secret: true, hint: 'From @BotFather' },
      { key: 'chatId', label: 'Chat id', type: 'text', hint: 'A number such as -1001234567890, or @channelname' },
    ],
  },
  {
    name: 'discord', title: 'Discord',
    fields: [
      { key: 'webhookUrl', label: 'Webhook URL', type: 'password', secret: true, hint: 'https://discord.com/api/webhooks/...' },
    ],
  },
]);

/** The card description with the given name, or undefined. */
export function cardNamed(name) {
  return CARDS.find((card) => card.name === name);
}

/** Splits a comma or line separated text into trimmed, non-empty, unique entries. */
export function parseList(text) {
  const parts = String(text ?? '').split(/[,\n]/).map((part) => part.trim()).filter(Boolean);
  return [...new Set(parts)];
}

/** The words shown for an event name; the raw name when it is not known. */
export function eventLabel(name) {
  return EVENT_OPTIONS.find(([value]) => value === name)?.[1] ?? name;
}

/** True when a value is the mask, which the form sends back unchanged. */
export function isMasked(value) {
  return value === MASK;
}

/**
 * The body of PUT /notifications/{card}. values holds what the form shows: enabled, events (array),
 * channels (text), and the card's own field values as text.
 */
export function buildPayload(card, values) {
  const description = cardNamed(card);
  const payload = {
    enabled: Boolean(values.enabled),
    events: [...values.events],
    paths: parseList(values.channels),
  };
  for (const field of description?.fields ?? []) {
    payload[field.key] = fieldValue(field, values[field.key]);
  }
  return payload;
}

/** Converts one form value to the type the server expects for its field. */
function fieldValue(field, raw) {
  if (field.type === 'number') {
    return Number.parseInt(raw, 10) || 0;
  }
  if (field.list) {
    return parseList(raw);
  }
  return String(raw ?? '').trim();
}

/** The status line under a card: when it last sent, or that it has not sent yet. */
export function sentText(lastSentAt) {
  if (!lastSentAt) {
    return 'Nothing sent yet';
  }
  return `Last sent ${new Date(lastSentAt).toLocaleString()}`;
}
