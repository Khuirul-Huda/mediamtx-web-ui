# mtx-ui

[![tests](https://github.com/Khuirul-Huda/mediamtx-web-ui/actions/workflows/ci.yml/badge.svg)](https://github.com/Khuirul-Huda/mediamtx-web-ui/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](LICENSE)

(formerly mediamtx-playlist, under heavy development & testing) A secure web UI for [MediaMTX](https://github.com/bluenviron/mediamtx). Watch live and recorded video, manage
paths, users and clients. All of it ships as one small binary. Works with MediaMTX v1.21 and v1.22
([details](docs/guide/compatibility.md)).

![The Watch page playing a live stream](docs/public/screenshot.png)

## Features

- **Live video** over WebRTC, and **recordings** on a day timeline
- **Paths, clients, storage, users, audit log** and **MediaMTX settings** in one place
- **Your password never leaves the browser** (OPAQUE sign-in)
- **TLS 1.3** with post-quantum key exchange (X25519MLKEM768)
- **Secrets encrypted at rest** (AES-256-GCM), with key rotation
- **Respects your `mediamtx.yml`**: changes only what you change, and keeps it across MediaMTX restarts
- **One static binary** for Linux, macOS and Windows, amd64 and arm64, or a Docker image

## Quick start

1. Download `mtx-ui` from the [releases](https://github.com/Khuirul-Huda/mediamtx-web-ui/releases).
2. Add a few lines to `mediamtx.yml` ([which ones](docs/guide/connect-mediamtx.md)).
3. Run it next to MediaMTX:

   ```sh
   export MTXUI_MTX_USER=mtx-ui MTXUI_MTX_PASS='a-long-random-password'
   ./mtx-ui
   ```

4. Open the setup link it prints, and create your admin account.

### With Docker

The image `ghcr.io/khuirul-huda/mediamtx-web-ui` is published with each release, for amd64 and arm64.
Next to a MediaMTX on the same machine:

```sh
curl -fsSLO https://raw.githubusercontent.com/Khuirul-Huda/mediamtx-web-ui/v1.1/deploy/compose.yaml
MTXUI_MTX_PASS='a-long-random-password' docker compose up -d
docker compose logs mtx-ui   # the setup link
```

See [Docker](docs/guide/docker.md) for a bundle that runs MediaMTX too.

## Documentation

[Getting started](docs/guide/getting-started.md) ·
[Docker](docs/guide/docker.md) ·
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

[GPL-3.0](LICENSE). Not affiliated with the MediaMTX project.
