#!/bin/sh
# Builds the OPAQUE client WebAssembly module and copies the Go runtime glue
# into web/wasm/. Run from the repository root.
set -eu

WASM_DIR=web/wasm
WASM_FILE="$WASM_DIR/opaque.wasm"

mkdir -p "$WASM_DIR"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$WASM_FILE" ./cmd/opaque-wasm
# install, not cp: the source in GOROOT is read-only, and cp cannot overwrite the copy a
# previous run made (seen in CI, where the build runs as a normal user).
install -m 644 "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$WASM_DIR/wasm_exec.js"
gzip -9 -n -k -f "$WASM_FILE"

echo "wasm sizes:"
wc -c "$WASM_FILE" "$WASM_FILE.gz" "$WASM_DIR/wasm_exec.js"
