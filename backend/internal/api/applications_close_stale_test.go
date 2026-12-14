package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/gio-del/sumisura/backend/internal/api"
	"github.com/gio-del/sumisura/backend/internal/tracking"
)

func TestCloseStaleApplications_ConflictIsReportedPerIdAndOthersAreClosed(t *testing.T) {
	dataDir := seedDataDir(t)
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}}))
	defer server.Close()

	old := time.Now().Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	var items []map[string]string
	for _, company := range []string{"Acme", "Globex"} {
		id := saveJobListingWithURL(t, server.URL, company, "https://boards.example.com/"+company)
		path := filepath.Join(dataDir, "applications", id+".md")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		aged := regexp.MustCompile(`(?m)^status:.*$`).ReplaceAllString(string(raw), "status: sent")
		aged = regexp.MustCompile(`(?m)^statusUpdatedAt:.*$`).ReplaceAllString(aged, "statusUpdatedAt: \""+old+"\"")
		if err := os.WriteFile(path, []byte(aged), 0o644); err != nil {
			t.Fatal(err)
		}
		v, err := tracking.ApplicationVersion(dataDir, id)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, map[string]string{"id": id, "version": v})
	}
	items[1]["version"] = "stale-token"

	resp := postJSON(t, server.URL+"/api/applications/close-stale", map[string]any{"items": items})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var out struct {
		Closed  int
		Results []struct{ ID, Outcome, Error string }
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Closed != 1 || len(out.Results) != 2 || out.Results[0].Outcome != "closed" || out.Results[1].Outcome != "conflict" || out.Results[1].ID != items[1]["id"] {
		t.Errorf("unexpected response: %+v", out)
	}

	empty := postJSON(t, server.URL+"/api/applications/close-stale", map[string]any{"items": []any{}})
	defer empty.Body.Close()
	if empty.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for no items, got %d", empty.StatusCode)
	}
}
