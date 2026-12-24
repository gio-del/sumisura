package generation

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/gio-del/sumisura/backend/internal/masterdata"
)

// This file holds the exported facades over the Generation pipeline's
// automated quality checks (groundedness, ATS-parsability, page count,
// language), one per check point. They exist so a second caller — the
// cvcheck CLI under backend/cmd/cvcheck, which the tailor-cv skill shells
// out to (issue #104, ADR-0028) — runs the exact same check code the web
// app's Generate/Render path runs, without exporting the scoring internals
// (checkGroundedness, computeGroundedness, buildATSReport,
// cvExpectedFields, countPDFPages) themselves.

// CheckSelectionGroundedness is the Text Review check point's facade: it
// verifies selection is traceable to the Master Data under dataDir (the
// same rule Generate enforces via validateSelection — each bullet's Source
// must be the verbatim Master Data bullet at SourceIndex, otherwise the
// overlap score would be measured against invented "source" text), then
// runs the groundedness check over every rewritten bullet against its own
// source bullet.
//
// Bullets only: a skill-side Selection+Rewrite result has no Cover Letter,
// so GroundednessResult.CoverLetter is always empty here. An empty result
// means the check ran and flagged nothing.
func CheckSelectionGroundedness(dataDir string, selection SelectionResult) (GroundednessResult, error) {
	if info, err := os.Stat(dataDir); err != nil {
		return GroundednessResult{}, fmt.Errorf("reading master data directory: %w", err)
	} else if !info.IsDir() {
		return GroundednessResult{}, fmt.Errorf("master data directory %s is not a directory", dataDir)
	}

	entries, err := masterdata.ListEntries(dataDir)
	if err != nil {
		return GroundednessResult{}, fmt.Errorf("loading master data: %w", err)
	}
	if err := validateSelection(selection, entries); err != nil {
		return GroundednessResult{}, err
	}
	result := computeGroundedness(selection, CoverLetterResult{}, nil)
	profile, err := loadProfile(dataDir)
	if err != nil {
		return GroundednessResult{}, err
	}
	if err := validateTitles(profile, selection); err != nil {
		return GroundednessResult{}, err
	}
	result.Summary = summaryGroundedness(profile.Summary, selection)
	return result, nil
}

// RenderedCVCheck is the Visual Review check point's result for one
// rendered Tailored CV: the mechanical signals Render attaches in the app
// (page count, the ATS Report), plus the target language the assembled
// data asked the template to render in.
type RenderedCVCheck struct {
	PageCount int       `json:"pageCount"`
	ATSReport ATSReport `json:"atsReport"`

	// Language is the assembled data's lang after NormalizeLanguage — what
	// the app's Render would have stamped into the document.
	Language string `json:"language"`
	// LanguageWarning is set when the assembled data's lang is missing or
	// isn't already a supported, normalized code, i.e. when the rendered
	// document's language may not be the one intended.
	LanguageWarning string `json:"languageWarning,omitempty"`

	// TimelineWarnings names every temporal claim the CV makes that Master
	// Data does not support, or that the rendered text layer does not
	// actually show (ADR-0045). Dates are claims like any other, and until
	// this check existed nothing scored them.
	TimelineWarnings []string `json:"timelineWarnings,omitempty"`

	// UnicodeWarnings names invisible or ambiguous characters in the
	// assembled strings — a zero-width space inside a technology name costs
	// nothing visually and costs the keyword match an ATS runs on it.
	UnicodeWarnings []string `json:"unicodeWarnings,omitempty"`

	// MarkupWarnings names assembled strings still carrying Markdown
	// markup. Master Data is Markdown but template/cv.typ prints what it is
	// given literally, so a bullet written with `inline code` renders with
	// its backticks visible (issue #170). Advisory, like every other signal
	// here.
	MarkupWarnings []string `json:"markupWarnings,omitempty"`

	// ClientNameWarnings names text that still carries a client's real name
	// when its Entry sets a Client Label to hide it (issue #232): the label
	// replaces the client line, not what the bullets say.
	ClientNameWarnings []string `json:"clientNameWarnings,omitempty"`
}

// markdownMarkup matches the inline Markdown that reaches the PDF verbatim:
// `code`, **bold**, *emphasis* and _emphasis_ (the last only between word
// boundaries, so snake_case identifiers are not flagged).
var markdownMarkup = regexp.MustCompile("`[^`]+`" + `|\*\*[^*]+\*\*|\*[^*]+\*|\b_[^_]+_\b`)

