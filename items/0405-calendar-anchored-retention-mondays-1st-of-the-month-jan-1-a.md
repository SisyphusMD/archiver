# #405 Calendar-anchored retention (Mondays, 1st of the month, Jan 1 and Jul 1, Jan 1 yearly)

- Kind: issue, state: closed, by cody, created 2026-12-05T10:52:00-08:00
- Labels: type:feature; milestone: none

Cody, 2026-12-05, planning the Humble Pixels Mac mini backups (humblepixels/macmini-vms#40 on forgejo.humblepixels.com): retention should be anchored to calendar dates, not to the age of revisions.

## Wanted

Retention tiers pinned to the calendar, for example:

- every nightly revision for the last 7 days
- the revision from each Monday for about a month
- the revision from the 1st of every month for 6 months
- the revisions from Jan 1 and Jul 1 until 2 years
- the revision from Jan 1 forever

His words: "maybe it shouldn't be about account but instead about date? Like Jan 1 and July 1 for 6mo. Jan 1 for yearly. 1st of all months for monthly. Every Monday for weekly."

## Today

`PRUNE_KEEP` passes Duplicacy's age-based `-keep n:m` ("one revision every n days for revisions older than m days"). Which revision survives a tier depends on when backups ran, so the yearly one drifts away from Jan 1 and the weekly one from Monday.

## Notes for the design gate

- archiver already decides deletions itself before pruning (`internal/localprune`: `prune -dry-run`, drop in-use revisions, prune the rest with `-r` per snapshot ID), so a calendar policy could choose the revisions to delete and reuse that path, including the in-use registry and the secondary mirror rails.
- Open points: which revision counts as "the Jan 1 one" when that night's backup failed or ran twice (nearest after? first of the day?), time zone (`TZ`), how the setting is spelled next to `PRUNE_KEEP` and whether the two can mix, how mirroring to secondaries follows it, and a migration from an age-based history (revisions already pruned become the nearest anchors).
- Consumers: nas and vps today; the Mac mini's `core` and `apps` VMs will start on age-based tiers (daily 7 days, weekly to a month, monthly to 6 months, every 6 months to 2 years, yearly forever) and switch when this ships.

## cody, 2026-12-05T10:58:16-08:00

Taken by a Claude session (from the bench orchestrator, at Cody's request). Technical calls follow as comments; judgment calls go to Cody one at a time.

## cody, 2026-12-05T10:59:48-08:00

Technical call: The anchor for a calendar period is the earliest revision of that snapshot ID created in the period (week from Monday, month, half-year from Jan 1 or Jul 1, year from Jan 1). A missed anchor night falls to the next revision in the period; two runs on the anchor day keep the first. Why: It is "nearest after the anchor date", it never needs a revision that does not exist, and because the earliest revision of a period is never deleted while a tier covers it, the choice is stable from run to run: a nightly prune and one prune after years keep the same set.

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T10:59:49-08:00

Technical call: The daily tier keeps every revision inside its window, not one per day. Why: Cody asked for "every nightly revision"; a manual backup taken mid-day before a risky change should not vanish at the next maintenance. Where two readings differ, the one that keeps more wins.

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T10:59:49-08:00

Technical call: Dates are calendar dates in the container TZ (the existing setting, default UTC). Archiver lists revisions with TZ=UTC forced on the duplicacy child, parses the UTC start time and converts it to TZ itself. Why: duplicacy list prints the revision start time to the minute in its own process zone; forcing UTC removes any chance of the child and the parser disagreeing near midnight. Calendar arithmetic in Go on local dates is DST-safe (a 23 or 25 hour day is still one date).

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T10:59:49-08:00

Technical call: The calendar planner replaces only the duplicacy dry run inside internal/localprune: under the same exclusive in-use gate it lists the revisions, chooses deletions, and the existing Split (in-use revisions wait), prune -id -r per snapshot ID and fossil reclaim run unchanged. It applies to every storage maintenance prunes directly, as PRUNE_KEEP does today. Why: Reuses the proven deletion path and the in-use registry instead of a second one.

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T10:59:50-08:00

Technical call: The planner fails closed and keeps its own rails: a failed listing deletes nothing; an ID with any revision whose time cannot be read deletes nothing; an ID's newest revision is never selected; a bad policy refuses container start, and no policy string can mean keep nothing. Why: Retention deletes backups; any doubt must keep data, not drop it.

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T10:59:50-08:00

Technical call: Mirroring to secondaries needs no change: copy workers already delete on a secondary exactly the revisions the primary no longer has, under the existing rails. The first prune after switching policy may trip the more-than-half rail; archiver mirror --allow-large passes it, as after any retention change. Why: PlanMirror follows whatever local deleted, so a calendar-pruned primary is mirrored with no second policy.

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T10:59:50-08:00

Technical call: Migration from an age-based history is the same rule: on the first calendar prune every period keeps the earliest revision that survived the age-based policy, so nothing is lost that the calendar policy could keep. Archiver will show what a policy would delete without deleting before anyone switches (a dry-run command, like mirror --dry-run). Why: The earliest-in-period rule needs no special migration step, and a preview is how the switch gets proven on real storage before it deletes anything.

Decided by: Claude, 2026-12-05.

## cody, 2026-12-05T11:01:35-08:00

Technical call: Calendar retention is a separate setting, PRUNE_CALENDAR="daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever" (each tier a calendar period and how long its anchors stay; d/w/m/y or forever; tiers optional). Setting it together with PRUNE_KEEP refuses container start. The default stays the age-based PRUNE_KEEP, so nas and vps change nothing until they opt in. An ADR records that archiver now chooses its own deletions. Why: PRUNE_KEEP stays literally Duplicacy's -keep arguments; mixing two policies would make it unclear which revision survives; opt-in keeps live pruning unchanged.

Decided by: Claude (bench orchestrator), 2026-12-05.

## cody, 2026-12-05T11:21:47-08:00

Dry-run proof against real storage (nas primary `local`, read-only), 2026-12-05 11:21 PST.

How: `duplicacy -no-script list -a -storage local` run with `TZ=UTC` inside the running nas archiver container, in its maintenance repository, with nothing running but a cowanserver copy (listing is lock-free). Only the snapshot lines left the container: 82 revisions over 9 snapshot IDs. That listing then went through this branch's own `localprune.Listed` and `Calendar.Plan`, with `TZ=America/Los_Angeles` as on nas. Nothing on nas changed.

- **The issue's tiers** (`daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever`): **0 deletions**, no unreadable IDs. nas's age-based history (`-keep 0:33 -keep 7:4 -keep 1:1`) holds one revision a week back to Nov 2-8 plus the dailies since Dec 1. Each weekly survivor is its week's first and Nov 2-4 is November's first, so switching keeps everything there now, as the migration rule intends.
- **A tighter policy, to show what gets selected** (`daily:3d weekly:2w`): 19 deletions, checked by hand. Every ID loses its Nov 2-4 and Nov 8-11 weeklies, the weeks before the span's Nov 21. Garage also loses Dec 1 (rev 252), because Monday Nov 30 (rev 251) anchors that week and Dec 1 is before the 3-day window. Dec 2-5 and the Nov 17 week onward stay.

nas and vps still run `PRUNE_KEEP`, so nothing live changes when this merges or releases until a deployment sets `PRUNE_CALENDAR`. Before any deployment switches, `archiver maintenance --dry-run` on the released image repeats this proof through the real path.

## cody, 2026-12-05T12:33:54-08:00

Status: done. PR #406 merged (main 24e6f85; head d130416 verified as an ancestor of main).

- Shipped on main: `PRUNE_CALENDAR` (opt-in; setting it beside `PRUNE_KEEP` refuses to start), `archiver maintenance --dry-run` and ADR 55. Not released yet: it goes out with the next rc.
- Live: nothing changed. nas and vps still run `PRUNE_KEEP`. Switching one of them, or the Humble Pixels Mac mini VMs (humblepixels/macmini-vms#40), is a separate step that needs its own go, after a release. The step before it: run `archiver maintenance --dry-run` on the released image with `PRUNE_CALENDAR` set and `PRUNE_KEEP=` cleared.
- Verified: unit tests with `-race`, a real-duplicacy integration test (new CI step), every required check, the AI review (F1 withdrawn), the Codex review (5 findings, all fixed) and the read-only nas dry-run proof above.
- Blockers: none.

## cody, 2026-12-05T13:59:06-08:00

Added requirement from humblepixels/macmini-vms#40: storages may sit behind B2 Object Lock (governance, 30-day default), and prune must still succeed there.

Finding, from Duplicacy 3.3.0 source (the version archiver pins):
- Native B2 backend (`b2://`): fossilizing a chunk is a hide (allowed under Object Lock), but deleting a fossil and deleting a pruned revision's snapshot file call b2_delete_file_version, which B2 refuses for a locked version. `duplicacy_snapshotmanager.go` returns false on the first failed snapshot delete, so prune would fail nightly once any pruned revision is younger than the lock (hourly revisions are dropped after 2 days, the lock is 30).
- S3 backend against B2's S3 endpoint (`s3://`): DeleteObject without a version id becomes a hide marker, and MoveFile is CopyObject plus that delete, so prune never deletes a locked version. A bucket lifecycle rule removes hidden versions once their lock expires. Cost: deleted data stays about 30 more days, and fossils are a server-side copy.
- NAS (SFTP plus read-only snapshots): no conflict.

Gate before anything relies on the bucket: on a throwaway B2 bucket with Object Lock (governance, 1-day default), run archiver backup, prune, check and restore over the S3 endpoint, confirm the lifecycle rule removes hidden versions after the lock expires, and confirm the recovery kit upload and the read-only envelope key work over S3. Fallback if it fails: no Object Lock on B2, relying on NAS snapshots plus a B2 key without delete rights; that needs Cody's yes first.

## cody, 2026-12-05T14:37:24-08:00

Test result for the Object Lock requirement (from humblepixels/macmini-vms#40):

Object Lock test, 2026-12-05 (Pacific), throwaway bucket `hp-locktest-51nsar5v` (governance, 1-day default, lifecycle "keep only the last version"), Duplicacy from the pinned archiver image 1.0.0-rc.7, same steps over each path: 3 backups, `prune -r 1`, backup, `prune -r 2`, check, restore.

- **Native B2 API (`b2://`)**: backups, check and restore pass, but both prunes exit 100. The pruned revisions' snapshot files were never removed (B2 still holds one plain upload of each, no hide), and the next prune reports "should have been deleted already". This is the failure predicted from the source.
- **S3 endpoint (`s3://us-west-004@s3.us-west-004.backblazeb2.com/...`)**: every prune exits 0. Snapshot files of pruned revisions become hide markers; chunks are fossilized as copy plus hide; fossils deleted by `prune -all -exhaustive -exclusive` become hide markers. `check -a -fossils` passes and a restore matches byte for byte. All 61 uploaded versions still exist under governance retention, so nothing was actually erased.
- Non-exclusive fossil deletion (step 2) did not run within the session because of Duplicacy's timing rule; it calls the same `DeleteFile` that the exclusive prune exercised.

Also found:
- The B2 web UI sets the bucket default to **compliance**, not governance; set the mode with `b2_update_bucket`.
- A web-UI "Read and Write" key includes `bypassGovernance` and `writeFileRetentions`, which defeat governance. Production backup keys must be created through `b2_create_key` with an explicit capability list that excludes both.
- An older bucket `humblepixels-archiver` (Object Lock on, 9 GB, June 2025) exists, referenced by no HP repo; its key has `bypassGovernance`. Left untouched; for Cody.

Still open before the gate passes:
1. After the lock expires (from 2026-12-07), confirm the lifecycle rule removed the hidden versions.
2. In the archiver build: recovery kit upload and the read-only envelope key over the S3 path.
Then delete the test bucket (its key expires on its own after 3 days).
