// Notifications page (admin): email, Telegram and Discord cards that send monitoring events. It reads
// GET /notifications and saves each card with PUT /notifications/{card}; Send test uses POST .../test.
import { h } from '../lib/dom.js';
import { pageHeader } from '../shell.js';
import { CARDS } from './notifications/model.js';
import { cardElement } from './notifications/cardForm.js';

const NO_CLEANUP = () => {};
const DROPPED_TEXT = (count) => `${count} messages were dropped because too many were waiting to be sent.`;

/** Loads every card's settings and status, and the dropped count. */
async function loadCards(context, cards, dropped) {
  try {
    const view = await context.api.get('/notifications');
    for (const [name, card] of cards) {
      card.show(view.cards[name]);
    }
    dropped.textContent = view.dropped > 0 ? DROPPED_TEXT(view.dropped) : '';
  } catch (err) {
    context.toast(err.message, 'error');
  }
}

/** Renders the Notifications page. Only admins reach it; the router checks the role. */
export function render(container, context) {
  const cards = new Map(CARDS.map((description) => [description.name, cardElement(description, context)]));
  const dropped = h('p', { class: 'sub', role: 'status' });
  container.replaceChildren(
    pageHeader({ title: 'Notifications', subtitle: 'Send monitoring events by email, Telegram or Discord' }),
    h('div', { class: 'page-body stack' }, dropped, ...[...cards.values()].map((card) => card.el)));
  loadCards(context, cards, dropped);
  return NO_CLEANUP;
}
