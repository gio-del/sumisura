// Package atsboard fetches open roles from a company's public ATS job
// board API (Greenhouse, Lever, Ashby) and normalizes them into a common
// Listing shape, per PRD "ATS Job Board Aggregation" and ADR-0007's
// documented-public-API-only boundary.
package atsboard

import (
	"errors"
	"net/http"
)

// ErrBoardNotFound is returned when a provider's public job board API has
// no board matching the given slug (story 6) — distinct from a board that
// exists but currently has zero open roles.
var ErrBoardNotFound = errors.New("atsboard: job board not found")

// maxBoardBytes caps a board API response. Generous on purpose: a large
// company's board with full descriptions runs to several MB.
const maxBoardBytes = 32 << 20 // 32 MB

// Listing is the common intermediate shape every provider's fetch function
// normalizes into, before it becomes a Job Listing (CONTEXT.md's Job
// Listing entry) via the existing Save path.
type Listing struct {
	Title       string `json:"title"`
	Location    string `json:"location"`
	URL         string `json:"url"`
	Description string `json:"description"`
	// LogoURL is the source's Company Logo image URL, populated by a
	// provider's fetch function when its response exposes one (per-job or
	// board-level) — empty when it doesn't (see each Fetch*Listings
	// function's doc comment for what was actually checked). Downloaded
	// and stored the same way ADR-0013 already does for extension-captured
	// logos (issue #42).
	LogoURL string `json:"logoUrl,omitempty"`
}

// HTTPDoer is the minimal http.Client surface fetch functions depend on, so
// callers (including tests) can inject a fake returning fixture responses
// instead of making live network calls (per the PRD's Testing Decisions).
// *http.Client satisfies this interface, so production code just passes
// outbound.Client.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}
