import type { Contract } from './check'
import type {
  ATSReports,
  AddedTrackedBoard,
  Application,
  ApplicationGroups,
  ApplicationMailto,
  ApplicationStats,
  Today,
  Offer,
  AddPendingCaptureResult,
  CaptureHints,
  AtsListing,
  AuthStatus,
  ContactSuggestion,
  Entry,
  EntryProblem,
  RecordProblem,
  SnippetProblem,
  GenerateResult,
  GenerationComparison,
  IndexedGeneration,
  DiskUsage,
  SetupCheck,
  JobListingResponse,
  FreshnessBatchResult,
  CloseStaleResponse,
  JobListingSearchRow,
  JobListingSummaryWithApplication,
  JobListingDetail,
  JobListingWithApplication,
  PendingCapture,
  Profile,
  RenderResult,
  CaptureLookupBatchResult,
  CompanyConflict,
  CaptureLookupResult,
  SaveConflict,
  SaveJobListingResult,
  Snippet,
  TagLintReport,
  GapsReport,
  CoverageReport,
  TrashList,
  TrashRestored,
  UsageReport,
  ImportPreview,
  TrackedBoard,
  UsageSummary,
} from '../types'

import type listEntriesPopulated from './fixtures/list-entries.populated.json'
import type listEntryProblemsPopulated from './fixtures/list-entry-problems.populated.json'
import type listRecordProblemsPopulated from './fixtures/list-record-problems.populated.json'
import type listSnippetProblemsPopulated from './fixtures/list-snippet-problems.populated.json'
import type listPendingCaptureProblemsPopulated from './fixtures/list-pending-capture-problems.populated.json'
import type getEntrySparse from './fixtures/get-entry.sparse.json'
import type createEntry from './fixtures/create-entry.json'
import type updateEntry from './fixtures/update-entry.json'
import type getProfilePopulated from './fixtures/get-profile.populated.json'
import type getProfileSparse from './fixtures/get-profile.sparse.json'
import type updateProfileSparse from './fixtures/update-profile.sparse.json'
import type gaps from './fixtures/gaps.json'
import type jobListingCoverage from './fixtures/job-listing-coverage.json'
import type listTrashFixture from './fixtures/list-trash.json'
import type restoreTrashFixture from './fixtures/restore-trash.json'
import type masterDataUsage from './fixtures/master-data-usage.json'
import type importPreview from './fixtures/import-preview.json'
import type importSave from './fixtures/import-save.json'
import type tagLint from './fixtures/tag-lint.json'
import type listSnippetsPopulated from './fixtures/list-snippets.populated.json'
import type getSnippetSparse from './fixtures/get-snippet.sparse.json'
import type createSnippet from './fixtures/create-snippet.json'
import type updateSnippet from './fixtures/update-snippet.json'
import type listJobListingsPopulated from './fixtures/list-job-listings.populated.json'
import type listJobListingsSearch from './fixtures/list-job-listings.search.json'
import type listJobListingsSparse from './fixtures/list-job-listings.sparse.json'
import type getJobListingPopulated from './fixtures/get-job-listing.populated.json'
import type getJobListingSparse from './fixtures/get-job-listing.sparse.json'
import type saveJobListingSparse from './fixtures/save-job-listing.sparse.json'
import type saveJobListingDuplicate from './fixtures/save-job-listing.duplicate.json'
import type captureJobListingFromExtension from './fixtures/capture-job-listing-from-extension.json'
import type captureCompletesPending from './fixtures/capture-job-listing-from-extension.completes-pending.json'
import type correctJobListing from './fixtures/correct-job-listing.json'
import type captureLookupUntracked from './fixtures/capture-lookup.untracked.json'
import type captureLookupTracked from './fixtures/capture-lookup.tracked-with-siblings.json'
import type captureLookupBatch from './fixtures/capture-lookup.batch.json'
import type saveJobListingDuplicatePosting from './fixtures/save-job-listing.duplicate-posting.json'
import type captureDuplicatePosting from './fixtures/capture-job-listing-from-extension.duplicate-posting.json'
import type captureCompanyHasListings from './fixtures/capture-job-listing-from-extension.company-has-listings.json'
import type captureReplaced from './fixtures/capture-job-listing-from-extension.replaced.json'
import type suggestContact from './fixtures/suggest-contact.json'
import type resolveJobListing from './fixtures/resolve-job-listing.json'
import type checkFreshness from './fixtures/check-freshness.json'
import type checkAllFreshness from './fixtures/check-all-freshness.json'
import type closeStaleApplications from './fixtures/close-stale-applications.json'
import type archiveJobListing from './fixtures/archive-job-listing.json'
import type unarchiveJobListing from './fixtures/unarchive-job-listing.json'
import type listApplicationsPopulated from './fixtures/list-applications.populated.json'
import type listGenerationsPopulated from './fixtures/list-generations.populated.json'
import type listApplicationsSparse from './fixtures/list-applications.sparse.json'
import type applicationStatsPopulated from './fixtures/application-stats.populated.json'
import type applicationStatsEmpty from './fixtures/application-stats.empty.json'
import type todayPopulated from './fixtures/today.populated.json'
import type todayEmpty from './fixtures/today.empty.json'
import type offersPopulated from './fixtures/offers.populated.json'
import type offersEmpty from './fixtures/offers.empty.json'
import type updateApplicationStatus from './fixtures/update-application-status.json'
import type updateApplicationMethod from './fixtures/update-application-method.json'
import type updateApplicationContact from './fixtures/update-application-contact.json'
import type addApplicationContact from './fixtures/add-application-contact.json'
import type deleteApplicationContact from './fixtures/delete-application-contact.json'
import type updateApplicationFollowUp from './fixtures/update-application-follow-up.json'
import type updateApplicationInterviews from './fixtures/update-application-interviews.json'
import type updateApplicationCloseReason from './fixtures/update-application-close-reason.json'
import type applicationMailto from './fixtures/application-mailto.json'
import type recordGenerationPopulated from './fixtures/record-generation.populated.json'
import type recordGenerationSparse from './fixtures/record-generation.sparse.json'
import type addApplicationNote from './fixtures/add-application-note.json'
import type editApplicationNote from './fixtures/edit-application-note.json'
import type deleteApplicationNote from './fixtures/delete-application-note.json'
import type createGenerationPopulated from './fixtures/create-generation.populated.json'
import type createGenerationSparse from './fixtures/create-generation.sparse.json'
import type previewGeneration from './fixtures/preview-generation.json'
import type renderGenerationPopulated from './fixtures/render-generation.populated.json'
import type diskUsageFixture from './fixtures/disk-usage.json'
import type compareGenerationsFixture from './fixtures/compare-generations.json'
import type getAtsReport from './fixtures/get-ats-report.json'
import type listAtsListingsPopulated from './fixtures/list-ats-listings.populated.json'
import type listTrackedBoardsPopulated from './fixtures/list-tracked-boards.populated.json'
import type addTrackedBoard from './fixtures/add-tracked-board.json'
import type authStatus from './fixtures/auth-status.json'
import type listPendingCapturesPopulated from './fixtures/list-pending-captures.populated.json'
import type listPendingCapturesSparse from './fixtures/list-pending-captures.sparse.json'
import type addPendingCapturePending from './fixtures/add-pending-capture.pending.json'
import type addPendingCaptureAlreadyTracked from './fixtures/add-pending-capture.already-tracked.json'
import type addPendingCaptureJobListing from './fixtures/add-pending-capture.job-listing.json'
import type completePendingCapture from './fixtures/complete-pending-capture.json'
import type pendingCaptureHints from './fixtures/pending-capture-hints.json'
import type setupCheckReady from './fixtures/setup-check.ready.json'
import type setupCheckMissing from './fixtures/setup-check.missing.json'
import type usagePopulated from './fixtures/usage.populated.json'
import type usageSparse from './fixtures/usage.sparse.json'

