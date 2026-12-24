package generation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// hangingBinary puts a `name` that never exits first on PATH and returns the
// file it writes its process id to.
func hangingBinary(t *testing.T, name string) (pidFile string) {
	t.Helper()
	dir := t.TempDir()
	pidFile = filepath.Join(dir, "pid")
	script := "#!/bin/sh\necho $$ > '" + pidFile + "'\nexec sleep 60\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return pidFile
}

func shortenTimeout(t *testing.T, limit *time.Duration, to time.Duration) {
	t.Helper()
	prev := *limit
	*limit = to
	t.Cleanup(func() { *limit = prev })
}

func assertProcessGone(t *testing.T, pidFile string) {
	t.Helper()
	content, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the fake binary never ran: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("process %d is still there (kill -0: %v)", pid, err)
	}
}

func TestRender_HungTypst_FailsAtTheTimeLimit(t *testing.T) {
	projectRoot, dataDir := seedRenderProject(t)
	pidFile := hangingBinary(t, "typst")
	shortenTimeout(t, &typstTimeout, 500*time.Millisecond)

	start := time.Now()
	_, err := Render(context.Background(), projectRoot, dataDir, RenderRequest{Slug: "acme-corp"})
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "did not finish within 500ms") {
		t.Fatalf("expected a timeout error, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("Render took %s", elapsed)
	}
	assertProcessGone(t, pidFile)
}

func TestRender_CancelledContext_StopsTypst(t *testing.T) {
	projectRoot, dataDir := seedRenderProject(t)
	pidFile := hangingBinary(t, "typst")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		// Cancel once the process is running.
		for ctx.Err() == nil {
			if content, err := os.ReadFile(pidFile); err == nil && strings.HasSuffix(string(content), "\n") {
				cancel()
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	_, err := Render(ctx, projectRoot, dataDir, RenderRequest{Slug: "acme-corp"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a cancellation error, got %v", err)
	}
	assertProcessGone(t, pidFile)
}

func TestRender_HungPdftotext_ReportsUnavailableAndStillRenders(t *testing.T) {
	requireBinary(t, "typst")
	projectRoot, dataDir := seedRenderProject(t)
	pidFile := hangingBinary(t, "pdftotext")
	shortenTimeout(t, &pdftotextTimeout, 500*time.Millisecond)

	result, err := Render(context.Background(), projectRoot, dataDir, RenderRequest{Slug: "acme-corp"})
	if err != nil {
		t.Fatalf("a hung pdftotext must not fail Render: %v", err)
	}
	report := result.ATSReports.CV
	if report.Status != ParsabilityUnavailable || !strings.Contains(report.Reason, "did not finish within 500ms") {
		t.Errorf("expected an unavailable report naming the timeout, got %+v", report)
	}
	assertProcessGone(t, pidFile)
}
