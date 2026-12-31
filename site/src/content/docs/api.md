---
title: API reference
description: Every route the backend serves, what it does, and which need the access token.
---

The web app, the browser extension, the `tailor-cv` skill and a phone's share
sheet all talk to the same HTTP API under `/api`. You only need this page to
script against it yourself, for example from an iOS Shortcut.

**Access.** With `LAN_AUTH_TOKEN` unset (the default, localhost only) nothing
is gated. Once it is set, every `/api` route needs the token, either in the
`X-Sumisura-Token` header or as the access cookie a browser gets from
`POST /api/auth/session` (for the token, or for a username and password where
`LAN_AUTH_USER` and `LAN_AUTH_PASSWORD` are set). The only exceptions are the two `/api/auth/*` paths
and the extension capture's CORS preflight. See
[LAN-reachable mode](./lan-mode.md).

**Shapes.** Request and response bodies are JSON. Their exact shapes are not
repeated here: the source of truth is `frontend/src/api/types.ts`, which the
contract fixtures under `frontend/src/api/contract/fixtures/` hold to the
backend (ADR-0035).

**Writes.** Routes that rewrite or delete a record accept an optional
`If-Match` version token and answer `409` when the record changed under you.
Without the header they write unconditionally.

**Body size.** A request body can be up to 2 MiB, and 4 KiB on
`POST /api/auth/session`; the CV import preview takes up to 256 KiB of text.
A larger one answers `413` and writes nothing.

The routes that call Claude can run for minutes. They carry a 10-minute
deadline.

**Headers.** Every response carries `X-Content-Type-Options: nosniff`,
`X-Frame-Options: SAMEORIGIN` and `Content-Security-Policy: frame-ancestors
'self'`, so another site cannot show the app in a frame.

## Health and access

| Route | What it does |
|---|---|
| `GET /api/healthz` | Liveness check: `{"status":"ok"}`. |
| `GET /api/auth/status` | Whether this installation needs access, whether this request has it, and whether browsers sign in with a username and password (`passwordLogin`). Ungated. |
| `POST /api/auth/session` | Exchanges `{"token"}`, or `{"username", "password"}` where those are set, for an HttpOnly access cookie. Ungated. |
| `DELETE /api/auth/session` | Clears the access cookie (signs this browser out). Ungated. |
| `GET /api/export` | Downloads a full backup as a zip: `profile.yaml`, `experience/`, `projects/` and `cover-letter-snippets/`, your Job Listings, Applications and Pending Captures (`jobs/`, `applications/`, `pending-captures/`), the followed job boards (`tracked-boards.yaml`, `tracked-boards-seen.yaml`) and the Claude usage history (`usage-log.json`, `usage-log.incomplete.json`); anything absent is omitted. `?scope=tracking` leaves the Master Data, boards and usage history out and returns only `jobs/`, `applications/` and `pending-captures/`; any other `scope` is a 400. The archive is built in full before it is sent, with a `Content-Length`; if any file cannot be read the answer is a 500 and no download. |
| `GET /api/setup-check` | Read-only installation check: a list of items (`id`, `status` of `ok`, `missing` or `notNeeded`, `required`, `hint`) and `ready`, false when a required item is missing. Covers typst at the pinned version, the Claude key (reported as set or not, never its value); with the `claude-code` backend also the `claude` binary on `PATH` (required) and `CLAUDE_CODE_OAUTH_TOKEN` (advisory), the key then being optional; `data/profile.yaml`, at least one Entry, `template/`, a writable `output/`, the optional Python and prose clean-up skill, and LAN mode's token. Makes no network call and no Claude call. The app shows it as the Installation page. |
| `GET /api/usage` | Claude API usage and estimated cost, per Generation and in total. |

## Master Data