// The API contract (issue #99): every golden response fixture the backend's
// handler tests capture (backend/internal/api/contract_test.go) is asserted
// here against the type types.ts declares for that route, by `tsc -b` alone.
// A failure names the route, the JSON path and what disagrees; see check.ts
// for exactly what is compared and what 'populated'/'sparse' add.
//
// When a response changes on purpose, regenerate the fixtures with
//   cd backend && UPDATE_CONTRACT_FIXTURES=1 go test ./internal/api -run TestContract
// then change types.ts until `npm run build` passes. Never hand-edit a
// fixture to make this file compile.
//
// The last argument exempts a path from the populated/sparse extra check
// only, where the scenario cannot reach that variant; each says why.

// Master Data

export const listEntries: Contract<typeof listEntriesPopulated, Entry[], 'GET /api/master-data/entries (populated)', 'populated'> =
  true
export const listEntryProblems: Contract<
  typeof listEntryProblemsPopulated,
  EntryProblem[],
  'GET /api/master-data/entries/problems (populated)',
  'populated'
> = true
export const listRecordProblems: Contract<
  typeof listRecordProblemsPopulated,
  RecordProblem[],
  'GET /api/tracking/problems (populated)',
  'populated'
> = true
export const listSnippetProblems: Contract<
  typeof listSnippetProblemsPopulated,
  SnippetProblem[],
  'GET /api/master-data/snippet-problems (populated)',
  'populated'
