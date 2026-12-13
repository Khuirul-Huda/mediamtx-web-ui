# mtx-ui: running and securing it

`mtx-ui` is one Go binary. It serves the web UI and the JSON API (`/api/v1`, see
[API.md](API.md)) and talks to a MediaMTX server (tested with v1.22.1). It keeps its
own data (users, sessions, channels, audit log) in one SQLite file in its data
directory.

## Install

Download the archive for your system from the GitHub release page. Each archive holds
`mtx-ui` (`mtx-ui.exe` on Windows), this documentation, `API.md` and the license.
Every release also has `checksums.sha256` and a build-provenance attestation:

```sh
sha256sum -c checksums.sha256 --ignore-missing
gh attestation verify mtx-ui_<version>_linux_amd64.tar.gz --repo Khuirul-Huda/mediamtx-web-playlist
```

Targets: linux, darwin and windows, each for amd64 and arm64. The binaries are
static (no cgo).

## Configure MediaMTX

mtx-ui needs MediaMTX's control API, playback server, WebRTC server and metrics. It
also answers MediaMTX's HTTP authentication callback, so viewers and cameras sign in
to MediaMTX with mtx-ui accounts. In `mediamtx.yml`:

```yaml
api: yes
apiAddress: 127.0.0.1:9997
playback: yes
playbackAddress: 127.0.0.1:9996
metrics: yes
metricsAddress: 127.0.0.1:9998
webrtc: yes
webrtcAddress: :8889

authMethod: http
authHTTPAddress: http://127.0.0.1:8080/api/v1/mtx/auth
authHTTPExclude: []
```

Give mtx-ui a service login for MediaMTX. The password is read only from the
environment, so it never shows in a process list:

```sh
export MTXUI_MTX_USER=mtx-ui
export MTXUI_MTX_PASS='a long random value'
```

The auth callback lets that login do everything. Each mtx-ui user can create a
**streaming password** on the Account page and use it with their user name for RTSP,
WebRTC and HLS. Viewers may read and play back. Operators and admins may also publish.
A streaming password never grants the API, metrics or pprof.

MediaMTX does not write path changes made through its API to `mediamtx.yml`. mtx-ui
therefore keeps channels in its own database and adds them back to MediaMTX every
minute, for example after MediaMTX restarts.

## Run

```sh
mtx-ui --listen 127.0.0.1:8080 --data /var/lib/mtx-ui
```

On first start mtx-ui prints a one-time link:

```
First run: open http://127.0.0.1:8080/#/setup?token=... to create the admin account.
```

Open it to create the first admin. Admins invite other users from the Users page.
Each invite is a link that is valid for 24 hours.

If an admin loses their password, run this on the server:

```sh
mtx-ui users reset --data /var/lib/mtx-ui <name>
```

It prints a new enrolment link and ends that user's sessions.

`mtx-ui version` prints the version.

### Options

Every option can also be set in the environment.

| Flag | Environment | Default | Meaning |
|---|---|---|---|
| `--listen` | `MTXUI_LISTEN` | `127.0.0.1:8080` | address to listen on (`host:port`) |
| `--data` | `MTXUI_DATA` | `./mtx-ui-data` | data directory |
| `--mtx-api` | `MTXUI_MTX_API` | `http://127.0.0.1:9997` | MediaMTX control API |
| `--mtx-playback` | `MTXUI_MTX_PLAYBACK` | `http://127.0.0.1:9996` | MediaMTX playback server |
| `--mtx-webrtc` | `MTXUI_MTX_WEBRTC` | `http://127.0.0.1:8889` | MediaMTX WebRTC server |
| `--mtx-metrics` | `MTXUI_MTX_METRICS` | `http://127.0.0.1:9998` | MediaMTX metrics |
| (none) | `MTXUI_MTX_USER`, `MTXUI_MTX_PASS` | | service login for MediaMTX |
| `--tls-cert`, `--tls-key` | `MTXUI_TLS_CERT`, `MTXUI_TLS_KEY` | | PEM certificate and key for HTTPS |
| `--tls-self-signed` | `MTXUI_TLS_SELF_SIGNED` | off | create and reuse a self-signed certificate in `<data>/tls` |
| `--auth` | `MTXUI_AUTH` | `on` | `off` turns sign-in off |
| `--allow-remote-without-auth` | | off | needed for `--auth=off` on a non-loopback address |
| `--insecure-plain-http` | | off | needed for plain HTTP on a non-loopback address |
| `--trusted-proxy` | `MTXUI_TRUSTED_PROXY` | | CIDRs of reverse proxies whose `X-Forwarded-For` is believed |
| `--auth-callback-from` | `MTXUI_AUTH_CALLBACK_FROM` | loopback only | CIDRs allowed to call the MediaMTX auth callback |

