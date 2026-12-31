package generation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/gio-del/sumisura/backend/internal/atsboard"
	"github.com/gio-del/sumisura/backend/internal/htmltext"
	"github.com/gio-del/sumisura/backend/internal/masterdata"
	"github.com/gio-del/sumisura/backend/internal/outbound"
)

// ErrInvalidSelection marks a Client response that Generate rejects because
// it can't be trusted: it names an Entry/bullet absent from Master Data, or
// misreports a bullet's source text. Either would let fabricated content
// slip past Text Review, which the no-invented-facts constraint (see
// CONTEXT.md's Rewrite entry, ADR-0002) does not allow.
var ErrInvalidSelection = errors.New("client returned a selection not traceable to Master Data")

// Generate runs Selection+Rewrite for one Generation: pasted/fetched Job
// Description text drives Tailoring via client; no Job Description at all
// runs Default Mode, which never calls client (see CONTEXT.md's Default
// Mode entry).
func Generate(ctx context.Context, dataDir string, client Client, req GenerateRequest) (GenerateResult, error) {
	entries, err := masterdata.ListEntries(dataDir)
	if err != nil {
		return GenerateResult{}, fmt.Errorf("loading master data: %w", err)
	}

	jobDescription, err := ResolveJobDescription(ctx, req.JobDescription, req.JobDescriptionURL)
	if err != nil {
		return GenerateResult{}, err
	}

	profile, err := loadProfile(dataDir)
	if err != nil {
		return GenerateResult{}, err
	}
	summary := profile.Summary

	if jobDescription == "" {
		return GenerateResult{Mode: ModeDefault, Selection: resolveTitles(profile, defaultModeSelection(entries, summary)), Language: DefaultLanguage}, nil
	}

	candidates := toCandidates(entries)
	headlineOptions, roleOptions := titleOptions(profile)

	selection, err := client.SelectAndRewrite(ctx, SelectionRequest{
		JobDescription:   jobDescription,
		Candidates:       candidates,
		Summary:          summary,
		HeadlineOptions:  headlineOptions,
		RoleOptions:      roleOptions,
		LanguageOverride: req.LanguageOverride,
		Previous:         req.BaseSelection,
	})
	if err != nil {
		return GenerateResult{}, fmt.Errorf("selecting and rewriting: %w", err)
	}
	selection = keepOwnTags(selection, entries)
	selection.Summary = resolveSummary(summary, selection.Summary)
	selection = resolveTitles(profile, selection)
	if err := validateSelection(selection, entries); err != nil {
		return GenerateResult{}, err
	}

	// The override wins even if the Client echoed something else back, so
	// a user-corrected language at Text Review is never second-guessed.
	language := selection.Language
	if req.LanguageOverride != "" {
		language = req.LanguageOverride
	}
	language = NormalizeLanguage(language)
	selection.Language = language

	snippets, err := masterdata.ListSnippets(dataDir)
	if err != nil {
		return GenerateResult{}, fmt.Errorf("loading cover letter snippets: %w", err)
	}

	coverLetter, err := client.DraftCoverLetter(ctx, CoverLetterRequest{
		JobDescription: jobDescription,
		Candidates:     candidates,
		Snippets:       toCandidateSnippets(snippets),
		Language:       language,
	})
	if err != nil {
		return GenerateResult{}, fmt.Errorf("drafting cover letter: %w", err)
	}
	if err := validateCoverLetter(coverLetter, snippets); err != nil {
		return GenerateResult{}, err
	}

	ral, err := ResolveRAL(ctx, jobDescription, "", client)
	// The salary estimate is optional: a cut-off or refused one must not
	// throw away a finished Selection and Cover Letter.
	var stopped *StopError
	if errors.As(err, &stopped) {
		ral = RALRange{Source: RALSourceUnresolved}
	} else if err != nil {
		return GenerateResult{}, fmt.Errorf("resolving RAL range: %w", err)
	}

	// Non-blocking (issue #231): runs before the groundedness checks so they
	// see the text Text Review will show.
	cleanup := cleanupGeneration(ctx, &selection, &coverLetter)

	groundedness := computeGroundedness(selection, coverLetter, snippets)
	groundedness.Summary = summaryGroundedness(summary, selection)
	groundedness.CoverLetter = append(groundedness.CoverLetter,
		CheckCoverLetterGroundedness(coverLetter.Body, selectedEntries(selection, entries), citedSnippets(coverLetter, snippets), profile)...)

	jobTerms := CheckJobTermCoverage(jobDescription, generatedText(selection, entries, coverLetter.Body), entries, selectedIDs(selection))

	return GenerateResult{
		Mode:           ModeTailored,
		JobDescription: jobDescription,
		Selection:      selection,
		CoverLetter:    &coverLetter,
		JobTerms:       &jobTerms,
		RAL:            &ral,
		Usage:          aggregateUsage(DrainUsage(client)),
		Language:       language,
		Groundedness:   &groundedness,
		Cleanup:        &cleanup,
		BasedOn:        basedOn(req),
	}, nil
}

