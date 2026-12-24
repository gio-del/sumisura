package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/api"
)

// Ids taken from the URL must never reach a file outside their data folder,
// even when an encoded slash smuggles "../" into them.
func TestTraversalIDs_Answer4xxAndLeaveOutsideFilesAlone(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	for _, dir := range []string{"experience", "projects", "cover-letter-snippets", "jobs", "applications"} {
		if err := os.MkdirAll(filepath.Join(dataDir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// One canary per place a "../" id could land, each parseable as any of
	// the record types so that only the id check can reject it.
	const canary = "---\nkind: closing\nemployer: Canary\nstart: 2020-01\ntitle: Canary\ncompany: Canary\n---\n\n- canary\n"
	canaries := []string{
		filepath.Join(root, "canary.md"),
		filepath.Join(dataDir, "canary.md"),
	}
	for _, path := range canaries {
		if err := os.WriteFile(path, []byte(canary), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, ProjectRoot: root}))
	defer server.Close()

	const snippetBody = `{"kind":"closing","body":"overwritten"}`
	const entryBody = `{"type":"experience","employer":"X","role":"Y","start":"2020-01","bullets":["overwritten"]}`

	type request struct{ method, path, body string }
	var requests []request
	for _, id := range []string{"..%2Fcanary", "..%2F..%2Fcanary", "..%5C..%5Ccanary", "canary%00"} {
		snippet := "/api/master-data/cover-letter-snippets/" + id
		entry := "/api/master-data/entries/experience%2F" + id
		listing := "/api/job-listings/" + id
		application := "/api/applications/" + id
		requests = append(requests,
			request{"GET", snippet, ""},
			request{"PUT", snippet, snippetBody},
			request{"DELETE", snippet, ""},
			request{"GET", entry, ""},
			request{"PUT", entry, entryBody},
			request{"DELETE", entry, ""},
			request{"GET", listing, ""},
			request{"PATCH", listing, `{"title":"overwritten"}`},
			request{"DELETE", listing, ""},
			request{"POST", listing + "/archive", ""},
			request{"GET", application + "/mailto", ""},
			request{"PATCH", application + "/status", `{"status":"applied"}`},
			request{"POST", application + "/notes", `{"body":"overwritten"}`},
		)
	}

	for _, r := range requests {
		req, err := http.NewRequest(r.method, server.URL+r.path, strings.NewReader(r.body))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode < 400 || resp.StatusCode > 499 {
			t.Errorf("%s %s: expected 4xx, got %d: %s", r.method, r.path, resp.StatusCode, body)
		}
		for _, path := range canaries {
			content, err := os.ReadFile(path)
			if err != nil || string(content) != canary {
				t.Fatalf("%s %s: canary %s changed (err %v)", r.method, r.path, path, err)
			}
		}
	}

	if _, err := os.Stat(filepath.Join(dataDir, ".trash")); !os.IsNotExist(err) {
		t.Errorf("expected nothing to reach the trash, stat err %v", err)
	}
}

func TestHandNamedSnippetID_StillWorks(t *testing.T) {
	dataDir := t.TempDir()
	dir := filepath.Join(dataDir, "cover-letter-snippets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "My Closing_v2..md"), []byte("---\nkind: closing\n---\n\nBye.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir}))
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/master-data/cover-letter-snippets/My%20Closing_v2.")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
