package api_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/api"
)

func TestOriginGuard(t *testing.T) {
	handler := api.NewRouter(api.RouterConfig{
		DataDir:          t.TempDir(),
		GenerationClient: &fakeGenerationClient{},
		AllowedHosts:     []string{" Sumisura.Example.org ", "box.local:8080", ""},
	})

	const host = "localhost:8080"
	tests := []struct {
		name      string
		method    string
		host      string
		origin    string
		fetchSite string
		forbidden bool
	}{
		{name: "no Origin: skill, Shortcut, curl", method: "POST", host: host},
		{name: "web app", method: "POST", host: host, origin: "http://localhost:8080"},
		{name: "web app behind the Vite proxy", method: "PATCH", host: "localhost:5173", origin: "http://localhost:5173"},
		{name: "web app behind TLS, default port", method: "PUT", host: "box.tail1.ts.net", origin: "https://box.tail1.ts.net"},
		{name: "proxy spelling out the default port", method: "POST", host: "box.tail1.ts.net:443", origin: "https://box.tail1.ts.net"},
		{name: "ts.net on another port", method: "DELETE", host: "box.tail1.ts.net:8446", origin: "https://box.tail1.ts.net:8446"},
		{name: "proxy rewriting Host", method: "POST", host: "127.0.0.1:8080", origin: "https://sumisura.example.org", fetchSite: "same-origin"},
		{name: "Firefox extension", method: "POST", host: host, origin: "moz-extension://abc"},
		{name: "Chrome extension", method: "PATCH", host: host, origin: "chrome-extension://abc"},
		{name: "foreign Origin POST", method: "POST", host: host, origin: "https://evil.example", forbidden: true},
		{name: "foreign Origin PATCH", method: "PATCH", host: host, origin: "https://evil.example", forbidden: true},
		{name: "foreign Origin PUT", method: "PUT", host: host, origin: "https://evil.example", forbidden: true},
		{name: "foreign Origin DELETE", method: "DELETE", host: host, origin: "https://evil.example", forbidden: true},
		{name: "cross-site fetch", method: "POST", host: host, origin: "https://evil.example", fetchSite: "cross-site", forbidden: true},
		{name: "another port on this machine", method: "POST", host: host, origin: "http://localhost:3000", forbidden: true},
		{name: "opaque Origin", method: "POST", host: host, origin: "null", forbidden: true},
		{name: "foreign Origin GET is left to CORS", method: "GET", host: host, origin: "https://evil.example"},
		{name: "IPv4", method: "GET", host: "192.168.1.20:8080"},
		{name: "IPv6", method: "GET", host: "[::1]:8080"},
		{name: "IPv6 without a port", method: "GET", host: "[fd7a::1]"},
		{name: "upper case and trailing dot", method: "GET", host: "Box.Tail1.TS.net."},
		{name: "ALLOWED_HOSTS", method: "GET", host: "sumisura.example.org"},
		{name: "ALLOWED_HOSTS entry with a port", method: "GET", host: "box.local"},
		{name: "rebound name GET", method: "GET", host: "evil.example", forbidden: true},
		{name: "rebound name, same-origin POST", method: "POST", host: "evil.example", origin: "http://evil.example", fetchSite: "same-origin", forbidden: true},
		{name: "rebound name preflight", method: "OPTIONS", host: "evil.example", forbidden: true},
		{name: "ts.net lookalike", method: "GET", host: "ts.net.evil.example", forbidden: true},
		{name: "suffix without the dot", method: "GET", host: "evilts.net", forbidden: true},
		{name: "empty Host", method: "GET", host: "", forbidden: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// An unrouted path: whatever passes the guard answers 404.
			req := httptest.NewRequest(tt.method, "/api/nope", nil)
			req.Host = tt.host
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tt.fetchSite)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			want := http.StatusNotFound
			if tt.forbidden {
				want = http.StatusForbidden
			}
			if rec.Code != want {
				t.Errorf("got %d, want %d (%s)", rec.Code, want, rec.Body)
			}
		})
	}
}

func TestOriginGuard_ForeignPostWritesNothing(t *testing.T) {
	dataDir := seedDataDir(t)
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}}))
	defer server.Close()

	// text/plain needs no preflight, so only the guard stops it.
	req, err := http.NewRequest(http.MethodPost, server.URL+"/api/job-listings/from-extension",
		strings.NewReader(`{"company":"Acme","description":"Go engineer."}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Origin", "https://evil.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "jobs")); !os.IsNotExist(err) {
		t.Errorf("expected nothing written, stat data/jobs: %v", err)
	}
}

// The extension routes answer CORS to the extension only, never to a page
// and never with "*".
func TestExtensionRoutes_CORSForExtensionOriginsOnly(t *testing.T) {
	handler := api.NewRouter(api.RouterConfig{DataDir: seedDataDir(t), GenerationClient: &fakeGenerationClient{}})
	routes := []struct{ method, path string }{
		{"POST", "/api/job-listings/from-extension"},
		{"POST", "/api/job-listings/capture-lookup"},
		{"PATCH", "/api/applications/x/status"},
	}
	origins := map[string]string{
		"moz-extension://abc":    "moz-extension://abc",
		"chrome-extension://abc": "chrome-extension://abc",
		"https://evil.example":   "",
		"":                       "",
	}
	for _, route := range routes {
		for origin, want := range origins {
			for _, method := range []string{"OPTIONS", route.method} {
				req := httptest.NewRequest(method, route.path, strings.NewReader(`{}`))
				req.Host = "localhost:8080"
				if origin != "" {
					req.Header.Set("Origin", origin)
				}
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
					t.Errorf("%s %s from %q: Allow-Origin %q, want %q", method, route.path, origin, got, want)
				}
			}
		}
	}
}
