package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/api"
)

// send posts body as it is. With chunked, the request declares no length,
// so only reading it can find out that it is too large.
func send(t *testing.T, method, url, body string, chunked bool) (int, string, http.Header) {
	t.Helper()
	var reader io.Reader = strings.NewReader(body)
	if chunked {
		reader = io.MultiReader(reader)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(got), resp.Header
}

// oversized is a valid JSON object a little over n bytes.
func oversized(n int) string {
	return `{"padding":"` + strings.Repeat("a", n) + `"}`
}

func TestBodyLimit_OversizedWritesAnswer413AndWriteNothing(t *testing.T) {
	dataDir := t.TempDir()
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, ProjectRoot: t.TempDir(), GenerationClient: importFake()}))
	t.Cleanup(server.Close)

	routes := []struct{ method, path string }{
		{"POST", "/api/master-data/entries"},
		{"PUT", "/api/master-data/entries/experience/acme"},
		{"POST", "/api/master-data/import/preview"},
		{"POST", "/api/master-data/import/entries"},
		{"PUT", "/api/master-data/profile"},
		{"POST", "/api/master-data/cover-letter-snippets"},
		{"PUT", "/api/master-data/cover-letter-snippets/opening"},
		{"POST", "/api/job-listings"},
		{"POST", "/api/job-listings/from-extension"},
		{"POST", "/api/job-listings/capture-lookup"},
		{"PATCH", "/api/job-listings/acme"},
		{"POST", "/api/pending-captures"},
		{"POST", "/api/pending-captures/acme/complete"},
		{"POST", "/api/pending-captures/acme/hints"},
		{"POST", "/api/applications/close-stale"},
		{"PATCH", "/api/applications/acme/status"},
		{"PATCH", "/api/applications/acme/method"},
		{"POST", "/api/applications/acme/contacts"},
		{"PATCH", "/api/applications/acme/contacts/c1"},
		{"PATCH", "/api/applications/acme/follow-up"},
		{"PATCH", "/api/applications/acme/interviews"},
		{"PATCH", "/api/applications/acme/close-reason"},
		{"POST", "/api/applications/acme/generations"},
		{"POST", "/api/applications/acme/notes"},
		{"PATCH", "/api/applications/acme/notes/n1"},
		{"POST", "/api/generations"},
		{"POST", "/api/generations/preview"},
		{"POST", "/api/generations/render"},
		{"POST", "/api/ats/tracked-boards"},
	}
	body := oversized(2 << 20)
	for _, route := range routes {
		for _, chunked := range []bool{false, true} {
			status, got, _ := send(t, route.method, server.URL+route.path, body, chunked)
			if status != http.StatusRequestEntityTooLarge || !strings.Contains(got, "too large") {
				t.Errorf("%s %s (chunked=%v) = %d %q, want 413", route.method, route.path, chunked, status, got)
			}
		}
	}
	if files, err := os.ReadDir(dataDir); err != nil || len(files) != 0 {
		t.Errorf("data/ holds %d entries after refused writes (err %v), want none", len(files), err)
	}
}

func TestBodyLimit_LargeJobDescriptionIsAccepted(t *testing.T) {
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: t.TempDir(), ProjectRoot: t.TempDir(), GenerationClient: importFake()}))
	t.Cleanup(server.Close)

	body := `{"company":"Acme","title":"Engineer","jobDescription":"` + strings.Repeat("Build reliable services. ", 8000) + `"}`
	status, got, _ := send(t, http.MethodPost, server.URL+"/api/job-listings", body, false)
	if status != http.StatusCreated {
		t.Fatalf("status = %d %q, want 201", status, got)
	}
}

func TestBodyLimit_OversizedSignInAnswers413WithoutCookie(t *testing.T) {
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: t.TempDir(), ProjectRoot: t.TempDir(), LANAuthToken: "secret"}))
	t.Cleanup(server.Close)

	// The right token, so only the size can be what refuses it.
	body := `{"token":"secret","padding":"` + strings.Repeat("a", 4<<10) + `"}`
	for _, chunked := range []bool{false, true} {
		status, got, header := send(t, http.MethodPost, server.URL+"/api/auth/session", body, chunked)
		if status != http.StatusRequestEntityTooLarge {
			t.Errorf("chunked=%v: status = %d %q, want 413", chunked, status, got)
		}
		if cookie := header.Get("Set-Cookie"); cookie != "" {
			t.Errorf("chunked=%v: refused sign-in set a cookie", chunked)
		}
	}
	if status, got, _ := send(t, http.MethodPost, server.URL+"/api/auth/session", `{"token":"secret"}`, false); status != http.StatusNoContent {
		t.Errorf("normal sign-in = %d %q, want 204", status, got)
	}
}
