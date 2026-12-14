# #419 ci: run the PR checks on gitea-mq merge branches (merge queue step 1)

- Kind: pull, state: closed, by cody, created 2026-12-09T07:00:25-08:00
- Labels: none; milestone: none
- refs/pull/419/head -> main, merged: True

Closes #418

Merge queue batch 2 (cody/agents#826), step 1: the required PR checks also run on pushes to `gitea-mq/**`, where the queue reads them as `(push)`. Publishing stays on its existing triggers. Each queue push gets its own concurrency group; PRs and tags keep one group per ref. Renovate's automerge becomes the `merge-queue` label. CONTRIBUTING and CHANGELOG are updated to match.

Jobs the queue's checks need (such as the CHANGELOG check) run on every event, and publish jobs stay gated on version tags, so a queue push never publishes. The proof run shows every queue context green.

Proof: this head is pushed to `gitea-mq/proof-418`, where mqcheck reads every queue context.

No tests: CI workflow and config only. The proof push is the test.


## forgejo-actions, 2026-12-09T07:01:35-08:00

<!-- ai-review -->
**AI review** of `a7f438dbe5`: Clean CI workflow change that adds `gitea-mq/**` push triggers, adjusts concurrency groups for queue runs, extends the `pr-validate` job condition, rewrites Dockerfile-change detection to handle queue pushes, switches Renovate from automerge to the `merge-queue` label, and updates docs/tests accordingly. No correctness, security, or rule violations found.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