| Route | What it does |
|---|---|
| `GET /api/master-data/profile` | The profile (`profile.yaml`). `404` until one exists. |
| `PUT /api/master-data/profile` | Replaces the profile. |
| `GET /api/master-data/entries` | Every readable Entry (experience and projects); a file that cannot be read is skipped and named by `/entries/problems`. |
| `GET /api/master-data/entries/problems` | The Entry files the list skipped because they could not be read (broken frontmatter), as `[{file, reason}]` — empty when all are valid. The Master Data page shows them as a warning; the files are never modified. |
| `POST /api/master-data/entries` | Creates an Entry. |
| `GET /api/master-data/entries/{id...}` | One Entry, by its path-like id (e.g. `experience/acme`). |
| `PUT /api/master-data/entries/{id...}` | Replaces an Entry. |
| `DELETE /api/master-data/entries/{id...}` | Deletes an Entry. |
| `GET /api/master-data/cover-letter-snippets` | Every readable Cover Letter Snippet; a file that cannot be read is skipped (also by Generation) and named by `/snippet-problems`. |
| `GET /api/master-data/snippet-problems` | The Snippet files the list skipped because they could not be read (broken frontmatter), as `[{file, reason}]` — empty when all are valid. The Cover Letter Snippets page shows them as a warning; the files are never modified. |
| `POST /api/master-data/cover-letter-snippets` | Creates a Snippet. |
| `GET /api/master-data/cover-letter-snippets/{id...}` | One Snippet. |
| `PUT /api/master-data/cover-letter-snippets/{id...}` | Replaces a Snippet. |
| `DELETE /api/master-data/cover-letter-snippets/{id...}` | Deletes a Snippet. |
| `GET /api/master-data/tag-lint` | Groups of Entry tags that look like spellings of the same thing. |
| `POST /api/master-data/import/preview` | Body `{"text": "<pasted CV>"}`. Returns draft Entries proposed by Claude from that text, each with the bullets not found in it (`notInText`) and a free id; `skipped` counts proposals dropped as invalid. Writes nothing. Calls Claude. |
| `POST /api/master-data/import/entries` | Saves one approved draft under the `id` it carries. `409` if that id already exists: an import never overwrites. |
| `GET /api/master-data/gaps` | Words and word pairs that recur in at least two non-archived Job Descriptions, each with the Job Listings citing it and whether any Entry's Tags or text carry it. Uncovered first. Read-only, no Claude call. |
| `GET /api/master-data/trash` | The previous versions of deleted or overwritten Entries and Cover Letter Snippets (`items`, newest first, each with its raw `content`). Kept 10 per item for 90 days. |
| `POST /api/master-data/trash/{id}/restore` | Recreates the item under its old id, or a numbered one if that is taken, and removes it from the trash. Returns the id it now has and its `kind`. `404` if the trashed item is gone. |
| `DELETE /api/master-data/trash/{id}` | Permanently deletes one trashed version. |
| `GET /api/master-data/usage` | For every Entry and Cover Letter Snippet: `generations` (how many Generations chose it), `lastUsedAt` (absent when never) and `share` (of `countedGenerations`; `0` when there are none), least used first. `legacySkipped` counts the Generations recorded before usage was kept; they are outside the denominator. Read-only, no Claude call. |

## Job Listings