// findMarkdownMarkup reports every assembled bullet still carrying inline
// Markdown. Master Data files are Markdown, so writing `server.json` in a
// bullet is the natural instinct — and template/cv.typ prints the body
// literally, backticks included.
func findMarkdownMarkup(cv cvData) []string {
	var warnings []string
	report := func(where, text string) {
		if m := markdownMarkup.FindString(text); m != "" {
			warnings = append(warnings, fmt.Sprintf("%s: %s renders literally, backticks and asterisks included", where, m))
		}
	}
	for _, exp := range cv.Experience {
		who := exp.Employer
		if exp.Client != "" {
			who = exp.Client + " (" + exp.Employer + ")"
		}
		for i, b := range exp.Bullets {
			report(fmt.Sprintf("experience %q bullet %d", who, i), b)
		}
	}
	for _, p := range cv.Projects {
		for i, b := range p.Bullets {
			report(fmt.Sprintf("project %q bullet %d", p.Name, i), b)
		}
	}
	return warnings
}

// TermSource is what an ATS Report's term coverage is computed from: the
// Job Description the CV was tailored to and the Master Data tag
// vocabulary (TagVocabulary). A zero TermSource — Default Mode — leaves
// term coverage out.
type TermSource struct {
	JobDescription string
	Tags           []string
}

// CheckRenderedCV is the Visual Review check point's facade: given the
// rendered CV PDF at pdfPath and the assembled data (the data.json it was
// compiled from, in the shape template/cv.typ reads), it counts pages and
// builds the ATS Report with the same expected-field list Render uses. A
// missing pdftotext degrades to ParsabilityUnavailable rather than an
// error, exactly as in Render; an unreadable PDF or malformed assembled
// data is an error, since no verdict can be reached at all.
// entries is the Master Data the CV was assembled from, which the timeline
// check compares its dates against; passing none skips those comparisons
// rather than guessing.
func CheckRenderedCV(ctx context.Context, pdfPath string, assembledData []byte, terms TermSource, entries []masterdata.Entry) (RenderedCVCheck, error) {
	var cv cvData
	if err := json.Unmarshal(assembledData, &cv); err != nil {
		return RenderedCVCheck{}, fmt.Errorf("parsing assembled data: %w", err)
	}

	pageCount, err := countPDFPages(pdfPath)
	if err != nil {
		return RenderedCVCheck{}, fmt.Errorf("counting rendered pages: %w", err)
	}

	result := RenderedCVCheck{
		PageCount: pageCount,
		ATSReport: buildATSReport(ctx, pdfPath, cvExpectedFields(cv), terms.JobDescription, terms.Tags),
		Language:  NormalizeLanguage(cv.Lang),
	}
	result.MarkupWarnings = findMarkdownMarkup(cv)
	result.ClientNameWarnings = findClientNames(cv)
	result.UnicodeWarnings = findSuspiciousUnicode(cv)
	result.TimelineWarnings = checkTimeline(cv, entries, result.ATSReport.ExtractedText)
	switch {
	case strings.TrimSpace(cv.Lang) == "":
		result.LanguageWarning = fmt.Sprintf("assembled data has no lang; the CV was rendered in the default language (%s)", result.Language)
	case cv.Lang != result.Language:
		result.LanguageWarning = fmt.Sprintf("assembled data's lang %q is not a supported language code; the app would render this CV as %q", cv.Lang, result.Language)
	}
	return result, nil
}

// RenderedCoverLetterCheck is the Visual Review check of a rendered Cover
// Letter: its page count (a letter should fit one) and its ATS Report.
type RenderedCoverLetterCheck struct {
	PageCount int       `json:"coverLetterPageCount"`
	ATSReport ATSReport `json:"coverLetterAtsReport"`
}

// CheckRenderedCoverLetter counts the pages of a rendered Cover Letter PDF and
// builds its ATS Report from the cover-letter-data.json it was compiled from,
// with the same expected fields Render uses. Malformed data or an unreadable
// PDF is an error; a missing pdftotext degrades to ParsabilityUnavailable.
func CheckRenderedCoverLetter(ctx context.Context, pdfPath string, assembledData []byte) (RenderedCoverLetterCheck, error) {
	var cl coverLetterData
	if err := json.Unmarshal(assembledData, &cl); err != nil {
		return RenderedCoverLetterCheck{}, fmt.Errorf("parsing cover letter data: %w", err)
	}
	pageCount, err := countPDFPages(pdfPath)
	if err != nil {
		return RenderedCoverLetterCheck{}, fmt.Errorf("counting rendered cover letter pages: %w", err)
	}
	return RenderedCoverLetterCheck{
		PageCount: pageCount,
		ATSReport: buildATSReport(ctx, pdfPath, coverLetterExpectedFields(cl), "", nil),
	}, nil
}
