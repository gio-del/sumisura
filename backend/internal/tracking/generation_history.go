package tracking

import (
	"path/filepath"

	"github.com/gio-del/sumisura/backend/internal/atomicfile"
)

// RecordGeneration appends record to the Application identified by id's
// Generation history (story 11), after the FE has rendered it via POST
// /api/generations/render. Always appends — regenerating (story 12) never
// overwrites a prior record (story 13). The record is stamped at
// CurrentSchemaVersion, so its empty fields read as genuinely empty; the
// Application's own version is carried through unchanged.
func RecordGeneration(dataDir, id string, record GenerationRecord) (Application, error) {
	recordMu.Lock()
	defer recordMu.Unlock()

	application, err := getApplication(dataDir, id)
	if err != nil {
		return Application{}, err
	}
	record.SchemaVersion = CurrentSchemaVersion
	application.Generations = append(application.Generations, record)

	if err := atomicfile.WriteFile(filepath.Join(dataDir, applicationsDir, id+".md"), renderApplication(application), 0o644); err != nil {
		return Application{}, err
	}
	return application, nil
}
