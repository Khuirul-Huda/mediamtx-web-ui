package main

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-ui/internal/mtx"
)

// mediaMTXInfoTimeout bounds the one version lookup at startup, so a slow MediaMTX cannot delay serving.
const mediaMTXInfoTimeout = 5 * time.Second

// supportedMediaMTXVersions lists the MediaMTX minor versions on which every real MediaMTX test of
// mtx-ui passes (docs/guide/compatibility.md). Older ones lack API routes that mtx-ui uses.
var supportedMediaMTXVersions = []string{"1.22", "1.21"}

// logMediaMTXVersion asks the MediaMTX API for its version, logs it once, and warns when it is not supported.
// A MediaMTX that does not answer is logged and ignored: mtx-ui keeps starting.
func logMediaMTXVersion(ctx context.Context, cfg settings, logger *slog.Logger) {
	client := mtx.New(cfg.mtxEndpoints(), cfg.mtxCreds, newMediaMTXClient())
	infoCtx, cancel := context.WithTimeout(ctx, mediaMTXInfoTimeout)
	defer cancel()
	info, err := client.Info(infoCtx)
	if err != nil {
		logger.Info("MediaMTX version unknown: it did not answer on /v3/info", "error", err)
		return
	}
	logger.Info("MediaMTX version", "version", info.Version)
	if isSupportedMediaMTXVersion(info.Version) {
		return
	}
	logger.Warn("MediaMTX version is not fully supported by this mtx-ui; see the MediaMTX versions page of the docs",
		"version", info.Version, "supported", strings.Join(supportedMediaMTXVersions, ", "))
}

// isSupportedMediaMTXVersion reports whether version belongs to a supported minor version.
func isSupportedMediaMTXVersion(version string) bool {
	minor := minorOfVersion(version)
	if minor == "" {
		return false
	}
	for _, supported := range supportedMediaMTXVersions {
		if supported == minor {
			return true
		}
	}
	return false
}

// minorOfVersion returns "1.22" for "v1.22.1", or "" when the version has no major and minor part.
func minorOfVersion(version string) string {
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[0] + "." + parts[1]
}
