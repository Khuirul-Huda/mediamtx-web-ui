# How it keeps you safe

mtx-ui guards cameras, so it is strict by default. This page explains what it does in plain words, and what it
does **not** protect against.

## Your password is never sent

Most websites send your password to the server, which then checks it against a stored hash. mtx-ui uses
**OPAQUE** ([RFC 9807](https://www.rfc-editor.org/rfc/rfc9807)) instead:

- Your browser and the server run a cryptographic exchange. At the end, both know that you typed the right
  password, but the password itself never leaves your browser. This is true when you sign in, and also when you
  set or change your password.
- The server stores only an OPAQUE record, never the password or a plain hash of it. An attacker cannot
  prepare a table of guesses in advance.
- If someone steals the whole data folder, they can still try guesses offline, one account at a time. Each guess
  costs them a full Argon2id run, so a long password stays out of reach.
- Your browser first stretches the password with Argon2id (64 MiB of memory). This makes each guess expensive.

The OPAQUE code runs in your browser as WebAssembly, in a background worker, so the page stays responsive.

## The connection

- **TLS 1.3 only.** Older TLS versions are refused.
- **Hybrid post-quantum key exchange.** With browsers that support it, the connection key is agreed with
  X25519MLKEM768. Someone who records your traffic today cannot decrypt it later with a quantum computer.

## Sessions

- After sign-in you get a cookie that scripts cannot read and that is never sent to other sites.
- The server keeps only a hash of it, so a stolen database contains no usable sessions.
- You are signed out after 1 hour without activity, and after 12 hours in any case.
- Changing your password signs you out on every device.

## Against attacks from the web

- A strict Content Security Policy only lets the page run its own code, never inline scripts.
- Requests that change something must come from mtx-ui's own pages, so other sites cannot act on your behalf.
- The page cannot be embedded in another site's frame.

## Against password guessing

- Each IP address gets 5 quick sign-in attempts, then one every 6 seconds.
- After 5 attempts on one account, that account is locked for 15 minutes.
- For a name that does not exist, the server answers just like it does for a real account. A wrong name and a
  wrong password look the same from outside.

## Secrets are not shown

Passwords and keys in MediaMTX settings, and passwords inside camera addresses, are shown as `********`. If you
save a form without changing them, the real values are kept.

## A record of what happened

Admins can see an **audit log** with:

- sign-ins and sign-outs;
- user changes;
- channel and setting changes;
- disconnected clients;
- refused stream logins.

Entries are kept for 180 days.

## What it does not protect against

We prefer to be honest about the limits:

- **OPAQUE itself is not post-quantum.** It relies on elliptic-curve cryptography. No post-quantum version of
  OPAQUE is standardised yet. The post-quantum protection is in the HTTPS connection around it.
- **Certificates use classic signatures** (for example ECDSA). A future quantum computer could forge them.
  This needs an active attack at that time; it does not expose traffic recorded today.
- **Plain HTTP protects only the password.** Without HTTPS, sessions and video can be read on the network.
  That is why mtx-ui only allows plain HTTP on loopback unless you opt in.
- **Response times may reveal whether a user name exists.** For a real account the server also updates its
  database. Someone who measures times very carefully might notice the difference. The rate limit slows this
  down but does not prevent it.
- **Streaming passwords travel unencrypted over RTSP and RTMP** unless you enable RTSPS or RTMPS in MediaMTX.
- **The computer running mtx-ui must be trusted.** Anyone with access to its data folder or memory can take
  over the server.
