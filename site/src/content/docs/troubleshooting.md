---
title: Troubleshooting
description: The failures people actually hit, and what they mean.
---

The app's **Installation** page (`/setup`, also linked from a notice on the Today page when something required is missing) checks all of the items below at once and says what to do about each.

## `typst: command not found`

Rendering shells out to the Typst CLI. Install it and make sure it is on your
`PATH`. The repo pins a version in `typst-version.txt`; the skill warns before
rendering if your local version differs, because a different version can change
pagination — and the CV has a hard one-page limit.

## The PDF is two pages

Selection chose too much, or your bullets are long. Re-run and ask for fewer
Entries, or tighten the source bullets. The page-count check runs before Visual
Review precisely so you see this before you send it anywhere.

## "ATS-parsability: unavailable"

That check needs `pdftotext` (poppler-utils). Without it the check reports
itself unavailable rather than failing — install poppler if you want it.

## A render fails with "did not finish within"

The backend stops `typst` after 60 seconds and `pdftotext` after 30; both
normally finish in seconds. A stopped `typst` fails the render. A stopped
`pdftotext` does not: the PDF is produced and the ATS-parsability check reports
itself unavailable. Render again; if it keeps happening, run the tool by hand on
the files in that `output/` directory to see where it hangs.

## Every Claude call fails

Check `ANTHROPIC_API_KEY` in `.env`, then restart the backend — the key is read
at startup. A 401 from the API means the key; a 429 means rate limits; an error
naming a model usually means an override in `.env` pointing at a model id that
does not exist.

## The claude-code backend does not work

With `SUMISURA_CLAUDE_BACKEND=claude-code`, the `claude` binary must be on the
backend's `PATH`; the published image does not include it. Install Claude Code
where the backend runs, or switch back to `api`. If calls fail to authenticate,
put a token from `claude setup-token` in `CLAUDE_CODE_OAUTH_TOKEN` (not needed
if `claude` is already signed in there) and restart. RAL estimation, contact
research, capture hints and Application Method inference still need
`ANTHROPIC_API_KEY`.

## "Claude's answer was cut off" or "Claude refused to answer"

The message names the step. Every Claude call has a length limit, and an answer
that reaches it is thrown away rather than shown with content missing. Shorten
what the message names (the Job Description, or the CV text you are importing,
which you can import in parts) and run it again. A refusal means Claude declined
the input, so look for what it might have objected to. Both calls are still
billed and appear in the usage totals. An optional lookup (salary range,
application method) that ends this way is left unresolved and does not stop the
rest.

## Port already in use

Something else is on `8080` or `5173`. Stop it, or change the ports in
`docker-compose.yml`.

## The extension button does nothing

Sumisura has to be running, since the extension posts to
`http://localhost:8080`. If it is running, the posting may be behind a login
wall or in a layout the extractor does not recognise — paste the description
into the app instead.

## A save "lost" my job description

Saving does best-effort research (salary range, application method) before
writing. Stopping the backend mid-save aborts that, though the shutdown drains
in-flight requests for 15 seconds first. If you stopped it during a save, paste
it again.

## A job page or board fails with a timeout or "too large"

Requests to other sites (job pages, ATS boards, freshness checks, logos) give up
after 30 seconds, and a freshness check that times out reads as unknown. A job
page over 10 MB, or a board response over 32 MB, is refused; for a job page,
paste the description into the app instead.

## A job URL is refused as having "no readable job posting"

The page holds very little text or is drawn by JavaScript, so there is nothing
reliable to save. Open the posting in your browser and paste the description
instead.

## A job URL is refused as a "private or local network address"

Sumisura only fetches job pages and logos from public addresses. A link that is,
resolves to or redirects to this machine, your LAN or your tailnet (loopback,
private, link-local and `100.64.0.0/10` ranges) is not requested, so that a
hostile link can't reach your own services. Paste the job description text
instead. A logo behind such an address is skipped and the listing is still saved.

For the same reason these requests ignore `HTTP_PROXY` and `HTTPS_PROXY`: the
server needs direct access to the internet to fetch job pages, boards and logos.
The Claude API calls are not affected. A DNS filter or VPN that answers public
names with private or `100.64.0.0/10` addresses triggers the same error.

## Generation takes minutes

That is normal: Selection, Rewrite, cover letter and research are several model
calls. There is deliberately no total-response timeout, because a cap tight
enough to be useful would break the pipeline. Claude-calling routes do carry a
10-minute deadline.

## A warning on the Master Data page names a file

An Entry file under `data/experience/` or `data/projects/` could not be read, usually broken frontmatter (an unclosed quote, a missing `---`). The app leaves it out of the list, Generation and checks, shows the file and the reason, and never changes it. Open the named file, fix the frontmatter, and reload.

## Files in `data/` or `output/` are owned by root

The published image runs as the owner of `data/`, unless some files there are
already root-owned (written by an older version, or by a `sudo` copy), `data/`
itself is, or its owner cannot write to `data/` or `output/`. The log
(`docker compose -f docker-compose.release.yml logs`) says which. Give the
files to your own user and restart:

```sh
sudo chown -R "$(id -u):$(id -g)" data output
docker compose -f docker-compose.release.yml restart
```

The development setup (`docker compose up` from a checkout) is not affected by
this and still writes as root.

## Something else

Search the [issues](https://github.com/gio-del/sumisura/issues), then open one
with your version, how you run it, and the steps. Redact your CV content —
please do not paste your career history into a public issue.
