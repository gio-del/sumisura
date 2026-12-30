package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"

	"github.com/gio-del/sumisura/backend/internal/atsboard"
)

type addTrackedBoardRequest struct {
	Provider atsboard.Provider `json:"provider"`
	Slug     string            `json:"slug"`
	Label    string            `json:"label"`
}

// trackedBoardWithNewCount adds a read-only new-since-last-check count
// preview to a TrackedBoard, so the FE can badge boards worth opening
// without fetching every board's full listing (Implementation Decisions).
type trackedBoardWithNewCount struct {
	atsboard.TrackedBoard
	NewCount int `json:"newCount"`
	// Error says why the board could not be checked; its NewCount is then 0
	// and means nothing.
	Error string `json:"error,omitempty"`
}

// trackedBoardCheckConcurrency bounds how many boards the list fetches at
// once — low on purpose, like freshness checks, to not hammer one ATS.
const trackedBoardCheckConcurrency = 3

// countNewListings fetches b's current listings and counts those not seen
// yet, without changing seen-state.
func countNewListings(ctx context.Context, dataDir string, doer atsboard.HTTPDoer, b atsboard.TrackedBoard) (int, error) {
	listings, err := atsboard.Fetch(ctx, doer, b.Provider, b.Slug)
	if errors.Is(err, atsboard.ErrBoardNotFound) {
		return 0, errors.New("board not found: it may have been renamed or removed")
	}
	if err != nil {
		return 0, err
	}
	seenURLs, existed, err := atsboard.SeenURLs(dataDir, b.ID)
	if err != nil {
		return 0, err
	}
	// No seen-state yet means this board has never actually been opened —
	// treat its count as 0 rather than the whole backlog, matching the
	// listings endpoint's own first-fetch seeding behavior (story 5).
	if !existed {
		return 0, nil
	}
	count := 0
	for _, l := range atsboard.MarkNewSinceLastCheck(listings, seenURLs) {
		if l.New {
			count++
		}
	}
	return count, nil
}

// listTrackedBoardsHandler lists the companies/boards the user checks
// regularly, so the FE can offer them instead of re-entering a slug every
// time (story 5), each annotated with a new-listing count. Computing the
// count fetches each board's current listings but — unlike the listings
// endpoint itself — never mutates seen-state, so just viewing this list
// doesn't silently mark anything as seen (story 3 ties "seen" to actually
// viewing a board's fetched list, not to this summary). Boards are fetched
// at most trackedBoardCheckConcurrency at a time, in the tracked order; one
// that fails is logged and reported in its Error rather than failing the
// whole list.
func listTrackedBoardsHandler(dataDir string, atsHTTPDoer atsboard.HTTPDoer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		boards, err := atsboard.ListTrackedBoards(dataDir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		result := make([]trackedBoardWithNewCount, len(boards))
		var wg sync.WaitGroup
		sem := make(chan struct{}, trackedBoardCheckConcurrency)
		for i, b := range boards {
			sem <- struct{}{}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				result[i] = trackedBoardWithNewCount{TrackedBoard: b}
				count, err := countNewListings(r.Context(), dataDir, atsHTTPDoer, b)
				if err != nil {
					log.Printf("api: checking tracked board %q: %v", b.ID, err)
					result[i].Error = err.Error()
					return
				}
				result[i].NewCount = count
			}()
		}
		wg.Wait()

		writeJSON(w, http.StatusOK, result)
	}
}

func createTrackedBoardHandler(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req addTrackedBoardRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		if req.Slug == "" || req.Provider == "" {
			http.Error(w, "provider and slug are required", http.StatusBadRequest)
			return
		}

		board, err := atsboard.AddTrackedBoard(dataDir, req.Provider, req.Slug, req.Label)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, board)
	}
}

// deleteTrackedBoardHandler untracks a board and drops its seen-state
// (story 6), so re-tracking it later starts a fresh baseline instead of
// resurrecting stale seen-history.
func deleteTrackedBoardHandler(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := atsboard.RemoveTrackedBoard(dataDir, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := atsboard.RemoveSeenState(dataDir, id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