func basedOn(req GenerateRequest) string {
	if req.BaseSelection == nil {
		return ""
	}
	return req.BasedOn
}

// Preview runs Selection alone for req: no Rewrite, no Cover Letter
// drafting, no RAL Range estimation, and (unlike Generate) never persisted
// against an Application — a cheap sanity check of what Selection would
// pick before committing to a full Generation (see the "Dry-run Selection
// preview" PRD). Default Mode behaves exactly as in Generate: every Entry
// included, unmodified, no Client call.
func Preview(ctx context.Context, dataDir string, client Client, req GenerateRequest) (GenerateResult, error) {
	entries, err := masterdata.ListEntries(dataDir)
	if err != nil {
		return GenerateResult{}, fmt.Errorf("loading master data: %w", err)
	}

	jobDescription, err := ResolveJobDescription(ctx, req.JobDescription, req.JobDescriptionURL)
	if err != nil {
		return GenerateResult{}, err
	}

	profile, err := loadProfile(dataDir)
	if err != nil {
		return GenerateResult{}, err
	}
	summary := profile.Summary

	if jobDescription == "" {
		return GenerateResult{Mode: ModeDefault, Selection: resolveTitles(profile, defaultModeSelection(entries, summary))}, nil
	}

	selection, err := client.SelectOnly(ctx, SelectionRequest{
		JobDescription: jobDescription,
		Candidates:     toCandidates(entries),
	})
	if err != nil {
		return GenerateResult{}, fmt.Errorf("selecting: %w", err)
	}
	if err := validateSelection(selection, entries); err != nil {
		return GenerateResult{}, err
	}
	selection = keepOwnTags(selection, entries)
	selection.Summary = summary
	selection = resolveTitles(profile, selection)

	return GenerateResult{Mode: ModeTailored, JobDescription: jobDescription, Selection: selection}, nil
}

// ResolveRAL implements the PRD's RAL Range lookup, now against two
// sources: the Job Description text and, for a LinkedIn capture, the
// listing's own dedicated salary-badge text (listingSalaryText — empty for
// every other intake path, which behaves exactly as before). If only one
// source states a figure, that's Stated exactly as before, regardless of
// which source it came from. If both state figures, overlapping/matching
// ranges resolve to the Job-Description-stated figure (the listing figure
// discarded, no conflict surfaced); non-overlapping ranges report
// RALSourceConflict with both figures labeled, rather than picking one
// silently (ADR-0014). Only when neither source states anything does this
// ask the Client to research one (via web search), same as before.
// Exported so the tracking package (Job Listing's RAL Range, see
// CONTEXT.md) can reuse the same lookup Generate uses, rather than
// duplicating it.
func ResolveRAL(ctx context.Context, jobDescription string, listingSalaryText string, client Client) (RALRange, error) {
	descriptionRAL, descriptionOK := ParseStatedRAL(jobDescription)
	listingRAL, listingOK := ParseStatedRAL(listingSalaryText)

	switch {
	case descriptionOK && listingOK:
		if ralRangesOverlap(descriptionRAL, listingRAL) {
			return descriptionRAL, nil
		}
		return RALRange{
			Source:            RALSourceConflict,
			DescriptionStated: ralFigureFrom(descriptionRAL),
			ListingStated:     ralFigureFrom(listingRAL),
		}, nil
	case descriptionOK:
		return descriptionRAL, nil
	case listingOK:
		return listingRAL, nil
	}

	ral, err := client.EstimateRAL(ctx, jobDescription)
	if err != nil {
		return RALRange{}, err
	}
	if ral.Source != RALSourceEstimated && ral.Source != RALSourceNA {
		// Defensive: only ParseStatedRAL may report RALSourceStated.
		ral.Source = RALSourceEstimated
	}
	return ral, nil
}

