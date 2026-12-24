# ADR-0053: The release container runs the server as the owner of `data/`

- Status: accepted
- Date: 2026-12-24
- Relates to: [ADR-0039](0039-backend-serves-the-production-frontend.md)

## Context

The release image had no `USER` and the compose file no `user:`, while
`data/` and `output/` are bind mounts. On a rootful Linux Docker every record
and PDF the app wrote was root's: the person who installed it, and the
`tailor-cv` skill running as them, could need `sudo` to edit Master Data or
delete an output directory. The process that handles downloaded job pages also
had more privilege than it needs.

A fixed `USER` in the image cannot work: the right uid is the host user's,
which the image does not know.

## Decision

The image's entrypoint (`docker-entrypoint.sh`), when started as root, drops
with `setpriv` to the uid and gid of `/workspace/data` before starting the
server.

- An explicit `user:` is left alone.
- A missing or empty root-owned `output/` (Docker creates a missing bind-mount
  source as root) is handed to the data owner.
- It keeps running as root, and logs one line with the `chown` command, when
  `data/` is root-owned, when anything under `data/` or `output/` is (an
  install from before this change), or when the data owner cannot write to
  either. It never changes the ownership of existing files.

## Consequences

- Existing installs start as before and can opt in with one `chown`.
- Rootless Docker maps the host user to container root, so the server stays
  "root" there, which is already correct on the host.
