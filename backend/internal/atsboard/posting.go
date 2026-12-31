package atsboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/gio-del/sumisura/backend/internal/htmltext"
	"github.com/gio-del/sumisura/backend/internal/outbound"
	"github.com/gio-del/sumisura/backend/internal/postingkey"
)

// ErrNoPosting is returned by FetchPosting when rawURL is not a Greenhouse,
// Lever or Ashby posting link, or the board API has no description for it.
var ErrNoPosting = errors.New("atsboard: no such posting")

// BoardSlug is rawURL's first path segment as the link spells it:
// postingkey.Key.Board is lowercased, and the APIs are asked for the
// original.
func BoardSlug(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	slug, _, _ := strings.Cut(strings.TrimLeft(u.EscapedPath(), "/"), "/")
	return slug
}

// FetchPosting returns the one posting rawURL links to, read from its
// provider's public job board API.
func FetchPosting(ctx context.Context, doer HTTPDoer, rawURL string) (Listing, error) {
	key, ok := postingkey.Of(rawURL)
	if !ok {
		return Listing{}, ErrNoPosting
	}

	var listings []Listing
	var err error
	switch key.Provider {
	case postingkey.Greenhouse:
		return fetchGreenhousePosting(ctx, doer, BoardSlug(rawURL), key.ID)
	case postingkey.Lever:
		listings, err = FetchLeverListings(ctx, doer, BoardSlug(rawURL))
	case postingkey.Ashby:
		listings, err = FetchAshbyListings(ctx, doer, BoardSlug(rawURL))
	default:
		return Listing{}, ErrNoPosting
	}
	if err != nil {
		return Listing{}, err
	}
	for _, l := range listings {
		if other, ok := postingkey.Of(l.URL); ok && other.ID == key.ID && strings.TrimSpace(l.Description) != "" {
			return l, nil
		}
	}
	return Listing{}, ErrNoPosting
}

func fetchGreenhousePosting(ctx context.Context, doer HTTPDoer, boardSlug, jobID string) (Listing, error) {
	url := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs/%s", boardSlug, jobID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Listing{}, fmt.Errorf("building Greenhouse request: %w", err)
	}
	resp, err := doer.Do(req)
	if err != nil {
		return Listing{}, fmt.Errorf("fetching Greenhouse job %q on board %q: %w", jobID, boardSlug, err)
	}
	defer resp.Body.Close() //nolint:errcheck // idiomatic response-body drain: the read is already done and there's nothing to do about a close failure
	if resp.StatusCode != http.StatusOK {
		return Listing{}, fmt.Errorf("fetching Greenhouse job %q on board %q: got status %d", jobID, boardSlug, resp.StatusCode)
	}

	var j greenhouseJob
	if err := json.NewDecoder(outbound.LimitReader(resp.Body, maxBoardBytes)).Decode(&j); err != nil {
		return Listing{}, fmt.Errorf("parsing Greenhouse job %q on board %q: %w", jobID, boardSlug, err)
	}
	listing := j.listing()
	if listing.Description == "" {
		return Listing{}, ErrNoPosting
	}
	return listing, nil
}
