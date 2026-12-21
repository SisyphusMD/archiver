# #442 Export the recent-uploads sum and count per service

- Kind: issue, state: closed, by cody, created 2026-12-21T00:36:56-08:00
- Labels: status:in-progress, type:feature; milestone: none

The k8s weekly upload rule (`archiver_service:uploaded_bytes:7d`) sums `archiver_service_last_uploaded_bytes` over a time window, which counts eight nightly runs whenever the newest finishes earlier in the day than the one seven days before (bryantserver/k8s#4880). k8s now uses a 165-hour window as a stopgap.

Archiver already keeps the last seven successful uploads per service in `Recent` (persisted as `recent_uploaded`). Export them as `archiver_service_recent_uploaded_bytes_sum` and `archiver_service_recent_uploads`, so the rule can sum exactly seven runs (requiring count 7 and a current success).

Part of the backup overhaul, bryantserver/k8s#4883.

## cody, 2026-12-21T01:05:25-08:00

Merged in #443 (5375cfc). Ships with the next release; the k8s rule switch is tracked in bryantserver/k8s#4976.
