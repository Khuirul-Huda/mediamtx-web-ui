# Architecture

A static page: `index.html`, `css/styles.css` and ES modules under `js/`. There is no build step and no
framework. The browser loads `js/main.js` as a module and everything else follows from its imports.

## Layers

```
js/
├── main.js            Starts the app and connects the pieces that no component owns
├── core/              Pure logic. No DOM, no network of its own, imports only other core modules
├── state/             What the screen shows right now, and the saved channels
├── services/          Fetch data, draw the lists, drive the player
├── components/        Pieces of the page: calendar, dialog, toast, status bar, privacy toggle, mobile menu
└── config/            References to the elements of index.html
```

The rule that keeps this testable: **`core/` imports only `core/`**. Everything that can be decided without a
page lives there and is unit-tested in Node. The other folders touch the DOM and are covered by browser tests.

### core/

| Module | Decides |
| --- | --- |
| `mediamtxUrls.js` | The addresses of `/list` and `/get`. |
| `mediamtxApi.js` | `listRecordings` and `probeLatency`: one request each, with a time limit, telling the failures apart. |
| `apiError.js` | `ApiError` and its kinds: network, timeout, HTTP, invalid response. |
| `errorMessages.js` | The title and hint shown for an `ApiError`. |
| `channelValidation.js` | What a user may type for a channel: host normalising, names, duplicates. |
| `channelStore.js` | The saved channels and the selection, over anything shaped like `localStorage`. Repairs damaged data. |
| `dateRange.js` | Parsing the two date fields, the bounds of a day, the text for a date field. |
| `calendar.js` | Month arithmetic. |
| `latestOnly.js` | Runs one job at a time so that only the newest counts. |
| `latencyBadge.js` | The class and text of a latency badge. |
| `privacy.js` | The class that blurs what privacy mode hides. |
| `plural.js` | "1 Clip", "2 Clips". |
| `html.js` | An `html` tagged template that escapes what it interpolates. |

### state/

- `channels.js` creates the one `ChannelStore` over `localStorage`.
- `appState.js` holds what the screen shows: the channel being edited, measured latencies, privacy mode, the
  calendar's month and selected day, the address of the clip being played, and the last list of clips (kept so
  that switching privacy mode can redraw it without asking the server again).

### services/ and components/

- `channelService.js` draws the channel list, selects and deletes channels, and measures latencies.
- `recordingService.js` lists the clips of the selected channel for the chosen range and draws them or says why
  there are none.
- `playerService.js` plays a clip, resets the player, copies the address, downloads.
- `components/` has the calendar, the add/edit dialog (with its connection test), the toast, the status bar
  (selected channel, time of the last update, clock), the privacy toggle and the mobile menu.

Modules that draw HTML use the `html` template from `core/html.js`, so channel names and paths reach the page
as text and never as markup.

## Starting up

`initApp` in `main.js` runs when the DOM is ready:

1. Draw the channel list and start measuring every channel's latency.
2. Show today in the calendar and in the two date fields. This asks the server for nothing.
3. Initialise the dialog, the mobile menu and the privacy toggle, and connect the buttons.
4. Subscribe to the channel store: any change redraws the list and the header; a different selected channel, or
   a change to its host, path or MP4 format, also loads its recordings and measures its latency. (Known gap:
   editing a channel that is *not* selected does not measure it again, so its badge keeps the reading of its old
   address until the page is opened again.)
5. Show the selected channel and start the clock.
6. If a channel is selected, ask for its recordings, **once**.
7. Set `data-app-ready` on `<html>`. The browser tests wait for it.

## Asking for recordings

`fetchRecordings` (in `recordingService.js`):

1. No usable channel: forget the last clips and say "No channel selected".
2. Parse the two date fields. A missing date is explained and nothing is requested.
3. Show the loader and call `listRecordings` through a `LatestOnly`. Starting a request aborts the one it replaces,
   and an answer that arrives after a newer request was made is dropped, so a slow answer for the previous
   channel or day cannot replace the current one.
4. Draw the clips, or the reason there are none. A failure shows a title and a hint (`errorMessages.js`) in the
   list and in a toast.

The 30 second limit on a list request and the 5 second limit on a latency probe are plain `setTimeout`s, not
`AbortSignal.timeout`, so the browser tests can drive them with a fake clock.

## Latency badges

Every channel is probed once at startup, each with its own `LatestOnly`, all at the same time, so one silent host
does not delay the others. A probe is a `/list` request for an empty range (start and end are the same
instant). **Any answer counts**, an error status included, because it proves the server is there. A channel shows
`...` until it has been measured, `N/A` if the server did not answer (the connection failed, or nothing came
back within 5 seconds), and `<n>ms` otherwise
(under 100 ms is good, under 300 ms medium, above that bad).

