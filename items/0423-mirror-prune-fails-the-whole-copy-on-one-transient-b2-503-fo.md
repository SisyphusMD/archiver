# #423 Mirror prune fails the whole copy on one transient B2 503 (fossilize ServiceUnavailable)

- Kind: issue, state: closed, by cody, created 2026-12-09T13:47:10-08:00
- Labels: none; milestone: none

**Seen:** Humble Pixels `core` (Mac mini VM), 2026-12-09. The `b2` mirror copy fails with `mirror prune of core-caddy: duplicacy exited 100` and the "Storage Down" alert fired at 13:27 PT after 40 minutes of failures.

**Cause (from the archiver log):** during the mirror prune, Backblaze B2's S3 API answers one chunk's fossilize with `503 ServiceUnavailable: Service unavailable, please try again later` (request ids 70817560e9e7d2ab, 52316a70dbeacff3, 56f9632615acf507). duplicacy exits 100 on that single 503 and the archiver fails the whole copy, then backs off (5 min, then 30 min). 40 such 503s in 24 hours; between them the same copy succeeds (5 of 13 runs in 6 hours completed). The NAS copy is unaffected.

**Ask:** a transient 503 (and 500/429) from the storage during prune should be retried for that operation (with backoff), not fail the copy run; and the Storage Down alert should not fire while copies keep succeeding between transient errors. Options to weigh: duplicacy's own retry setting for the S3 backend, a bounded re-run of the prune step only, or fewer prune threads for B2.


## cody, 2026-12-10T00:59:30-08:00

Released and live: fix merged in #424, shipped as v1.0.0-rc.8 (release #425/#426), and the NAS has run rc.8 since 12/10 00:59 PT (bryantserver/nas#239). Transient B2 errors during the mirror prune now retry with backoff instead of failing the copy run; Storage Down no longer fires while copies succeed, and a prune that keeps failing raises its own Storage Prune Failing alert. Renovate now follows archiver release candidates.
