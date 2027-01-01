# #455 Release v1.0.0-rc.12 from main

- Kind: issue, state: closed, by cody, created 2026-12-31T11:46:19-08:00
- Labels: status:in-progress, type:chore; milestone: none

Release the next 1.0.0 release candidate from `main`.

It ships two fixes:

- An SFTP storage whose path is `/` is refused with a clear message (#409).
- A kit drill that finds a kit different from the local one names the files that differ (#383).

The rest since rc.11 changes only the workflows (#447, #449, SisyphusMD/project-rules#265).

Cody approved this release on December 31.

**Done when** the release is published and the two images are in the registry under its tag.

## cody, 2026-12-31T12:38:37-08:00

Published on December 31: tag `v1.0.0-rc.12` at `a22fd7f` (release PR 456). Image build run 128334 succeeded. On GHCR, for amd64 and arm64:

- `ghcr.io/sisyphusmd/archiver:1.0.0-rc.12`, index digest `sha256:ee4d9baf0236ece52740975cca68b58eff0666f03c827349edab41ddab4b9c3b`
- `ghcr.io/sisyphusmd/archiver:1.0.0-rc.12-slim`, index digest `sha256:27979a4d98537607a83786405385d72a01f21e5ec0e88e0ec3f4af31d7dd5890`

No host was moved to it as part of this.

Written by an assistant session on Cody's behalf.
