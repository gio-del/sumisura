package tracking

import (
	"os"
	"sync"
)

// recordMu serialises every read-then-write of a Job Listing or Application
// file, so one writer never overwrites another's change with an older copy.
// Hold it from the read the write is based on to the write itself, and never
// across a network or Claude call: re-read the record after the wait instead.
// It covers this process only; the If-Match version token covers the rest.
var recordMu sync.Mutex

// rereadJobListing reads before's record again after a wait. A record deleted
// meanwhile is os.ErrNotExist, also when its slug already names a newer save.
func rereadJobListing(dataDir string, before JobListing) (JobListing, error) {
	current, err := getJobListing(dataDir, before.ID)
	if err != nil {
		return JobListing{}, err
	}
	if current.SavedAt != before.SavedAt {
		return JobListing{}, os.ErrNotExist
	}
	return current, nil
}
