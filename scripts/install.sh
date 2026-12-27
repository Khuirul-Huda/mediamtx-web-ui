#!/bin/sh
# Builds mtx-ui from this checkout and installs it for the current user. No Docker, no root.
# Usage: sh scripts/install.sh [directory]    (default: $HOME/.local/bin)
set -eu

# The first Go release that downloads the newer toolchain go.mod asks for by itself.
MIN_GO_MINOR=21

die() {
    printf 'install: %s\n' "$*" >&2
    exit 1
}

require_go() {
    command -v go >/dev/null 2>&1 || die "Go is not installed. Get Go 1.$MIN_GO_MINOR or newer: https://go.dev/dl/"
    found=$(cd / && go env GOVERSION)
    minor=$(printf '%s\n' "$found" | sed -n 's/^go1\.\([0-9]*\).*/\1/p')
    [ "${minor:-0}" -ge "$MIN_GO_MINOR" ] || die "$found is too old. Get Go 1.$MIN_GO_MINOR or newer: https://go.dev/dl/"
}

main() {
    target=${1:-$HOME/.local/bin}
    require_go
    # Some Linux packages of Go turn toolchain downloads off.
    export GOTOOLCHAIN="${GOTOOLCHAIN:-auto}"
    mkdir -p "$target"
    target=$(cd "$target" && pwd)
    cd "$(dirname "$0")/.."

    printf 'install: building mtx-ui, this takes a few minutes the first time\n'
    sh scripts/build-wasm.sh >/dev/null
    version=$(git describe --tags --always 2>/dev/null || echo source)
    CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$target/mtx-ui" ./cmd/mtx-ui

    printf 'install: done. Start it with: %s/mtx-ui --data %s/mtx-ui-data\n' "$target" "$HOME"
}

main "$@"
