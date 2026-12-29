---
title: Tracking applications
description: Job Listings, Applications, statuses, notes and generations — the part of Sumisura that is not about writing.
---

Tailoring a CV for a job you never record is how job searches get lost. Every
job you save becomes a **Job Listing** with an **Application** attached.

## Saving a job

- **Paste** a URL or the description text into the web app.
- **Pull from an ATS board** — Greenhouse, Lever and Ashby expose public job
  boards; track a board and browse its listings in the app.
- **Capture what you are reading** with the [browser extension](./extension.md)
  on LinkedIn or Indeed.
- **Save a link from your phone** for later. It waits in **To complete** until
  you add its description (see below).

On save, Sumisura does some best-effort work: it resolves a salary range where
the posting or public sources allow, infers how one applies (ATS form, email,
referral), and downloads the company logo. Any of these can come back
`unresolved` without blocking the save, and you can retry later. Only PNG, JPEG,
GIF, WebP and ICO logos are kept; an SVG logo is skipped, because it can carry
script.

## To complete: links saved from another device

A job spotted in the LinkedIn or Indeed app on your phone doesn't come with its
description, only a link. Sumisura keeps such a link as a **Pending Capture** in
the **To complete** inbox rather than as a half-empty Job Listing:

- a public **Greenhouse, Lever or Ashby** link skips the inbox entirely:
  Sumisura reads the posting from the board's public API and saves the Job
  Listing straight away, the same way *Browse ATS Boards* does. If that lookup
  fails (board gone, posting closed), the link waits in To complete as usual;
- it has no Application or status and doesn't count in your statistics;
- sharing the same posting twice keeps one entry, and sharing a posting you
  already track tells you so instead of saving it again;
- capturing the posting with the [browser extension](./extension.md), or saving
  a Job Listing for the same link by hand, completes it automatically;
