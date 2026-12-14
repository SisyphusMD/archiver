# #406 feat(maintenance): calendar-anchored retention (PRUNE_CALENDAR) and maintenance --dry-run

- Kind: pull, state: closed, by cody, created 2026-12-05T11:19:53-08:00
- Labels: risk:backup, risk:data-loss; milestone: none
- refs/pull/406/head -> main, merged: True

Closes #405

Cody wants retention pinned to the calendar: Mondays for about a month, the 1st for half a year, Jan 1 and Jul 1 for two years, Jan 1 forever. `PRUNE_KEEP` is Duplicacy's age-based `-keep n:m`, so the revision a tier keeps depends on when backups ran, and the yearly one drifts away from Jan 1.

What changes:

- **`PRUNE_CALENDAR`**, e.g. `daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever`. The daily tier keeps every revision of its days. The other tiers keep the earliest revision of each week (from Monday), month, half-year or year whose period their span still overlaps, counted in `TZ` dates. A missed anchor night falls to the next revision in the period; of two runs on the anchor day, the first stays. Each ID's newest revision always stays. It is opt-in: the `PRUNE_KEEP` default is untouched, so nas and vps change nothing. Setting both refuses to start, and so do a bad spec and an unknown `TZ` while a calendar is set (Go would otherwise count dates in UTC without saying so).
- **The plan replaces only Duplicacy's dry run** in `internal/localprune`. Under the same in-use gate it runs `list -a` with `TZ=UTC` and converts the start times itself. `Split`, `prune -id -r` and the fossil reclaim stay as they were. The planner fails closed: an ID with an unreadable, repeated or out-of-order listing line keeps everything, and a failed listing deletes nothing. Mirroring needs no change, because copy workers already delete on secondaries exactly what the primary dropped.
- **`archiver maintenance --dry-run`** prints what the policy in force (calendar or `PRUNE_KEEP`) would delete. It works in a repository of its own and registers only storages that already exist. It adopts no fossil collections, and it checks, deletes, records and notifies nothing. In a preview, `PRUNE_KEEP` must be plain `-keep n:m` pairs, because it lands after `-dry-run` on duplicacy's command line.
- ADR 55 records that Archiver now chooses these deletions itself (the bench orchestrator decided the spelling and the ADR on #405).

What the tests reject:

- **Path independence:** nightly prunes over four years of random missed and doubled nights must keep the same set as one prune at the end, and re-planning must delete nothing. A planner that checks each revision's own age against the span fails this test (tried).
- **Edge cases:** a missed or doubled anchor night, a daily tier dropping a manual run, dates judged in UTC instead of `TZ`, 24-hour day arithmetic across DST, midnight-skipping DST (Asuncion 2023-10-01; the old planner fails it), month spans from the 31st, and a newest revision dropped.
- **Listing and dry run:** a listing duplicacy prints in its own zone (the maintenance test's fake lists nothing without `TZ=UTC`), a failed listing that still prunes, a preview that runs `prune`, and a `PRUNE_KEEP` like `-dry-run=false` reaching a preview.
- **Config:** a bad spec, both policies set, or an unknown zone that does not refuse.
- `tests/integration/prune-calendar.sh` (new CI step) runs the real duplicacy on six revisions with rewritten listing dates. The dry run must name revisions 2,4 and delete nothing. Maintenance must then delete exactly those, and a second dry run must find nothing. A missing secondary must not be created by a preview.

Evidence: `go test -race ./cmd/... ./internal/...`, vet and gofmt are clean. `prune-calendar.sh` and `prune-in-use.sh` pass on an image built from this branch. The new tests failed against a stub planner, and the DST and listing tests failed against the planner before the review fixes.

Cross-model review (Codex) found five issues, all fixed here: `-dry-run=false` in a preview, unanchored listing lines, midnight-skipping DST, unknown `TZ`, and the preview touching the live repository and adopting fossils. The residual tag risk: a multi-line snapshot tag could still forge a listing line at the very end. Archiver never tags backups, so that needs a foreign writer on the storage.

Large diff: one feature whose parts cannot ship apart. The planner and its rails are the feature. The preview is how the switch is proven on real storage before anything deletes (#405). Rule 10 puts the ADR, generated config reference and docs in the same PR.


## cody, 2026-12-05T11:20:14-08:00

Labelled risk:data-loss and risk:backup after opening (the repo had no risk: labels until #407). Please re-route the AI review to the strong route: this changes which backup revisions maintenance deletes.

## forgejo-actions, 2026-12-05T11:50:51-08:00

<!-- ai-review -->
**AI review** of `d1304164f6`: Calendar-anchored retention (PRUNE_CALENDAR) and maintenance --dry-run are well-implemented with comprehensive tests covering path independence, DST, missed/double runs, fail-closed rails, and an integration test against real duplicacy. The earlier F1 finding is withdrawn per the documented design decision.

### Withdrawn

- **F1** (suggestion, `internal/localprune/calendar.go:163`) Daily tier keeps N+1 calendar days, not N: Cody confirmed this is deliberate: a span counts back from today (which is inside the span), so daily:7d covers today plus 7 days before it. The docs state 'a span is a minimum' and 'for at least as long as its tier says', and the #405 decision records 'where two readings differ, the one that keeps more wins.' Code and docs agree; no change needed.
  - Reviewer: Withdrawn. The N+1 behaviour is the documented, decided design: a span is a minimum and rounding keeps more. The docs and the issue decision both state this explicitly.

(The model's first answer was rejected (no JSON object in the model's answer); this is its second, with any finding the first had that it left out.)


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjEiLCAiZmlsZSI6ICJpbnRlcm5hbC9sb2NhbHBydW5lL2NhbGVuZGFyLmdvIiwgImxpbmUiOiAxNjMsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiRGFpbHkgdGllciBrZWVwcyBOKzEgY2FsZW5kYXIgZGF5cywgbm90IE4iLCAiZGV0YWlsIjogIkNvZHkgY29uZmlybWVkIHRoaXMgaXMgZGVsaWJlcmF0ZTogYSBzcGFuIGNvdW50cyBiYWNrIGZyb20gdG9kYXkgKHdoaWNoIGlzIGluc2lkZSB0aGUgc3BhbiksIHNvIGRhaWx5OjdkIGNvdmVycyB0b2RheSBwbHVzIDcgZGF5cyBiZWZvcmUgaXQuIFRoZSBkb2NzIHN0YXRlICdhIHNwYW4gaXMgYSBtaW5pbXVtJyBhbmQgJ2ZvciBhdCBsZWFzdCBhcyBsb25nIGFzIGl0cyB0aWVyIHNheXMnLCBhbmQgdGhlICM0MDUgZGVjaXNpb24gcmVjb3JkcyAnd2hlcmUgdHdvIHJlYWRpbmdzIGRpZmZlciwgdGhlIG9uZSB0aGF0IGtlZXBzIG1vcmUgd2lucy4nIENvZGUgYW5kIGRvY3MgYWdyZWU7IG5vIGNoYW5nZSBuZWVkZWQuIiwgInJlc3BvbnNlIjogIldpdGhkcmF3bi4gVGhlIE4rMSBiZWhhdmlvdXIgaXMgdGhlIGRvY3VtZW50ZWQsIGRlY2lkZWQgZGVzaWduOiBhIHNwYW4gaXMgYSBtaW5pbXVtIGFuZCByb3VuZGluZyBrZWVwcyBtb3JlLiBUaGUgZG9jcyBhbmQgdGhlIGlzc3VlIGRlY2lzaW9uIGJvdGggc3RhdGUgdGhpcyBleHBsaWNpdGx5LiJ9XQ== -->

## cody, 2026-12-05T12:06:13-08:00

F1: the extra period is deliberate, and the docs already say so. A span counts back from today, which is itself inside the span, so `daily:7d` covers today plus the 7 days before it. Rounding toward keeping more is the rule recorded on #405 ("where two readings differ, the one that keeps more wins"): retention mistakes should fail toward keeping data. docs/maintenance.md says "A tier keeps a period's anchor while any part of the period is inside its span, so a span is a minimum", and the PRUNE_CALENDAR reference says "for at least as long as its tier says". Code and docs agree, so no change.