mtx-ui refuses to start when a setting would expose it carelessly. It stops if it
would listen beyond loopback without sign-in, or without TLS, unless you add the
matching opt-in flag. It stops with exit code 2 and a one-line reason.

## Security model

**Passwords never leave the browser.** Sign-in uses OPAQUE (RFC 9807), an augmented
PAKE. The browser runs the OPAQUE client (Go compiled to WebAssembly, in a Web
Worker) and sends only protocol messages. The server stores an OPAQUE record, not a
password hash, and never sees the password, not even during registration. The
password is stretched with Argon2id (64 MiB, 3 passes, 4 lanes) in the browser. The
suite is ristretto255 with SHA-512, and the context string is `mtx-ui/opaque/v1`.

**Transport.** HTTPS is TLS 1.3 only. The preferred key exchange is the hybrid
X25519MLKEM768, then X25519. Clients that support ML-KEM, such as current Chrome,
Firefox and Go, therefore get a key exchange that resists a future quantum computer.
Traffic recorded today cannot be decrypted later that way.

**Sessions.** The cookie is `__Host-mtxui_session` with `HttpOnly`, `Secure` and
`SameSite=Strict`. The server stores only a SHA-256 hash of the token. A session ends
after 1 hour idle or 12 hours in total. A password change ends every session of that
user.

**Requests.** Every state-changing request needs the header `X-MTXUI: 1` and passes
Go's cross-origin protection. Responses carry a strict Content-Security-Policy
(`script-src 'self' 'wasm-unsafe-eval'`, no inline script or style), plus HSTS over
TLS, COOP, CORP, `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: no-referrer`
and a restrictive `Permissions-Policy`.

**Guessing.** Sign-in, setup and enrolment calls are limited per client IP: a burst of
5, then one every 6 seconds. Five started sign-ins for one user lock that user for 15
minutes. For an unknown, disabled or locked user the server answers with a
deterministic fake OPAQUE response, so the messages look the same as for a real user.

**Secrets in views.** MediaMTX config values whose names end in pass, password,
passphrase, secret or token are masked, and so are passwords inside URLs (also in
channel sources). A masked value sent back unchanged is ignored, so saving a form
never overwrites a secret with the mask.

**Audit log.** Sign-ins, user and channel changes, config changes, kicked clients and
refused stream logins (throttled) are recorded, and entries are kept for 180 days.

**Files.** The data directory is created with umask 077. The self-signed key is mode
0600 in a 0700 directory.

### Limits, stated plainly

- **OPAQUE itself is not post-quantum.** Its security rests on ristretto255. No
  post-quantum augmented PAKE is standardised yet. The post-quantum part is the TLS
  key exchange around it.
- **Certificate signatures are classical** (ECDSA P-256 for the self-signed
  certificate, or whatever your CA issues).
- **Over plain HTTP nothing is encrypted.** OPAQUE still keeps the password from being
  sent, but session cookies and video are exposed. Plain HTTP is only allowed on
  loopback unless you opt in.
- **Timing can hint whether a user exists.** The fake response for an unknown user
  takes the same OPAQUE steps, but a real user's sign-in also writes to the database.
  A careful attacker measuring response times may tell the two apart. The rate limit
  slows such probing; it does not remove it.
- **Streaming passwords are bearer secrets.** MediaMTX receives them in the clear over
  RTSP/RTMP unless you enable RTSPS/RTMPS/HTTPS on MediaMTX.

## Build from source

Requires Go (the version in `go.mod` downloads itself) and Node 22 for the web tests.

```sh
sh scripts/build-wasm.sh            # OPAQUE client for the browser -> web/wasm/
go build -o mtx-ui ./cmd/mtx-ui     # embeds web/ into the binary
```

Release archives: `sh scripts/build-release.sh <version> <goos> <goarch> <outdir>`.

## Tests

```sh
go test -race ./...                          # unit and HTTP tests
MTXUI_MEDIAMTX_BIN=$(sh scripts/fetch-mediamtx.sh | tail -n1) \
  go test -run TestReal -v ./...             # against a real MediaMTX (needs ffmpeg)
npm ci && npm run build:wasm && npm run test:wasm
npm run test:web:unit && npm run test:web:e2e   # browser tests against a fake API
```

CI runs all of these, plus `govulncheck`. The release workflow runs them again before
it builds the archives.
