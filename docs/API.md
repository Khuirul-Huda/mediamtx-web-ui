# mtx-ui HTTP API (v1)

You do not need this page to use mtx-ui. It is for people who write scripts or other tools that talk to mtx-ui,
and for contributors. The web UI uses exactly this API.

```sh
curl http://127.0.0.1:8080/api/v1/health
# {"status":"ok","version":"1.1.0"}
```

::: info Signing in from a script
Signing in uses OPAQUE, so a script cannot simply send a user name and password. There are no API keys yet.
A script can run next to mtx-ui on the same machine with `--auth=off` on a loopback address. Or it can be a small
Go program inside this repository that signs in with `internal/opaqueclient`, as the tests in `cmd/mtx-ui` do.
:::

All endpoints live under `/api/v1`. Bodies are JSON (`Content-Type:
application/json`) unless noted. Binary values (OPAQUE messages) are base64url
without padding. Times are RFC 3339 strings in UTC.

## Conventions

- **Session:** cookie `__Host-mtxui_session` (HttpOnly, Secure, SameSite=Strict,
  Path=/). The UI never reads it.
- **Unsafe methods** (POST, PATCH, PUT, DELETE) must send the header
  `X-MTXUI: 1` and come from the same origin (checked with `Sec-Fetch-Site` /
  `Origin`). Otherwise: 403 `{"error":"cross-origin request refused"}`.
- **Errors:** `{"error": "<human-readable message>"}` with a status code:
  400 bad input, 401 not signed in, 403 role too low or CSRF, 404, 409 conflict,
  429 rate limited (with `Retry-After`), 502 MediaMTX unreachable or failed
  (message includes what MediaMTX answered), 503 auth busy.
- **Roles:** `viewer` < `operator` < `admin`. Each route below lists the minimum.
- **Auth disabled** (`--auth=off`): every route behaves as if an admin is signed
  in; `GET /auth/state` says `authEnabled:false`.
- All API answers carry `Cache-Control: no-store`.

## Public

| Method | Path | Body | Answer |
|---|---|---|---|
| GET | `/health` | | `{"status":"ok","version":"1.1.0"}` |
| GET | `/auth/state` | | `{"authEnabled":true,"setupRequired":false,"user":{"name":"alice","role":"admin"}\|null}` |
| POST | `/auth/login/start` | `{"username","ke1"}` | `{"flowId","ke2"}` |
| POST | `/auth/login/finish` | `{"flowId","ke3"}` | sets cookie; `{"user":{"name","role"}}`; 401 `invalid username or password` |
| POST | `/auth/logout` | | 204, clears cookie |
| POST | `/auth/setup/start` | `{"token","username","request"}` | `{"flowId","response"}` |
| POST | `/auth/setup/finish` | `{"flowId","record"}` | `{"user":{...}}` (not signed in; log in next) |
| GET | `/auth/enroll?token=` | | `{"username"}` |
| POST | `/auth/enroll/start` | `{"token","request"}` | `{"flowId","response","username"}` |
| POST | `/auth/enroll/finish` | `{"flowId","record"}` | `{"user":{...}}` |
| POST | `/mtx/auth` | MediaMTX HTTP auth body | 200 allow / 401 deny. Served only on the callback listener (`127.0.0.1:9180` by default); the main listener answers 404. Only from allowed IPs (loopback by default). |

`/auth/*` POSTs are rate limited per client IP (10 per minute, burst 5).

## Signed in (viewer)

