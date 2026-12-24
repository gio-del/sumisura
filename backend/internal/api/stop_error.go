package api

import (
	"errors"
	"net/http"

	"github.com/gio-del/sumisura/backend/internal/generation"
)

// writeStopError answers a cut-off or refused Claude call with its own
// message, without the internal wrapping around it, and reports whether err
// was one.
func writeStopError(w http.ResponseWriter, err error) bool {
	var stopped *generation.StopError
	if !errors.As(err, &stopped) {
		return false
	}
	http.Error(w, stopped.Error(), http.StatusBadGateway)
	return true
}
