# #424 fix(copier): retry transient prune errors; separate prune-failure alert

- Kind: pull, state: closed, by cody, created 2026-12-09T22:55:45-08:00
- Labels: merge-queue; milestone: none
- fix/423-b2-prune-retry -> main, merged: True

Closes #423

A transient storage error (B2 503/500/429) during the mirror prune failed the whole copy run and fired Storage Down while copies kept succeeding.

- Mirror and fossil-collection prunes retry transient errors with 15/30/60 s backoff; classification reads the status and provider-code positions of duplicacy output, anchored; non-transient errors fail at once; Stop interrupts backoff.
- Verified copies clear the outage clock, so Storage Down no longer fires while copies succeed. Persistent prune failure has its own alert (Storage Prune Failing / Recovered) until a prune succeeds.
- LastSuccess still advances only when caught up; batch success is recorded separately.

Review: cx review (backup risk), all findings fixed. Tests: go test -race (all packages), go vet, gofmt; includes a disposable-storage regression with a transient failure after a partial prune.


## forgejo-actions, 2026-12-09T23:00:11-08:00

<!-- ai-review -->
**AI review** of `875e6d625f`: The PR correctly addresses issue #423 by adding bounded in-pass retry with backoff for transient prune errors (503/500/429), separating prune-failure alerts from Storage Down, and recording copy success independently so healthy copies suppress false outage alerts. The classification logic, retry mechanism, state management, and alert separation are sound, and the test suite is thorough—including a disposable-storage regression that verifies data integrity after a partial prune mutation followed by a successful retry.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
