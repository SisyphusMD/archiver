# #444 Release v1.0.0-rc.11 from main

- Kind: issue, state: closed, by cody, created 2026-12-21T07:14:19-08:00
- Labels: status:in-progress, type:chore; milestone: none

Release the next 1.0.0 release candidate from `main`.

It ships the two per-service upload gauges, `archiver_service_recent_uploaded_bytes` and `archiver_service_recent_uploads` (#442), so a weekly upload budget can sum exactly the last seven backups. The rest since rc.10 is Renovate digest bumps (Go base image, cosign).

Cody approved cutting rc.11 and moving the house NAS to it (bryantserver/k8s#4976 waits on it).

**Done when** the release is published, and the two images are in the registry under its tag.

## cody, 2026-12-21T08:42:08-08:00

Published: tag v1.0.0-rc.11 at 72e7b12 (release PR #445), image build run 106808 succeeded; `ghcr.io/sisyphusmd/archiver:1.0.0-rc.11` index digest sha256:2cf90ff63d1bd8b2c00976c46e1403541460edaef261f0f6c53a2f8b9625becf.
