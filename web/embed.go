// Package web holds the browser UI that the mtx-ui binary serves. Run
// scripts/build-wasm.sh first so web/wasm/ contains the OPAQUE module.
package web

import "embed"

// Assets is the UI file tree with index.html at its root. Tests and dev
// files under web/test/ are not embedded.
//
//go:embed index.html css js vendor all:wasm
var Assets embed.FS
