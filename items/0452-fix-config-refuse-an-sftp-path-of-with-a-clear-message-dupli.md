# #452 fix(config): refuse an SFTP path of / with a clear message (Duplicacy crashes on it, #409)

- Kind: pull, state: closed, by cody, created 2026-12-30T21:23:18-08:00
- Labels: merge-queue; milestone: none
- refs/pull/452/head -> main, merged: True

Closes #409.

With `STORAGE_TARGET_N_SFTP_PATH=/`, Duplicacy 3.3.0 crashes while it strips the trailing slashes, and archiver only said that the storage could not be initialized. A path of slashes only is now refused when the settings are checked, with a message that says to use a folder.

The issue leaves the choice open. I chose to refuse it because the storage URL, the recovery kit's upload, its drill and its printed instructions each build this path themselves, and a folder in the share works today. Nobody loses a working setup, since Duplicacy never accepted `/`.


## forgejo-actions, 2026-12-30T21:29:28-08:00

<!-- ai-review -->
**AI review** of `f9e3d9ea11`: Small, focused fix that rejects SFTP paths consisting entirely of slashes before Duplicacy can crash on them. The validation logic, tests (rejection and acceptance cases), docs, and changelog are all correct and in scope for #409.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
