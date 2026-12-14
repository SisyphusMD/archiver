# #415 ci: queue PR check runs instead of cancelling them

- Kind: pull, state: closed, by cody, created 2026-12-07T13:48:31-08:00
- Labels: none; milestone: none
- refs/pull/415/head -> main, merged: True

Refs SisyphusMD/project-rules#183

Re-copy of the shared CI caller after SisyphusMD/project-rules#202: `cancel-in-progress: false` keeps PR check runs queued instead of cancelled, because Forgejo kept re-posting a cancelled run's "Has been cancelled" failure over the newer green run. Copies match requires it.

No tests: copies the shared CI caller; the shared gate's Copies match check proves the copy.


Re-run after SisyphusMD/project-rules#202 merged.

## forgejo-actions, 2026-12-07T13:56:40-08:00

<!-- ai-review -->
**AI review** of `ac9e92139e`: Single-line change to `cancel-in-progress` in the CI workflow, re-copied from the shared gate after project-rules#202. The change directly addresses issue #183 (cancelled runs posting stale failure statuses over green runs), the diff is minimal, and the 'No tests' justification is valid since the Copies match check verifies the copy.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
