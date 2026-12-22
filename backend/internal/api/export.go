package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gio-del/sumisura/backend/internal/tracking"
)

func exportDataHandler(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var scope tracking.ExportScope
		switch r.URL.Query().Get("scope") {
		case "":
		case string(tracking.ScopeTracking):
			scope = tracking.ScopeTracking
		default:
			http.Error(w, `scope must be "tracking" or omitted`, http.StatusBadRequest)
			return
		}
		filename := fmt.Sprintf("sumisura-export-%s.zip", time.Now().UTC().Format("20060102T150405Z"))

		// The archive is built in full before anything is sent: these zips are
		// backups, and an error after the 200 would leave a truncated one that
		// looks like a successful download.
		archive, size, err := buildExportArchive(dataDir, scope)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer removeTempFile(archive)

		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		// A failure here means the client went away; the status is already
		// sent and Content-Length tells it the download is incomplete.
		if _, err := io.Copy(w, archive); err != nil {
			log.Printf("api: sending export archive: %v", err)
		}
	}
}

// buildExportArchive writes the whole export to a temporary file and returns
// it rewound, with its size. On success the caller owns the file and must
// pass it to removeTempFile; on error nothing is left behind.
func buildExportArchive(dataDir string, scope tracking.ExportScope) (*os.File, int64, error) {
	f, err := os.CreateTemp("", "sumisura-export-*.zip")
	if err != nil {
		return nil, 0, fmt.Errorf("export: creating temporary file: %w", err)
	}
	size, err := writeExportArchive(f, dataDir, scope)
	if err != nil {
		removeTempFile(f)
		return nil, 0, err
	}
	return f, size, nil
}

func writeExportArchive(f *os.File, dataDir string, scope tracking.ExportScope) (int64, error) {
	if err := tracking.ExportData(dataDir, f, scope); err != nil {
		return 0, err
	}
	size, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, fmt.Errorf("export: sizing temporary file: %w", err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return 0, fmt.Errorf("export: rewinding temporary file: %w", err)
	}
	return size, nil
}

func removeTempFile(f *os.File) {
	if err := f.Close(); err != nil {
		log.Printf("api: closing export temporary file: %v", err)
	}
	if err := os.Remove(f.Name()); err != nil {
		log.Printf("api: removing export temporary file: %v", err)
	}
}
