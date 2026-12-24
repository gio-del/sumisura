package tracking

import (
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
