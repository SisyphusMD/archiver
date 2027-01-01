# #456 Release v1.0.0-rc.12

- Kind: pull, state: closed, by cody, created 2026-12-31T11:48:43-08:00
- Labels: merge-queue; milestone: none
- release/v1.0.0-rc.12 -> main, merged: True

Closes #455. The prepared release passed qualification.

No tests: The workflow replays the exact changelog and image-reference edits that passed qualification.

## forgejo-actions, 2026-12-31T11:49:02-08:00

<!-- ai-review -->
**AI review** of `dc07bf8c40`: Clean release PR that adds the v1.0.0-rc.12 version header to the changelog, moving the previously-unreleased entries under it. The diff is minimal and correct for a Prepare Release workflow output; the 'No tests' justification is appropriate since the underlying fixes were tested in their own PRs and this change is a version bump only.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-input 002546648a47e7c076913cdadb867bfcb77040e8384a6b04b4bfbf88d6168d38 -->
<!-- ai-review-state W10= -->
