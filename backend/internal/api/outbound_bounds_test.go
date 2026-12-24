package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gio-del/sumisura/backend/internal/api"
	"github.com/gio-del/sumisura/backend/internal/outbound"
)

// With no injected doer the router must use the bounded shared client, so a
// site that never answers can't hang the bulk recheck.
func TestCheckAllFreshness_HungSiteEndsAsUnknown(t *testing.T) {
	allowLoopback(t)
	previous := outbound.Client.Timeout
	outbound.Client.Timeout = 200 * time.Millisecond
	t.Cleanup(func() { outbound.Client.Timeout = previous })

	release := make(chan struct{})
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/hung" {
			<-release
		}
	}))
	t.Cleanup(site.Close)
	t.Cleanup(func() { close(release) }) // runs before site.Close

	dataDir := seedDataDir(t)
	saver := httptest.NewServer(api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}}))
	defer saver.Close()
	saveJobListingWithURL(t, saver.URL, "Hung Corp", site.URL+"/hung")
	saveJobListingWithURL(t, saver.URL, "Fine Corp", site.URL+"/fine")

	router := api.NewRouter(api.RouterConfig{DataDir: dataDir, GenerationClient: &fakeGenerationClient{}})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "http://localhost/api/job-listings/check-freshness", nil)
	router.ServeHTTP(rec, req)

	var result struct {
		Checked, Live, Unknown int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("status %d, body %q: %v", rec.Code, rec.Body, err)
	}
	if result.Checked != 2 || result.Live != 1 || result.Unknown != 1 {
		t.Errorf("result = %+v, want 2 checked: 1 live, 1 unknown", result)
	}
}
