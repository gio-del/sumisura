package tracking

import (
	"context"
	"path/filepath"

	"github.com/gio-del/sumisura/backend/internal/atomicfile"
	"github.com/gio-del/sumisura/backend/internal/generation"
)

// Resolve re-attempts RAL Range resolution and/or Application Method
// inference for the Job Listing identified by id, for whichever of the two
// is currently Unresolved — skipping whichever is already resolved
// (stories 9, 12) — and writes back only the field(s) that changed. A field
// that fails again simply stays Unresolved; Resolve itself only errors on
// an unknown id (story 11, 17). Calling it when nothing is Unresolved is a
// safe no-op (story 13).
func Resolve(ctx context.Context, dataDir string, client Client, id string) (JobListing, Application, error) {
	listing, err := getJobListing(dataDir, id)
	if err != nil {
		return JobListing{}, Application{}, err
	}
	application, err := getApplication(dataDir, id)
	if err != nil {
		return JobListing{}, Application{}, err
	}

	// The calls can take minutes and run without the lock.
	var ral *generation.RALRange
	if listing.RAL.Source == generation.RALSourceUnresolved {
		r := resolveRALBestEffort(ctx, listing.JobDescription, "", client)
		ral = &r
	}
	var method *ApplicationMethod
	if application.Method.Kind == MethodUnresolved {
		m := resolveApplicationMethodBestEffort(ctx, listing.JobDescription, client)
		method = &m
	}
	RecordStandaloneUsage(dataDir, client)

	// Apply the results to the records as they are now, and only to fields
	// still Unresolved: a value entered during the wait wins.
	recordMu.Lock()
	defer recordMu.Unlock()

	listing, err = rereadJobListing(dataDir, listing)
	if err != nil {
		return JobListing{}, Application{}, err
	}
	application, err = getApplication(dataDir, id)
	if err != nil {
		return JobListing{}, Application{}, err
	}

	if ral != nil && listing.RAL.Source == generation.RALSourceUnresolved {
		listing.RAL = *ral
		if err := atomicfile.WriteFile(filepath.Join(dataDir, jobsDir, id+".md"), renderJobListing(listing), 0o644); err != nil {
			return JobListing{}, Application{}, err
		}
	}

	if method != nil && application.Method.Kind == MethodUnresolved {
		application.Method = *method
		if err := atomicfile.WriteFile(applicationPath(dataDir, id), renderApplication(application), 0o644); err != nil {
			return JobListing{}, Application{}, err
		}
	}

	return listing, application, nil
}