- **Complete** asks for the pasted description, the company and the job title,
  then saves an ordinary Job Listing. Company and title are prefilled when the
  share mentioned them, and otherwise suggested from the description you paste
  (only empty fields are filled). The same form appears on the share screen
  right after sharing, so a job can be finished on the phone
  ([details](./phone-capture.md#finishing-a-job-on-the-phone));
- **Dismiss** drops a link you've lost interest in.

Share entry points send the link to `POST /api/pending-captures` as
`{ "url": …, "text": …, "title": … }`. Only one of `url` or `text` needs to
contain the link. The response says what happened (`outcome`: `pending`,
`already-pending`, `already-tracked`, or `job-listing` for an ATS link saved
straight away) along with a ready-made `message`.

## Today

The app opens on **Today**, a read-only page that gathers what needs action
without opening four others: **Follow-up** (Applications whose follow-up day is
today or past), **Interviews** (the next 7 days, with date, time and
Application), **Stalled** (Applications past the inactivity threshold) and
**To look at** (the followed ATS boards and the captures waiting in To
complete). A block with nothing in it is hidden, and when all are empty the
page says so. Closed Applications (Rejected, Withdrawn, Offer) and archived
Job Listings never show. The page only reads stored records: it does not fetch
any board. Each time a followed board is checked (opening it in *Browse ATS
Boards*) the app stores the listings found and when; *To look at* then shows
how many of the new ones are not saved yet, with the time of the last check
("12 new, checked at 9:30 AM"). Without a stored check it shows the number of
followed boards. Master Data now lives at `/entries`.

## The Application

Each Application carries:

- a **status** through a defined pipeline: saved → tailoring → sent →
  interviewing → offer, plus rejected and withdrawn
- **timestamped notes** you can edit and delete
- an optional **follow-up date**, set from the Job Listing page
- optional **interviews**: date and time, a short note (e.g. "technical with the CTO") and an address or link, added from the Job Listing page next to the follow-up. The Applications page shows the date of the next one
- an optional **close reason** once it is rejected or withdrawn
- **contacts**: as many as the process has (recruiter, hiring manager, referral, other), each with an email and an optional phone or link, added, edited and removed one by one from the Job Listing page; one can be suggested for you. The email draft goes to the first recruiter unless you pick another
- every **Generation** produced for the job, with the model used and its cost
- a **freshness** check: is the posting still live? See [How freshness is decided](#how-freshness-is-decided)

### How freshness is decided

A check answers **live**, **unreachable** (the posting is gone) or
**unknown** (it could not tell). Nothing is archived or changed besides that
answer.

- **Greenhouse** links (`…greenhouse.io/<board>/jobs/<id>`) are looked up in
  Greenhouse's public job board API, because a closed job's page can still
  load. A job the API has is live. A job it lacks, on a board it knows, is
  unreachable (unknown for an EU-hosted board). An unknown board or an API
  error is unknown.
- **Ashby** links (`jobs.ashbyhq.com/<board>/<id>`) are looked up in the
  board's public job list. A job in the list is live; one that is not, or an
  API error, is unknown, never unreachable.
- **Every other link**, including Lever and company career pages that embed a
  board, is opened: a successful answer is live, a "not found" (404) is
  unreachable, and anything else (a login page, a timeout, a server error) is
  unknown.

The Applications view groups everything by status, and floats stale
applications — nothing has moved for two weeks — to the top of their group.

**Close stale Applications** on the Applications page lists the stale
applications still at Sent, each ticked, and moves the ones you confirm to
Withdrawn with the close reason "No response", keeping their history. An
application with a follow-up date still ahead is not stale and is never
offered, and neither are those at Interviewing or Offer. Nothing is sent to
anyone. If one changed on disk since the page loaded it is left as it was and
the rest are still closed.

**Export CSV** on the Applications page downloads every application, archived
ones too (an `archived` column tells them apart), as a CSV for a spreadsheet:
company, title, location, status, saved and last-status-change dates, salary
range with currency and source, application method, URL and number of
Generations, plus a `contacts` column with every contact. Notes are never included. Cells that start with `=`, `+`, `-` or `@` get a
leading apostrophe so the spreadsheet does not run them as formulas.

The Job Listing page shows a read-only **History** of the application: one line
per status it has been through, with the date and the whole days spent there
("for N days" for the current one), and the close reason beside a current
Rejected or Withdrawn. It reads what is already stored, with no Claude call. An
application saved before history was recorded shows its single Saved line.

A **close reason** says why an application ended: no response, rejected after
screening, rejected after the interview, salary mismatch, position closed, or
other. Pick it when you move an application to Rejected or Withdrawn, or later
from its Job Listing page; moving it back to Interviewing clears it. It shows
as a badge in the lists, as a `close_reason` column in the CSV, and as a count
per reason on the Statistics page. It is counted locally, with no Claude call,
and never sends or schedules anything.

A follow-up date replaces that two-week rule for the application it is set on:
it is flagged "Follow-up overdue" once the day has passed, in any status that
is not final, and shows "Follow-up dd/mm" until then. Clear the date to go
back to the two-week rule.

**Add to calendar** on the Applications page downloads the follow-up dates as an
`.ics` file: one all-day event per open application (not rejected, withdrawn,
an offer or archived), titled "Follow-up: role @ company", with the status and
a link to the Job Listing. Import it into any calendar app; nothing is sent to
an outside service. Each event keeps the same UID, so importing again updates
it. Every future interview of an open application is in the same file as a timed
event (one hour, local time, "Interview: role @ company", with the note, the
location and the link). In LAN mode the download goes through the normal sign-in.

## Other applications at the same company

A Job Listing's page shows an "Other applications at this company" panel when you track other roles there. Each row links to the listing and gives its title, current Status, the close reason if it ended, and when its Status last changed; archived listings are included and marked. Company names are compared ignoring case, punctuation and legal suffixes such as `S.p.A.` or `Inc`, so "Acme Inc." and "ACME" are one company while "Acme" and "Acmeron" are not. The panel never blocks anything and makes no Claude call; with no other listing it does not appear.

## Coverage of your Master Data

A Job Listing's page has a "Coverage" section, closed until you ask for it ("Show coverage"). It lists the words and word pairs of the Job Description that your Entries carry in their Tags or text, each with the Entries that cover it, and the ones no Entry carries, with a link to add an Entry. It uses the same matching as the Gaps report but on this one listing, with no recurrence threshold, so you can see before spending a Generation whether it is worth adding an Entry or a tag first. It makes no Claude call; with no Job Description or no Entries it says so instead of failing.

## Comparing Generations

When an Application has two or more Generations, its page offers **Compare
Generations**: pick two and read what changed, in text, read-only. It lists the
Entries only one of them used (by title), the rewritten bullets that differ,
the Tag Row, the About me summary and the cover letter. Differences stack as
a before/after pair so they read on a phone without side scrolling. The
comparison reads each Generation's `output/<slug>/selection.json` (written by
the `tailor-cv` skill) and `cover-letter.txt`; a Generation missing them
shows "Data not available". Nothing here calls Claude.

## Comparing offers

The Offers view lists every Application in the Offer status side by side:
company, role, location, RAL Range and its source, the date the offer
arrived (from the status history), and the latest Notes, with a link to the
record. Sort by highest RAL or by offer date. A RAL Range in conflict shows
both declared figures as they are; neither is picked.

Salaries in different currencies are never converted or ordered together:
each currency gets its own group, and the page says they are not comparable.
Offers with no single RAL figure (a conflict between currencies, or no figure
at all) sit in a separate group. Nothing here calls Claude.

## Generated CVs

**Generated CVs** lists every CV this installation has produced, newest first.
It reads two places at once:

- Generations **recorded** against an Application, which carry the company,
  the job title, the language and the groundedness verdict
- directories in `output/` that **no record mentions** — a Default Mode run,
  or one driven by the `tailor-cv` skill. These are marked *Not tracked*, and
  their date is read from the directory name's timestamp.

A Generation whose files have since been deleted stays on the list without
working links: `output/` is derived, safe to clear out, and the record is the
thing worth keeping.

**Delete files** clears one Generation's `output/<slug>/` directory — the PDFs
and the assembled JSON beside them. It never touches the record: a Generation
tracked against an Application keeps its entry, with the cost, language and
groundedness verdict you may need months later, and its row simply reports the
files as missing. An untracked Generation has no record to keep, so its row
goes away with the files. The page asks once before deleting, and nothing is
recoverable afterwards — the files are removed, not moved to a trash folder.

## Searching

The **Search** box on the Job Listings page finds a word in a listing's title,
company or Job Description, and in the notes, contacts (name, role, email) and
interview notes of its application, ignoring upper and lower case. A listing
found only there shows a "Found in a note / contact / interview" label. It combines with the
status, company, location, date and RAL filters and with the archived view; a
blank search filters nothing.

## Priority

Mark a Job Listing **high**, **medium** or **low** priority from its row or its
page to remember which ones you want most before spending a Generation on them.
Choosing "not set" clears it, and a listing starts with none. The Job Listings
page can filter by priority and, with **High priority first**, list high ones
before medium, low and undecided ones; without it the order is unchanged.
Priority is your own note: it does not change the Application's Status or what
Selection picks.

`PATCH /api/job-listings/{id}` takes `priority` as `high`, `medium`, `low` or `""`
to clear it; any other value is a `400`. `GET /api/job-listings` takes
`?priority=` and `?sort=priority`.

## Archiving

Archive a Job Listing to get it out of the default view without deleting
anything. Archived listings still count in your statistics and can be brought
back.

To clean up the list in bulk, tick the checkbox on each row and press
**Archive selected**, or press **Select Saved for over N days** (30 by default)
to tick every listing whose Application has sat at Saved for longer than that.
Only active listings whose Application is still at Saved have a checkbox; started
applications are archived one at a time. Each listing is archived on its own, so a
listing that changed on disk meanwhile is reported and skipped without stopping
the rest. Use **Unarchive** under Show: Archived to restore.

## Your records are yours

`data/jobs/`, `data/applications/` and `data/pending-captures/` are gitignored
flat files: they are about your job search, not your career history. Use
**Export backup** in the app to download a zip of all three — that is the backup path, since git is deliberately not carrying
them. The zip also holds your Master Data (`profile.yaml`, `experience/`, `projects/`, `cover-letter-snippets/`), which is gitignored too,
your followed job boards and the postings already seen on them (`tracked-boards.yaml`, `tracked-boards-seen.yaml`) and the Claude usage history
(`usage-log.json`, `usage-log.incomplete.json`);
`GET /api/export?scope=tracking` returns the tracking records alone. To put a zip back, see [Restoring an export](./upgrading.md#restoring-an-export).