// ralRangesOverlap reports whether a and b's [Min,Max] ranges share any
// point at all — touching counts as overlapping (e.g. 40000-50000 and
// 50000-60000).
func ralRangesOverlap(a, b RALRange) bool {
	return *a.Min <= *b.Max && *b.Min <= *a.Max
}

func ralFigureFrom(ral RALRange) *RALFigure {
	return &RALFigure{Min: *ral.Min, Max: *ral.Max, Currency: ral.Currency}
}

// maxJobPageBytes caps the job page read from a Job Description URL.
const maxJobPageBytes = 10 << 20 // 10 MB

// ResolveJobDescription returns the Job Description text to use: text
// verbatim if set, the posting at url if that's set instead, or "" (Default
// Mode, for a Generation) if neither is. A Greenhouse, Lever or Ashby
// posting is read from its board API; any other URL, or one the API cannot
// answer for, is downloaded and refused with ErrNotAPosting when the page
// clearly holds no posting. Exported so the tracking
// package (saving a Job Listing from pasted text or a URL, story 1) can
// reuse the same resolution Generate uses.
func ResolveJobDescription(ctx context.Context, text, url string) (string, error) {
	if text != "" {
		return text, nil
	}
	if url == "" {
		return "", nil
	}

	// Any API failure falls back to the page, which reports its own.
	if posting, err := atsboard.FetchPosting(ctx, outbound.Client, url); err == nil {
		return posting.Description, nil
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("building request for job description URL: %w", err)
	}
	resp, err := outbound.Client.Do(httpReq)
	if errors.Is(err, outbound.ErrBlockedAddress) {
		return "", fmt.Errorf("job description URL: %w; paste the job description text instead", outbound.ErrBlockedAddress)
	}
	if err != nil {
		return "", fmt.Errorf("fetching job description URL: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // idiomatic response-body drain: the read is already done and there's nothing to do about a close failure
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetching job description URL: got status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(outbound.LimitReader(resp.Body, maxJobPageBytes))
	if errors.Is(err, outbound.ErrTooLarge) {
		return "", fmt.Errorf("job description page: %w; paste the job description text instead", err)
	}
	if err != nil {
		return "", fmt.Errorf("reading job description URL body: %w", err)
	}
	page := string(body)
	if !looksLikePosting(page) {
		return "", ErrNotAPosting
	}
	return htmltext.FromHTML(page), nil
}

func toCandidates(entries []masterdata.Entry) []CandidateEntry {
	candidates := make([]CandidateEntry, len(entries))
	for i, e := range entries {
		candidates[i] = CandidateEntry{
			ID:          e.ID,
			Type:        e.Type,
			Employer:    e.Employer,
			Client:      e.Client,
			ClientLabel: e.ClientLabel,
			Role:        e.Role,
			Name:        e.Name,
			Start:       e.Start,
			Flagship:    e.Flagship,
			Tags:        e.Tags,
			Bullets:     e.Bullets,
		}
	}
	return candidates
}

func toCandidateSnippets(snippets []masterdata.Snippet) []CandidateSnippet {
	candidates := make([]CandidateSnippet, len(snippets))
	for i, s := range snippets {
		candidates[i] = CandidateSnippet{ID: s.ID, Kind: s.Kind, Lang: s.Lang, Tags: s.Tags, Body: s.Body}
	}
	return candidates
}

// validateCoverLetter rejects a Client response that cites a Cover Letter
// Snippet not present in Master Data, the same traceability backstop
// validateSelection applies to Selection (see ADR-0010).
// citedSnippets are the Snippets coverLetter says it drew from.
func citedSnippets(coverLetter CoverLetterResult, snippets []masterdata.Snippet) []masterdata.Snippet {
	var out []masterdata.Snippet
	for _, s := range snippets {
		if slices.Contains(coverLetter.SourceSnippetIDs, s.ID) {
			out = append(out, s)
		}
	}
	return out
}

func validateCoverLetter(result CoverLetterResult, snippets []masterdata.Snippet) error {
	known := make(map[string]bool, len(snippets))
	for _, s := range snippets {
		known[s.ID] = true
	}
	for _, id := range result.SourceSnippetIDs {
		if !known[id] {
			return fmt.Errorf("%w: unknown cover letter snippet id %q", ErrInvalidSelection, id)
		}
	}
	return nil
}

// defaultModeSelection includes every Entry, unmodified (Rewrite is
// skipped, per CONTEXT.md's Default Mode entry), Flagship Entries first
// then by most recent Start date, so the FE and Render see the most
// representative work first without the user needing to reorder it.
func defaultModeSelection(entries []masterdata.Entry, summary string) SelectionResult {
	sorted := make([]masterdata.Entry, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Flagship != sorted[j].Flagship {
			return sorted[i].Flagship
		}
		return sorted[i].Start > sorted[j].Start
	})

	result := SelectionResult{Entries: make([]SelectedEntry, len(sorted)), Summary: summary}
	for i, e := range sorted {
		bullets := make([]SelectedBullet, len(e.Bullets))
		for j, b := range e.Bullets {
			bullets[j] = SelectedBullet{SourceIndex: j, Source: b, Rewritten: b}
		}
		result.Entries[i] = SelectedEntry{EntryID: e.ID, Reason: "Default Mode: included in full.", Bullets: bullets}
	}
	return result
}

// validateSelection rejects a Client response that isn't traceable to
// Master Data: an unknown EntryID, an out-of-range SourceIndex, or a
// reported Source that doesn't match what's actually on disk for that
// bullet. Rewritten text is exempt — Rewrite is allowed to reword it.
func validateSelection(selection SelectionResult, entries []masterdata.Entry) error {
	byID := make(map[string]masterdata.Entry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
	}

	for _, se := range selection.Entries {
		entry, ok := byID[se.EntryID]
		if !ok {
			return fmt.Errorf("%w: unknown entry id %q", ErrInvalidSelection, se.EntryID)
		}
		for _, b := range se.Bullets {
			if b.SourceIndex < 0 || b.SourceIndex >= len(entry.Bullets) {
				return fmt.Errorf("%w: entry %q has no bullet at index %d", ErrInvalidSelection, se.EntryID, b.SourceIndex)
			}
			if entry.Bullets[b.SourceIndex] != b.Source {
				return fmt.Errorf("%w: entry %q bullet %d source text does not match master data", ErrInvalidSelection, se.EntryID, b.SourceIndex)
			}
		}
		if len(se.Tags) > MaxEntryTags {
			return fmt.Errorf("%w: entry %q has %d tags, at most %d print", ErrInvalidSelection, se.EntryID, len(se.Tags), MaxEntryTags)
		}
		for _, t := range se.Tags {
			if !slices.Contains(entry.Tags, t) {
				return fmt.Errorf("%w: entry %q has no tag %q", ErrInvalidSelection, se.EntryID, t)
			}
		}
	}
	return nil
}

// loadProfile is the profile, or the zero Profile when there is none yet.
func loadProfile(dataDir string) (masterdata.Profile, error) {
	profile, err := masterdata.GetProfile(dataDir)
	if errors.Is(err, masterdata.ErrNoProfile) {
		return masterdata.Profile{}, nil
	}
	if err != nil {
		return masterdata.Profile{}, fmt.Errorf("loading profile: %w", err)
	}
	return profile, nil
}

// titleOptions are the headlines and per-employer roles a Client may choose
// between, only where there is a real choice (more than the default).
func titleOptions(profile masterdata.Profile) ([]string, map[string][]string) {
	var headlines []string
	if t := profile.HeadlineTitles(); len(t) > 1 {
		headlines = t
	}
	var roles map[string][]string
	for name, e := range profile.Employers {
		if t := e.Titles(); len(t) > 1 {
			if roles == nil {
				roles = map[string][]string{}
			}
			roles[name] = t
		}
	}
	return headlines, roles
}

// resolveTitles fills Selection's headline and employer roles (issue #238):
// a Client's choice is kept only when it is one of the profile's listed
// titles, spelled exactly; anything else, or no choice, falls back to the
// profile's own headline or role, so no title is ever invented.
func resolveTitles(profile masterdata.Profile, selection SelectionResult) SelectionResult {
	selection.Headline = pickTitle(profile.HeadlineTitles(), selection.Headline, profile.Headline)
	roles := EmployerRoles{}
	for name, e := range profile.Employers {
		if role := pickTitle(e.Titles(), selection.EmployerRoles[name], e.Role); role != "" {
			roles[name] = role
		}
	}
	selection.EmployerRoles = nil
	if len(roles) > 0 {
		selection.EmployerRoles = roles
	}
	return selection
}

func pickTitle(allowed []string, chosen, def string) string {
	if slices.Contains(allowed, chosen) {
		return chosen
	}
	return def
}

// validateTitles rejects a headline or employer role that profile.yaml does
// not list, or a role for an employer it does not know (issue #238). Empty
// values are fine: Render falls back to the profile's defaults.
func validateTitles(profile masterdata.Profile, selection SelectionResult) error {
	if h := selection.Headline; h != "" && !slices.Contains(profile.HeadlineTitles(), h) {
		return fmt.Errorf("%w: headline %q is not in profile.yaml's headline or headline_options", ErrInvalidSelection, h)
	}
	for name, role := range selection.EmployerRoles {
		e, ok := profile.Employers[name]
		if !ok {
			return fmt.Errorf("%w: no employers entry %q in profile.yaml", ErrInvalidSelection, name)
		}
		if role != "" && !slices.Contains(e.Titles(), role) {
			return fmt.Errorf("%w: role %q is not in profile.yaml's role or role_options for %q", ErrInvalidSelection, role, name)
		}
	}
	return nil
}

// resolveSummary keeps the About me traceable: no source means none is
// printed, whatever the Client wrote, and a Client that skipped it falls
// back to the user's own text.
func resolveSummary(source, rewritten string) string {
	if source == "" {
		return ""
	}
	if strings.TrimSpace(rewritten) == "" {
		return source
	}
	return rewritten
}

// summaryGroundedness flags the rewritten About me's sentences against what
// Rewrite may draw on for it: the profile's own summary and the bullets this
// Selection kept (their source and rewritten text), as the Cover Letter is
// scored against its sources.
func summaryGroundedness(source string, selection SelectionResult) []GroundednessFlag {
	rewritten := selection.Summary
	if source == "" || rewritten == "" || rewritten == source {
		return nil
	}
	sources := []string{source}
	for _, se := range selection.Entries {
		for _, b := range se.Bullets {
			sources = append(sources, b.Source, b.Rewritten)
		}
	}
	return checkGroundedness(sources, rewritten)
}

// firstTags is the tag row of an Entry nobody chose tags for: its first
// MaxEntryTags, in the order the user wrote them.
func firstTags(tags []string) []string {
	if len(tags) > MaxEntryTags {
		return slices.Clone(tags[:MaxEntryTags])
	}
	return slices.Clone(tags)
}

// keepOwnTags drops any tag a Client returned that its Entry does not have,
// and anything past MaxEntryTags. A tag row is a claim like a bullet, but
// failing a whole Generation over one stray tag would cost a full rerun;
// dropping it keeps the row traceable at no cost.
func keepOwnTags(selection SelectionResult, entries []masterdata.Entry) SelectionResult {
	byID := make(map[string]masterdata.Entry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
	}
	for i, se := range selection.Entries {
		entry, ok := byID[se.EntryID]
		if !ok || se.Tags == nil {
			continue
		}
		kept := make([]string, 0, len(se.Tags))
		for _, t := range se.Tags {
			if slices.Contains(entry.Tags, t) && !slices.Contains(kept, t) && len(kept) < MaxEntryTags {
				kept = append(kept, t)
			}
		}
		selection.Entries[i].Tags = kept
	}
	return selection
}
