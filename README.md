# mtx-ui

[![tests](https://github.com/Khuirul-Huda/mediamtx-web-ui/actions/workflows/ci.yml/badge.svg)](https://github.com/Khuirul-Huda/mediamtx-web-ui/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](LICENSE)

A secure web UI for [MediaMTX](https://github.com/bluenviron/mediamtx). Watch live and recorded video, manage
paths, users and clients. All of it ships as one small binary.

## Features

- **Live video** over WebRTC, and **recordings** on a day timeline
- **Paths, clients, storage, users, audit log** and **MediaMTX settings** in one place
- **Your password never leaves the browser** (OPAQUE sign-in)
- **TLS 1.3** with post-quantum key exchange (X25519MLKEM768)
- **One static binary** for Linux, macOS and Windows, amd64 and arm64

## Quick start

1. Download `mtx-ui` from the [releases](https://github.com/Khuirul-Huda/mediamtx-web-ui/releases).
2. Add a few lines to `mediamtx.yml` ([which ones](docs/guide/connect-mediamtx.md)).
3. Run it next to MediaMTX:

   ```sh
   export MTXUI_MTX_USER=mtx-ui MTXUI_MTX_PASS='a-long-random-password'
   ./mtx-ui
   ```

4. Open the setup link it prints, and create your admin account.

## Documentation

[Getting started](docs/guide/getting-started.md) ·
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
