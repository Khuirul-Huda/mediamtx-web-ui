# mtx-ui

[![tests](https://github.com/Khuirul-Huda/mediamtx-web-ui/actions/workflows/ci.yml/badge.svg)](https://github.com/Khuirul-Huda/mediamtx-web-ui/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/license-AGPL--3.0-blue.svg)](LICENSE)

> [!WARNING]
> **Under development, but usable.** This project (formerly mediamtx-playlist) is still changing: screens, options
> and behaviour can differ between versions. Try it on your own setup before you rely on it, and back up its data
> folder before you upgrade.

A secure web UI for [MediaMTX](https://github.com/bluenviron/mediamtx). Watch live and recorded video, manage
channels, users and clients. All of it ships as one small binary. Works with MediaMTX v1.21 and v1.22
([details](docs/guide/compatibility.md)).

![The home screen with a live camera and a picture of every channel](docs/public/screenshot.png)

## Screenshots

The pictures show the current source code with generated test video and made-up camera names. A published release
can look different.

| Live view | Recordings and clip export |
|---|---|
| ![One camera live, with its controls, viewers and events](docs/public/screenshots/studio.jpg) | ![The recordings timeline with a clip marked](docs/public/screenshots/recordings.jpg) |
| **Kiosk wall** | **Channels** |
| ![Six cameras filling the window](docs/public/screenshots/kiosk.jpg) | ![A card for every channel](docs/public/screenshots/channels.jpg) |

![The home screen in the dark theme](docs/public/screenshots/home-dark.jpg)

<p>
  <img src="docs/public/screenshots/phone-home.jpg" width="240" alt="Home screen on a phone">
  <img src="docs/public/screenshots/phone-studio.jpg" width="240" alt="A camera on a phone">
  <img src="docs/public/screenshots/phone-kiosk.jpg" width="240" alt="Kiosk wall on a phone">
</p>

## Features

- **Live video** over WebRTC, and **recordings** on a day timeline with clip export
- **[Kiosk wall](docs/guide/kiosk.md)** of up to nine cameras, kept in the address so a reload shows the same wall
- **Channels, clients, storage, users, audit log** and **MediaMTX settings** in one place
- **Your password never leaves the browser** (OPAQUE sign-in)
- **TLS 1.3** with post-quantum key exchange (X25519MLKEM768)
- **Secrets encrypted at rest** (AES-256-GCM), with key rotation
- **Respects your `mediamtx.yml`**: changes only what you change, and keeps it across MediaMTX restarts
- **One static binary** for Linux, macOS, Windows and the BSDs (64-bit), or a Docker image

## Quick start: web UI only, without Docker

For a MediaMTX you already run on the same machine (Linux or macOS). You need git and
[Go](https://go.dev/dl/) 1.21 or newer.

1. Build and install `mtx-ui` into `~/.local/bin`:

   ```sh
   git clone https://github.com/Khuirul-Huda/mediamtx-web-ui.git
   cd mediamtx-web-ui
   sh scripts/install.sh
   ```

2. Turn on these two settings in `mediamtx.yml`, then restart MediaMTX:

   ```yaml
   api: yes
   playback: yes
   ```

3. Start it, open the setup link it prints, and create your admin account:

   ```sh
   ~/.local/bin/mtx-ui --data ~/mtx-ui-data
   ```

`mtx-ui` listens on this computer only. To open it from a phone or another PC, turn on
[HTTPS](docs/guide/https.md).

With MediaMTX's default settings, its accounts stay as they are: whoever can reach MediaMTX can still watch and
publish there directly, and the `mtx-ui` sign-in protects only the web UI. To have MediaMTX check `mtx-ui` accounts
too, follow [Connect MediaMTX](docs/guide/connect-mediamtx.md).

## Full setup

The releases so far are pre-releases. If the releases page is empty, build from source as above.

1. Download `mtx-ui` from the [releases](https://github.com/Khuirul-Huda/mediamtx-web-ui/releases).
2. Add a few lines to `mediamtx.yml` ([which ones](docs/guide/connect-mediamtx.md)).
3. Run it next to MediaMTX:

   ```sh
   export MTXUI_MTX_USER=mtx-ui MTXUI_MTX_PASS='a-long-random-password'
   ./mtx-ui
   ```

4. Open the setup link it prints, and create your admin account.

### With Docker

The image `ghcr.io/khuirul-huda/mediamtx-web-ui` is published with each release, for amd64 and arm64. A
pre-release does not move the `latest` tag, so the compose files name the version. Next to a MediaMTX on the same machine:

```sh
curl -fsSLO https://raw.githubusercontent.com/Khuirul-Huda/mediamtx-web-ui/main/deploy/compose.yaml
MTXUI_MTX_PASS='a-long-random-password' docker compose up -d
docker compose logs mtx-ui   # the setup link
```

See [Docker](docs/guide/docker.md) for a bundle that runs MediaMTX too.

## Documentation

[Getting started](docs/guide/getting-started.md) ·
[Docker](docs/guide/docker.md) ·
[Kiosk](docs/guide/kiosk.md) ·
[Existing MediaMTX settings](docs/guide/existing-config.md) ·
[MediaMTX versions](docs/guide/compatibility.md) ·
[Options](docs/guide/options.md) ·
[HTTPS](docs/guide/https.md) ·
[Security](docs/guide/security.md) ·
[API](docs/API.md)

## Development

```sh
sh scripts/build-wasm.sh && go build ./cmd/mtx-ui
go test ./...
```

See [Build and test](docs/contributing/development.md) for the browser tests and the tests against a real
MediaMTX.

The original single-page playlist is still here: see [Classic playlist](docs/classic.md).

## License

[AGPL-3.0](LICENSE). Not affiliated with the MediaMTX project.