| Method | Path | Answer |
|---|---|---|
| GET | `/me` | `{"name","role"}` |
| POST | `/me/password/start` | body `{"request"}` -> `{"flowId","response"}`; needs a login in the last 10 minutes, else 401 `sign in again to change your password` |
| POST | `/me/password/finish` | body `{"flowId","record"}` -> 204; ends every session of the user, this one included (cookie cleared): sign in again with the new password |
| POST | `/me/stream-token` | `{"token":"..."}` shown once; use as the password for RTSP/WebRTC/HLS reads with user = your name |
| GET | `/paths` | `{"items":[Path]}` (see below) |
| GET | `/paths/{name...}` | `Path` |
| GET | `/recordings` | `{"items":[{"name","segments":[{"start","duration"}]}]}` |
| GET | `/spans/{name...}?start=&end=` | `{"tolerance":1,"spans":[{"start","end","duration","segments"}]}` (the MediaMTX playback server already joins contiguous segments; mtx-ui also joins entries whose gap is ≤ 1 s) |
| GET | `/playback?path=&start=&duration=&format=fmp4\|mp4` | video stream (proxied from the MediaMTX playback server; `Range` forwarded) |
| POST | `/live/{name...}/whep` | body: SDP offer (`application/sdp`) -> 201 SDP answer, `Location: /api/v1/live/{name}/whep/{session}` |
| PATCH | `/live/{name...}/whep/{session}` | trickle ICE (`application/trickle-ice-sdpfrag`) -> relayed status |
| DELETE | `/live/{name...}/whep/{session}` | relayed status |
| GET | `/events` | `text/event-stream`; event `paths` with data `{"items":[Path]}` on change (polled every 2 s), comment `: ping` every 25 s |
| GET | `/channels` | `{"items":[Channel]}` |

`Path` = `{"name","confName","source":{"type","id"}|null,"available","online",
"onlineTime","recording","tracks":[{"codec"}],"readerCount","inboundBytes",
"outboundBytes","channel":Channel|null}`.

`Channel` = `{"id","name","path","source","description","record","managed",
"createdAt","updatedAt"}`.

## Operator

| Method | Path | Body | Answer |
|---|---|---|---|
| POST | `/channels` | `{"name","path","source","description","record"}` | 201 `Channel`. When `source` is set or `record` is true, mtx-ui adds (or patches) the MediaMTX path config and marks the channel `managed`. |
| PATCH | `/channels/{id}` | any of the fields | `Channel`; managed path config patched to match |
| DELETE | `/channels/{id}` | | 204; a managed path config is deleted from MediaMTX |
| GET | `/clients` | | `{"items":[{"kind","id","created","remoteAddr","state","path","query","userAgent","inboundBytes","outboundBytes"}]}` |
| POST | `/clients/{kind}/{id}/kick` | | 204 |
| DELETE | `/segments/{name...}?start=` | | 204 |

## Admin

| Method | Path | Body | Answer |
|---|---|---|---|
| GET | `/users` | | `{"items":[{"id","name","role","enrolled","disabled","lockedUntil","createdAt"}]}` |
| POST | `/users` | `{"name","role"}` | 201 `{"user":{...},"enrollUrl":"/#/enroll?token=..."}` |
| PATCH | `/users/{id}` | `{"role"}` or `{"disabled":true\|false}` | user |
| POST | `/users/{id}/reset` | | `{"enrollUrl"}` |
| DELETE | `/users/{id}` | | 204 |
| GET | `/audit?before=&limit=&actor=&action=` | | `{"items":[{"id","at","actor","action","target","ip","outcome","detail"}],"next":<id>\|null}` |
| GET | `/server/info` | | `{"mediamtx":{"version","started"},"mtxui":{"version"},"metrics":{"available":true,"inboundBytes","outboundBytes","paths","readers"}}` |
| GET | `/server/config/global` | | MediaMTX global config (as MediaMTX returns it) |
| PATCH | `/server/config/global` | partial config | 204 |
| GET | `/server/config/path-defaults` | | MediaMTX path defaults |
| PATCH | `/server/config/path-defaults` | partial config | 204 |
| GET | `/server/config/paths` | | `{"items":[PathConf]}` |

Every change (sign in/out, setup, enrollment, user and channel changes, kicks,
segment deletes, config patches, stream token rotation, refused MediaMTX auth)
is written to the audit log.

## MediaMTX HTTP auth (`POST /mtx/auth`)

Set in `mediamtx.yml`:

```yaml
authMethod: http
authHTTPAddress: http://127.0.0.1:9180/api/v1/mtx/auth
authHTTPExclude: []
```

Decision:
- user and password equal the service credential mtx-ui uses for MediaMTX
  (`MTXUI_MTX_USER` / `MTXUI_MTX_PASS`) -> allow every action;
- password is a valid stream token of that user (enabled) -> `read` and
  `playback` for every role, `publish` for operator and admin;
  `api`, `metrics`, `pprof` -> deny;
- anything else -> deny (401), audited as `stream.denied` at most once per
  minute per user+IP.