> = true
export const listPendingCaptureProblems: Contract<
  typeof listPendingCaptureProblemsPopulated,
  RecordProblem[],
  'GET /api/pending-captures/problems (populated)',
  'populated'
> = true
export const getEntry: Contract<
  typeof getEntrySparse,
  Entry,
  'GET /api/master-data/entries/{id} (sparse)',
  'sparse',
  // An experience Entry cannot be valid without its employer and role.
  // A stored Entry always has a last-modified date (git, else file mtime);
  // only the create/update responses omit it.
  '$.employer' | '$.role' | '$.lastModified' | '$.lastModified.at'
> = true
export const postEntry: Contract<typeof createEntry, Entry, 'POST /api/master-data/entries'> = true
export const putEntry: Contract<typeof updateEntry, Entry, 'PUT /api/master-data/entries/{id}'> = true

export const getProfile: Contract<typeof getProfilePopulated, Profile, 'GET /api/master-data/profile (populated)', 'populated'> =
  true
export const getProfileWithoutSections: Contract<typeof getProfileSparse, Profile, 'GET /api/master-data/profile (sparse)', 'sparse'> =
  true
export const putProfile: Contract<typeof updateProfileSparse, Profile, 'PUT /api/master-data/profile (sparse)', 'sparse'> = true

export const listGenerations: Contract<
  typeof listGenerationsPopulated,
  IndexedGeneration[],
  'GET /api/generations',
  'populated'
> = true

export const postImportPreview: Contract<typeof importPreview, ImportPreview, 'POST /api/master-data/import/preview'> = true
export const postImportEntry: Contract<typeof importSave, Entry, 'POST /api/master-data/import/entries'> = true

export const getJobListingCoverage: Contract<typeof jobListingCoverage, CoverageReport, 'GET /api/job-listings/{id}/coverage'> = true
export const getGaps: Contract<typeof gaps, GapsReport, 'GET /api/master-data/gaps'> = true

export const getTrash: Contract<typeof listTrashFixture, TrashList, 'GET /api/master-data/trash'> = true
export const postRestoreTrash: Contract<
  typeof restoreTrashFixture,
  TrashRestored,
  'POST /api/master-data/trash/{id}/restore'
> = true
export const getMasterDataUsage: Contract<typeof masterDataUsage, UsageReport, 'GET /api/master-data/usage'> = true

export const getTagLint: Contract<typeof tagLint, TagLintReport, 'GET /api/master-data/tag-lint'> = true

export const listSnippets: Contract<
  typeof listSnippetsPopulated,
  Snippet[],
  'GET /api/master-data/cover-letter-snippets (populated)',
  'populated'
> = true
export const getSnippet: Contract<typeof getSnippetSparse, Snippet, 'GET /api/master-data/cover-letter-snippets/{id} (sparse)', 'sparse'> =
  true
export const postSnippet: Contract<typeof createSnippet, Snippet, 'POST /api/master-data/cover-letter-snippets'> = true
export const putSnippet: Contract<typeof updateSnippet, Snippet, 'PUT /api/master-data/cover-letter-snippets/{id}'> = true

// Job Listings