## What MediaMTX answers

Measured against MediaMTX v1.22.1; the mock in `dev/mockMediamtx.js` reproduces it and its own tests pin the
behaviour.

| Request | Answer |
| --- | --- |
| `GET /list?path=p&start=…&end=…`, something recorded | `200`, `[{ "start": "<RFC 3339, microseconds>", "duration": <number of seconds>, "url": "…" }]`. `duration` is a JSON number. |
| the same, nothing recorded in the range | `404` with `{"status":"error","error":"no recording segments found"}`. The app treats this as an empty list. |
| a path that is not configured | `400` with `path 'x' is not configured`. |
| an unparsable date | `400`. |
| `GET /get?path=p&start=…&duration=…` | The clip, streamed. `404` when `start` was 136 µs earlier than the listed value. |

The last row is why the app keeps `start` as the text the server listed and never turns it into a `Date`, which
keeps milliseconds only: a `start` cut to milliseconds was refused. That the player cannot seek is a separate
limit of the server, listed in the README under Known issues.

## Dates and the range

The two date fields hold minutes (`YYYY-MM-DDTHH:mm`, local time). The range sent to the server covers the whole
last minute: `end` becomes the end of its minute, `…:59.999`. Choosing a day, or *Reset to Today*, fills the
fields with `00:00` and `23:59` and loads that day. Instants are sent as UTC (`toISOString()`).

## Saved data

All of it is in `localStorage`:

| Key | Holds |
| --- | --- |
| `mmtx_channels` | The channels: id, name, host, path, MP4 format. |
| `mmtx_current_channel` | The id of the selected channel. |
| `mmtx_privacy_mode` | `"true"` or `"false"`. |
| `mmtx_channels_corrupt` | The original text of anything that could not be loaded. |

The store repairs what it can when it opens: a host without `http://` gets it; text that is not valid JSON, a
value that is not a list, and entries without an id, name, host and path are set aside under
`mmtx_channels_corrupt` and the usable channels are kept. Nothing damaged is deleted. The settings of the first
version of the app (`mmtx_host`, `mmtx_path`, `mmtx_mp4`) become a channel and are then removed.

## Tests

- `tests/unit` runs on `node:test` against `core/` and the dev servers. Fakes stand in for `fetch` and for
  `localStorage`; there are no mocks of the code under test. The range logic is run in five timezones, by
  changing `process.env.TZ`, because a sign error in an offset is invisible in a UTC container.
- `tests/e2e` runs Playwright against the real pages, with a static server and a mock MediaMTX started for each
  worker. Tailwind, Font Awesome and Google Fonts are replaced by stubs, so the suite needs no internet and
  nothing it cannot see is part of a result; a request to any non-loopback address fails the test. Time is
  controlled with Playwright's clock: a fixed date by default, or a paused one (`pausedClock`) for timeouts.
- What the E2E suite cannot see: how the page *looks* (the stubs mean no styles apply, so the specs read class
  names, and on a small screen only which classes the menu and the recordings sheet carry, not whether they
  are on screen), whether a clip actually *plays* (the mock sends placeholder bytes, so the specs check the
  player's `src`, not the picture), real MediaMTX behaviour (the mock follows the measurements above), and any
  browser but Chromium.

### Which spec covers which flow

| Flow | Specs in `tests/e2e` |
|---|---|
| First visit, nothing saved | `boot`, `startup` |
| Add, edit, delete and switch channels | `channels`, `channelDialog`, `selectedChannel`, `hostInput` |
| The channel dialog: defaults, Force MP4, validation, Enter, Escape, test connection | `channelDialog`, `channels`, `hostInput` |
| Browse by day, by month, by manual range | `calendar`, `dateRange` |
| The list of clips, its count, refresh | `recordings`, `statusBar` |
| Play a clip | `playClip`, `recordings` |
| Copy the address, download the file | `copyUrl`, `downloadClip` |
| Privacy mode | `privacy` |
| Failures, slow and stale answers, hosts that stay silent | `requestErrors`, `supersededRequests`, `latency` |
| Saved and damaged data, the first version's settings | `savedData` |
| Notices and the clock | `toast`, `statusBar` |
| Names that look like markup | `markupSafety` |
| The menu and the recordings sheet on a phone | `mobileNavigation` |
| Everything in one visit | `journey` |

## Dev servers

`server.js` serves this folder with the static server in `dev/staticServer.js` (path traversal is refused, only
`GET` and `HEAD` are answered, and no CORS headers are added). `dev/mockDemo.js` starts the mock with demo
clips. Both are for development; the app itself needs only some static file server.
