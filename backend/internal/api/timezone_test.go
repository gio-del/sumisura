package api

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/gio-del/sumisura/backend/internal/tracking"
)

// Interview times are wall-clock values read in the process's zone, which an
// installation sets with TZ (issue #410). Go reads TZ once at start-up, so
// the test runs itself again with it set.
func TestInterviewLaterTodayInLocalZone(t *testing.T) {
	const zone = "America/New_York"
	if os.Getenv("SUMISURA_TZ_CHILD") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "TZ="+zone, "SUMISURA_TZ_CHILD=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("with TZ=%s: %v\n%s", zone, err, out)
		}
		return
	}

	// 17:00 in New York, 22:00 UTC: the 18:00 interview is still ahead,
	// though UTC is already past that wall-clock time.
	now := time.Date(2026, 11, 5, 22, 0, 0, 0, time.UTC).In(time.Local)
	item := icsItem("a", "Acme", "Dev", tracking.StatusInterviewing, "")
	item.Application.Interviews = []tracking.Interview{{At: "2026-11-05T18:00"}}
	items := []tracking.ListingWithApplication{item}

	today := tracking.BuildToday(items, now, tracking.DefaultStaleThreshold)
	if len(today.Interviews) != 1 {
		t.Errorf("Today: want the interview, got %+v", today.Interviews)
	}
	if out := writeFollowUpsICS(items, "", now); !strings.Contains(out, "DTSTART:20261105T180000\r\n") {
		t.Errorf(".ics: interview missing:\n%s", out)
	}
}
