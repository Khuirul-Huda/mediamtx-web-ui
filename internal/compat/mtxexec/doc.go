// Package mtxexec holds compatibility tests that run a real MediaMTX binary to establish how
// it executes hook commands (runOn* options): argument splitting, variable expansion, which
// hooks fire, signal handling, failure and restart behaviour, and API-set hooks.
//
// The tests skip unless MTXUI_MEDIAMTX_BIN points at a MediaMTX binary. They contain no
// production code; the findings are recorded in the facts report that accompanies them.
package mtxexec
