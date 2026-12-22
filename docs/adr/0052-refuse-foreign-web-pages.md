# ADR-0052: The API refuses foreign web pages, with or without a token

- Status: accepted
- Date: 2026-12-22
- Relates to: [ADR-0004](0004-standalone-web-app.md), [ADR-0040](0040-remote-access-through-a-private-network-only.md), [ADR-0043](0043-extension-looks-up-tracked-state-before-a-click.md)

## Context

Localhost with no authentication (ADR-0004) keeps other machines out, not the web pages open in the user's own browser. A page could send a `text/plain` POST that needs no preflight, read the extension routes through `Access-Control-Allow-Origin: *`, or use DNS rebinding to become "same origin" and read everything.

## Decision

One check in front of every request, including static files and ahead of the LAN token gate:

- **`Host`** must be `localhost`, an IP address, a `*.ts.net` name, or listed in `ALLOWED_HOSTS`. A rebinding attack needs a name its author controls.
- **`Origin`**, on any method other than GET, HEAD and OPTIONS, must be absent, the app's own (same host and port as `Host`, or `Sec-Fetch-Site: same-origin`) or a `moz-extension://` / `chrome-extension://` origin.
- **CORS** is granted to extension origins only, never `*`.

## Consequences

- Clients that send no `Origin` (the `tailor-cv` skill, an iOS Shortcut, curl) are unaffected.
- An install reached under another name (reverse proxy, `.local`, bare hostname) must set `ALLOWED_HOSTS`.
- Any installed browser extension is accepted, not only this one: its id differs per browser and install.
- This is not authentication: whoever can reach the port without a browser still can (ADR-0004).
