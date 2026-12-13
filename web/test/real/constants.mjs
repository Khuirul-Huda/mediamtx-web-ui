// Names and fixed values shared by the real-stack browser suite.

export const MEDIAMTX_BIN_ENV = 'MTXUI_MEDIAMTX_BIN';
export const UI_URL_ENV = 'MTXUI_E2E_UI_URL';
export const SETUP_LINK_ENV = 'MTXUI_E2E_SETUP_LINK';

export const SKIP_REASON = `set ${MEDIAMTX_BIN_ENV} to a MediaMTX v1.22.1 binary to run the real-stack browser suite`;

export const ADMIN_NAME = 'admin';
export const ADMIN_PASSWORD = 'Ghost-Lantern-2026!';
export const WRONG_PASSWORD = 'Ghost-Lantern-2026?';
export const VIEWER_NAME = 'viewer';
export const VIEWER_PASSWORD = 'Quiet-River-Stone-7!';

export const STREAM_PATH = 'cam/test';

// mtx-ui's sign-in and enrolment routes share one per-IP bucket: a burst of five calls, then one
// call every six seconds (internal/httpapi/ratelimit.go). The suite waits these intervals out
// explicitly rather than retrying a rejected call.
export const RATE_BURST = 5;
export const RATE_REFILL_MS = 6_000;

// Recorded segments that must exist before playback is tested (the recorder cuts a segment every 2 s).
export const RECORDING_SEGMENTS_NEEDED = 2;
