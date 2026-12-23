package tracking

import (
	"errors"
	"os"
	"time"

	"github.com/gio-del/sumisura/backend/internal/recordversion"
)

// CloseStaleOutcome is what happened to one Application in a
// CloseStaleApplications batch.
type CloseStaleOutcome string

const (
	// CloseStaleClosed: moved to Withdrawn with close reason no-response.
	CloseStaleClosed CloseStaleOutcome = "closed"
	// CloseStaleConflict: the version token no longer matches the file; the
	// record was left untouched.
	CloseStaleConflict CloseStaleOutcome = "conflict"
	// CloseStaleNotStale: not at Sent, or not (any more) stale; untouched.
	CloseStaleNotStale CloseStaleOutcome = "not-stale"
	// CloseStaleNotFound: no such Application.
	CloseStaleNotFound CloseStaleOutcome = "not-found"
	// CloseStaleFailed: any other failure (typically a failed write).
	CloseStaleFailed CloseStaleOutcome = "failed"
)

// CloseStaleItem names one Application to close and the version token the
// caller read it at.
type CloseStaleItem struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

// CloseStaleResult is the per-id outcome of a batch; Error says why when the
// outcome is not "closed".
type CloseStaleResult struct {
	ID      string            `json:"id"`
	Outcome CloseStaleOutcome `json:"outcome"`
	Error   string            `json:"error,omitempty"`
}

// CloseStaleApplications moves each listed Application that is still at Sent
// and stale (IsStaleWithFollowUp at now/threshold) to Withdrawn with close
// reason no-response (issue #348), keeping the Status history. Each item is
// checked against its own version token, and one failing never stops the
// others: the result has one entry per item, in order. A record that is not
// at Sent or no longer stale (for instance a future follow-up date) is
// refused and left unmodified.
func CloseStaleApplications(dataDir string, items []CloseStaleItem, now time.Time, threshold time.Duration) []CloseStaleResult {
	results := make([]CloseStaleResult, 0, len(items))
	for _, item := range items {
		results = append(results, closeStale(dataDir, item, now, threshold))
	}
	return results
}

func closeStale(dataDir string, item CloseStaleItem, now time.Time, threshold time.Duration) CloseStaleResult {
	fail := func(outcome CloseStaleOutcome, msg string) CloseStaleResult {
		return CloseStaleResult{ID: item.ID, Outcome: outcome, Error: msg}
	}
	recordMu.Lock()
	defer recordMu.Unlock()

	application, err := getApplication(dataDir, item.ID)
	if errors.Is(err, os.ErrNotExist) {
		return fail(CloseStaleNotFound, "application not found")
	}
	if err != nil {
		return fail(CloseStaleFailed, err.Error())
	}
	// A record the lists skip is never touched by a bulk operation.
	if _, err := getJobListing(dataDir, item.ID); err != nil {
		return fail(CloseStaleFailed, "its Job Listing cannot be read: "+err.Error())
	}
	if err := recordversion.Check(applicationPath(dataDir, item.ID), item.Version); err != nil {
		return conflictOrFailed(item.ID, err)
	}
	if application.Status != StatusSent {
		return fail(CloseStaleNotStale, "only an Application at Sent can be closed as no response")
	}
	if !IsStaleWithFollowUp(application.Status, application.StatusUpdatedAt, application.FollowUpAt, now, threshold) {
		return fail(CloseStaleNotStale, "this Application is no longer stale")
	}
	if _, err := updateStatusLocked(dataDir, item.ID, StatusWithdrawn, CloseReasonNoResponse, item.Version); err != nil {
		return conflictOrFailed(item.ID, err)
	}
	return CloseStaleResult{ID: item.ID, Outcome: CloseStaleClosed}
}

func conflictOrFailed(id string, err error) CloseStaleResult {
	if errors.Is(err, recordversion.ErrMismatch) {
		return CloseStaleResult{ID: id, Outcome: CloseStaleConflict, Error: "this Application changed on disk since it was read; reload to see the current version"}
	}
	return CloseStaleResult{ID: id, Outcome: CloseStaleFailed, Error: err.Error()}
}
