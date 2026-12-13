# Codecs that work

mtx-ui shows what MediaMTX receives, records and plays back. Not every codec and track layout works in every
step, so this page lists what we measured with MediaMTX v1.22.1.

Each combination was published with ffmpeg 6.1.1 over RTSP (TCP), RTMP and SRT (MPEG-TS). The input was a
5-second test pattern with a tone. MediaMTX recorded it in 1-second fMP4 segments, and then we asked for the
recording list and the playback in fMP4 and MP4. We ran 270 combinations twice, and both runs gave the same
outcome for every one.

## How to read the tables

| Result | Meaning |
|---|---|
| **yes** | It publishes, MediaMTX reports every track, the recording keeps every track, and playback plays every track. |
| **lost** | It publishes, but MediaMTX or the recorder drops a track, so some audio or video is missing. |
| **no** | It could not be published: ffmpeg could not send it, or MediaMTX refused it. |

Columns are audio codecs. "no audio" is a video-only stream; "AAC + Opus" is two audio tracks in one stream.

## RTSP

| Video \ audio | AAC | Opus | G.711 A-law | G.711 µ-law | G.722 | MP3 | MP2 | AC-3 | no audio | AAC + Opus |
|---|---|---|---|---|---|---|---|---|---|---|
| H.264 baseline | yes | yes | yes | yes | lost | yes | yes | no | yes | |
| H.264 high (B-frames) | yes | yes | yes | yes | lost | yes | yes | no | yes | yes |
| H.265 | yes | yes | yes | yes | lost | yes | yes | no | yes | |
| VP8 | lost | lost | lost | lost | lost | lost | lost | no | lost | |
| VP9 | yes | yes | yes | yes | lost | yes | yes | no | yes | |
| AV1 | no | no | no | no | no | no | no | no | no | |
| M-JPEG | lost | lost | lost | lost | lost | lost | lost | no | lost | |
| MPEG-4 part 2 | yes | yes | yes | yes | lost | yes | yes | no | yes | |
| MPEG-2 | yes | yes | yes | yes | lost | yes | yes | no | yes | |
| audio only | yes | yes | yes | yes | lost | yes | yes | no | | |

## RTMP

| Video \ audio | AAC | Opus | G.711 A-law | G.711 µ-law | G.722 | MP3 | MP2 | AC-3 | no audio | AAC + Opus |
|---|---|---|---|---|---|---|---|---|---|---|
| H.264 baseline | yes | no | yes | yes | no | yes | no | no | yes | |
| H.264 high (B-frames) | yes | no | yes | yes | no | yes | no | no | yes | no |
| H.265 | yes | no | yes | yes | no | yes | no | no | yes | |
| VP8 | no | no | no | no | no | no | no | no | no | |
| VP9 | yes | no | yes | yes | no | yes | no | no | yes | |
| AV1 | no | no | no | no | no | no | no | no | no | |
| M-JPEG | no | no | no | no | no | no | no | no | no | |
| MPEG-4 part 2 | no | no | no | no | no | no | no | no | no | |
| MPEG-2 | no | no | no | no | no | no | no | no | no | |
| audio only | yes | no | yes | yes | no | yes | no | no | | |

## SRT (MPEG-TS)

| Video \ audio | AAC | Opus | G.711 A-law | G.711 µ-law | G.722 | MP3 | MP2 | AC-3 | no audio | AAC + Opus |
|---|---|---|---|---|---|---|---|---|---|---|
| H.264 baseline | yes | yes | lost | lost | lost | yes | yes | yes | yes | |
| H.264 high (B-frames) | yes | yes | lost | lost | lost | yes | yes | yes | yes | yes |
| H.265 | yes | yes | lost | lost | lost | yes | yes | yes | yes | |
| VP8 | lost | lost | no | no | no | lost | lost | lost | no | |
| VP9 | lost | lost | no | no | no | lost | lost | lost | no | |
| AV1 | lost | lost | no | no | no | lost | lost | lost | no | |
| M-JPEG | lost | lost | no | no | no | lost | lost | lost | no | |
| MPEG-4 part 2 | yes | yes | lost | lost | lost | yes | yes | yes | yes | |
| MPEG-2 | yes | yes | lost | lost | lost | yes | yes | yes | yes | |
| audio only | yes | yes | no | no | no | yes | yes | yes | | |

## What the lost and failed cases have in common

- **AV1** did not publish usefully in any protocol. Over RTSP, MediaMTX rejects the SDP that ffmpeg 6.1 sends
  (`clock rate not found`). Over SRT, only the audio is kept.
- **VP8 and M-JPEG** cannot be recorded. MediaMTX logs `no supported tracks found, skipping recording` for a
  video-only stream. With audio, the recording keeps only the audio, so playback has no video.
- **G.722** over RTSP is not kept in recordings. The stream plays back without it.
- **G.711** is kept, but plays back as 16-bit linear PCM, not as G.711.
- **SRT** drops one of the two tracks in mixed streams. G.711 and G.722 audio is dropped next to H.264, H.265,
  MPEG-4 and MPEG-2 video. VP8, VP9, AV1 and M-JPEG video is dropped next to any audio that publishes.
- **AC-3** over RTSP makes ffmpeg report `400 Bad Request` from MediaMTX. Over RTMP it is not carried at all.
- **MPEG-TS recording** was tried only for the five combinations that fMP4 refused. It recorded none of them.

VP9 over RTSP needs ffmpeg's experimental RTP support, which the test turns on. A camera or encoder that does not
need that flag is not covered by this page.

## Live playback in the browser

The tables above say what MediaMTX does on the server. What a browser can play is a separate question. Two
results from our browser tests with Chromium:

- **H.264 with Opus** plays live over WebRTC and plays back from recordings.
- **VP9 recordings do not play back in Chromium.** MediaMTX v1.22.1 writes the VP9 colour information in the MP4
  it serves with reserved values, and Chromium then decodes no frames. The same file with those values corrected
  plays. Live VP9 over WebRTC is not affected. If you need recordings to play in the browser, prefer H.264.

Other browsers and other codecs were not checked.

## Run the matrix again

The matrix needs a MediaMTX binary and ffmpeg. It is behind a build tag, so `go test ./...` does not run it:

```sh
MTXUI_MEDIAMTX_BIN=/path/to/mediamtx go test -tags codecmatrix -race -count=1 -v -timeout 60m ./internal/compat/codecs/
```

The test prints one row per combination with the publish, track, fMP4 recording, MPEG-TS recording and playback
results. A full run took about four to five minutes on four CPUs with `-race`.

## Left out

- WebRTC (WHIP) publishing: ffmpeg 6.1 has no WHIP muxer, so it was not tested.
- Browser playback of each codec: see the note above.
- Recordings longer than five seconds, retention and deletion, and recordings made while viewers are connected.
- Encrypted RTSP, RTMP and SRT, and hardware encoders.
- Other MediaMTX versions than v1.22.1.
