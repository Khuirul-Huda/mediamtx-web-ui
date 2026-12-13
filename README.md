# MediaMTX Web Playlist

A web page for browsing and playing the recordings of a [MediaMTX](https://mediamtx.org) server, with several
channels in one place. It runs entirely in the browser: pick a channel, pick a day, click a clip.

![Screenshot](./.github/image.png)

## mtx-ui: the full web UI (new in 1.1)

Version 1.1 adds `mtx-ui`, a single Go binary that serves a complete web UI for MediaMTX and is ready to sign
in to:

- **Watch:** live video over WebRTC, and recordings on a day timeline with continuous spans.
- **Paths and channels**, **connected clients** (with kick), **storage per path**, **users and roles**, an
  **audit log**, and **MediaMTX server settings**.
- **Sign-in where the password never leaves the browser** (OPAQUE, RFC 9807), sessions in strict cookies, and
  TLS 1.3 with the hybrid post-quantum key exchange X25519MLKEM768.
- **MediaMTX logins through mtx-ui accounts**: cameras and players use a per-user streaming password.

Download it from the releases page and follow [Getting started](docs/guide/getting-started.md). The guide is also
published as a website, built from [docs/](docs/) with VitePress (`npm run docs:dev` to preview it locally).

The rest of this README describes the original single-page playlist, which is still in this repository and
still works on its own.

## Features

- **Several channels.** Each has a name, a server address and a stream path, and is saved in the browser.
- **Calendar and range.** Click a day, or type a start and an end and press *Apply Filter*.
- **Latency badges.** Every channel is measured when the page opens, so a dead server is visible at once.
- **Privacy mode.** Blurs the paths and addresses on the page, for screenshots and screen sharing.
- **Copy URL and Download** for the clip being played.
- **A layout for small screens.** The browser tests run at desktop size only, so it is the least checked part.

Recordings are listed when you choose a channel or a day and when you press the refresh button. There is no
automatic refresh.

## Quick start

You need Node.js 22 or later for the bundled server. The page itself needs no build, so any static file server
works too (`python3 -m http.server 8000`, for example).

```bash
npm start
```

Open http://localhost:8123. Set `PORT` to change the port, and `HOST` to listen on one address only (by default it
listens on all of them, so a phone on your network can open the page).

`bun run server.js` was the original way to start it. It is not covered by the tests.

### Without a camera

```bash
npm run mock
```

This starts a stand-in for MediaMTX's playback server on port 9996 (`PORT` changes it) with three days of demo
clips for the paths `cam1` and `cam2`. In the page, add a channel with the host `http://localhost:9996` and the
path `cam1`. The clips are listed and the calendar, badges and errors all work, but the "video" the mock
serves is a few placeholder bytes, so a clip will not play.

## Using it

1. Press **Add New Channel** and fill in the **name**, the **server host** (the playback server of MediaMTX, for
   example `http://localhost:9996`) and the **stream path** (`cam1`). **Test Connection** lists today's
   recordings to check the address. **Force MP4 Format** asks the server for MP4 instead of fMP4.
2. Click a channel to select it. Its recordings for the chosen day are listed, newest first.
3. Click a day in the calendar, or set *Start* and *End* and press **Apply Filter**. **Reset to Today** goes back
   to the current day. The end of the range includes its last minute: `10:30` means up to `10:30:59`.
4. Click a clip to play it. **Copy URL** copies its address; **Download** saves it.

A host can be typed without `http://`; it is added. Names must be different from each other, ignoring case.

## What the page needs from your server

The host of a channel must be MediaMTX's **playback** server, and the page must be allowed to call it:

- **CORS.** The page and the server are different origins, so the server must allow the page's origin.
- **The same protocol.** A page served over `https://` cannot call an `http://` server (browsers block mixed
  content). Use `https://` for both, or `http://` for both.
- **No login.** The page cannot send credentials; a server that asks for them answers 401.

It calls two endpoints:

- `GET /list?path=<path>&start=<time>&end=<time>` for the recordings, as UTC times with milliseconds
  (`2026-06-15T00:00:00.000Z`). The answer is a JSON array of `{ "start": "<RFC 3339, microseconds>",
  "duration": <seconds as a number>, "url": "…" }`. A `404` means nothing was recorded in that range.
- `GET /get?path=<path>&start=<start as listed>&duration=<seconds>[&format=mp4]` for the clip itself.

These follow the [MediaMTX playback documentation](https://mediamtx.org/docs/usage/playback) and were checked
against MediaMTX v1.22.1. If a later version changes them, please open an issue.

## When something goes wrong

The list says what happened and what to try:

| Message | Usually means |
| --- | --- |
| Cannot reach the server | The address is wrong, the server is off, the protocol does not match the page's, or CORS blocks the page. |
| The server did not answer in time | A list request waited 30 seconds (5 for a latency badge). |
| The server rejected the request (400) | The path is not configured on that server, or a date is invalid. The server's own words are shown. |
| The server asked for credentials (401) | The server wants a login, which this page cannot give. |
| That does not look like a MediaMTX playback server | The address answers, but not with a list of recordings. Check the host and the port. |
| Pick a start / an end date and time | One of the two date fields is empty. |

A badge reading **N/A** means that server did not answer when it was last measured. Reload the page to measure
every channel again.

## Your data

Channels, the selected channel and the privacy setting are saved in your browser's `localStorage`. The page sends
nothing to any server except the ones you add as channels. It does load Tailwind (CDN), Font Awesome and Google
Fonts from the internet, so it needs a connection to look right; for an offline install, host those files
yourself.

If the saved channels are damaged, the page starts with the usable ones and keeps the original text under the key
`mmtx_channels_corrupt`.

## Development

The code is static ES modules, organised in layers; see [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

```bash
npm test             # unit tests, then browser tests
npm run test:unit    # node:test, no browser (fast)
npm run test:e2e     # Playwright against the page, with a mock MediaMTX
npm run test:coverage
```

The browser tests use Chromium. If Playwright has no browser on your machine yet, run
`npx playwright install chromium` once. They need no internet: the CDN assets are replaced by stubs. See
[CHANGELOG.md](CHANGELOG.md) for what changed in this version.

## Known issues

- Playback is not seekable, because of a limit of the server:
  [bluenviron/mediamtx#4199](https://github.com/bluenviron/mediamtx/issues/4199).
- A channel that is edited while another is selected keeps the latency of its old address until a reload.
- Only Chromium is tested.

## Ideas

- Several instances with a default one.
- A desktop application.

## Notice

This project is not affiliated with the MediaMTX project.

## Contributing

Issues and pull requests are welcome: https://github.com/Khuirul-Huda/mediamtx-web-playlist

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).
