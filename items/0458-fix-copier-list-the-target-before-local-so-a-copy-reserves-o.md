# #458 fix(copier): list the target before local, so a copy reserves only what it has to send (reserving all of local stopped prunes for days, and the mirror refused the backlog)

- Kind: pull, state: closed, by cody, created 2027-01-01T05:09:42-08:00
- Labels: merge-queue; milestone: none
- refs/pull/458/head -> main, merged: True

A copy reserved every local revision until its target's listing showed which ones it lacked. A prune in that window deleted nothing and left everything for the next day. Where maintenance and the hourly copy started in the same minute, this went on for days. The prune that finally got through then deleted so much at once that the offsite mirror refused it as more than half of the revisions, and stayed stuck.

**The copy now lists its target first.** When it lists local, it already knows what the target lacks and reserves only that, plus anything newer. A revision the target lacks cannot be part of a mirror's deletions, so a copy no longer builds up a backlog for the mirror to refuse.

**Accepted:** if another host deletes a revision from the target between the two listings, and a prune deletes the same one locally while the copy reads it, that copy fails and is retried. The gap existed before between the target's listing and Duplicacy's own, and is now longer by local's listing. Nothing is lost.

The cap on mirror deletions is unchanged. It still stops a listing error or a real policy change.

A host that is already stuck still needs one `archiver mirror --allow-large`.

**Checked:** a new test reads the reservations while the target is being listed, before and after a copy. It fails on the old order. Another covers a revision pruned between the two listings. The full Go suite passes, and the copier's tests pass with the race detector.

Closes #437


## forgejo-actions, 2027-01-01T05:10:33-08:00

<!-- ai-review -->
**AI review** of `174bfaf842` (read at `174bfaf842`; nothing it reads has changed since): The PR correctly reorders the copier's listing so the target is listed before local, ensuring only the revisions the target actually lacks are reserved as in-use. The change is well-scoped to issue #437, the two new tests cover the key scenarios (nothing reserved during target listing, and a revision pruned between listings is handled gracefully), and the ADR and changelog are updated in the same PR. No issues found.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-input 451d649e93f261059831d613faa1111f757d53f365513a95605bbaa910f00786 -->
<!-- ai-review-state W10= -->
