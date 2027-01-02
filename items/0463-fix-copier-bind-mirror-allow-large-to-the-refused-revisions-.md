# #463 fix(copier): bind mirror --allow-large to the refused revisions and to one pass (after a failed pass it stayed armed, unseen, for whatever came later, #462)

- Kind: pull, state: closed, by cody, created 2027-01-01T18:49:28-08:00
- Labels: merge-queue; milestone: none
- refs/pull/463/head -> main, merged: True

Closes #462

`archiver mirror --allow-large` switched the cap off ("never delete more than half of an ID's revisions at once") until a mirror pass finished. If a pass failed, it stayed off with no limit and nobody could see it, and a later pass could delete whatever it then found.

**Now**
- It allows only the revisions whose deletion is refused at that moment, and prints them. Anything else a later listing would delete stays under the cap. If nothing is refused, it arms nothing.
- It ends with the next mirror pass, whether or not that pass finishes, after 24 hours, and with a restart. It is checked again when each deletion starts, so a pause or a wait for the copy lock cannot outlast it.
- `archiver status` and `status --json` show it. `archiver mirror --cancel-allow-large` takes it back.
- `copies.log` records when it is armed, ends, expires or is cancelled.

**Choices**
- 24 hours rather than one: a worker may first have a long copy to finish, and the list already limits what it can do.
- A failed pass uses it up (also the wish of the session working on the backups). It has to be armed again.
- Ctrl-C while the command lists the storages does not cancel it. The log and the status show it, and there is a command for that.
- A deletion already running is ended only by `archiver stop`, as before.

**Tests:** unit tests for the list, a failed gate, listing and prune, expiry and cancellation during a pause, arming during a pass, restart, and a clock set back. I removed four of the safeguards one at a time, and a test failed each time. The copy-workers integration test now refuses, allows and deletes on real storages.

Merging changes nothing on a host until the next release.


## forgejo-actions, 2027-01-01T18:53:11-08:00

<!-- ai-review -->
**AI review** of `e51a5d3b84`: The PR correctly binds `--allow-large` to the specific refused revisions, adds a 24-hour expiry, per-pass retirement, status display, a cancel command, and `copies.log` entries. The implementation is thorough, the state is persisted so a restart clears the allowance, and the deletion-time re-check prevents a pause or lock wait from outliving the override. Test coverage is extensive (unit, command-level, and integration) and the docs and changelog are updated in the same PR.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-input 691636850ce34bb419c4650f2d6ecda69e6fc9fc834ae070332cab809a188bc4 -->
<!-- ai-review-state W10= -->
