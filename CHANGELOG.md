# Changelog

## 0.0.1 (pre-release)

The first version after the single-file original. It fixes the bugs found in a review, adds tests for everything it
touches, and splits the code into layers (see [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)).

### Added: mtx-ui

A single Go binary that serves a full web UI for MediaMTX and the JSON API behind it. The guide (setup, options,
security) is a VitePress site in [docs/](docs/guide/getting-started.md); the API is in [docs/API.md](docs/API.md).

- **Pages:** Home with a live picture of each camera, a studio per camera (live over WHEP, recordings on a day
  timeline, clip export), Channels, Clients, Storage, Users, Audit log, Activity, Notifications, Server settings
  and Account. They work on phones and desktops, in light and dark.
- **[Kiosk](docs/guide/kiosk.md):** a full-window wall of 1, 4, 6 or 9 live cameras, kept in the address.
- **Sign-in with OPAQUE (RFC 9807):** the password never leaves the browser. Argon2id runs in a WebAssembly worker.
  Admins invite users with one-time links, and `mtx-ui users reset` recovers a lost admin.
- **Transport:** TLS 1.3 only, with the hybrid post-quantum key exchange X25519MLKEM768 preferred. You can give
  your own certificate or let it make a self-signed one.
- **Strict defaults:**
  - `__Host-` session cookies; a CSP without inline code; cross-origin protection.
  - Per-IP rate limits and per-user lockout.
  - Secrets masked in every view.
  - Refuses to listen beyond loopback without sign-in or TLS unless told to.
- **MediaMTX authentication through mtx-ui accounts** (`authMethod: http`). Each user can create a streaming
  password.
- **Works next to your `mediamtx.yml`.** mtx-ui changes only the settings you change in it, never takes over a path
  it did not create, and writes its changes back after MediaMTX restarts. Channels can carry extra MediaMTX path
  settings; only an admin may set `runOn...` commands or `recordPath`.
- **Secrets encrypted at rest** with AES-256-GCM, a key check at start, and `mtx-ui secrets rotate`.
- **Monitoring and the Activity page.** Source, viewer and recording events arrive through `curl` hooks with a
  per-path token on a loopback-only port. mtx-ui checks that MediaMTX can reach it before turning monitoring on,
  and never overwrites a hook it did not write.
- **Notifications** by email, Telegram and Discord, each with its own switch, with debounce and retries.
- **Docker image** (distroless, non-root) for amd64 and arm64, with compose files for MediaMTX on the same machine
  and for a bundle that runs MediaMTX too.
- **MediaMTX versions:** v1.22 and v1.21 are supported, v1.20 partly; CI runs the real tests on each. A
  [codec matrix](docs/guide/codecs.md) lists which encoders publish and play.
- **License:** AGPL-3.0, changed from GPL-3.0.
- **`scripts/install.sh`:** builds and installs the web UI from source for the current user, without Docker.
- **Releases** for 64-bit linux, darwin, windows, freebsd, netbsd and openbsd, with `checksums.sha256` and build-provenance
  attestations. They are built from a release or pre-release.
- **Tests against a real MediaMTX** in CI and before every release: OPAQUE setup and sign-in, stream publish and
  read through the auth callback, playback and the API client.

### Fixed

- **Channel names and paths are shown as text.** A name such as `<img src=x onerror=…>` ran script and one with a
  `<` garbled the page. Names, paths and hosts are now escaped everywhere they are drawn.
- **A server host typed without `http://`** (`192.168.1.5:9996`) was saved as typed, broke the next draw of the
  list, and kept the app dead on every visit after. It now gets `http://`. Other schemes, addresses with a login
  in them, and addresses with whitespace are refused with a reason, and the same rules apply to saved data. Test
  Connection also no longer says "successful" for a host it never contacted.
- **Damaged saved data no longer stops the app.** Text that is not valid JSON, a value that is not a list, and
  channels without a usable id, name, host or path are set aside under `mmtx_channels_corrupt`, and the usable
  channels are listed.
- **A deleted channel no longer comes back.** The settings of the first version of the app were never removed
  after they became a channel.
- **The header, the clips and the player follow the selected channel.** Editing the selected channel left the old
  name in the header and the old recordings on screen; deleting the last channel left its clips and their count;
  deleting the selected channel left its clip in the player.
- **The calendar's month buttons skipped months** from the 29th to the 31st: "next" on January 31 went to March,
  and February could not be reached.
- **Failures say what went wrong.** Every failed list showed "Check CORS settings or URL". A path the server does
  not know, a server error, a refused login, and a host that is not MediaMTX now each have their own message, with
  the server's own reason when it gave one. Only "cannot reach the server" still mentions CORS.
- **An empty date field asks for the date** instead of reporting a connection failure, and nothing is requested.
- **A slow answer no longer replaces a newer one.** Switching channel or day quickly could show the clips (or the
  error) of the previous choice, or bring back the clips of a channel just deleted.
- **The last minute of a range was left out.** The range `00:00 – 23:59` was sent as ending at `23:59:00`, so a
  clip that started at `23:59:30` was never listed. The end is now the last instant of its minute
  (`…T23:59:59.999Z` for a whole day).
- **Latency badges.** They were measured one after another with no time limit, so one silent host held up all the
  others. They are measured together and each gives up after 5 seconds (shown as `N/A`). A latency of 0 ms was
  shown as "...".
- **The page asked the server twice** for the first day when it opened on a saved channel. It asks once.
- **"1 Clips" and "Found 1 recordings"** are now "1 Clip" and "Found 1 recording".
- **The clip counter** is reset when a message replaces the list, instead of staying at its last value.
- **Escape on a small screen closed the recordings sheet together with the channel dialog on top of it.** One press
  now closes the dialog and the next closes the sheet.

### Changed

- A list request gives up after 30 seconds instead of waiting for as long as the browser does.
- Channel names must differ **ignoring case**, and the rule now also applies when a channel is edited. The toast
  for a rejected channel is titled "Check the channel".
- Failure toasts are "Could not load recordings" and "Connection test failed".
- *Reset to Today* is a real button, so the keyboard reaches it.
- `server.js` serves only this folder and only to `GET` and `HEAD`, refuses hidden files and `node_modules`, adds
  no `Access-Control-Allow-Origin` header, and runs on Node (Bun is not tested).

### Added

- Unit tests (`node:test`) for the logic in `js/core/`, and browser tests (Playwright) against a mock MediaMTX.
  `npm test` runs both; the browser tests need no internet.
- `npm run mock`: a stand-in for MediaMTX's playback server with demo clips, to try the page without a camera.
- A GitHub Actions workflow that runs the tests.
- `docs/ARCHITECTURE.md`.

### Removed

- The hidden *Config* form in the sidebar and the code behind it, which could never run.
- Inline `onclick` handlers and the functions they forced onto `window`.
- The committed `.backup` files, a duplicated `@keyframes` block, and `js/utils/uiUtils.js` (split into modules
  named for what they do).
- `DEPENDENCY_GRAPH.md` and `js/README.md`, which described files that no longer exist, and the README's claim of
  an "auto-refresh" that the page never had.

### Known issues

- Playback is not seekable (a limit of the server).
- Editing a channel that is not selected does not measure its latency again.
- The clips in the list are `div`s with no tab stop, so a keyboard cannot play one.
- On a small screen the channel menu stays open after a channel is chosen, covering the clips until it is closed.
- Only Chromium is tested, and the tests cannot see how the page looks: Tailwind is replaced by a stub.
