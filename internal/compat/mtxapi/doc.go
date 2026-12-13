// Package mtxapi holds compatibility tests that run a real MediaMTX binary and drive every
// control, playback and metrics endpoint it serves through the internal/mtx client. They also
// record how MediaMTX treats configuration that was set outside mtx-ui: YAML, and API writes
// made by other tools.
//
// The tests skip unless MTXUI_MEDIAMTX_BIN points at a MediaMTX binary. They contain no
// production code; the findings are recorded in the facts report that accompanies them.
package mtxapi
