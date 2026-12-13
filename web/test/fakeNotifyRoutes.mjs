// In-memory notification cards for the fake API. Shapes as in docs/API.md. Used by fakeApi.mjs.
const NO_CONTENT = 204;
const MASK = '********';
const CARD_NAMES = ['email', 'telegram', 'discord'];
const SECRET_FIELDS = { email: ['password'], telegram: ['token'], discord: ['webhookUrl'] };
const FAILING_HOST = 'fail.example';
const TELEGRAM_TOKEN = /^\d+:[A-Za-z0-9_-]+$/;

const reply = (status, body) => ({ status, body });

function seedCard(card) {
  const base = { enabled: false, events: ['online', 'offline'], paths: [] };
  const fields = {
    email: { host: '', port: 587, security: 'starttls', username: '', password: '', from: '', to: [] },
    telegram: { token: '', chatId: '' },
    discord: { webhookUrl: '' },
  }[card];
  return { settings: { ...base, ...fields }, lastError: '', lastSentAt: null };
}

/** The notification part of a fresh fake state: three cards and no dropped messages. */
export function notifySeed() {
  return { notifications: { dropped: 0, cards: Object.fromEntries(CARD_NAMES.map((name) => [name, seedCard(name)])) } };
}

/** The settings as GET answers them: every stored secret masked. */
function masked(settings, card) {
  const copy = { ...settings };
  for (const field of SECRET_FIELDS[card]) {
    if (copy[field]) {
      copy[field] = MASK;
    }
  }
  return copy;
}

function cardView(state, card) {
  const stored = state.notifications.cards[card];
  return { settings: masked(stored.settings, card), lastError: stored.lastError, lastSentAt: stored.lastSentAt };
}

function getNotifications(state) {
  const cards = Object.fromEntries(CARD_NAMES.map((name) => [name, cardView(state, name)]));
  return reply(200, { dropped: state.notifications.dropped, cards });
}

/** A secret the form sent back as the mask keeps the stored value; any other value replaces it. */
function keepSecrets(card, previous, incoming) {
  const kept = { ...incoming };
  for (const field of SECRET_FIELDS[card]) {
    if (kept[field] === MASK) {
      kept[field] = previous[field];
    }
  }
  return kept;
}

/** The checks the real server makes that a form can trip over; the fake checks the same ones. */
function problemWith(card, settings) {
  if (settings.events.length === 0) {
    return 'choose at least one event';
  }
  if (card === 'telegram' && !TELEGRAM_TOKEN.test(settings.token)) {
    return 'telegram: the bot token must look like 123456:ABC-def, as @BotFather gives it';
  }
  return null;
}

function putNotification(state, card, body) {
  if (!CARD_NAMES.includes(card)) {
    return reply(404, { error: 'unknown notification card' });
  }
  const previous = state.notifications.cards[card].settings;
  const settings = keepSecrets(card, previous, body);
  const problem = problemWith(card, settings);
  if (problem) {
    return reply(400, { error: problem });
  }
  state.notifications.cards[card] = { ...state.notifications.cards[card], settings };
  return reply(200, cardView(state, card));
}

function testNotification(state, card) {
  const stored = state.notifications.cards[card];
  if (!stored) {
    return reply(404, { error: 'unknown notification card' });
  }
  if (card === 'email' && stored.settings.host === FAILING_HOST) {
    stored.lastError = 'provider answered HTTP 535: authentication failed';
    return reply(502, { error: stored.lastError });
  }
  stored.lastError = '';
  stored.lastSentAt = new Date().toISOString();
  return reply(NO_CONTENT, null);
}

// [method, path pattern, minRole, handler(state, request)], as in fakeApi.mjs
export const NOTIFY_ROUTES = [
  ['GET', /^\/notifications$/, 'admin', (s) => getNotifications(s)],
  ['PUT', /^\/notifications\/([^/]+)$/, 'admin', (s, req) => putNotification(s, req.match[1], req.body)],
  ['POST', /^\/notifications\/([^/]+)\/test$/, 'admin', (s, req) => testNotification(s, req.match[1])],
];
