package api_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gio-del/sumisura/backend/internal/api"
	"github.com/gio-del/sumisura/backend/internal/atsboard"
)

// slowBoards serves empty Greenhouse boards, fails the ones named "down",
// and records the most requests it ever had in flight.
type slowBoards struct {
	inFlight, most atomic.Int32
}

func (s *slowBoards) Do(req *http.Request) (*http.Response, error) {
	now := s.inFlight.Add(1)
	defer s.inFlight.Add(-1)
	for {
		most := s.most.Load()
		if now <= most || s.most.CompareAndSwap(most, now) {
			break
		}
	}
	time.Sleep(20 * time.Millisecond)
	if strings.Contains(req.URL.Path, "down") {
		return nil, errors.New("connection refused")
	}
	status := http.StatusOK
	if strings.Contains(req.URL.Path, "gone") {
		status = http.StatusNotFound
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"jobs": []}`)), Request: req}, nil
}

func TestListTrackedBoards_FailingBoards_AreReportedAndOrderKept(t *testing.T) {
	dataDir := seedDataDir(t)
	slugs := []string{"a", "down", "b", "gone", "c", "d", "e", "f"}
	for _, slug := range slugs {
		if _, err := atsboard.AddTrackedBoard(dataDir, atsboard.ProviderGreenhouse, slug, ""); err != nil {
			t.Fatal(err)
		}
	}
	boards := &slowBoards{}
	server := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}, ATSHTTPDoer: boards}))
	t.Cleanup(server.Close)

	res, err := http.Get(server.URL + "/api/ats/tracked-boards")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var got []struct {
		Slug  string `json:"slug"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}

	var order []string
	for _, b := range got {
		order = append(order, b.Slug)
		switch b.Slug {
		case "down":
			if !strings.Contains(b.Error, "connection refused") {
				t.Errorf("down: error = %q", b.Error)
			}
		case "gone":
			if !strings.Contains(b.Error, "board not found") {
				t.Errorf("gone: error = %q", b.Error)
			}
		default:
			if b.Error != "" {
				t.Errorf("%s: error = %q, want none", b.Slug, b.Error)
			}
		}
	}
	if !slices.Equal(order, slugs) {
		t.Errorf("order = %v, want %v", order, slugs)
	}
	if most := boards.most.Load(); most < 2 || most > 3 {
		t.Errorf("most fetches in flight = %d, want 2 or 3", most)
	}
}
