# #383 Kit drill failure should name the differing entry

- Kind: issue, state: closed, by cody, created 2026-11-21T22:14:11-08:00
- Labels: status:in-progress, type:bug; milestone: none

ArchiverKitDrillFailed fired for backblaze and cowanserver from 2026-11-17 03:29Z until a manual `archiver kit-drill` passed on 2026-11-21 22:03 PT. The only evidence was "kit differs from the local kit": `compareDrill` in internal/kit/drill.go does not say which file differed, and container logs had rotated past the run, so the cause could not be found. Hypothesis: a drill between the 03:00 PT shelf upload (bootstrap/shelf/kit/k8s.bundle) and the ~04:10 PT kit placement compares a stale kit against a changed shelf; also unexplained is what triggered a 03:29Z run when KIT_DRILL_SCHEDULE is 0 6 15 * *.

Fix: report the differing entry names (and placement time vs shelf mtime) in the drill result and metrics/log line.

## cody, 2026-12-30T18:23:21-08:00

December 30, 6:30 PM PT. Fixed in PR 451, merged today. A failed kit drill now lists the files that changed, are missing or are only in the kit, and says when the kit was made. The log, the notification, `archiver status` and the saved result all carry it.

It reaches running installs with the next archiver release. The current one, 1.0.0-rc.11, does not have it.

- **Left out:** file names in the metrics, since each failure would leave a new series behind, and the date of the changed local file, which the drill does not have. The kit's own date is there instead.
- **Not explained:** what started the drill at 03:29Z in November, off its schedule. The first-drill rule in `docs/recovery.md` (a drill at container start or after a backup, once every offsite storage holds the kit) could do that. Nothing left from that day can confirm it.

Written by an assistant session on Cody's behalf.
