# #451 fix(kit): name the files that differ when a kit drill fails (a past failure could not be explained, #383)

- Kind: pull, state: closed, by cody, created 2026-12-30T17:57:38-08:00
- Labels: merge-queue; milestone: none
- refs/pull/451/head -> main, merged: True

Closes #383.

A failed kit drill only said "kit differs from the local kit". Now it lists every file that changed, is missing or is only in the kit, and says when the kit was made:

`kit differs from the local kit: changed: extra/k8s.bundle. The kit was made 2026-11-16 04:10 PST`

The text goes everywhere the old one went: the log, the notification, `archiver status` and the saved result. It shows up to five names of each kind, and quotes a name that could break a log line or read as several names. After about 1 MiB of unexpected names it stops reading, so a planted archive cannot fill the memory. It holds file names only, never their contents.

- **Not in the metrics.** File names as labels would leave a new series behind for every failure.
- **Not the local file's date.** The issue asks for it, but the drill compares fresh copies that no longer have it. The kit's own date answers the same question: whether the kit was made before the latest local change.

What is compared is unchanged, and every difference still fails the drill. A kit without `SHA256SUMS`, or with a wrong one, keeps its own error when nothing else differs.

`archiver status` left out its sign-in reminder when a message contained "sign-in". A file name can now do that, so a failed drill always shows the reminder.


## forgejo-actions, 2026-12-30T18:09:24-08:00

<!-- ai-review -->
**AI review** of `5db4fcdab2`: Well-implemented change that enriches kit drill failure messages with differing file names, a memory-bounded guard against untrusted archives, and a fix for the sign-in reminder in status output. Tests are thorough and cover the key scenarios including the memory limit, quoting, and the status regression.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
