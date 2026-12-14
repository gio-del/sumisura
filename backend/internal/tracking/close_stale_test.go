package tracking_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/gio-del/sumisura/backend/internal/tracking"
)

func writeSentApplication(t *testing.T, dataDir, id, status, updatedAt, followUpAt string) string {
	t.Helper()
	writeRecord(t, dataDir, "jobs", id+".md", fmt.Sprintf("---\nschemaVersion: %d\ntitle: Backend Engineer\ncompany: %s\nsource: manual\nsavedAt: \"2026-09-08T09:14:07Z\"\nral:\n    source: n/a\nfreshnessStatus: not-yet-checked\n---\n\nBuild Go services.\n", tracking.CurrentSchemaVersion, id))
	body := fmt.Sprintf("schemaVersion: %d\njobListingId: %s\nstatus: %s\nstatusUpdatedAt: %q\nmethod:\n    kind: portal\n    value: \"\"\n", tracking.CurrentSchemaVersion, id, status, updatedAt)
	if followUpAt != "" {
		body += fmt.Sprintf("followUpAt: %q\n", followUpAt)
	}
	writeRecord(t, dataDir, "applications", id+".md", body)
	v, err := tracking.ApplicationVersion(dataDir, id)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestCloseStaleApplications_ClosesStaleSentAsNoResponseKeepingHistory(t *testing.T) {
	dataDir := t.TempDir()
	now := time.Now()
	old := now.Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	v := writeSentApplication(t, dataDir, "acme", "sent", old, "")

	res := tracking.CloseStaleApplications(dataDir, []tracking.CloseStaleItem{{ID: "acme", Version: v}}, now, tracking.DefaultStaleThreshold)
	if len(res) != 1 || res[0].Outcome != tracking.CloseStaleClosed {
		t.Fatalf("expected closed, got %+v", res)
	}
	pair, err := tracking.Get(dataDir, "acme")
	if err != nil {
		t.Fatal(err)
	}
	a := pair.Application
	if a.Status != tracking.StatusWithdrawn || a.CloseReason != tracking.CloseReasonNoResponse {
		t.Errorf("expected withdrawn/no-response, got %s/%s", a.Status, a.CloseReason)
	}
	if len(a.StatusHistory) == 0 || a.StatusHistory[len(a.StatusHistory)-1].Status != tracking.StatusWithdrawn {
		t.Errorf("expected a Withdrawn history entry, got %+v", a.StatusHistory)
	}
	if a.StatusUpdatedAt == old {
		t.Error("expected statusUpdatedAt refreshed")
	}
}

func TestCloseStaleApplications_RefusesWhatIsNotStaleAndLeavesItUntouched(t *testing.T) {
	dataDir := t.TempDir()
	now := time.Now()
	old := now.Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	recent := now.Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	future := now.Add(5 * 24 * time.Hour).Format(tracking.FollowUpDateLayout)

	items := []tracking.CloseStaleItem{
		{ID: "recent", Version: writeSentApplication(t, dataDir, "recent", "sent", recent, "")},
		{ID: "future", Version: writeSentApplication(t, dataDir, "future", "sent", old, future)},
		{ID: "interviewing", Version: writeSentApplication(t, dataDir, "interviewing", "interviewing", old, "")},
		{ID: "saved", Version: writeSentApplication(t, dataDir, "saved", "saved", old, "")},
		{ID: "missing"},
	}
	res := tracking.CloseStaleApplications(dataDir, items, now, tracking.DefaultStaleThreshold)
	want := []tracking.CloseStaleOutcome{tracking.CloseStaleNotStale, tracking.CloseStaleNotStale, tracking.CloseStaleNotStale, tracking.CloseStaleNotStale, tracking.CloseStaleNotFound}
	for i, w := range want {
		if res[i].Outcome != w || res[i].Error == "" {
			t.Errorf("%s: expected %s with an error, got %+v", items[i].ID, w, res[i])
		}
	}
	for _, it := range items[:4] {
		if v, _ := tracking.ApplicationVersion(dataDir, it.ID); v != it.Version {
			t.Errorf("%s was modified", it.ID)
		}
	}
}

func TestCloseStaleApplications_ConflictOnOneDoesNotStopTheOthers(t *testing.T) {
	dataDir := t.TempDir()
	now := time.Now()
	old := now.Add(-30 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	vA := writeSentApplication(t, dataDir, "a", "sent", old, "")
	writeSentApplication(t, dataDir, "b", "sent", old, "")
	vC := writeSentApplication(t, dataDir, "c", "sent", old, "")

	res := tracking.CloseStaleApplications(dataDir, []tracking.CloseStaleItem{{ID: "a", Version: vA}, {ID: "b", Version: "stale-token"}, {ID: "c", Version: vC}}, now, tracking.DefaultStaleThreshold)
	got := []tracking.CloseStaleOutcome{res[0].Outcome, res[1].Outcome, res[2].Outcome}
	want := []tracking.CloseStaleOutcome{tracking.CloseStaleClosed, tracking.CloseStaleConflict, tracking.CloseStaleClosed}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("outcomes %v, want %v", got, want)
		}
	}
	pair, _ := tracking.Get(dataDir, "b")
	if pair.Application.Status != tracking.StatusSent {
		t.Errorf("conflicting record must stay Sent, got %s", pair.Application.Status)
	}
}
