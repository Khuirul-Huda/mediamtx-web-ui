# Monitoring and the Activity page

Monitoring records what happens to a channel: when its source connects and disconnects, when a viewer
starts and stops watching, and when a recording segment is written. Each event appears on the channel's
**Activity** page within about a second, with the time and the details MediaMTX gives.

## Turn it on

1. Go to **Channels**, press **Edit** on a channel that mtx-ui manages (one with a source or a record).
2. Switch on **Monitoring**. Press **Open activity** to see the events.

You need the operator role. Turning monitoring off takes the same switch.

To also see every connection on the server, an admin turns on **Connection events** on the **Server**
page. This adds global connect and disconnect events for all connections, not only one channel.

## What mtx-ui adds to MediaMTX

Monitoring sets these keys on the channel's path. Each one runs `curl`, which posts the event to mtx-ui on
`127.0.0.1:9180`:

- `runOnAvailable`, `runOnUnavailable`, `runOnOnline`, `runOnOffline`
- `runOnRead`, `runOnUnread`
- `runOnRecordSegmentCreate`, `runOnRecordSegmentComplete`

Each command carries a token that only mtx-ui can check. In the config views the token shows as `********`.
With **Connection events** on, mtx-ui also sets `runOnConnect` and `runOnDisconnect` in the global config.

mtx-ui writes only keys that are empty. If a key already runs another command, turning monitoring on is
refused and nothing changes. Turning monitoring off clears only the commands mtx-ui wrote, and leaves any
other command alone.

## Before it is switched on

mtx-ui checks that MediaMTX can reach it. It adds a short-lived test path, waits up to five seconds for
MediaMTX to call back, and removes the path again. If nothing arrives, it tries again with a simpler
command. If that also fails, the switch stays off and the page shows:

> MediaMTX could not reach mtx-ui at http://127.0.0.1:9180, or curl is not installed where MediaMTX runs

Check that `curl` is installed on the machine where MediaMTX runs, and that MediaMTX can reach the callback
listener. See [Options](./options) for `--hook-base-url` when MediaMTX reaches mtx-ui by another name.

### MediaMTX in Docker

The official `bluenviron/mediamtx` image has no `curl` (and no shell), so monitoring cannot work with it
as it is: the check above fails with the message shown. Build your own MediaMTX image that adds `curl`, or run
MediaMTX directly on the machine. This also applies to the bundle in [Docker](./docker).

## Restarts

Turning monitoring on restarts the channel's path once, so its publisher reconnects. The **Connection events**
switch reloads MediaMTX, so every connection drops for a moment.

If MediaMTX restarts, mtx-ui restores the monitoring keys on its next check, as it does for the other
settings it changes.

## Details

Events carry the details MediaMTX passes: the source type and id for a source event, and the reader type and
id for a viewer. Segment events carry the segment path, and the duration for a completed segment.

mtx-ui stores events for 30 days and then deletes them.

## Limits

- The query string of a stream is not recorded. MediaMTX gives it to the hook only as a text value that curl
  cannot import when it is empty, so mtx-ui leaves it out.
- The token is not rotated. Changing the hook base URL needs monitoring turned off and on again.
- Turning monitoring on needs a channel mtx-ui manages. A path that MediaMTX configures itself is not changed.
- The Activity page keeps the newest 100 events per page and shows older ones with **Load more**.
- Setting a monitoring key in the channel's extra settings is refused while monitoring is on.
- Connection events need the connections switch on the Server page. They are not stored per channel.

Full `details` for every event need curl 8.3 or later where MediaMTX runs. An older curl still reports
the event, with empty details.
