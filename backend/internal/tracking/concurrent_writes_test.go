package tracking_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"sync"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/generation"
	"github.com/gio-del/sumisura/backend/internal/tracking"
)

// hookClient runs onRAL while a RAL Range call is "in flight".
type hookClient struct {
	fakeFreshnessClient
	onRAL func() (generation.RALRange, error)
}

func (c hookClient) EstimateRAL(context.Context, string) (generation.RALRange, error) {
	return c.onRAL()
}

func saveForConcurrency(t *testing.T, dataDir string, client tracking.Client) tracking.JobListing {
	t.Helper()
	listing, _, err := tracking.Save(context.Background(), dataDir, client, nil, tracking.SaveRequest{
		Company:        "Acme Corp",
		URL:            "https://boards.example.com/acme/jobs/1",
		JobDescription: "Go backend engineer.",
	})
	if err != nil {
		t.Fatal(err)
	}
	return listing
}

func assertGone(t *testing.T, dataDir, id string) {
	t.Helper()
	if _, err := tracking.GetJobListing(dataDir, id); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted Job Listing is back: err = %v", err)
	}
	_, problems, err := tracking.ListWithProblems(dataDir)
	if err != nil || len(problems) != 0 {
		t.Fatalf("expected a clean list, got problems %v, err %v", problems, err)
	}
}

