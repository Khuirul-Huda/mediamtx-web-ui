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
| `--auth-callback-from` | `MTXUI_AUTH_CALLBACK_FROM` | only this computer may ask who may watch |

## HTTPS

| Flag | Variable |
|---|---|
| `--tls-cert`, `--tls-key` | `MTXUI_TLS_CERT`, `MTXUI_TLS_KEY` |
| `--tls-self-signed` | `MTXUI_TLS_SELF_SIGNED=true` |
| `--trusted-proxy` | `MTXUI_TRUSTED_PROXY` |

See [HTTPS](./https).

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
