# MediaMTX versions

mtx-ui talks to MediaMTX through its API, so the MediaMTX version matters. This page lists the versions we
test, what works in each, and what mtx-ui does when it meets another version.

CI runs the real MediaMTX tests against each version below. Each test starts a real MediaMTX, so the results
come from MediaMTX itself, not from a mock.

## Supported versions

| MediaMTX | Status | Connecting and the API | Sign-in through mtx-ui | Live | Recordings and playback | Hooks |
|---|---|---|---|---|---|---|
| v1.22.1 (default) | Supported | 27 of 27 | 1 of 1 | 6 of 6 | 3 of 3 | 18 of 18 |
| v1.21.4 | Supported | 25 of 27 | 1 of 1 | 6 of 6 | 3 of 3 | 18 of 18 |
| v1.20.1 | Partly works | 20 of 27 | 1 of 1 | 0 of 6 | 2 of 3 | 18 of 18 |

Each cell is the number of tests that passed. The areas mean:

- **Connecting and the API**: reading and changing MediaMTX settings and paths through mtx-ui, and reapplying
  them after a restart.
- **Sign-in through mtx-ui**: MediaMTX asks mtx-ui whether a viewer or publisher may use a stream.
- **Live**: listing the clients connected to a path and disconnecting them.
- **Recordings and playback**: listing, playing and deleting recorded segments.
- **Hooks**: the `runOn*` commands, run the way MediaMTX runs them.

Versions older than v1.20 and newer than v1.22.1 are **not tested**.

## What differs on older versions

- **v1.21.4** behaves like v1.22.1 for everything mtx-ui uses. Two checks differ only in detail: one test expects
  the release name v1.22.1, and MediaMTX words the error for a bad source differently. It still rejects it.
- **v1.20.1** has no path defaults API, so mtx-ui cannot read or change path defaults, and extra settings on a
  channel cannot be checked. It has no connection list and kick routes, so the Live area shows no connected
  clients and cannot disconnect them. Deleting a recording segment also fails. Sign-in, listing and playing
  recordings, and hooks passed their tests. We did not run the browser tests on this version.

## The version warning

When mtx-ui starts, it reads the MediaMTX version once and writes it to the log. If the version is not a
supported one, it also writes a warning:

```
level=WARN msg="MediaMTX version is not fully supported by this mtx-ui; see the MediaMTX versions page of the docs" version=v1.20.1 supported="1.22, 1.21"
```

mtx-ui keeps running after the warning. If MediaMTX does not answer at startup, mtx-ui logs
`MediaMTX version unknown` and keeps starting. mtx-ui checks the version after its own callback port is open,
because MediaMTX asks that port whether mtx-ui may use its API.

## Check your version

With MediaMTX running on the same machine with its default API port:

```sh
curl http://127.0.0.1:9997/v3/info
```

The `version` field is the MediaMTX version, for example `"v1.22.1"`. If your MediaMTX asks for a login here,
add `-u user:password`.

## Tests skipped on some versions

A test is skipped on a version only when that MediaMTX lacks what the test checks. Each skip is listed in the
CI job `mediamtx-versions`.

**v1.21.4**

| Test | Reason |
|---|---|
| `TestInfoReportsTheReleaseUnderTest` | The test expects the release name v1.22.1. |
| `TestInvalidConfigValueIsRejectedWithMediaMTXsMessage` | MediaMTX rejects the bad source with HTTP 400, but its message text differs. |

**v1.20.1**

| Test | Reason |
|---|---|
| `TestRealReapplyRestoresChannelAndGlobalChangesAfterRestart` | The path defaults API is not found (HTTP 404). |
| `TestRealMediaMTXReportsPublishedPathAndClient` | The connection list route is not found. |
| `TestRealMediaMTXKickDisconnectsPublisher` | The connection list and kick routes are not found. |
| `TestClientsListsTheRTSPAndRTMPPublishersOnTheirPaths` | The connection list route is not found. |
| `TestConnectionListRoutesAnswerForEveryEnabledProtocol` | The connection list routes return 404. |
| `TestKickDisconnectsARealPublisher` | The kick route is not found. |
| `TestKickEndpointExistsForEveryConnectionKind` | The kick routes are not found. |
| `TestPathConfigRoundTripKeepsEveryKeyWithItsValue` | The path defaults API is not found. |
| `TestPathConfigPatchChangesOnlyTheGivenKey` | The path defaults API is not found. |
| `TestPathDefaultsPatchChangesOnlyTheGivenField` | The path defaults API is not found. |
| `TestPathDefaultsPatchKeepsOtherFieldsAndRestartRestoresTheYAMLValue` | The path defaults API is not found. |
| `TestRecordingsListGetPlaybackAndDeleteWorkTogether` | Deleting a recording segment is not found. |
| `TestInfoReportsTheReleaseUnderTest` | The test expects the release name v1.22.1. |
| `TestInvalidConfigValueIsRejectedWithMediaMTXsMessage` | MediaMTX rejects the bad source with HTTP 400, but its message text differs. |

## Limits

- We test only the versions in the table, on Linux amd64. A version that is not listed may work, but we have not
  checked it.
- A passing cell says what the tests checked, not everything MediaMTX can do.
- To run the same tests yourself, set `MEDIAMTX_VERSION`, for example
  `MEDIAMTX_VERSION=v1.21.4 sh scripts/fetch-mediamtx.sh`, then follow the development guide. On Linux amd64 the
  script only accepts the versions in this table, because it checks each download against a digest we pinned.
