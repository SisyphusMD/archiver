# #448 fix(ci): pin skopeo to an immutable tag (a routine rebuild upstream could remove the pinned image)

- Kind: pull, state: closed, by cody, created 2026-12-21T17:12:44-08:00
- Labels: merge-queue; milestone: none
- refs/pull/448/head -> main, merged: True

Closes #447

The image workflows pinned a plain `quay.io/skopeo/stable` tag by digest. quay deletes the old digest when it rebuilds that tag, so a run could fail on a missing image. The pins now use `v1.25.1-immutable`, which upstream does not overwrite. Part of bryantserver/k8s#5025.

Most of these pins move from skopeo 1.24.1 to 1.25.1. The other house image repos are taking the same change.

No tests: only the image pin in the workflows changes, and the next run exercises it. The new image pulls through the NAS mirror and starts.


## forgejo-actions, 2026-12-21T17:25:47-08:00

<!-- ai-review -->
**AI review** of `a4f6fdc067`: Clean, focused CI configuration change that pins skopeo to an immutable tag across all workflow occurrences, addressing a real operational risk (quay deleting old digests on tag rebuild). All hunks serve the single concern, the diff is small, the CHANGELOG is updated, and the 'No tests:' justification is valid for a workflow image pin with no application code change.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
