# #461 perf(release): build on the newest release's layers (the cache tags stopped in November and every candidate stored 616 MB again)

- Kind: pull, state: closed, by cody, created 2027-01-01T08:45:24-08:00
- Labels: merge-queue; milestone: none
- refs/pull/461/head -> main, merged: True

Closes #457

The publish job read its build cache from `:0` and `:0-slim`, which stopped in November. So every release candidate stored all 616 MB again. It now reads the release-candidate tags and the major version's tags, because candidates move only the first and stable releases only the second.

**Checked:** the newest candidate carries the cache data for both architectures. bryantserver/sure-sync, whose cache tag is correct, adds only 0.12 MB per architecture with each release. This image itself was not built for the proof.

Each image stores its large layers at most once more with the first release after this. No release is needed for it now.

Part of the nightly off-site upload work (bryantserver/k8s#4905).


## forgejo-actions, 2027-01-01T08:46:26-08:00

<!-- ai-review -->
**AI review** of `19fb8457ce`: Focused fix replacing stale `:0`/`:0-slim` cache tags with release-candidate and major-version tags, plus a script step to derive the major version from the git ref. The logic is correct, the test validates both the script and the workflow structure, and the diff is minimal and on-topic.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-input fa48c7225f6c3acb082404f72fbe5e749b1262421b8bffdff2da737c4ccb0766 -->
<!-- ai-review-state W10= -->
