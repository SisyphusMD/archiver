# #450 chore(ci): drop the workflow permissions field (Forgejo ignores it and warns on every run, #449)

- Kind: pull, state: closed, by cody, created 2026-12-29T21:29:01-08:00
- Labels: merge-queue; milestone: none
- refs/pull/450/head -> main, merged: True

Closes #449.

Forgejo does not support `permissions` in workflows: it ignores the field and shows a warning on every run. This removes it from `docker-publish.yml`, `fuzz-weekly.yml`, `scan-weekly.yml`. No job changes what it does or may do.

Workflows under `.github/` are left alone, because GitHub does use the field there.

No tests: only an ignored field is removed.


## forgejo-actions, 2026-12-29T21:29:14-08:00

<!-- ai-review -->
**AI review** of `6800018f52`: The PR removes the `permissions` field from three Forgejo workflow files as requested by issue #449. The change is minimal, correct, and scoped to the issue; the 'No tests' justification is valid since the field was already ignored by Forgejo and no behavior changes.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
