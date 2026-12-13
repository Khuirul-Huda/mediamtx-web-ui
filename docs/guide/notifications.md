# Notifications

Notifications send monitoring events to you by email, Telegram or Discord. Each one is a card on the
**Notifications** page, and each card has its own on and off switch. Turn one on, fill in its settings,
and press **Save**. Only admins see the page.

You need [monitoring](./monitoring) on for the channels you want to hear about. Notifications send the
events that monitoring records; without monitoring there is nothing to send.

## What you get

Each card can send these events:

- source connected and source disconnected (the default: these two only)
- viewer started and viewer stopped
- recording segment complete
- server connection opened and server connection closed

A message looks like this:

```text
[mtx-ui] cam/front: source connected (rtspSession)
2026-06-01 12:00:03 UTC
```

Connection events have no channel, so they read `[mtx-ui] server connection opened (rtspConn)`. They are
sent only when the switch **Connection events** is on, which is on the [Server](./monitoring) page.

Under each card, **Only these channels** limits it to the channels you list, separated by commas. Leave
it empty to send for every monitored channel. A card with a channel list does not send server connection
events.

## Turn on email

Email sends through an SMTP server. Gmail is the common case.

1. For Gmail, turn on 2-step verification for your Google account, then create an **app password** at
   Google Account > Security > App passwords. Use that password, not your Google password.
2. On the **Notifications** page, switch on **Email** and fill in:
   - **SMTP server**: for Gmail, `smtp.gmail.com`
   - **Port** and **Connection**: `587` with **STARTTLS** (the usual choice), or `465` with **Implicit TLS**
   - **Username** and **Password**: your address and the app password
   - **From** and **To**: the sender and up to 10 recipients, separated by commas
3. Press **Save**, then **Send test**.

mtx-ui always checks the server's certificate. A login is sent only after the connection is encrypted.
Plain SMTP with no encryption is allowed only when the server is on the same machine (`localhost` or
`127.0.0.1`), for a local mail relay.

## Turn on Telegram

1. In Telegram, open **@BotFather**, send `/newbot`, and follow the steps. It gives you a bot **token**
   that looks like `123456:ABC-def...`. Keep it private.
2. Start a chat with your new bot, or add it to a group or channel, and send it a message.
3. Find the chat id. Open `https://api.telegram.org/bot<YOUR_TOKEN>/getUpdates` in a browser and look for
   `"chat":{"id":`. A group id is negative, such as `-1001234567890`. You can also use a public channel's
   name, such as `@mychannel`.
4. On the **Notifications** page, switch on **Telegram**, paste the token and the chat id, press **Save**,
   then **Send test**.

## Turn on Discord

1. In Discord, open the server, then **Server Settings** > **Integrations** > **Webhooks** > **New Webhook**.
2. Pick the channel the messages go to, then **Copy Webhook URL**.
3. On the **Notifications** page, switch on **Discord**, paste the URL, press **Save**, then **Send test**.

The URL must start with `https://discord.com/api/webhooks/` or `https://discordapp.com/api/webhooks/`.
Anyone with the URL can post to the channel, so keep it private.

## Test a card

**Send test** sends a test message now, with the settings you saved. The message is sent once, without the
debounce and without retries. If it fails, the card shows the provider's error. Secrets are never shown in
it. You can press **Send test** once every ten seconds for each card.

## How messages are sent

- **Repeats are held back.** The same card, channel and event, repeated within 60 seconds, is sent once.
  The next message after that window says how many were held back, as in `(and 3 more)`.
- **Failed sends are retried.** A send that fails because of a network error, a rate limit, or a server
  error is tried again after 2, 10 and 30 seconds. If the provider asks for a longer wait with
  `Retry-After`, mtx-ui waits up to one minute. Other errors, such as a wrong password or an unknown chat,
  are not retried. Then the card shows the last error.
- **A full queue drops the oldest message.** mtx-ui holds up to 256 messages waiting to be sent. When the
  queue is full, the oldest one is dropped, and the page shows how many were dropped.
- **Sending never slows monitoring.** Events are queued at once and sent in the background.

The page shows, for each card, the time of the last successful send and the last error.

## Privacy

Messages carry only:

- the channel path and the event name
- the source or viewer type, such as `rtspSession`, or the connection type
- the segment duration, for a completed recording segment
- the time, in the time zone of the machine mtx-ui runs on (UTC in Docker)

Messages never carry the query string of a stream, a segment's file path, a bot token, a webhook URL, a
cookie, or the monitoring hook token.

Your secrets are stored sealed in the database, with the same key as the other secrets that mtx-ui keeps.
The page shows a saved password, token or webhook URL as `********`. Saving the page without changing that
field keeps the saved value. Changes are written to the audit log by card name only; the values are not.

## Limits

- An email has at most 10 recipients.
- A Discord message is cut to 2000 characters, and a Telegram message to 4096.
- Each card sends to one destination: one SMTP server, one chat, or one webhook.
- The queue and the debounce are kept in memory. A restart clears them, so messages waiting to be sent
  at that moment are lost.
- Notifications are not stored. Use the **Activity** page for the history.
