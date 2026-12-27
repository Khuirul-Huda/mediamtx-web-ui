# Build and test

You need Go and Node 22. Go downloads the exact toolchain version listed in `go.mod` by itself.

## Build

```sh
sh scripts/build-wasm.sh            # the OPAQUE client for the browser, into web/wasm/
go build -o mtx-ui ./cmd/mtx-ui     # one binary with the web UI inside
```

To build the release archive for one target:

```sh
sh scripts/build-release.sh v0.0.1 linux amd64 ./out
```

## Test

```sh
go test -race ./...                 # Go unit and HTTP tests

npm ci
npm run build:wasm
npm run test:wasm                   # the WebAssembly OPAQUE client in Node
npm run test:web:unit               # web UI logic
npm run test:web:e2e                # web UI in Chromium, against a fake API
```

To use a Chromium you already have instead of the one Playwright downloads, set `PW_CHROMIUM_PATH` to its
path; CI does not set it.

### Against a real MediaMTX

These tests start a real MediaMTX and publish a test stream with ffmpeg. They are skipped unless
`MTXUI_MEDIAMTX_BIN` points to a MediaMTX binary:

```sh
export MTXUI_MEDIAMTX_BIN=$(sh scripts/fetch-mediamtx.sh | tail -n1)
go test -run TestReal -v ./...
```

`fetch-mediamtx.sh` downloads the pinned MediaMTX release and checks its checksum.

## Docs

This site is built with VitePress:

```sh
npm run docs:dev      # live preview on http://localhost:5173
npm run docs:build    # static site in docs/.vitepress/dist
```

## What CI checks

Every push runs:

- formatting, `go vet` and `govulncheck`;
- all Go tests, including the real MediaMTX ones;
- the web tests in Chromium;
- the docs build.

Publishing a release or pre-release on GitHub runs the tests again, then builds and uploads the archives for
64-bit Linux, macOS, Windows, FreeBSD, NetBSD and OpenBSD (the list is in `.github/workflows/release.yml`).
