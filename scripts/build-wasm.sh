#!/bin/sh
# Builds the OPAQUE client WebAssembly module and copies the Go runtime glue
# into web/wasm/. Run from the repository root.
set -eu

WASM_DIR=web/wasm
WASM_FILE="$WASM_DIR/opaque.wasm"

mkdir -p "$WASM_DIR"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$WASM_FILE" ./cmd/opaque-wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$WASM_DIR/wasm_exec.js"
gzip -9 -n -k -f "$WASM_FILE"

echo "wasm sizes:"
wc -c "$WASM_FILE" "$WASM_FILE.gz" "$WASM_DIR/wasm_exec.js"
