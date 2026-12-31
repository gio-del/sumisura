---
title: Upgrading
description: How versions work, and what each release asks of you.
---

One version covers the whole product — backend, frontend, extension and plugin.
They are only guaranteed to work together at the same commit, so they ship
together.

Before 1.0, **a breaking change bumps the minor version**, and "breaking" means
*you* have to do something: a renamed environment variable, a record migration,
a removed route, a plugin reinstall. Release notes say so explicitly.

## The general upgrade

**Running a published image** — change the pinned version and pull:

<!-- x-release-please-start-version -->
```sh
# .env
SUMISURA_VERSION=v0.8.0
```
<!-- x-release-please-end -->
```sh
docker compose -f docker-compose.release.yml pull
docker compose -f docker-compose.release.yml up
```

Your `data/` and `output/` are mounted volumes, so an upgrade never touches
them.

**Running from a checkout:**

<!-- x-release-please-start-version -->
```sh
git fetch --tags
git checkout v0.8.0            # whatever the newest release is
docker compose build           # rebuild the images
docker compose up
```
<!-- x-release-please-end -->

Then, if the release notes mention the skill or the extension:

```sh
claude plugin install sumisura@sumisura-local   # reinstall the skill
```

and reload the unpacked extension in your browser.

Back up first if you are nervous. `data/` is not in git — use **Export backup** in the app (it includes your Master Data), or copy the `data/` directory.
[Restoring an export](#restoring-an-export) below puts that zip back.

## Restoring an export

The zip from **Export backup** holds `profile.yaml`, `experience/`, `projects/`, `cover-letter-snippets/`, `jobs/`, `applications/`, `pending-captures/`, `tracked-boards.yaml`, `tracked-boards-seen.yaml`, `usage-log.json` and `usage-log.incomplete.json`, each when it exists (a zip exported with `?scope=tracking` has only the three tracking directories). Older zips without the last four files restore as before.
To put it back on a new machine, or after losing `data/`, use the offline
restore command. It is a dry run unless you pass `-write`.

**Running a published image** (from the next release on; older images do not
have the command). Run these next to your `docker-compose.release.yml`, with
`export.zip` in the same directory:

```sh
mkdir -p data output                       # on a new machine: so that they are yours, not root's
docker compose -f docker-compose.release.yml stop
docker compose -f docker-compose.release.yml run --rm -v "$PWD/export.zip:/tmp/export.zip:ro" \
  sumisura restore-records /tmp/export.zip                       # report only
docker compose -f docker-compose.release.yml run --rm -v "$PWD/export.zip:/tmp/export.zip:ro" \
  sumisura restore-records -write /tmp/export.zip                # apply
docker compose -f docker-compose.release.yml up
```

The command runs as the owner of `data/`, as the app does, so the restored files
are yours. (If `data/` or some files in it are root's, it runs as root and says
so; see [the note on file ownership](#next-release--the-published-image-no-longer-writes-files-as-root).)

**Running from a checkout:**

```sh
cd backend
go run ./cmd/restore-records -data-dir ../data export.zip                      # report only
go run ./cmd/restore-records -data-dir ../data -write export.zip               # apply
go run ./cmd/restore-records -data-dir ../data -write -overwrite export.zip    # also replace existing files
```

A file that already exists is never touched unless you pass `-overwrite`. An
entry outside those paths, or with `..` or an absolute path in its
name, makes the command fail before anything is written. Exit codes: `0`
nothing pending, `3` a dry run found records to restore, `1` an error, `2` a
bad flag or missing zip.

If the zip comes from an earlier version, run the migration below afterwards.

## Migrating records

Some releases add fields to Job Listing and Application records. Records written
earlier read as legacy and keep working, but a one-shot migration brings them
current. It is a dry run unless you pass `-write`.

**Running a published image** (from the next release on). Stop the app first,
so that nothing else writes the records meanwhile:

```sh
docker compose -f docker-compose.release.yml stop
docker compose -f docker-compose.release.yml run --rm sumisura migrate-records          # report only
cp -r data data-backup                                                                  # these files are not in git
docker compose -f docker-compose.release.yml run --rm sumisura migrate-records -write   # apply
docker compose -f docker-compose.release.yml up
```

**Running from a checkout:**

```sh
cd backend
go run ./cmd/migrate-records -data-dir ../data          # report only
cp -r ../data ../data-backup                            # these files are not in git
go run ./cmd/migrate-records -data-dir ../data -write   # apply
```

Exit codes: `0` nothing pending, `3` a dry run found work to do, `1` an error.

It only backfills what is provably already on disk, and names anything it cannot
know rather than inventing it. Every record is read and validated before
anything is written, so a corrupt or newer-than-expected record stops the run
with nothing changed.

### Postings held by more than one Job Listing

The same run also reports any posting your corpus holds twice — two Job Listings
whose URLs point at the same posting, which was possible before saving started
refusing a posting you already track. It prints each one's file, Job Title, saved
date and Application Status, oldest first:

```
Postings held by more than one Job Listing (reported, never resolved):
  linkedin:4012345678
    jobs/acme.md    Backend Engineer  saved 2026-09-08T09:14:07Z  status saved
    jobs/acme-2.md  Backend Engineer  saved 2026-09-11T10:00:00Z  status sent
```

These count as pending work, so a dry run that finds one exits `3`. **`-write`
never resolves them.** Merging would mean choosing which Status history, which
Notes and which Generations survive, and that is your call, not a tool's: keep
the record you want and archive or delete the other yourself. A `-write` run
therefore completes normally (exit `0`) and goes on reporting them until you do.

Application records gained an optional follow-up date (schema version 3). It
has nothing to backfill: the migration only stamps the new version, and
applications without a date keep the two-week stale rule.

Application records also gained an optional close reason (schema version 4). The
migration only stamps the version: applications already Rejected or Withdrawn
are reported as having no recoverable reason, and none is invented.

Job Listing records also gained an optional priority (schema version 5). The
migration only stamps the version: no priority is invented for existing listings.

Application records gained an optional list of interviews (schema version 6),
which has nothing to backfill.

Application records now hold a list of contacts instead of a single one (schema
version 7). The migration turns an existing `contact` into a one-element
`contacts` list with the role *recruiter* (the only kind the old field
described, so the email draft still goes to the same person) and reports it as
backfilled. Nothing else is invented. Run it before using the new version on an
existing `data/`: a record still holding the old `contact` key is not read as a
contact until it is migrated.

## Version-specific notes

### Next release — the published image no longer writes files as root

The image now runs the app as the owner of your `data/` directory, so records
and PDFs are yours. An install that already has root-owned files keeps running
as root, as before, and says so in `docker compose logs`. To switch, run this
once next to your compose file and restart:

```sh
sudo chown -R "$(id -u):$(id -g)" data output
docker compose -f docker-compose.release.yml restart
```

A `user:` you set in your own compose file is still respected. With rootless
Docker there is nothing to do: the container's root is already your user.

### Next release — unknown host names are refused

The backend now answers only to `localhost`, IP addresses and `*.ts.net`. If you
open the app, or point `SUMISURA_API_URL`, at any other name (a reverse proxy,
`mybox.local`, a bare hostname), add it to `ALLOWED_HOSTS` in `.env`, and copy
the new `ALLOWED_HOSTS` line into your compose file if you keep your own.

### 0.4.0 — one Job Listing per posting, and a card that knows what you track

Two things to do, in this order.

**Run the record migration.** Job Listings now record **where the role is**, so
records written before this release are a schema version behind (with a
published image, use the Docker commands under
[Migrating records](#migrating-records)):

```sh
cd backend
go run ./cmd/migrate-records -data-dir ../data          # report only
go run ./cmd/migrate-records -data-dir ../data -write   # apply
```

It stamps them forward and fills nothing in — nothing on disk says where an
already-saved role was, and guessing it from the Job Description would write a
guess down as a fact, so the dry run names `location` as unknowable for each
record instead. Add one by hand on the Job Listing's page wherever you want it.
**The app works untouched without this**; running it is what makes an absent
location mean "none" rather than "unknowable".

The same run reports any posting your corpus already holds twice (see
[Postings held by more than one Job Listing](#postings-held-by-more-than-one-job-listing)
above), because saving now refuses a posting you already track.

**Reload the browser extension.** Its `manifest.json` changed — it gained a
capture shortcut (`Alt+Shift+S`, rebindable at `chrome://extensions/shortcuts`)
and host permissions for the two job boards it already ran on, which the
shortcut needs to reach the page. An unpacked extension keeps working until you
reload it, but the shortcut silently does nothing until you do.

Nothing else needs action: the capture button became a card, which asks your own
backend about the posting you have open before you click. No new environment
variable, and no change to how the app is run.

### 0.2.0 — Master Data became local-only

All Master Data is now gitignored, not just `data/profile.yaml`:
`data/experience/`, `data/projects/` and `data/cover-letter-snippets/` joined it,
and the stubs moved to `data/examples/`
([ADR-0038](https://github.com/gio-del/sumisura/blob/main/docs/adr/0038-all-master-data-is-local-only.md)).

Your files are read from the same paths as before, so **nothing moves on your
disk and nothing needs regenerating**. After pulling, git simply stops tracking
them. Two things to know:

- If your own Master Data was committed to a fork or a private remote, the
  history is still there. Removing it takes a history rewrite, not this upgrade.
- `data/` is now entirely yours to back up. A private repo or a synced folder
  covers it.

### 0.2.0 — prebuilt images, one port

Releases now publish `ghcr.io/gio-del/sumisura:<version>` (amd64 and arm64),
where the Go backend also serves the production frontend build — one container,
one port, no CORS
([ADR-0039](https://github.com/gio-del/sumisura/blob/main/docs/adr/0039-backend-serves-the-production-frontend.md)).
Self-hosting no longer needs Node, Go or a checkout: take
`docker-compose.release.yml`, add `.env` and `data/`, and run it.

Nothing is forced on you. `docker compose up` from a checkout is unchanged and
still hot-reloads through Vite. If you move to the image, note that the app is
on **8080**, not 5173, and that LAN mode's token now guards `/api/*` rather
than every path — the frontend's own files load without it, since a browser
cannot attach a header to the request that loads a page.

### 0.1.0 — first public release

Nothing to migrate. If you were running the project before it was renamed from
CV Reporter, see the rename notes in the release: environment variables changed
from `CV_REPORTER_MODEL_*` to `SUMISURA_MODEL_*`, the LAN header became
`X-Sumisura-Token`, and the plugin is now installed as
`sumisura@sumisura-local` and invoked as `/sumisura:tailor-cv`.
