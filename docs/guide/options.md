# All options

Every option is a command-line flag, and most can also be set as an environment variable. Flags win over
variables.

## Where to listen and keep data

| Flag | Variable | Default |
|---|---|---|
| `--listen` | `MTXUI_LISTEN` | `127.0.0.1:8080` |
| `--data` | `MTXUI_DATA` | `./mtx-ui-data` |

The data folder holds a single SQLite file with users, sessions, channels and the audit log, plus the
self-signed certificate if you use one. Only the owner can read it. Back it up like any other database.

## MediaMTX

| Flag | Variable | Default |
|---|---|---|
| `--mtx-api` | `MTXUI_MTX_API` | `http://127.0.0.1:9997` |
| `--mtx-playback` | `MTXUI_MTX_PLAYBACK` | `http://127.0.0.1:9996` |
| `--mtx-webrtc` | `MTXUI_MTX_WEBRTC` | `http://127.0.0.1:8889` |
| `--mtx-metrics` | `MTXUI_MTX_METRICS` | `http://127.0.0.1:9998` |
| | `MTXUI_MTX_USER`, `MTXUI_MTX_PASS` | the service login, see [Connect MediaMTX](./connect-mediamtx) |
| | `MTXUI_MTX_PASS_FILE` | the service password read from a file (one trailing newline removed); not together with `MTXUI_MTX_PASS` |
| `--callback-listen` | `MTXUI_CALLBACK_LISTEN` | `127.0.0.1:9180` |
| `--hook-base-url` | `MTXUI_HOOK_BASE_URL` | `http://` plus `--callback-listen`; the base URL that monitoring hooks post to, for example `http://mtx-ui.internal:9180`. Only `http://` or `https://`, a host and a port, no path, spaces or quotes. See [Monitoring](./monitoring) |
| `--auth-callback-from` | `MTXUI_AUTH_CALLBACK_FROM` | only this computer may ask who may watch |

MediaMTX calls mtx-ui on the callback listener. It is plain HTTP and serves only `/api/v1/mtx/*`; the web UI
address does not serve those paths. A callback listener on a network address needs `--auth-callback-from`, and it
must not use the same address as `--listen`.

## HTTPS

| Flag | Variable |
|---|---|
| `--tls-cert`, `--tls-key` | `MTXUI_TLS_CERT`, `MTXUI_TLS_KEY` |
| `--tls-self-signed` | `MTXUI_TLS_SELF_SIGNED=true` |
| `--trusted-proxy` | `MTXUI_TRUSTED_PROXY` |

See [HTTPS](./https).

## Secrets at rest

Camera URLs (they can contain passwords) and the sign-in keys are stored sealed in the database. The key comes from,
in order:

| Source | Set with |
|---|---|
| a key file | `--secret-key-file` or `MTXUI_SECRET_KEY_FILE` |
| the environment | `MTXUI_SECRET_KEY` (the base64 key itself) |
| `secret.key` in the data folder | created on first run, owner-only, and reused |

The key is 32 random bytes in base64. A key file that other users can read is refused (`chmod 600` it). Give the key
once: a file and `MTXUI_SECRET_KEY` together is an error. A key file outside the data folder, for example a Docker
secret, is stronger than the `secret.key` next to the database, and mtx-ui says so at startup.

If the key does not match the database, mtx-ui refuses to start and does not change the data.

To change the key, run `mtx-ui secrets rotate [--data DIR] [--secret-key-file FILE] --new-key-file FILE`. It
re-seals everything in one transaction and then prints what to change: point `--secret-key-file` at the new file,
or replace `<data>/secret.key` with it. It refuses while mtx-ui is running on the same data folder.
Step by step: [Encrypted secrets](./encryption).

## Sign-in

| Flag | Variable | Default |
|---|---|---|
| `--auth` | `MTXUI_AUTH` | `on` |

`--auth=off` turns sign-in off, so everyone who can reach mtx-ui is an admin. Use it only on a machine that
nobody else can reach.

## Safety switches

mtx-ui refuses to start with settings that would expose it by accident, and tells you why:

| You want | You must add |
|---|---|
| sign-in off on a network address | `--allow-remote-without-auth` |
| plain HTTP on a network address | `--insecure-plain-http` |

## Commands

| Command | What it does |
|---|---|
| `mtx-ui` | runs the server |
| `mtx-ui version` | prints the version |
| `mtx-ui users reset [--data DIR] <name>` | prints a new invite link for a user and signs them out |
| `mtx-ui secrets rotate [--data DIR] [--secret-key-file FILE] --new-key-file FILE` | re-seals the database under a new key |
| `mtx-ui healthcheck` | exits 0 when the local server answers its health endpoint, for a Docker `HEALTHCHECK`; takes the same flags as `serve` and checks the certificate, never skips it |
