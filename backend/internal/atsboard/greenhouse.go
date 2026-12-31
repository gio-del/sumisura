package atsboard

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"

	"github.com/gio-del/sumisura/backend/internal/htmltext"
	"github.com/gio-del/sumisura/backend/internal/outbound"
)

type greenhouseJob struct {
	Title    string `json:"title"`
	Location struct {
		Name string `json:"name"`
	} `json:"location"`
	AbsoluteURL string `json:"absolute_url"`
	Content     string `json:"content"`
}

func (j greenhouseJob) listing() Listing {
	// content is HTML, usually entity-encoded ("&lt;p&gt;"): decode it
	// into markup before turning that into text.
	return Listing{
		Title:       j.Title,
		Location:    j.Location.Name,
		URL:         j.AbsoluteURL,
		Description: htmltext.FromHTML(html.UnescapeString(j.Content)),
	}
}

type greenhouseResponse struct {
	Jobs []greenhouseJob `json:"jobs"`
}

// FetchGreenhouseListings fetches boardSlug's open roles from Greenhouse's
// public job board API (documented, read-only — see ADR-0007) and
// normalizes them into the common Listing shape (story 1).
//
// Company Logo (issue #42): verified against live boards-api.greenhouse.io
// responses (both the per-job jobs?content=true payload and the
// board-level /v1/boards/{slug} endpoint) — neither exposes a logo/image
// field, so Listing.LogoURL is always left empty here. Confirmed against
// several public Greenhouse boards; if that ever changes, populate it from
// whichever field carries it.
func FetchGreenhouseListings(ctx context.Context, doer HTTPDoer, boardSlug string) ([]Listing, error) {
	url := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", boardSlug)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("building Greenhouse request: %w", err)
	}

	resp, err := doer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching Greenhouse board %q: %w", boardSlug, err)
	}
	defer resp.Body.Close() //nolint:errcheck // idiomatic response-body drain: the read is already done and there's nothing to do about a close failure

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("Greenhouse board %q: %w", boardSlug, ErrBoardNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching Greenhouse board %q: got status %d", boardSlug, resp.StatusCode)
	}

	var parsed greenhouseResponse
	if err := json.NewDecoder(outbound.LimitReader(resp.Body, maxBoardBytes)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("parsing Greenhouse response for board %q: %w", boardSlug, err)
	}

	listings := make([]Listing, 0, len(parsed.Jobs))
	for _, j := range parsed.Jobs {
		listings = append(listings, j.listing())
	}
	return listings, nil
}

// GreenhouseJobOpen asks the public job board API whether one job is still
// published. false with a nil error means it is confidently gone: the job
// answers 404 while its board answers 200. A board the API doesn't know
// (ErrBoardNotFound) or any other answer is an error, never "gone".
func GreenhouseJobOpen(ctx context.Context, doer HTTPDoer, boardSlug, jobID string) (bool, error) {
	board := "https://boards-api.greenhouse.io/v1/boards/" + boardSlug
	status, err := getStatus(ctx, doer, board+"/jobs/"+jobID)
	if err != nil {
		return false, fmt.Errorf("fetching Greenhouse job %q on board %q: %w", jobID, boardSlug, err)
	}
	switch status {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
	default:
		return false, fmt.Errorf("fetching Greenhouse job %q on board %q: got status %d", jobID, boardSlug, status)
	}

	status, err = getStatus(ctx, doer, board)
	if err != nil {
		return false, fmt.Errorf("fetching Greenhouse board %q: %w", boardSlug, err)
	}
	switch status {
	case http.StatusOK:
		return false, nil
	case http.StatusNotFound:
		return false, fmt.Errorf("Greenhouse board %q: %w", boardSlug, ErrBoardNotFound)
	default:
		return false, fmt.Errorf("fetching Greenhouse board %q: got status %d", boardSlug, status)
	}
}

// getStatus GETs url and returns only the response's status code.
func getStatus(ctx context.Context, doer HTTPDoer, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := doer.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close() //nolint:errcheck // only the status is read
	return resp.StatusCode, nil
}