| Route | What it does |
|---|---|
| `GET /api/job-listings` | Every Job Listing paired with its Application. Add `?archived=all` to include archived ones, `?priority=high` (or `medium`, `low`) to keep one priority, `?sort=priority` to put high ones first (undecided last; ignored when `?sort=ral` is given; without it the order is unchanged), `?location=` to filter by where the role is, or `?q=` to search the title, company and Job Description, plus the Application's Note bodies, Contact name, role and email, and Interview notes (case-insensitive substring; blank is ignored; combines with every other filter). A row found only in the Application's own text carries `matchedIn`: `note`, `contact` or `interview`. |
| `POST /api/job-listings` | Saves a Job Listing from a pasted Job Description (`jobDescription`) or a posting link (`jobDescriptionUrl`, see [Job Description links](./tailoring.md#job-description-links)); a link with no readable posting is a `400` and saves nothing. Calls Claude (RAL Range, Application Method). |
| `POST /api/job-listings/from-extension` | The browser extension's capture. Calls Claude. |
| `OPTIONS /api/job-listings/from-extension` | CORS preflight for the extension capture. Ungated. |
| `POST /api/job-listings/capture-lookup` | Whether a posting is tracked, and what else you track at that company. Read-only, no Claude call. |
| `OPTIONS /api/job-listings/capture-lookup` | CORS preflight for the lookup. Ungated. |
| `GET /api/job-listings/{id}` | One Job Listing, with its full Job Description, and its Application, plus `sameCompany`: the other Job Listings at the same company (`jobListingId`, `title`, `status`, `closeReason`, `statusUpdatedAt`, `archived`), archived ones included. |
| `PATCH /api/job-listings/{id}` | Corrects the Job Title, Company, Location or RAL Range, or sets the priority. Honours `If-Match`. |
| `DELETE /api/job-listings/{id}` | Deletes a Job Listing and its Application. |
| `GET /api/job-listings/{id}/coverage` | How far your Master Data covers this Job Listing's Job Description: `covered` (each term with the `entryIds` of the Entries whose Tags or text carry it) and `uncovered` (terms no Entry carries). Same matching as the Gaps report, applied to one listing with no recurrence threshold. Read-only, no Claude call; 404 for an unknown id. |
| `GET /api/job-listings/{id}/logo` | The Company Logo image, when one was downloaded. Only PNG, JPEG, GIF, WebP and ICO are saved; it is served with a `sandbox` Content-Security-Policy. |
| `POST /api/job-listings/{id}/resolve` | Retries whichever of RAL Range and Application Method is still Unresolved. Calls Claude. |
| `POST /api/job-listings/{id}/suggest-contact` | Researches a Contact to suggest. Writes nothing. Calls Claude. |
| `POST /api/job-listings/check-freshness` | Rechecks every non-archived Job Listing whose Application is still Saved, a few at a time, without calling Claude. Answers `{checked, live, unreachable, unknown, changedIds, errors}`; a failing listing is reported in `errors` and never stops the rest. Archives nothing. |
| `POST /api/job-listings/{id}/check-freshness` | Rechecks whether the posting is still open. |
| `POST /api/job-listings/{id}/archive` | Archives the Job Listing. |
| `POST /api/job-listings/{id}/unarchive` | Brings it back from the archive. |

### One Job Listing per posting

Every route that saves a Job Listing — the manual form, the ATS browse save, the extension capture and Pending Capture completion — refuses a posting you already track. The refusal is `409` with this body:

```json
{
  "reason": "duplicate-posting",
  "message": "This posting is already saved as a Job Listing.",
  "existing": {
    "id": "acme",
    "title": "Backend Engineer",
    "company": "Acme",
    "savedAt": "2026-09-20T09:12:44.102Z",
    "archived": false
  }
}
```

Two URLs are the same posting when they share a Posting Key, so LinkedIn's search-pane URL and the posting's own `/jobs/view/` page count as one, as do Indeed's `jk` and `vjk` and a Greenhouse, Lever or Ashby posting and its apply page. On any other site the key is the host, the path and the query without tracking parameters (`utm_*`, `gclid`, `fbclid`, `ref`, `source`, `gh_src`, `lever-source` and the like), in any order: `?gh_jid=1` and `?gh_jid=2` on one career page are two postings. The fragment is ignored. A listing with no URL, or one whose URL is not an absolute `http(s)` link, has no Posting Key and is never refused.

An archived Job Listing still holds its Posting Key, so re-saving its posting is refused too. `existing.archived` says so, which is what lets a client offer to bring it back instead; the message itself is the same either way.

This is separate from `duplicateWarning`, the fuzzy "this looks like a role you already have" hint that still comes back on a successful save and never blocks anything.

### Looking a posting up before saving it

`POST /api/job-listings/capture-lookup` is what the browser extension asks about the posting you have open, before you click anything. It writes nothing and makes no Claude call. It takes one of two forms.

**Single** — the posting you are looking at, plus what else you track at that company:

```json
{ "url": "https://www.linkedin.com/jobs/view/4012345678/", "company": "Acme" }
```

```json
{
  "tracked": {
    "id": "acme",
    "title": "Backend Engineer",
    "savedAt": "2026-09-20T09:12:44.102Z",
    "status": "saved",
    "archived": false,
    "allowedTransitions": ["tailoring", "withdrawn"]
  },
  "company": {
    "listings": [
      { "id": "acme-2", "title": "Platform Engineer", "savedAt": "2026-09-18T11:02:10.551Z", "status": "tailoring" }
    ]
  }
}
```

`tracked` is `null` when the posting is not tracked. `allowedTransitions` is the Status state machine's own answer for the current Status, so a client offers only legal moves — every move is still re-validated on the way in. `company.listings` excludes archived Job Listings and the tracked listing itself, and matches company names through the same normalisation the duplicate score uses, so "Acme Inc.", "ACME, Inc" and "Acme S.p.A." are one company.

**Batch** — tracked state only, for badging a results page in one request:

```json
{ "urls": ["https://www.linkedin.com/jobs/view/4012345678/", "https://www.linkedin.com/jobs/view/4099999999/"] }
```

```json
{
  "results": [
    { "url": "https://www.linkedin.com/jobs/view/4012345678/", "tracked": { "id": "acme", "status": "saved" } },
    { "url": "https://www.linkedin.com/jobs/view/4099999999/", "tracked": null }
  ]
}
```

At most 200 URLs per request; more is a `400`. A URL with no recognisable Posting Key is simply untracked.

Like the capture route, the lookup carries CORS headers (for `moz-extension://` and `chrome-extension://` origins only) and answers an `OPTIONS` preflight without a token, because a browser strips custom headers from a preflight. The POST itself is gated in LAN mode like any other `/api` request.

### Correcting a Job Listing

`PATCH /api/job-listings/{id}` takes any subset of `title`, `company`, `location` and `ral`. A field you don't send is left alone; sending `title` or `location` as `""` clears it, and an empty `company` is a `400`, since a Job Listing without one isn't a Job Listing.

```json
{ "title": "Staff Backend Engineer", "location": "Remote (EU)", "ral": { "min": 55000, "max": 65000, "currency": "EUR" } }
```

A `ral` you send is recorded with `"source": "manual"` — the figure is yours, and you're never shown it as though Claude had estimated it. The source is stamped by the backend whatever you send, so a client can't claim a figure was stated by the posting, and `POST /api/job-listings/{id}/resolve` leaves a `manual` range alone exactly as it leaves a `stated` one: a retry can't overwrite the most reliable figure on the record.

**`url` and `jobDescription` are refused with a `400`**, rather than ignored. The URL is the record's identity, which one-Job-Listing-per-posting rests on; the Job Description is what the RAL Range, the Application Method and every recorded Generation were derived from.

Like every other record-writing route, it honours an optional `If-Match` carrying the Job Listing's version token and answers `409` when the record changed on disk since you read it.

### Deciding about a company you already track

`POST /api/job-listings/from-extension` takes an optional `resolution`, the client's answer to "you already track other roles at this company".

If a capture arrives with **no** `resolution` and the company has non-archived Job Listings, nothing is written, no Claude call is made, and the answer is `409`:

```json
{
  "reason": "company-has-listings",
  "message": "You already track other roles at this company.",
  "company": {
    "listings": [
      { "id": "acme-2", "title": "Platform Engineer", "savedAt": "2026-09-18T11:02:10.551Z", "status": "tailoring" }
    ]
  }
}
```

This is a question, not a refusal — the client answers it:

| `resolution` | What happens |
|---|---|
| `{"kind": "save-anyway"}` | Saves the role alongside the existing ones. Answers the company question only: the one-Job-Listing-per-posting refusal still applies and is not skippable. |
| `{"kind": "replace", "jobListingId": "acme-2"}` | Saves the new role, then archives the named one. `201` carries `archivedJobListingId`. |
| `{"kind": "unarchive-existing", "jobListingId": "acme"}` | Brings that Job Listing back from the archive and saves nothing. Answers `200` with the listing. |

A `replace` target is checked before anything is written — it must exist, not already be archived, and belong to the company being saved. Otherwise the answer is `409` with `reason: "replace-target-unavailable"` and nothing is written, so a stale choice fails cleanly instead of half-applying. Replace **archives, never deletes**: the replaced Application's Status history, Notes and Generations all survive, and you can unarchive it.

If the save succeeds but the archive does not, the `201` carries `"archiveFailed": true` rather than swallowing it — you are never left believing you consolidated something you didn't.

This gate is on the extension route only. `POST /api/job-listings` and the ATS browse save keep today's post-save `duplicateWarning` and never ask. That asymmetry is deliberate and temporary; the two are expected to converge.

## Pending Captures (To complete)

| Route | What it does |
|---|---|
| `GET /api/pending-captures` | Every link shared from another device that is waiting for its Job Description; a file that cannot be read is skipped and named by `/pending-captures/problems`. |
| `GET /api/pending-captures/problems` | The Pending Capture files the list skipped because they could not be read, as `[{file, reason}]` — empty when all are valid. The To complete page shows them as a warning; the files are never modified. |
| `POST /api/pending-captures` | Saves a shared link (`url`, `text`, `title`). A public Greenhouse, Lever or Ashby link is saved straight as a Job Listing. |
| `DELETE /api/pending-captures/{id}` | Dismisses one. |
| `POST /api/pending-captures/{id}/hints` | Suggests Company and Job Title from a pasted Job Description (`jobDescription`), to pre-fill the completion form. Writes nothing. Calls Claude. |
| `POST /api/pending-captures/{id}/complete` | Turns it into a Job Listing from a confirmed Company and pasted Job Description. Calls Claude. |

## Applications

| Route | What it does |
|---|---|
| `GET /api/tracking/problems` | The Job Listing and Application files every list skips: unreadable, written with a newer `schemaVersion`, or missing their other half. `[{file, reason}]`, empty when all are valid. The Job Listings and Applications pages show them as a warning; the files are never modified. |
| `GET /api/applications` | Every Application, grouped by Status. Takes the same `archived` parameter. |
| `GET /api/today` | The read-only Today view: `followUps` (open Applications whose follow-up day is today or past), `interviews` (those in the next 7 days, soonest first), `stale` (open Applications with no follow-up day idle past the 14-day threshold) and, for "to look at", `trackedBoards` and `pendingCaptures` counts, plus `newListings` (new postings found at the boards' last checks and not saved since) and `lastBoardCheck` (time of the latest check), both omitted until a check is stored. Rejected, Withdrawn and Offer Applications and archived Job Listings never appear. Reads stored records only: no board is fetched and Claude is not called. |
| `GET /api/applications/stats` | The funnel and time-in-stage statistics, plus `closeReasons`: how many Applications carry each close reason, zero counts included. |
| `GET /api/applications/{id}/package.zip` | Downloads a zip of the files to send: the CV and, if the latest recorded Generation has one, the Cover Letter, named `<Profile-Name>-CV.pdf` and `<Profile-Name>-Lettera.pdf` (the name comes from `profile.yaml`, reduced to letters, digits and hyphens; without a profile name, `CV.pdf` and `Lettera.pdf`). 404 when the Application is unknown, has no Generation, or its files are no longer in `output/`. |
| `GET /api/applications/export.csv` | Downloads one row per Application, archived ones included, as a UTF-8 CSV with a BOM for spreadsheets. Notes are left out; a `contacts` column lists every contact as `Name <email> (role) phone-or-link`, separated by `;`; a `close_reason` column holds the close reason; cells a spreadsheet would read as a formula get a leading apostrophe. |
| `GET /api/applications/follow-ups.ics` | Downloads an iCalendar file with one all-day event per open Application (not Rejected, Withdrawn or Offer, not archived) that has a follow-up date, plus one timed event per future interview. Each event has a stable UID, so importing it again updates rather than duplicates. |
| `GET /api/applications/offers` | The Applications in Offer, newest offer first, with Location, RAL Range, the date of the offer and the latest Notes. Archived Job Listings are left out. |
| `POST /api/applications/close-stale` | Closes stale Applications in bulk as no response: `{"items": [{"id", "version"}]}`, each moved from Sent to Withdrawn with close reason `no-response` and a Status history entry. Each item is checked against its own `version` (as `If-Match` would be); the answer is 200 with `{closed, results}`, one `{id, outcome, error}` per item in order, where `outcome` is `closed`, `conflict` (changed on disk), `not-stale` (not at Sent, or no longer stale, for example a future follow-up date), `not-found` or `failed`. Only `closed` changes anything, and one item failing never stops the others. 400 for an empty list. |
| `PATCH /api/applications/{id}/status` | Moves the Application to another Status. An optional `closeReason` (`no-response`, `rejected-after-screening`, `rejected-after-interview`, `salary-mismatch`, `position-closed`, `other`) is accepted only when moving to Rejected or Withdrawn, else 400; moving to any other Status clears it. Honours `If-Match`. Carries CORS headers for extension origins only, for the browser extension's card. |
| `OPTIONS /api/applications/{id}/status` | CORS preflight for that move. Ungated. |
| `PATCH /api/applications/{id}/method` | Corrects the Application Method. |
| `POST /api/applications/{id}/contacts` | Adds a Contact (`{"name": "…", "email": "…", "role": "recruiter", "detail": "…"}`): `email` is required, `role` is `recruiter`, `manager`, `referral` or `other` (default `other`), `name` and `detail` (a phone number or link) are optional. The server assigns the `id`. Returns 201 with the Application. Honours `If-Match`. |
| `PATCH /api/applications/{id}/contacts/{contactId}` | Replaces one Contact's fields (same body as the add). 404 for an unknown `contactId`. Honours `If-Match`. |
| `DELETE /api/applications/{id}/contacts/{contactId}` | Removes one Contact. 404 for an unknown `contactId`. Honours `If-Match`. |
| `PATCH /api/applications/{id}/close-reason` | Sets the close reason of a Rejected or Withdrawn Application (`{"closeReason": "salary-mismatch"}`) or clears it (empty string). 400 for any other Status or an unknown value. Honours `If-Match`. |
| `PATCH /api/applications/{id}/interviews` | Replaces the interviews (`{"interviews": [{"at": "YYYY-MM-DDTHH:MM", "note": "…", "location": "…"}]}`, `note` and `location` optional) or clears them (empty list). `at` is local date and time. Stored soonest first; a bad `at` is 400. Honours `If-Match`. |
| `PATCH /api/applications/{id}/follow-up` | Sets the follow-up day (`{"followUpAt": "YYYY-MM-DD"}`) or clears it (empty string). Honours `If-Match`. |
| `GET /api/applications/{id}/mailto` | A `mailto:` link drafting an email to a Contact: the one named by `?contactId=` (404 if unknown), else the first recruiter, else the first of the list. 400 when the Application has no Contact. |
| `POST /api/applications/{id}/generations` | Records a rendered Generation in the Application's history. The skill uses this too. |
| `POST /api/applications/{id}/notes` | Adds a Note. |
| `PATCH /api/applications/{id}/notes/{noteId}` | Edits a Note. |
| `DELETE /api/applications/{id}/notes/{noteId}` | Deletes a Note. |

## Generations

| Route | What it does |
|---|---|
| `POST /api/generations` | Runs Selection, Rewrite and the Cover Letter draft for a Job Description (or Default Mode). Optional `basedOn` is the slug of an approved Generation (one recorded against an Application, with a readable `selection.json`) to start from; the response's `basedOn` echoes it. `400` for an unknown, unrecorded or selection-less slug. The result also carries `jobTerms.missing`: the Job Description's recurring terms (named at least twice) absent from the generated CV and Cover Letter, each with the `entryIds` of unselected Entries that contain it. Advisory, computed locally. Calls Claude. |
| `POST /api/generations/preview` | Selection only, to preview which Entries would be used. Calls Claude. |
| `POST /api/generations/render` | Renders the approved text to PDF with Typst and returns the page count and ATS Reports. Pass `jobDescription` for term coverage. |
| `GET /api/generations` | Every CV generated so far, and whether its files are still under `output/`. |
| `GET /api/generations/disk-usage` | With optional `?olderThanDays=` (default `90`): the total bytes of `output/` and, per Generation directory, `bytes`, `createdAt`, the `applicationId` (absent when no record claims it) and `superseded`. A Generation is `superseded` when it is not the latest of its Application, or when its Application has been Rejected/Withdrawn for more than `olderThanDays` days; the latest Generation of an open Application and unrecorded directories never are. Read-only: delete through `DELETE /api/generations/{slug}`. `400` for a malformed `olderThanDays`. |
| `GET /api/generations/compare` | With `?a=<slug>&b=<slug>`: The read-only textual difference between two Generations' `output/` directories: Entries only in one of them (by title), rewritten bullets that differ, Tag Row changes, the summary and the cover letter. A Generation without a readable `selection.json` (legacy) reports `selectionAvailable: false` and no selection-derived differences. `400` for a malformed slug, `404` when either directory is missing. Never calls Claude. |
| `GET /api/generations/{slug}/ats-report` | The Generation's ATS Reports (CV and cover letter), from its record or from `output/`. `404` when none was kept. |
| `GET /api/generations/{slug}/{file}` | One of a Generation's files, e.g. `cv.pdf`. |
| `DELETE /api/generations/{slug}` | Deletes a Generation's files. |

## ATS job boards

| Route | What it does |
|---|---|
| `GET /api/ats/{provider}/{slug}/listings` | Open postings on a public Greenhouse, Lever or Ashby board. |
| `GET /api/ats/tracked-boards` | The boards you follow, in the order you followed them, each with `newCount`, the postings you haven't seen. The boards are fetched a few at a time. One that cannot be checked (renamed, removed or unreachable) has `error` with the reason, is logged, and its `newCount` of 0 means nothing; the others are unaffected. Viewing the list does not mark anything as seen. |
| `POST /api/ats/tracked-boards` | Follows a board. |
| `DELETE /api/ats/tracked-boards/{id}` | Stops following a board. |
