package tracking

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gio-del/sumisura/backend/internal/atomicfile"
	"github.com/gio-del/sumisura/backend/internal/atsboard"
	"github.com/gio-del/sumisura/backend/internal/freshness"
	"github.com/gio-del/sumisura/backend/internal/postingkey"
)

// CheckFreshness runs an on-demand liveness check (issue #59, "Job
// Description link-rot / staleness check") against the Job Listing
// identified by id's own source URL, persists the classified result, and
// returns the updated Job Listing. It's on-demand only — triggered by an
// explicit user action via the API handler, never a background poller —
// per the PRD's Testing Decisions.
func CheckFreshness(ctx context.Context, dataDir string, doer HTTPDoer, id string) (JobListing, error) {
	listing, err := getJobListing(dataDir, id)
	if err != nil {
		return JobListing{}, err
	}

	// A Job Listing with no recorded source URL has nothing to check —
	// leave FreshnessStatus/FreshnessCheckedAt untouched rather than firing
	// a request at an empty URL or corrupting a prior result (story 12).
	if strings.TrimSpace(listing.URL) == "" {
		return listing, nil
	}

	status := checkPosting(ctx, doer, listing.URL)

	// The record may have been edited or deleted during the check: apply the
	// result to what is on disk now.
	recordMu.Lock()
	defer recordMu.Unlock()

	listing, err = rereadJobListing(dataDir, listing)
	if err != nil {
		return JobListing{}, err
	}
	listing.FreshnessStatus = toFreshnessStatus(status)
	listing.FreshnessCheckedAt = time.Now().UTC().Format(time.RFC3339Nano)

	if err := atomicfile.WriteFile(filepath.Join(dataDir, jobsDir, id+".md"), renderJobListing(listing), 0o644); err != nil {
		return JobListing{}, err
	}
	return listing, nil
}

// checkPosting classifies the posting at rawURL. Greenhouse and Ashby keep
// answering 200 for a removed job's page (issue #396), so for their URLs the
// public job board API is asked instead of the page; an API failure is
// Unknown, never a fallback to the page. Every other URL is fetched by
// freshness.Check.
func checkPosting(ctx context.Context, doer HTTPDoer, rawURL string) freshness.Status {
	key, ok := postingkey.Of(rawURL)
	if !ok || (key.Provider != postingkey.Greenhouse && key.Provider != postingkey.Ashby) {
		return freshness.Check(ctx, doer, rawURL)
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return freshness.StatusUnknown // unreachable: Of already parsed it
	}
	// key.Board is lowercased; ask the API for the slug as the link spells it.
	board, _, _ := strings.Cut(strings.TrimLeft(u.EscapedPath(), "/"), "/")

	if key.Provider == postingkey.Greenhouse {
		open, err := atsboard.GreenhouseJobOpen(ctx, doer, board, key.ID)
		switch {
		case err != nil:
			return freshness.StatusUnknown
		case open:
			return freshness.StatusLive
		// The API host is the US one: what it lacks says nothing about a
		// board hosted in the EU.
		case strings.HasSuffix(strings.ToLower(u.Hostname()), ".eu.greenhouse.io"):
			return freshness.StatusUnknown
		default:
			return freshness.StatusUnreachable
		}
	}

	listings, err := atsboard.FetchAshbyListings(ctx, doer, board)
	if err != nil {
		return freshness.StatusUnknown
	}
	for _, l := range listings {
		if other, ok := postingkey.Of(l.URL); ok && other.ID == key.ID {
			return freshness.StatusLive
		}
	}
	// Not known whether the list holds every open job (unlisted ones may be
	// left out), so absence is not proof that it closed.
	return freshness.StatusUnknown
}

// toFreshnessStatus maps freshness.Check's pure classification result onto
// the persisted FreshnessStatus enum, which additionally carries
// FreshnessNotYetChecked (a record-level concept with no equivalent in a
// single check's outcome, so it never appears here).
func toFreshnessStatus(s freshness.Status) FreshnessStatus {
	switch s {
	case freshness.StatusLive:
		return FreshnessLive
	case freshness.StatusUnreachable:
		return FreshnessUnreachable
	default:
		return FreshnessUnknown
	}
}

// freshnessBatchConcurrency bounds how many source URLs CheckAllFreshness
// fetches at once — low on purpose, so a long list doesn't hammer one ATS.
const freshnessBatchConcurrency = 3

// FreshnessBatchError is one Job Listing a batch check could not complete
// (typically a failed write of the record).
type FreshnessBatchError struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

// FreshnessBatchResult summarises CheckAllFreshness: how many listings were
// checked, the count per classified outcome, the ids whose stored status
// actually changed, and the ones that failed.
type FreshnessBatchResult struct {
	Checked     int                   `json:"checked"`
	Live        int                   `json:"live"`
	Unreachable int                   `json:"unreachable"`
	Unknown     int                   `json:"unknown"`
	ChangedIDs  []string              `json:"changedIds"`
	Errors      []FreshnessBatchError `json:"errors"`
}

// CheckAllFreshness runs CheckFreshness over every non-archived Job Listing
// whose Application is still Saved (or missing a status), with at most
// freshnessBatchConcurrency checks in flight. One listing failing never
// stops the others. It only ever rewrites each listing's freshness fields:
// nothing is archived or otherwise modified.
func CheckAllFreshness(ctx context.Context, dataDir string, doer HTTPDoer) (FreshnessBatchResult, error) {
	items, err := List(dataDir)
	if err != nil {
		return FreshnessBatchResult{}, err
	}

	var eligible []JobListing
	for _, it := range items {
		if it.JobListing.Archived || strings.TrimSpace(it.JobListing.URL) == "" {
			continue
		}
		if it.Application.Status != "" && it.Application.Status != StatusSaved {
			continue
		}
		eligible = append(eligible, it.JobListing)
	}

	result := FreshnessBatchResult{ChangedIDs: []string{}, Errors: []FreshnessBatchError{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, freshnessBatchConcurrency)
	for _, before := range eligible {
		sem <- struct{}{}
		wg.Add(1)
		go func(before JobListing) {
			defer wg.Done()
			defer func() { <-sem }()
			after, err := CheckFreshness(ctx, dataDir, doer, before.ID)
			mu.Lock()
			defer mu.Unlock()
			// Deleted while the batch ran: nothing left to report on.
			if errors.Is(err, os.ErrNotExist) {
				return
			}
			if err != nil {
				result.Errors = append(result.Errors, FreshnessBatchError{ID: before.ID, Error: err.Error()})
				return
			}
			result.Checked++
			switch after.FreshnessStatus {
			case FreshnessLive:
				result.Live++
			case FreshnessUnreachable:
				result.Unreachable++
			default:
				result.Unknown++
			}
			if after.FreshnessStatus != before.FreshnessStatus {
				result.ChangedIDs = append(result.ChangedIDs, before.ID)
			}
		}(before)
	}
	wg.Wait()
	sort.Strings(result.ChangedIDs)
	sort.Slice(result.Errors, func(i, j int) bool { return result.Errors[i].ID < result.Errors[j].ID })
	return result, nil
}
