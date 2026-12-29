package tracking_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/tracking"
)

func TestCheckFreshness_ByProvider(t *testing.T) {
	const (
		ghURL    = "https://job-boards.greenhouse.io/Acme/jobs/4567890"
		ghJob    = "https://boards-api.greenhouse.io/v1/boards/Acme/jobs/4567890"
		ghBoard  = "https://boards-api.greenhouse.io/v1/boards/Acme"
		euURL    = "https://job-boards.eu.greenhouse.io/Acme/jobs/4567890"
		ashbyID  = "0f8fad5b-d9cb-469f-a165-70867728950e"
		ashbyURL = "https://jobs.ashbyhq.com/Acme/" + ashbyID + "/application"
		ashbyAPI = "https://api.ashbyhq.com/posting-api/job-board/Acme"
		leverURL = "https://jobs.lever.co/acme/" + ashbyID
		pageURL  = "https://careers.example.com/jobs?gh_jid=4567890"
	)
	type answer struct {
		status int
		body   string
	}
	listed := `{"jobs":[{"jobUrl":"https://jobs.ashbyhq.com/Acme/` + ashbyID + `"}]}`

	// A URL missing from answers is a transport error.
	tests := []struct {
		name    string
		url     string
		answers map[string]answer
		want    tracking.FreshnessStatus
	}{
		{"greenhouse open", ghURL, map[string]answer{ghJob: {200, "{}"}}, tracking.FreshnessLive},
		{"greenhouse removed, page would answer 200", ghURL,
			map[string]answer{ghURL: {200, ""}, ghJob: {404, ""}, ghBoard: {200, "{}"}}, tracking.FreshnessUnreachable},
		{"greenhouse unknown board", ghURL, map[string]answer{ghJob: {404, ""}, ghBoard: {404, ""}}, tracking.FreshnessUnknown},
		{"greenhouse job 5xx", ghURL, map[string]answer{ghJob: {503, ""}}, tracking.FreshnessUnknown},
		{"greenhouse board 5xx", ghURL, map[string]answer{ghJob: {404, ""}, ghBoard: {500, ""}}, tracking.FreshnessUnknown},
		{"greenhouse timeout", ghURL, nil, tracking.FreshnessUnknown},
		{"greenhouse EU absent", euURL, map[string]answer{ghJob: {404, ""}, ghBoard: {200, "{}"}}, tracking.FreshnessUnknown},
		{"ashby listed", ashbyURL, map[string]answer{ashbyAPI: {200, listed}}, tracking.FreshnessLive},
		{"ashby absent", ashbyURL, map[string]answer{ashbyURL: {200, ""}, ashbyAPI: {200, `{"jobs":[]}`}}, tracking.FreshnessUnknown},
		{"ashby unknown board", ashbyURL, map[string]answer{ashbyAPI: {404, ""}}, tracking.FreshnessUnknown},
		{"ashby 5xx", ashbyURL, map[string]answer{ashbyAPI: {502, ""}}, tracking.FreshnessUnknown},
		{"ashby timeout", ashbyURL, nil, tracking.FreshnessUnknown},
		{"lever page", leverURL, map[string]answer{leverURL: {200, ""}}, tracking.FreshnessLive},
		{"company page", pageURL, map[string]answer{pageURL: {404, ""}}, tracking.FreshnessUnreachable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataDir := t.TempDir()
			listing, _, err := tracking.Save(context.Background(), dataDir, &fakeFreshnessClient{}, nil, tracking.SaveRequest{
				Company:        "Acme Corp",
				URL:            tt.url,
				JobDescription: "Go backend engineer.",
			})
			if err != nil {
				t.Fatal(err)
			}
			doer := fakeFreshnessDoer{do: func(req *http.Request) (*http.Response, error) {
				a, ok := tt.answers[req.URL.String()]
				if !ok {
					return nil, errors.New("i/o timeout")
				}
				return &http.Response{StatusCode: a.status, Body: io.NopCloser(strings.NewReader(a.body))}, nil
			}}
			updated, err := tracking.CheckFreshness(context.Background(), dataDir, doer, listing.ID)
			if err != nil {
				t.Fatal(err)
			}
			if updated.FreshnessStatus != tt.want {
				t.Errorf("FreshnessStatus = %q, want %q", updated.FreshnessStatus, tt.want)
			}
		})
	}
}
