package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/mtx"
)

// mtxUnreachableMessage is what clients see when MediaMTX cannot be reached or answers badly.
const mtxUnreachableMessage = "MediaMTX is not reachable"

// errLocalStore marks a failure of the channel store, which is not a MediaMTX failure.
var errLocalStore = errors.New("channel store failed")

// writeMTXError maps an error from MediaMTX to an HTTP answer. The transport detail is logged, not sent.
func writeMTXError(w http.ResponseWriter, err error) {
	var apiErr mtx.APIError
	switch {
	case errors.Is(err, mtx.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found in MediaMTX")
	case errors.As(err, &apiErr):
		writeError(w, http.StatusBadGateway, "MediaMTX answered: "+apiErr.Message)
	default:
		logf("MediaMTX request failed: %v", err)
		writeError(w, http.StatusBadGateway, mtxUnreachableMessage)
	}
}

// wrapStoreError marks err as a channel store failure so that writeFailure answers 500 for it.
func wrapStoreError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", errLocalStore, err)
}

// writeStoreError answers a failed store call with 500, logging the detail.
func writeStoreError(w http.ResponseWriter, err error) {
	logf("store failed: %v", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

// writeFailure answers a failed call that may involve MediaMTX or the channel store.
func writeFailure(w http.ResponseWriter, err error) {
	if errors.Is(err, errLocalStore) {
		writeStoreError(w, err)
		return
	}
	writeMTXError(w, err)
}
