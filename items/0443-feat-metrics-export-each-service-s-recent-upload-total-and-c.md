# #443 feat(metrics): export each service's recent upload total and count

- Kind: pull, state: closed, by cody, created 2026-12-21T00:44:09-08:00
- Labels: merge-queue; milestone: none
- refs/pull/443/head -> main, merged: True

Adds two per-service gauges from the persisted upload history (`Recent`, kept in `.backup-state.json`, so they survive restarts):

- `archiver_service_recent_uploaded_bytes`: total bytes uploaded by the last (up to) seven successful backups.
- `archiver_service_recent_uploads`: how many backups that total covers (0-7).

The k8s weekly budget rule sums a time window of `archiver_service_last_uploaded_bytes`, which counts eight nightly runs when the newest finishes earlier in the day than the one a week before (bryantserver/k8s#4880). With these it can require exactly seven runs.

Tests: render for empty, partial, full, rollover and identical uploads, and the record -> state file -> status -> render path across the eighth upload. Docs note that a success whose stats could not be parsed counts as 0 bytes (pre-existing behaviour of `record`).

Closes #442


## forgejo-actions, 2026-12-21T00:44:49-08:00

<!-- ai-review -->
**AI review** of `c5f0b0d11d`: Clean, focused PR adding two per-service Prometheus gauges (recent upload sum and count) from the existing `Recent` slice, with unit and integration tests covering empty/partial/full/rollover cases and the full record→state→render path. Docs and CHANGELOG updated. No issues found.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
