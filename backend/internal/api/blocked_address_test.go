package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/api"
	"github.com/gio-del/sumisura/backend/internal/outbound"
)

// allowLoopback lets the shared client reach a fake site served by httptest.
func allowLoopback(t *testing.T) {
	previous := outbound.Client.Transport
	outbound.Client.Transport = http.DefaultTransport
	t.Cleanup(func() { outbound.Client.Transport = previous })
}

// With the router's default client, a private job URL is refused with advice
// to paste the text, and a private logo URL is skipped without failing the save.
func TestBlockedAddresses(t *testing.T) {
	var hits atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer site.Close()
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: seedDataDir(t), GenerationClient: &fakeGenerationClient{}}))
	defer server.Close()

	for _, path := range []string{"/api/job-listings", "/api/generations", "/api/generations/preview"} {
		resp := postJSON(t, server.URL+path, map[string]any{"company": "Acme Corp", "jobDescriptionUrl": site.URL})
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), "paste the job description text") {
			t.Errorf("%s: status %d, body %q", path, resp.StatusCode, body)
		}
	}

	resp := postJSON(t, server.URL+"/api/job-listings", map[string]any{"company": "Acme Corp", "jobDescription": "A role.", "logoUrl": site.URL + "/logo.png"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("save with a private logo URL: status %d", resp.StatusCode)
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("%d requests reached the private site", n)
	}
}