export const listJobListings: Contract<
  typeof listJobListingsPopulated,
  JobListingSummaryWithApplication[],
  'GET /api/job-listings (populated)',
  'populated'
> = true
export const listJobListingsSearch_: Contract<
  typeof listJobListingsSearch,
  JobListingSearchRow[],
  'GET /api/job-listings?q= (matched in an Application note)'
> = true
export const listJobListingsWithoutOptionals: Contract<
  typeof listJobListingsSparse,
  JobListingSummaryWithApplication[],
  'GET /api/job-listings (sparse)',
  'sparse'
> = true
export const getJobListing: Contract<
  typeof getJobListingPopulated,
  JobListingDetail,
  'GET /api/job-listings/{id} (populated)',
  'populated',
  // One RAL Range is either a stated figure or a conflict between two; the
  // list fixture carries both.
  '$.jobListing.ral.min' | '$.jobListing.ral.max' | '$.jobListing.ral.currency' |
    // closeReason exists only on a Rejected or Withdrawn Application; this one
    // is Sent, and the list fixtures carry the closed variant.
    '$.application.closeReason'
> = true
export const getJobListingWithoutOptionals: Contract<
  typeof getJobListingSparse,
  JobListingDetail,
  'GET /api/job-listings/{id} (sparse)',
  'sparse'
> = true
export const saveJobListing: Contract<
  typeof saveJobListingSparse,
  SaveJobListingResult,
  'POST /api/job-listings (sparse)',
  'sparse',
  // A freshly saved Application always has both; only a migrated legacy one
  // lacks them (ADR-0034), which the GET sparse fixtures cover.
  '$.application.statusUpdatedAt' | '$.application.statusHistory'
> = true
export const saveJobListingWithDuplicate: Contract<
  typeof saveJobListingDuplicate,
  SaveJobListingResult,
  'POST /api/job-listings (duplicate warning)'
> = true
export const captureLookupOfAnUntrackedPosting: Contract<
  typeof captureLookupUntracked,
  CaptureLookupResult,
  'POST /api/job-listings/capture-lookup (untracked)',
  'sparse'
> = true
export const captureLookupOfATrackedPosting: Contract<
  typeof captureLookupTracked,
  CaptureLookupResult,
  'POST /api/job-listings/capture-lookup (tracked, with siblings)',
  'populated'
> = true
export const captureLookupBatchForm: Contract<
  typeof captureLookupBatch,
  CaptureLookupBatchResult,
  'POST /api/job-listings/capture-lookup (batch)'
> = true
export const saveJobListingRefusedAsDuplicatePosting: Contract<
  typeof saveJobListingDuplicatePosting,
  SaveConflict,
  'POST /api/job-listings (409 duplicate-posting)'
> = true
export const captureFromExtensionRefusedAsDuplicatePosting: Contract<
  typeof captureDuplicatePosting,
  SaveConflict,
  'POST /api/job-listings/from-extension (409 duplicate-posting)'
> = true
export const captureFromExtensionAskingAboutTheCompany: Contract<
  typeof captureCompanyHasListings,
  CompanyConflict,
  'POST /api/job-listings/from-extension (409 company-has-listings)'
> = true
export const captureFromExtensionReplacingARole: Contract<
  typeof captureReplaced,
  SaveJobListingResult,
  'POST /api/job-listings/from-extension (replace)'
> = true
export const captureFromExtension: Contract<
  typeof captureJobListingFromExtension,
  SaveJobListingResult,
  'POST /api/job-listings/from-extension'
> = true
export const captureFromExtensionCompletingPending: Contract<
  typeof captureCompletesPending,
  SaveJobListingResult,
  'POST /api/job-listings/from-extension (completes a Pending Capture)'
> = true
export const patchJobListing: Contract<
  typeof correctJobListing,
  JobListingResponse,
  'PATCH /api/job-listings/{id}'
> = true
export const postSuggestContact: Contract<typeof suggestContact, ContactSuggestion, 'POST /api/job-listings/{id}/suggest-contact'> = true
export const postResolve: Contract<typeof resolveJobListing, JobListingWithApplication, 'POST /api/job-listings/{id}/resolve'> = true
export const postCheckFreshness: Contract<typeof checkFreshness, JobListingResponse, 'POST /api/job-listings/{id}/check-freshness'> =
  true
