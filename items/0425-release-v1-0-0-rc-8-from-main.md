# #425 Release v1.0.0-rc.8 from main

- Kind: issue, state: closed, by cody, created 2026-12-09T23:39:10-08:00
- Labels: status:in-progress, type:chore; milestone: none

Cut v1.0.0-rc.8 from main with the mirror-prune retry and alert changes from #423 / #424. Use Prepare Release from main with bump `rc` and target `main`, merge the qualified PR through the merge queue, then dispatch Publish Release and verify the tag and Docker images.

## cody, 2026-12-09T23:39:10-08:00

Cody is taking this release through qualification, the merge queue and publication.

## cody, 2026-12-09T23:41:12-08:00

Decision: Use main with bump=rc and target main to prepare v1.0.0-rc.8. Why: This is the normal v1 release path.

Decided by: Cody, 2026-12-09.

## cody, 2026-12-10T00:45:30-08:00

v1.0.0-rc.8 is published. Prepare Release run 1533 qualified commit `8ae3e782e9760aaede9a7d8b2ab75983d79fc605`. Release PR #426 merged through the queue. Publish Release run 1538 tagged the verified merge `f79fb7182e0d652b60b921cfafddac705ad5d236`. Docker run 1545 passed on all publish targets.

Verified the GHCR full image for linux/amd64 and linux/arm64 at `ghcr.io/sisyphusmd/archiver:1.0.0-rc.8@sha256:e6a43b4a484102d10754ef3859997b2750fa7debcc3a3c64c3ac1d3af8860dc8`. The slim image also serves both architectures.
