package tracking

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/postingkey"
)

func TestPendingCaptures_BrokenFile_IsSkippedReportedAndKept(t *testing.T) {
	dataDir := t.TempDir()
	const url = "https://www.example.com/careers/42"
	key, ok := postingkey.Of(url)
	if !ok {
		t.Fatal("no posting key")
	}
	broken := pendingCaptureIDFor(key)
	if err := writePendingCapture(dataDir, PendingCapture{ID: "other-0123456789ab", URL: "https://example.com/1"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pendingCapturePath(dataDir, broken), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	captures, problems, err := ListPendingCapturesWithProblems(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(captures) != 1 || captures[0].ID != "other-0123456789ab" {
		t.Fatalf("captures = %+v, want only the readable one", captures)
	}
	want := filepath.ToSlash(filepath.Join(pendingCapturesDir, broken+".json"))
	if len(problems) != 1 || problems[0].File != want || problems[0].Reason == "" {
		t.Fatalf("problems = %+v, want %s with a reason", problems, want)
	}

	// Saving the same posting some other way must not remove the broken file.
	if id, err := RemovePendingCaptureFor(dataDir, url); err != nil || id != "" {
		t.Fatalf("RemovePendingCaptureFor = %q, %v", id, err)
	}
	if got, err := os.ReadFile(pendingCapturePath(dataDir, broken)); err != nil || string(got) != "{" {
		t.Fatalf("broken file changed: %q, %v", got, err)
	}
}

// Records written while Other keys dropped the query are named after host and
// path alone (issue #412).
func TestPendingCaptures_NamedUnderTheQuerylessKey(t *testing.T) {
	dataDir := t.TempDir()
	const role = "https://careers.example.com/jobs?gh_jid=1"
	const page = "https://careers.example.com/jobs"
	pageKey, _ := postingkey.Of(page)
	old := pendingCaptureIDFor(pageKey)
	if err := writePendingCapture(dataDir, PendingCapture{ID: old, URL: role}); err != nil {
		t.Fatal(err)
	}

	share := func(url string) AddPendingCaptureResult {
		t.Helper()
		got, err := AddPendingCapture(context.Background(), dataDir, nil, nil, PendingCaptureInput{URL: url})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := share(role); got.Outcome != OutcomeAlreadyPending || got.PendingCapture.ID != old {
		t.Fatalf("sharing the same role = %+v, want already pending as %s", got, old)
	}
	added := share(page)
	if added.Outcome != OutcomePending || added.PendingCapture.ID == old {
		t.Fatalf("sharing another link = %+v, want a new record", added)
	}
	if got := share(page); got.Outcome != OutcomeAlreadyPending {
		t.Fatalf("sharing it twice = %+v, want already pending", got)
	}
	if id, err := RemovePendingCaptureFor(dataDir, page); err != nil || id != added.PendingCapture.ID {
		t.Fatalf("RemovePendingCaptureFor(page) = %q, %v", id, err)
	}
	if id, err := RemovePendingCaptureFor(dataDir, role); err != nil || id != old {
		t.Fatalf("RemovePendingCaptureFor(role) = %q, %v", id, err)
	}
}