export const postCheckAllFreshness: Contract<typeof checkAllFreshness, FreshnessBatchResult, 'POST /api/job-listings/check-freshness'> = true
export const postCloseStale: Contract<typeof closeStaleApplications, CloseStaleResponse, 'POST /api/applications/close-stale'> = true
export const postArchive: Contract<typeof archiveJobListing, JobListingResponse, 'POST /api/job-listings/{id}/archive'> = true
export const postUnarchive: Contract<typeof unarchiveJobListing, JobListingResponse, 'POST /api/job-listings/{id}/unarchive'> = true

// Applications

export const listApplications: Contract<
  typeof listApplicationsPopulated,
  ApplicationGroups,
  'GET /api/applications (populated)',
  'populated',
  // The Applications view computes no stale-Entry information; only the Job
  // Listings list and detail routes attach it.
  '$.groups[].items[].application.generations[].staleEntries'
> = true
export const listApplicationsWithoutOptionals: Contract<typeof listApplicationsSparse, ApplicationGroups, 'GET /api/applications (sparse)', 'sparse'> =
  true
export const getStats: Contract<typeof applicationStatsPopulated, ApplicationStats, 'GET /api/applications/stats (populated)'> = true
export const getStatsEmpty: Contract<typeof applicationStatsEmpty, ApplicationStats, 'GET /api/applications/stats (empty)'> = true
export const getTodayView: Contract<typeof todayPopulated, Today, 'GET /api/today (populated)'> = true
export const getTodayViewEmpty: Contract<typeof todayEmpty, Today, 'GET /api/today (empty)'> = true
export const getOffers: Contract<typeof offersPopulated, Offer[], 'GET /api/applications/offers (populated)'> = true
export const getOffersEmpty: Contract<typeof offersEmpty, Offer[], 'GET /api/applications/offers (empty)'> = true
export const patchStatus: Contract<typeof updateApplicationStatus, Application, 'PATCH /api/applications/{id}/status'> = true
export const patchMethod: Contract<typeof updateApplicationMethod, Application, 'PATCH /api/applications/{id}/method'> = true
export const postContact: Contract<typeof addApplicationContact, Application, 'POST /api/applications/{id}/contacts'> = true
export const patchContact: Contract<typeof updateApplicationContact, Application, 'PATCH /api/applications/{id}/contacts/{contactId}'> = true
export const deleteContact: Contract<typeof deleteApplicationContact, Application, 'DELETE /api/applications/{id}/contacts/{contactId}'> = true
export const patchFollowUp: Contract<typeof updateApplicationFollowUp, Application, 'PATCH /api/applications/{id}/follow-up'> = true
export const patchInterviews: Contract<typeof updateApplicationInterviews, Application, 'PATCH /api/applications/{id}/interviews'> = true
export const patchCloseReason: Contract<typeof updateApplicationCloseReason, Application, 'PATCH /api/applications/{id}/close-reason'> = true
export const getMailto: Contract<typeof applicationMailto, ApplicationMailto, 'GET /api/applications/{id}/mailto'> = true
export const recordGeneration: Contract<
  typeof recordGenerationPopulated,
  Application,
  'POST /api/applications/{id}/generations (populated)'
> = true
export const recordMinimalGeneration: Contract<
  typeof recordGenerationSparse,
  Application,
  'POST /api/applications/{id}/generations (sparse)',
  'sparse',
  // A new Application and a new Generation are always stamped; only legacy
  // records lack these (ADR-0034).
  | '$.statusUpdatedAt'
  | '$.statusHistory'
  | '$.generations'
  | '$.generations[].schemaVersion'
> = true
export const postNote: Contract<typeof addApplicationNote, Application, 'POST /api/applications/{id}/notes'> = true
export const patchNote: Contract<typeof editApplicationNote, Application, 'PATCH /api/applications/{id}/notes/{noteId}'> = true
export const deleteNote: Contract<typeof deleteApplicationNote, Application, 'DELETE /api/applications/{id}/notes/{noteId}'> = true

// Generation pipeline

