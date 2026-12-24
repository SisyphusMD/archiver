# #446 PR #343 Actions runs wedged since Dec 10 behind a run whose blocked jobs never resolve

- Kind: issue, state: closed, by cody, created 2026-12-21T09:32:16-08:00
- Labels: none; milestone: none

Every Actions run for archiver PR #343 (`docker-publish.yml`) since Dec 10 has queued behind one run that never finishes.

- Run 80087 (Dec 10 18:03 PT): two test jobs failed (`Host-driven integration`, `Black-box suite`). The four jobs that need them (`Build multi-arch and push` full/slim, `Reconcile releases`, `Workflow summary`) stayed `blocked` (status 7, no task) instead of being skipped. Their `if:` (`startsWith(github.ref, 'refs/tags/v')` and the summary's) could never run on a PR. The run status is still `blocked`.
- The workflow's concurrency group is keyed on the ref with `cancel-in-progress: false`, so 15 later runs of #343 (80365 … 106898, Dec 10–21) wait behind it: 120 jobs on `light` and `ubuntu-latest` that no runner will ever take.
- Side effect: the k8s runner refresher (bryantserver/k8s #4551) treats any waiting job with matching labels as load, so it skips every pod with "queue not quiet" and can never refresh a runner while these sit.

Fix: cancel run 80087 and the 14 superseded waiting runs, keeping the newest (106898) so #343 gets a result (`POST /repos/SisyphusMD/archiver/actions/runs/{id}/cancel`, which v17 serves). My attempt was refused by the session's safety check and needs Cody's yes. Longer term, this looks like a Forgejo resolver bug (a blocked job whose needs failed and whose `if` is false should become skipped). A repeat would wedge the group again; worth an upstream report once reproduced.

## cody, 2026-12-21T11:41:19-08:00

Done Dec 21 at 11:25 PT with Cody's approval. Run 80087 and the 14 superseded waiting runs (80365 through 106254) are cancelled, and each one reads `cancelled`. The newest run, 106898, was kept and is now running, so PR #343 will get a current result. The k8s runner refresher made its first replacement on its next run (11:30 PT).

Closing, since the queue is clear. If a run wedges the same way again, it should be reproduced and reported upstream as a Forgejo bug: a job whose needs failed and whose `if` is false should be skipped, not left blocked. Nothing has been filed upstream.
