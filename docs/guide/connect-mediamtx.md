# Connect MediaMTX

mtx-ui reads paths, recordings and statistics from MediaMTX, and MediaMTX asks mtx-ui who may watch or publish.
For that, change these settings in `mediamtx.yml`:

```yaml
# Let mtx-ui read and change MediaMTX settings
api: yes
apiAddress: 127.0.0.1:9997

# Recorded video and statistics
playback: yes
playbackAddress: 127.0.0.1:9996
metrics: yes
metricsAddress: 127.0.0.1:9998

# Live video in the browser
webrtc: yes
webrtcAddress: :8889

# Ask mtx-ui who may watch or publish
authMethod: http
authHTTPAddress: http://127.0.0.1:9180/api/v1/mtx/auth
authHTTPExclude: []
```

Restart MediaMTX after saving. MediaMTX calls mtx-ui on its callback port, `127.0.0.1:9180` by default. That port
serves only these callbacks over plain HTTP, so the web UI can stay on HTTPS. Change it with `--callback-listen`.

## The service login

mtx-ui signs in to MediaMTX with the login you set in `MTXUI_MTX_USER` and `MTXUI_MTX_PASS`. You do not have to
create it anywhere: MediaMTX asks mtx-ui, and mtx-ui recognises its own login.

The password is read only from the environment, never from a command-line flag, so it does not show up in the
process list.

## Recording

Turn on recording in MediaMTX as usual (`record: yes` for the paths you want), or tick **Record** when you add a
channel on the **Channels** page. To see recordings, open a camera from **Home** and choose **Recordings**.

::: info Why channels are stored in mtx-ui
MediaMTX forgets paths that were added through its API when it restarts. mtx-ui keeps your channels in its own
database and adds them back every minute, so a restart of MediaMTX does not lose them.
:::

## MediaMTX on another machine

Point mtx-ui at it with `--mtx-api`, `--mtx-playback`, `--mtx-webrtc` and `--mtx-metrics`. Allow that machine to
call the auth callback with `--auth-callback-from 192.168.1.20/32` (by default only this computer may). See
[all options](./options).
