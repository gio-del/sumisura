package api

import (
	"net/http"

	"github.com/gio-del/sumisura/backend/internal/tracking"
)

// listRecordProblemsHandler names the Job Listing and Application files the
// lists skipped (unreadable, newer schemaVersion, missing other half) and
// why. Nothing is modified or deleted.
func listRecordProblemsHandler(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, problems, err := tracking.ListWithProblems(dataDir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, emptyIfNil(problems))
	}
}
