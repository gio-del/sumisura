package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/api"
)

const fixtureSVG = `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`

func assertSecurityHeaders(t *testing.T, header http.Header) {
	t.Helper()
	if got := header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := header.Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("X-Frame-Options = %q", got)
	}
	if got := header.Get("Content-Security-Policy"); !strings.Contains(got, "frame-ancestors 'self'") {
		t.Errorf("Content-Security-Policy = %q", got)
	}
}

func TestSecurityHeaders_OnAPIStaticAndRefusedResponses(t *testing.T) {
	server := staticServer(t, seedStaticDir(t))

	for _, path := range []string{"/", "/assets/index-a1b2c3d4.js", "/api/healthz", "/api/nope"} {
		_, _, header := get(t, server.URL+path)
		assertSecurityHeaders(t, header)
	}

	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "evil.example"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	assertSecurityHeaders(t, resp.Header)
}

// captureWithLogo saves a Job Listing whose logo download answers with the
// given Content-Type and body, returning its id and logo filename.
func captureWithLogo(t *testing.T, contentType string, body []byte) (serverURL, dataDir, id, logo string) {
	t.Helper()
	dataDir = seedDataDir(t)
	doer := fakeATSDoer{do: func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{contentType}},
			Body:       io.NopCloser(bytes.NewReader(body)),
		}, nil
	}}
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}, ATSHTTPDoer: doer}))
	t.Cleanup(server.Close)

	resp := postJSON(t, server.URL+"/api/job-listings/from-extension", map[string]any{
		"company":     "Acme Corp",
		"description": "Go backend engineer.",
		"logoUrl":     "https://media.linkedin.com/logo",
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	var saved struct {
		JobListing struct {
			ID   string `json:"id"`
			Logo string `json:"logo"`
		} `json:"jobListing"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&saved); err != nil {
		t.Fatal(err)
	}
	return server.URL, dataDir, saved.JobListing.ID, saved.JobListing.Logo
}

func TestJobListingLogo_OnlyRasterTypesAreSaved(t *testing.T) {
	cases := []struct {
		name, contentType string
		body              []byte
		wantExt           string
	}{
		{"png", "image/png", fixturePNG, ".png"},
		{"jpeg", "image/jpeg", []byte("\xff\xd8\xff\xe0"), ".jpg"},
		{"gif", "image/gif", []byte("GIF89a"), ".gif"},
		{"webp", "image/webp", []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), ".webp"},
		{"ico", "image/vnd.microsoft.icon", []byte("\x00\x00\x01\x00"), ".ico"},
		{"sniffed png", "application/octet-stream", fixturePNG, ".png"},
		{"svg", "image/svg+xml", []byte(fixtureSVG), ""},
		{"svg with parameters", "IMAGE/SVG+XML; charset=utf-8", []byte(fixtureSVG), ""},
		{"svg as text", "text/xml", []byte(`<?xml version="1.0"?>` + fixtureSVG), ""},
		{"other image type", "image/bmp", []byte("BM"), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, dataDir, id, logo := captureWithLogo(t, tc.contentType, tc.body)

			want := ""
			if tc.wantExt != "" {
				want = id + tc.wantExt
			}
			if logo != want {
				t.Errorf("logo = %q, want %q", logo, want)
			}
			entries, err := os.ReadDir(filepath.Join(dataDir, "jobs"))
			if err != nil {
				t.Fatal(err)
			}
			wantFiles := 1
			if want != "" {
				wantFiles = 2
			}
			if len(entries) != wantFiles {
				t.Errorf("expected %d files in jobs/, got %v", wantFiles, entries)
			}
		})
	}
}

func TestGetJobListingLogo_LegacySVGIsSandboxed(t *testing.T) {
	serverURL, dataDir, id, logo := captureWithLogo(t, "image/png", fixturePNG)
	// What an install saved before the raster-only rule looks like.
	writeFile(t, filepath.Join(dataDir, "jobs", id+".svg"), fixtureSVG)
	record := filepath.Join(dataDir, "jobs", id+".md")
	raw, err := os.ReadFile(record)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, record, strings.Replace(string(raw), logo, id+".svg", 1))

	code, body, header := get(t, serverURL+"/api/job-listings/"+id+"/logo")

	if code != http.StatusOK || body != fixtureSVG {
		t.Fatalf("expected the stored SVG, got %d %q", code, body)
	}
	if got := header.Get("Content-Security-Policy"); got != "sandbox; frame-ancestors 'self'" {
		t.Errorf("Content-Security-Policy = %q", got)
	}
	assertSecurityHeaders(t, header)
}
