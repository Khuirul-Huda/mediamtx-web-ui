// Package codecs measures which source codecs and track layouts work end to end through a real MediaMTX:
// publish with ffmpeg over RTSP, RTMP and SRT, then the path's tracks, recording and playback.
//
// The matrix needs a MediaMTX binary and ffmpeg, so its test is behind the codecmatrix build tag:
//
//	MTXUI_MEDIAMTX_BIN=/path/to/mediamtx go test -tags codecmatrix -race -count=1 -v -timeout 60m ./internal/compat/codecs/
//
// Without the tag only the pure table and helper tests run.
package codecs
