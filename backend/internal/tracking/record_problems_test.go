package tracking

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestListWithProblemsSkipsBrokenAndIncompleteRecords(t *testing.T) {
	dataDir := t.TempDir()
	files := map[string]string{
		"jobs/good.md":           "---\nschemaVersion: 7\ncompany: Good\nurl: https://example.com/jobs/1\n---\n\nJD\n",
		"applications/good.md":   "schemaVersion: 7\njobListingId: good\nstatus: saved\n",
		"jobs/broken.md":         "---\ncompany: \"Broken\n---\n",
		"applications/broken.md": "schemaVersion: 7\nstatus: sent\nstatusUpdatedAt: \"2000-01-01T00:00:00Z\"\n",
		"jobs/alone.md":          "---\nschemaVersion: 7\ncompany: Alone\nurl: https://example.com/jobs/2\n---\n\nJD\n",
		"jobs/newer.md":          "---\nschemaVersion: 99\ncompany: Newer\n---\n\nJD\n",
		"applications/newer.md":  "schemaVersion: 7\nstatus: saved\n",
		"applications/orphan.md": "schemaVersion: 7\nstatus: saved\n",
	}
	for name, content := range files {
		path := filepath.Join(dataDir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	listings, problems, err := ListWithProblems(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(listings) != 1 || listings[0].JobListing.ID != "good" {
		t.Fatalf("listings = %+v, want only good", listings)
	}
	want := []struct{ file, reason string }{
		{"applications/orphan.md", "no Job Listing file"},
		{"jobs/alone.md", "no Application file"},
		{"jobs/broken.md", "frontmatter"},
		{"jobs/newer.md", "unsupported schema version"},
	}
	if len(problems) != len(want) {
		t.Fatalf("problems = %+v, want %d", problems, len(want))
	}
	for i, w := range want {
		if problems[i].File != w.file || !strings.Contains(problems[i].Reason, w.reason) && w.file != "jobs/broken.md" {
			t.Errorf("problems[%d] = %+v, want %s (%s)", i, problems[i], w.file, w.reason)
		}
	}

	// A bulk close never touches the Application of a skipped Job Listing.
	version, err := ApplicationVersion(dataDir, "broken")
	if err != nil {
		t.Fatal(err)
	}
	results := CloseStaleApplications(dataDir, []CloseStaleItem{{ID: "broken", Version: version}}, time.Now(), DefaultStaleThreshold)
	if results[0].Outcome != CloseStaleFailed {
		t.Errorf("close stale = %+v, want failed", results[0])
	}

	// A half-done save can be repeated, without overwriting an orphan.
	if _, found, err := findByPostingKey(dataDir, "https://example.com/jobs/2"); err != nil || found {
		t.Errorf("half-saved listing: found = %v, err = %v", found, err)
	}
	listing, _, err := Save(context.Background(), dataDir, nil, nil, SaveRequest{Company: "Orphan", JobDescription: "JD"})
	if err != nil {
		t.Fatal(err)
	}
	if listing.ID != "orphan-2" {
		t.Errorf("id = %q, want orphan-2", listing.ID)
	}

	for name, content := range files {
		got, err := os.ReadFile(filepath.Join(dataDir, name))
		if err != nil || string(got) != content {
			t.Errorf("%s changed: %q, %v", name, got, err)
		}
	}
}