func TestCheckFreshness_KeepsAnEditMadeDuringTheCheck(t *testing.T) {
	dataDir := t.TempDir()
	listing := saveForConcurrency(t, dataDir, fakeFreshnessClient{})

	doer := fakeFreshnessDoer{do: func(*http.Request) (*http.Response, error) {
		if _, err := tracking.SetArchived(dataDir, listing.ID, true); err != nil {
			t.Error(err)
		}
		return emptyFreshnessResponse(http.StatusOK), nil
	}}
	if _, err := tracking.CheckFreshness(context.Background(), dataDir, doer, listing.ID); err != nil {
		t.Fatal(err)
	}

	got, err := tracking.GetJobListing(dataDir, listing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Archived || got.FreshnessStatus != tracking.FreshnessLive {
		t.Fatalf("archived = %v, freshness = %q", got.Archived, got.FreshnessStatus)
	}
}

func TestCheckFreshness_DoesNotRecreateADeletedListing(t *testing.T) {
	dataDir := t.TempDir()
	listing := saveForConcurrency(t, dataDir, fakeFreshnessClient{})

	doer := fakeFreshnessDoer{do: func(*http.Request) (*http.Response, error) {
		if err := tracking.Delete(dataDir, listing.ID); err != nil {
			t.Error(err)
		}
		return emptyFreshnessResponse(http.StatusOK), nil
	}}
	if _, err := tracking.CheckFreshness(context.Background(), dataDir, doer, listing.ID); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
	assertGone(t, dataDir, listing.ID)
}

func TestCheckAllFreshness_SkipsAListingDeletedDuringTheCheck(t *testing.T) {
	dataDir := t.TempDir()
	listing := saveForConcurrency(t, dataDir, fakeFreshnessClient{})

	doer := fakeFreshnessDoer{do: func(*http.Request) (*http.Response, error) {
		if err := tracking.Delete(dataDir, listing.ID); err != nil {
			t.Error(err)
		}
		return emptyFreshnessResponse(http.StatusOK), nil
	}}
	result, err := tracking.CheckAllFreshness(context.Background(), dataDir, doer)
	if err != nil {
		t.Fatal(err)
	}
	if result.Checked != 0 || len(result.Errors) != 0 {
		t.Fatalf("unexpected result %+v", result)
	}
	assertGone(t, dataDir, listing.ID)
}

// unresolvedListing saves a Job Listing whose RAL Range is Unresolved.
func unresolvedListing(t *testing.T, dataDir string) tracking.JobListing {
	t.Helper()
	listing := saveForConcurrency(t, dataDir, hookClient{onRAL: func() (generation.RALRange, error) {
		return generation.RALRange{}, errors.New("unavailable")
	}})
	if listing.RAL.Source != generation.RALSourceUnresolved {
		t.Fatalf("expected an Unresolved RAL Range, got %q", listing.RAL.Source)
	}
	return listing
}

func TestResolve_KeepsEditsMadeWhileWaiting(t *testing.T) {
	dataDir := t.TempDir()
	listing := unresolvedListing(t, dataDir)

	lo, hi := 40000, 50000
	client := hookClient{onRAL: func() (generation.RALRange, error) {
		high := tracking.PriorityHigh
		_, err := tracking.CorrectJobListingIfMatch(dataDir, listing.ID, tracking.JobListingCorrection{
			Priority: &high,
			RAL:      &generation.RALRange{Min: &lo, Max: &hi, Currency: "EUR"},
		}, "")
		if err != nil {
			t.Error(err)
		}
		return generation.RALRange{Source: generation.RALSourceNA}, nil
	}}
	got, _, err := tracking.Resolve(context.Background(), dataDir, client, listing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Priority != tracking.PriorityHigh || got.RAL.Source != generation.RALSourceManual {
		t.Fatalf("priority = %q, RAL source = %q", got.Priority, got.RAL.Source)
	}
}

func TestResolve_DoesNotRecreateADeletedListing(t *testing.T) {
	dataDir := t.TempDir()
	listing := unresolvedListing(t, dataDir)

	client := hookClient{onRAL: func() (generation.RALRange, error) {
		if err := tracking.Delete(dataDir, listing.ID); err != nil {
			t.Error(err)
		}
		return generation.RALRange{Source: generation.RALSourceNA}, nil
	}}
	if _, _, err := tracking.Resolve(context.Background(), dataDir, client, listing.ID); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
	assertGone(t, dataDir, listing.ID)
}

// saveBoth runs two Saves that are both past the first duplicate check
// before either writes.
func saveBoth(t *testing.T, dataDir string, urls [2]string) (ids [2]string, errs [2]error) {
	t.Helper()
	var arrived, done sync.WaitGroup
	arrived.Add(2)
	client := hookClient{onRAL: func() (generation.RALRange, error) {
		arrived.Done()
		arrived.Wait()
		return generation.RALRange{Source: generation.RALSourceNA}, nil
	}}
	for i, url := range urls {
		done.Add(1)
		go func() {
			defer done.Done()
			listing, _, err := tracking.Save(context.Background(), dataDir, client, nil, tracking.SaveRequest{
				Company: "Acme Corp", URL: url, JobDescription: "Go backend engineer.",
			})
			ids[i], errs[i] = listing.ID, err
		}()
	}
	done.Wait()
	return ids, errs
}

func TestSave_ConcurrentSameURL_CreatesOneListing(t *testing.T) {
	dataDir := t.TempDir()
	url := "https://boards.example.com/acme/jobs/1"
	_, errs := saveBoth(t, dataDir, [2]string{url, url})

	if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs[0], errs[1]), tracking.ErrDuplicate) {
		t.Fatalf("expected one success and one duplicate, got %v", errs)
	}
	items, err := tracking.List(dataDir)
	if err != nil || len(items) != 1 {
		t.Fatalf("expected one Job Listing, got %d, err %v", len(items), err)
	}
}

func TestSave_ConcurrentSameCompany_CreatesTwoRecords(t *testing.T) {
	dataDir := t.TempDir()
	ids, errs := saveBoth(t, dataDir, [2]string{
		"https://boards.example.com/acme/jobs/1",
		"https://boards.example.com/acme/jobs/2",
	})

	if errs[0] != nil || errs[1] != nil || ids[0] == ids[1] {
		t.Fatalf("expected two distinct saves, got ids %v, errs %v", ids, errs)
	}
	items, err := tracking.List(dataDir)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected two Job Listings, got %d, err %v", len(items), err)
	}
}
