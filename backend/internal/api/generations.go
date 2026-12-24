package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/gio-del/sumisura/backend/internal/generation"
	"github.com/gio-del/sumisura/backend/internal/outbound"
	"github.com/gio-del/sumisura/backend/internal/tracking"
)

var generationSlugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// generationFileContentTypes allowlists the files Render produces under
// output/<slug>/ that may be served/downloaded (story 10's PDF preview,
// story 11's downloads) — never an arbitrary path under projectRoot.
var generationFileContentTypes = map[string]string{
	"cv.pdf":           "application/pdf",
	"cover-letter.pdf": "application/pdf",
	"cover-letter.txt": "text/plain; charset=utf-8",
}

// listGenerationsHandler answers the "every CV generated so far" index
// (issue #173). It needs both roots: the records live under dataDir, the
// output directories under projectRoot.
func listGenerationsHandler(dataDir, projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		index, err := tracking.ListGenerations(dataDir, projectRoot)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, emptyIfNil(index))
	}
}

// deleteGenerationHandler removes one Generation's output/<slug>/
// directory — the PDFs and the assembled JSON beside them.
//
// It deletes derived artifacts only (ADR-0018): a Generation recorded
// against an Application keeps its record, which is the durable trace of
// what was sent, at what cost and with what groundedness verdict, and which
// the Generated CVs page then shows with its files reported missing. An
// unrecorded Generation has no record to keep, so deleting its directory
// removes it entirely.
//
// Deleting a directory that is already gone succeeds: the caller asked for
// it not to be there.
func deleteGenerationHandler(projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		// The same pattern the file-serving route validates against. It
		// admits no dot, slash or empty segment, so the join below cannot
		// escape output/ — never delete a path built from an unchecked slug.
		if !generationSlugRe.MatchString(slug) {
			http.NotFound(w, r)
			return
		}

		if err := os.RemoveAll(filepath.Join(projectRoot, "output", slug)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func getGenerationFileHandler(projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		file := r.PathValue("file")

		contentType, allowed := generationFileContentTypes[file]
		if !allowed || !generationSlugRe.MatchString(slug) {
			http.NotFound(w, r)
			return
		}

		path := filepath.Join(projectRoot, "output", slug, file)
		if _, err := os.Stat(path); err != nil {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", contentType)
		http.ServeFile(w, r, path)
	}
}

// getATSReportsHandler answers a Generation's ATS Reports (issue #198),
// from its record or from its output directory; 404 when it has none.
func getATSReportsHandler(dataDir, projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		if !generationSlugRe.MatchString(slug) {
			http.NotFound(w, r)
			return
		}
		reports, err := tracking.GetATSReports(dataDir, projectRoot, slug)
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "no ATS report recorded for this generation", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, reports)
	}
}

// compareGenerationsHandler answers the read-only textual difference between
// two Generations' output directories (a and b are slugs); 404 when either
// directory is missing. It never calls Claude.
func compareGenerationsHandler(dataDir, projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, b := r.URL.Query().Get("a"), r.URL.Query().Get("b")
		if !generationSlugRe.MatchString(a) || !generationSlugRe.MatchString(b) {
			http.Error(w, "a and b must be generation slugs", http.StatusBadRequest)
			return
		}
		result, err := generation.CompareGenerations(dataDir, projectRoot, a, b)
		if errors.Is(err, generation.ErrGenerationNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}

// renderGenerationHandler is a pass-through to generation.Render. The
// request's slug is only a label: Render derives the unique output
// directory from it (issue #105) and the response's slug names the one it
// actually wrote, which is what callers must record and serve from.
func renderGenerationHandler(dataDir, projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req generation.RenderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
			return
		}

		result, err := generation.Render(r.Context(), projectRoot, dataDir, req)
		if errors.Is(err, generation.ErrInvalidRenderRequest) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}

// loadBaseSelection resolves req.BasedOn (issue #315): it must name a
// Generation recorded against an Application of this installation, whose
// selection.json is readable. Anything else is a 400 with a clear message.
func loadBaseSelection(dataDir, projectRoot string, req *generation.GenerateRequest) error {
	if req.BasedOn == "" {
		return nil
	}
	index, err := tracking.ListGenerations(dataDir, projectRoot)
	if err != nil {
		return err
	}
	found := false
	for _, g := range index {
		if g.Slug == req.BasedOn && g.Recorded {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("%w: basedOn %q is not an approved Generation of this installation", errBadBasedOn, req.BasedOn)
	}
	content, err := os.ReadFile(filepath.Join(projectRoot, "output", req.BasedOn, "selection.json"))
	var selection generation.SelectionResult
	if err != nil || json.Unmarshal(content, &selection) != nil {
		return fmt.Errorf("%w: Generation %q has no readable selection to start from", errBadBasedOn, req.BasedOn)
	}
	req.BaseSelection = &selection
	return nil
}

var errBadBasedOn = errors.New("invalid basedOn")

func createGenerationHandler(dataDir, projectRoot string, client generation.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req generation.GenerateRequest
		if r.Body != nil && r.ContentLength != 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
				return
			}
		}

		if err := loadBaseSelection(dataDir, projectRoot, &req); errors.Is(err, errBadBasedOn) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		result, err := generation.Generate(r.Context(), dataDir, client, req)
		if err != nil {
			// No GenerationRecord will carry the usage of the calls already
			// billed, so it goes to the standalone usage log.
			tracking.RecordStandaloneUsage(dataDir, client)
		}
		if writeStopError(w, err) {
			return
		}
		if errors.Is(err, generation.ErrInvalidSelection) {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if errors.Is(err, outbound.ErrBlockedAddress) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}

// previewGenerationHandler serves the Selection-only preview (see the
// "Dry-run Selection preview" PRD): same request shape as
// createGenerationHandler, but never calls Rewrite, Cover Letter drafting,
// RAL Range estimation, or Render, and nothing about the response is ever
// persisted against an Application.
func previewGenerationHandler(dataDir string, client generation.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req generation.GenerateRequest
		if r.Body != nil && r.ContentLength != 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
				return
			}
		}

		result, err := generation.Preview(r.Context(), dataDir, client, req)
		// A preview has no GenerationRecord to carry its usage, so it goes
		// to the standalone usage log — drained now, even on failure (the
		// call was still billed), so it can't leak into the next Generation.
		tracking.RecordStandaloneUsage(dataDir, client)
		if writeStopError(w, err) {
			return
		}
		if errors.Is(err, generation.ErrInvalidSelection) {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if errors.Is(err, outbound.ErrBlockedAddress) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}

// diskUsageHandler answers the footprint of output/ and which Generations
// are proposed as superseded (issue #285). olderThanDays (default 90) is how
// long an Application must have been Rejected/Withdrawn. It only reports;
// deleting goes through DELETE /api/generations/{slug}.
func diskUsageHandler(dataDir, projectRoot string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		days := tracking.DefaultSupersededAfterDays
		if raw := r.URL.Query().Get("olderThanDays"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 0 {
				http.Error(w, "olderThanDays must be a non-negative integer", http.StatusBadRequest)
				return
			}
			days = n
		}
		usage, err := tracking.GetDiskUsage(dataDir, projectRoot, days, time.Now())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, usage)
	}
}
