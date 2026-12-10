package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/api"
)

func TestListJobListings_QueryFindsNote_ReportsMatchedIn(t *testing.T) {
	dataDir := seedDataDir(t)
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}}))
	defer server.Close()

	resp := postJSON(t, server.URL+"/api/job-listings", map[string]any{"company": "Note Corp", "jobDescription": "Plain role."})
	var created struct {
		ID         string `json:"id"`
		JobListing struct {
			ID string `json:"id"`
		} `json:"jobListing"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	id := created.ID
	if id == "" {
		id = created.JobListing.ID
	}
	if id == "" {
		t.Fatal("create response carries no id")
	}
	postJSON(t, server.URL+"/api/job-listings", map[string]any{"company": "Other Corp", "jobDescription": "Another."}).Body.Close()
	postJSON(t, server.URL+"/api/applications/"+id+"/notes", map[string]any{"body": "Recruiter mentioned a Flexible budget"}).Body.Close()

	get, err := http.Get(server.URL + "/api/job-listings?q=FLEXIBLE")
	if err != nil {
		t.Fatal(err)
	}
	defer get.Body.Close()
	var rows []map[string]any
	if err := json.NewDecoder(get.Body).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("want 1 row, got %d", len(rows))
	}
	if rows[0]["matchedIn"] != "note" {
		t.Fatalf("matchedIn = %v, want note", rows[0]["matchedIn"])
	}
}