export const generate: Contract<
  typeof createGenerationPopulated,
  GenerateResult,
  'POST /api/generations (populated)',
  'populated',
  // Generate reads no listing salary field, so its RAL Range is never a
  // conflict between two stated figures.
  '$.ral.descriptionStated' | '$.ral.listingStated'
> = true
export const generateDefaultMode: Contract<typeof createGenerationSparse, GenerateResult, 'POST /api/generations (sparse)', 'sparse'> =
  true
export const preview: Contract<typeof previewGeneration, GenerateResult, 'POST /api/generations/preview'> = true
export const render: Contract<
  typeof renderGenerationPopulated,
  RenderResult,
  'POST /api/generations/render (populated)',
  'populated',
  // A clean render of the real template parses 'ok', with nothing to report,
  // and a Cover Letter's report never has term coverage.
  | '$.atsReports.cv.missingFields'
  | '$.atsReports.cv.orderingViolations'
  | '$.atsReports.cv.reason'
  | '$.atsReports.coverLetter.missingFields'
  | '$.atsReports.coverLetter.orderingViolations'
  | '$.atsReports.coverLetter.reason'
  | '$.atsReports.coverLetter.termCoverage'
> = true
export const diskUsageContract: Contract<typeof diskUsageFixture, DiskUsage, 'GET /api/generations/disk-usage'> = true
export const getATSReport: Contract<typeof getAtsReport, ATSReports, 'GET /api/generations/{slug}/ats-report'> = true
export const compareGenerationsContract: Contract<typeof compareGenerationsFixture, GenerationComparison, 'GET /api/generations/compare'> = true

// ATS job boards

export const listAtsListings: Contract<
  typeof listAtsListingsPopulated,
  AtsListing[],
  'GET /api/ats/{provider}/{slug}/listings (populated)',
  'populated',
  // No supported provider exposes a Company Logo yet (atsboard/types.go).
  '$[].logoUrl'
> = true
export const listTrackedBoards: Contract<
  typeof listTrackedBoardsPopulated,
  TrackedBoard[],
  'GET /api/ats/tracked-boards (populated)',
  'populated'
> = true
export const postTrackedBoard: Contract<typeof addTrackedBoard, AddedTrackedBoard, 'POST /api/ats/tracked-boards'> = true

// Pending Captures
export const getPendingCaptures: Contract<
  typeof listPendingCapturesPopulated,
  PendingCapture[],
  'GET /api/pending-captures (populated)',
  'populated'
> = true
export const getPendingCapturesSparse: Contract<
  typeof listPendingCapturesSparse,
  PendingCapture[],
  'GET /api/pending-captures (sparse)',
  'sparse'
> = true
export const postPendingCapture: Contract<typeof addPendingCapturePending, AddPendingCaptureResult, 'POST /api/pending-captures (pending)'> =
  true
export const postPendingCaptureAlreadyTracked: Contract<
  typeof addPendingCaptureAlreadyTracked,
  AddPendingCaptureResult,
  'POST /api/pending-captures (already tracked)'
> = true
export const postPendingCaptureJobListing: Contract<
  typeof addPendingCaptureJobListing,
  AddPendingCaptureResult,
  'POST /api/pending-captures (ATS posting saved as a Job Listing)'
> = true
export const postCompletePendingCapture: Contract<
  typeof completePendingCapture,
  SaveJobListingResult,
  'POST /api/pending-captures/{id}/complete'
> = true
export const postPendingCaptureHints: Contract<typeof pendingCaptureHints, CaptureHints, 'POST /api/pending-captures/{id}/hints'> =
  true

// Access token
export const getAuthStatus: Contract<typeof authStatus, AuthStatus, 'GET /api/auth/status'> = true

// Setup check
export const getSetupCheckReady: Contract<typeof setupCheckReady, SetupCheck, 'GET /api/setup-check (ready)'> = true
export const getSetupCheckMissing: Contract<typeof setupCheckMissing, SetupCheck, 'GET /api/setup-check (missing)'> = true

// Usage

export const getUsage: Contract<typeof usagePopulated, UsageSummary, 'GET /api/usage (populated)', 'populated'> = true
export const getUsageComplete: Contract<typeof usageSparse, UsageSummary, 'GET /api/usage (sparse)', 'sparse'> = true
