import { test } from 'node:test';
import assert from 'node:assert/strict';
import { buildPayload, cardNamed, eventLabel, isMasked, parseList, sentText, CARDS, MASK } from '../../js/pages/notifications/model.js';

test('parseList splits commas and lines, trims, and drops blanks and repeats', () => {
  assert.deepEqual(parseList(' cam/front, garage\n\ncam/front , '), ['cam/front', 'garage']);
});

test('buildPayload sends the email card with its port as a number and recipients as a list', () => {
  const payload = buildPayload('email', {
    enabled: true, events: ['online'], channels: 'cam',
    host: ' smtp.example.com ', port: '587', security: 'starttls', username: 'mtx', password: MASK,
    from: 'alerts@example.com', to: 'ops@example.com, lead@example.com',
  });

  assert.deepEqual(payload, {
    enabled: true, events: ['online'], paths: ['cam'],
    host: 'smtp.example.com', port: 587, security: 'starttls', username: 'mtx', password: MASK,
    from: 'alerts@example.com', to: ['ops@example.com', 'lead@example.com'],
  });
});

test('buildPayload keeps no channel list when the field is empty', () => {
  const payload = buildPayload('discord', { enabled: false, events: ['online'], channels: '', webhookUrl: 'https://discord.com/api/webhooks/1/x' });

  assert.deepEqual(payload.paths, []);
  assert.equal(payload.webhookUrl, 'https://discord.com/api/webhooks/1/x');
});

test('every secret field of every card is a password input', () => {
  const secrets = CARDS.flatMap((card) => card.fields.filter((field) => field.secret).map((field) => field.type));

  assert.deepEqual(secrets, ['password', 'password', 'password']);
});

test('isMasked recognises only the server mask', () => {
  assert.equal(isMasked(MASK), true);
  assert.equal(isMasked('123:real'), false);
});

test('eventLabel names the known events and passes unknown names through', () => {
  assert.equal(eventLabel('offline'), 'Source disconnected');
  assert.equal(eventLabel('available'), 'available');
});

test('cardNamed finds a card by its API name', () => {
  assert.equal(cardNamed('telegram').title, 'Telegram');
  assert.equal(cardNamed('sms'), undefined);
});

test('sentText says when nothing has been sent', () => {
  assert.equal(sentText(null), 'Nothing sent yet');
  assert.match(sentText('2026-06-01T12:00:00Z'), /^Last sent /);
});
