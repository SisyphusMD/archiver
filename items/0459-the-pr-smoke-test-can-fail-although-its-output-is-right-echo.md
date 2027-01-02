# #459 The PR smoke test can fail although its output is right (echo into grep -q)

- Kind: issue, state: closed, by cody, created 2027-01-01T05:38:31-08:00
- Labels: status:in-progress, type:bug; milestone: none

The pull-request smoke test can fail although the container did what it should. It happened on January 1 in PR 458: the log shows the expected refusal message, followed by "Expected the bundle refusal message".

**Cause:** `echo "$OUT2" | grep -q …`. `grep -q` stops at its first match, `echo` can still be writing, and with `pipefail` the whole line then counts as failed. `tests/lint/piped-grep-q.sh` forbids exactly this, but only looks in `tests/`.

**Plan**
- [ ] The two smoke checks read to the end of the output.
- [ ] The lint also covers `.forgejo/`.
- [ ] `printf … | head -1` in the same workflow has the same weakness; take the first line without a pipe.

Written by an assistant session on Cody's behalf.
