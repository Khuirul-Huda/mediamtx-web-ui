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
| POST | `/channels` | `{"name","path","source","description","record","extra"}` | 201 `Channel`. When `source` is set or `record` is true, mtx-ui adds the MediaMTX path config and marks the channel `managed`. A path MediaMTX already has is refused with 409. |
| PATCH | `/channels/{id}` | any of the fields, and `extra` (see below) | `Channel`; managed path config patched to match. A managed channel moved to a path MediaMTX already has is refused with 409. |
| DELETE | `/channels/{id}` | | 204; a managed path config is deleted from MediaMTX |
| PUT | `/channels/{id}/monitoring` | `{"enabled":true\|false}` | `Channel` (with `monitored`). Turning it on probes MediaMTX and writes the monitoring hooks; 409 when a hook key holds another command or the path is missing, 502 when MediaMTX cannot reach mtx-ui, 400 for an unmanaged channel. See [Monitoring](./guide/monitoring). |
| GET | `/activity?path=&event=&before=&limit=` | | `{"items":[{"id","path","event","at","details"}]}`, newest first, at most 100 (`limit` 1 to 100); `before` is an item id |
| GET | `/activity/stream?path=` | | server-sent events: one `activity` event per new monitoring event for `path` |

`Channel` has `extra`: the extra MediaMTX path settings of a managed channel, as `{"<key>": <value>}` with secrets masked. `extra` in a create or update holds the settings to keep; `{}` clears them. A key must be a path default (not `name`, `source` or `record`) and have the same JSON type as its default, else 400. Only an admin may add or change a `runOn...` key or `recordPath` (403 otherwise). Only a managed channel may have extras (400 otherwise).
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
| PATCH | `/server/config/global` | partial config | 204. Each key sent is recorded so it is written back after a MediaMTX restart. A value that is the mask `********` is ignored. |
| GET | `/server/config/path-defaults` | | MediaMTX path defaults |
| PATCH | `/server/config/path-defaults` | partial config | 204 |
| DELETE | `/server/config/global/{key}` | | 204: the key goes back to the value it had before mtx-ui changed it; 404 when mtx-ui has not changed it |
| DELETE | `/server/config/path-defaults/{key}` | | 204; same as above for path defaults |
| GET | `/server/config/overlay` | | `{"items":[{"scope":"global"\|"pathdefaults","name","key","value","base"}]}`: every setting mtx-ui changed, with secrets masked |
| GET | `/server/config/paths` | | `{"items":[PathConf]}` |
| GET | `/server/monitoring` | | `{"connections":true\|false,"mode":"extended\|basic"}` |
| PUT | `/server/monitoring` | `{"connections":true\|false}` | the same body. Turning it on sets `runOnConnect` and `runOnDisconnect` globally and reloads MediaMTX; 409 when either key holds another command. |
| GET | `/notifications` | | `{"dropped":N,"cards":{"email","telegram","discord"}}`; each card is `{"settings","lastError","lastSentAt"}`. Settings carry `enabled`, `events`, `paths`, and the card's fields. Secrets are `********` when set. See [Notifications](./guide/notifications). |
| PUT | `/notifications/{card}` | the card's settings: `enabled`, `events`, `paths`, and the fields (email: `host`, `port`, `security` `starttls`/`tls`/`none`, `username`, `password`, `from`, `to`; telegram: `token`, `chatId`; discord: `webhookUrl`) | the card, as GET answers it. A secret sent as `********` keeps the stored one. 400 with the reason for invalid settings; 404 for an unknown card. Audited as `notify.update`. |
| POST | `/notifications/{card}/test` | | 204 when the test message is sent; 502 with the provider's error (secrets removed); 400 for settings that are not complete; 429 within ten seconds of the last test of the card. |

Every change (sign in/out, setup, enrollment, user and channel changes, kicks,
segment deletes, config patches, stream token rotation, refused MediaMTX auth)
is written to the audit log.

## MediaMTX monitoring hook (`POST /mtx/hook/{event}`)

Called by MediaMTX's curl hooks on the callback listener only. The path is in `?path=` and the token in the `X-MTXUI-Hook` header. A JSON body of text values carries the event's details. Answers 204; 400 for an unknown event or a body that is not JSON; 401 for a wrong token; 404 when monitoring is not on for the path; 413 for a body over 4 KiB.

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
