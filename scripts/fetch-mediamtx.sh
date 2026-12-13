#!/bin/sh
# Downloads the pinned MediaMTX release for this host, verifies it, and prints
# the absolute path of the mediamtx binary as the last line of stdout.
# Progress and errors go to stderr. The binary is only placed in the cache
# after its archive has passed both checksum checks.
set -eu

DEFAULT_MEDIAMTX_VERSION=v1.22.1
MEDIAMTX_VERSION=${MEDIAMTX_VERSION:-$DEFAULT_MEDIAMTX_VERSION}
RELEASE_URL=https://github.com/bluenviron/mediamtx/releases/download/$MEDIAMTX_VERSION
CACHE_ROOT=.cache/mediamtx

die() {
    printf 'fetch-mediamtx: %s\n' "$*" >&2
    exit 1
}

log() {
    printf 'fetch-mediamtx: %s\n' "$*" >&2
}

# pinned_linux_amd64_digest prints the SHA-256 of the linux_amd64 archive for each version
# that the compatibility matrix (docs/guide/compatibility.md) has tested. Other versions
# have no pin, so the fetch refuses them on linux_amd64.
pinned_linux_amd64_digest() {
    case $1 in
        v1.22.1) echo 654fefeaefacec7af6b439ab918cddef24189111a50a6df23ee29aa0c0c31d13 ;;
        v1.21.4) echo be0c05d9c8af8338116977e7f1c3fcb409fbf882075e5ab075cf8baad76a59d2 ;;
        v1.20.1) echo 81b143f55a5d23d4a8c028d52869c14ea4a59919900528698fcc97a747fd69c6 ;;
        *) return 1 ;;
    esac
}

detect_platform() {
    case $(uname -s) in
        Linux) os=linux ;;
        Darwin) os=darwin ;;
        *) die "unsupported operating system: $(uname -s)" ;;
    esac
    case $(uname -m) in
        x86_64 | amd64) arch=amd64 ;;
        arm64 | aarch64) arch=arm64 ;;
        *) die "unsupported architecture: $(uname -m)" ;;
    esac
    printf '%s_%s\n' "$os" "$arch"
}

sha256_file() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d' ' -f1
    else
        shasum -a 256 "$1" | cut -d' ' -f1
    fi
}

check_sha256_line() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum -c "$1"
    else
        shasum -a 256 -c "$1"
    fi
}

main() {
    cd "$(dirname "$0")/.."
    root=$(pwd)
    platform=$(detect_platform)
    archive=mediamtx_${MEDIAMTX_VERSION}_${platform}.tar.gz
    cache_dir=$CACHE_ROOT/$MEDIAMTX_VERSION/$platform
    binary=$cache_dir/mediamtx

    if [ -x "$binary" ]; then
        log "verified binary already cached"
        printf '%s/%s\n' "$root" "$binary"
        return 0
    fi

    mkdir -p "$cache_dir"
    work=$(mktemp -d "$cache_dir/download.XXXXXX")
    trap 'rm -rf "$work"' EXIT

    log "downloading $archive"
    curl -fsSL -o "$work/$archive" "$RELEASE_URL/$archive" \
        || die "download failed: $RELEASE_URL/$archive"
    curl -fsSL -o "$work/checksums.sha256" "$RELEASE_URL/checksums.sha256" \
        || die "download failed: $RELEASE_URL/checksums.sha256"

    verify_archive "$work" "$archive" "$platform"
    extract_binary "$work" "$archive"
    mv "$work/mediamtx" "$binary"
    chmod 755 "$binary"
    printf '%s/%s\n' "$root" "$binary"
}

verify_archive() {
    dir=$1
    name=$2
    platform=$3
    line=$(awk -v name="$name" '$2 == name || $2 == "*" name' "$dir/checksums.sha256")
    [ -n "$line" ] || die "no checksum listed for $name"
    printf '%s\n' "$line" > "$dir/expected.sha256"
    (cd "$dir" && check_sha256_line expected.sha256 >&2) \
        || die "checksum mismatch for $name"
    if [ "$platform" = linux_amd64 ]; then
        pinned=$(pinned_linux_amd64_digest "$MEDIAMTX_VERSION") \
            || die "no pinned digest for $MEDIAMTX_VERSION on linux_amd64; tested versions are listed in scripts/fetch-mediamtx.sh"
        actual=$(sha256_file "$dir/$name")
        [ "$actual" = "$pinned" ] \
            || die "archive $name does not match the pinned digest"
    fi
}

extract_binary() {
    tar -xzf "$1/$2" -C "$1" mediamtx
}

main "$@"
