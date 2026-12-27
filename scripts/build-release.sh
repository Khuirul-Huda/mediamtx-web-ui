#!/bin/sh
# Builds one mtx-ui release archive for a target platform and prints its path.
# Usage: scripts/build-release.sh <version> <goos> <goarch> <outdir>
# Expects web/wasm to be built already (scripts/build-wasm.sh).
set -eu

WASM_FILE=web/wasm/opaque.wasm
PRODUCT_NAME=mtx-ui

die() {
    printf 'build-release: %s\n' "$*" >&2
    exit 1
}

usage() {
    die "usage: scripts/build-release.sh <version> <goos> <goarch> <outdir>"
}

# Sets ext (binary suffix) and archive_ext from the target OS.
choose_formats() {
    case $1 in
        windows) ext=.exe archive_ext=.zip ;;
        linux | darwin | freebsd | netbsd | openbsd) ext= archive_ext=.tar.gz ;;
        *) die "unsupported GOOS: $1" ;;
    esac
}

# Packs the staging directory into an archive and prints its path.
pack() {
    stage_name=$1
    stage_dir=$2
    if [ "$archive_ext" = .zip ]; then
        (cd "$outdir" && rm -f "$stage_name.zip" && zip -qr "$stage_name.zip" "$stage_name")
    else
        tar -czf "$outdir/$stage_name.tar.gz" -C "$outdir" "$stage_name"
    fi
    rm -rf "$stage_dir"
    printf '%s/%s%s\n' "$outdir" "$stage_name" "$archive_ext"
}

main() {
    [ "$#" -eq 4 ] || usage
    version=$1
    goos=$2
    goarch=$3
    outdir=$4

    mkdir -p "$outdir"
    outdir=$(cd "$outdir" && pwd)
    cd "$(dirname "$0")/.."
    [ -f "$WASM_FILE" ] || die "$WASM_FILE is missing; run scripts/build-wasm.sh first"

    choose_formats "$goos"
    CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch \
        go build -trimpath -ldflags "-s -w -X main.version=$version" \
        -o "$outdir/$PRODUCT_NAME$ext" ./cmd/$PRODUCT_NAME

    stage_name=${PRODUCT_NAME}_${version}_${goos}_${goarch}
    stage_dir=$outdir/$stage_name
    rm -rf "$stage_dir"
    mkdir -p "$stage_dir/docs"
    cp "$outdir/$PRODUCT_NAME$ext" "$stage_dir/"
    cp LICENSE README.md "$stage_dir/"
    cp docs/API.md "$stage_dir/docs/"
    pack "$stage_name" "$stage_dir"
}

main "$@"
