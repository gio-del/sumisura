package atsboard_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/atsboard"
)

type fakeDoer struct {
	do func(*http.Request) (*http.Response, error)
}

func (f fakeDoer) Do(req *http.Request) (*http.Response, error) {
	return f.do(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// greenhouseFixture is a trimmed, representative recording of a real
// Greenhouse job board API response (GET
// /v1/boards/{slug}/jobs?content=true), used instead of a live network call.
const greenhouseFixture = `{
  "jobs": [
    {
      "id": 12345,
      "title": "Senior Backend Engineer",
      "location": {"name": "Milan, Italy"},
      "absolute_url": "https://boards.greenhouse.io/acme/jobs/12345",
      "content": "&lt;p&gt;We are looking for a &lt;strong&gt;backend&lt;/strong&gt; engineer.&lt;/p&gt;\n&lt;h3&gt;You&amp;#39;ll need&lt;/h3&gt;\n&lt;ul&gt;\n&lt;li&gt;Go&amp;amp;nbsp;&amp;amp;amp; SQL&lt;/li&gt;\n&lt;li&gt;Kubernetes&lt;/li&gt;\n&lt;/ul&gt;"
    },
    {
      "id": 67890,
      "title": "Product Designer",
      "location": {"name": "Remote"},
      "absolute_url": "https://boards.greenhouse.io/acme/jobs/67890",
      "content": "&lt;p&gt;Design great products.&lt;/p&gt;"
    }
  ],
  "meta": {"total": 2}
}`

func TestFetchGreenhouseListings_NormalizesFixtureResponse(t *testing.T) {
	var requestedURL string
	doer := fakeDoer{do: func(req *http.Request) (*http.Response, error) {
		requestedURL = req.URL.String()
		return jsonResponse(http.StatusOK, greenhouseFixture), nil
	}}

	listings, err := atsboard.FetchGreenhouseListings(context.Background(), doer, "acme")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if requestedURL != "https://boards-api.greenhouse.io/v1/boards/acme/jobs?content=true" {
		t.Errorf("expected request to Greenhouse's board jobs endpoint for slug %q, got %q", "acme", requestedURL)
	}

	if len(listings) != 2 {
		t.Fatalf("expected 2 listings, got %d", len(listings))
	}
	want := atsboard.Listing{
		Title:       "Senior Backend Engineer",
		Location:    "Milan, Italy",
		URL:         "https://boards.greenhouse.io/acme/jobs/12345",
		Description: "We are looking for a backend engineer.\nYou'll need\nGo & SQL\nKubernetes",
	}
	if listings[0] != want {
		t.Errorf("expected first listing %+v, got %+v", want, listings[0])
	}
}

// Documents issue #42's finding: Greenhouse's public job board API exposes
// no logo field (per-job or board-level), so Listing.LogoURL stays empty
// given a real-shaped fixture response with no such field.
func TestFetchGreenhouseListings_NoLogoFieldInResponse_LogoURLStaysEmpty(t *testing.T) {
	doer := fakeDoer{do: func(req *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, greenhouseFixture), nil
	}}

	listings, err := atsboard.FetchGreenhouseListings(context.Background(), doer, "acme")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, l := range listings {
		if l.LogoURL != "" {
			t.Errorf("expected listing %d LogoURL to stay empty, got %q", i, l.LogoURL)
		}
	}
}

func TestFetchGreenhouseListings_BoardNotFound_ReturnsErrBoardNotFound(t *testing.T) {
	doer := fakeDoer{do: func(req *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusNotFound, `{}`), nil
	}}

	_, err := atsboard.FetchGreenhouseListings(context.Background(), doer, "does-not-exist")
	if !errors.Is(err, atsboard.ErrBoardNotFound) {
		t.Fatalf("expected ErrBoardNotFound, got %v", err)
	}
}
