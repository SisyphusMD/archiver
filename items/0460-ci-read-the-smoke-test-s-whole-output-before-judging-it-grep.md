# #460 ci: read the smoke test's whole output before judging it (grep -q cut echo off, and a right answer counted as a failure)

- Kind: pull, state: closed, by cody, created 2027-01-01T05:41:32-08:00
- Labels: merge-queue; milestone: none
- refs/pull/460/head -> main, merged: True

The pull-request smoke test failed on PR 458 although the container printed the expected message. `echo "$OUT2" | grep -q …` under `pipefail`: `grep -q` stops at its first match, `echo` is cut off while still writing, and the line counts as failed.

- Both smoke checks now read the whole output.
- The lint that forbids this pattern also covers `.forgejo/`. It finds both lines in the old workflow.
- The release scan took its first tag with `printf … | head -1`, which has the same weakness. It now takes the first line without a pipe.

Closes #459


## forgejo-actions, 2027-01-01T05:41:48-08:00

<!-- ai-review -->
**AI review** of `a7ffe53de4`: Focused CI fix: replaces `grep -q` with `grep … >/dev/null` in two smoke checks, extends the piped-grep-q lint to `.forgejo/`, and replaces a `printf | head -1` with a parameter expansion to avoid the same SIGPIPE-under-pipefail class of bug. All three changes map directly to issue #459; the diff is small and correct.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-input 069601d8da09859f8b7c8c6d22c965fac457b8bd6b913f531730166807fbf7a2 -->
<!-- ai-review-state W10= -->
