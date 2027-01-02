# #437 Offsite mirror refuses the backlog left by archiver's own prune hold

- Kind: issue, state: closed, by cody, created 2026-12-17T10:09:23-08:00
- Labels: status:in-progress, type:bug; milestone: none

The offsite mirror can refuse its own normal deletions and then stay stuck until someone runs `archiver mirror --allow-large`.

**Seen on** Humble Pixels' `apps` VM, 1.0.0-rc.9 (rc.8 until December 14), with `PRUNE_KEEP="-keep 365:730 -keep 182:180 -keep 30:30 -keep 7:7 -keep 1:2"` and hourly backups:
1. December 13 to 15: the daily prune printed "Leaving revisions ... for the next prune: a copy or restore is still reading them" for every service, so nothing old was removed from the NAS.
2. December 16, noon: the hold ended and the prune removed about 139 of 182 revisions of each service at once.
3. Since then both copy workers refuse every pass with "Mirror deletions ... refused", and the host shows as degraded. Retention was never changed.

It doesn't recover alone. The NAS drops about 23 revisions a day and gains 24, so the share to delete stays above half.

**Wanted:** a backlog that archiver's own hold caused shouldn't look like a shortened retention. Two options:
- Judge a pass against what the configured policy would keep on that secondary, and refuse only when it deletes more than that.
- Delete a backlog over several passes, each under the cap.

The cap should still stop a listing error or a real policy change.

## cody, 2026-12-30T16:36:38-08:00

Found why the hold keeps happening (humblepixels/macmini-vms#607, 2026-12-30, rc.9):

- `copier.Worker.listLocal` registers every local revision as in use while the copy lists local and then the target. It narrows to the missing ones only after the target's listing, which takes 30 s to 3 min on B2 and Spaces.
- On the HP VMs, maintenance ran at 12:00, the same minute as the hourly backup, so the prune at about 12:01 nearly always landed inside that window. It held everything it planned (apps: held 8 of 11 days; core: held every day since December 22, now about 470 revisions per ID waiting).
- When a prune does get through, it removes several days at once, and the mirror then refuses it as more than half. So the hold feeds the refusal directly.

HP works around it by moving maintenance to 12:40, after the copies. A fix here could also cover the hold. For example, a prune that finds revisions held only by a copy still listing could wait for the narrowing (or retry once the copy finishes) instead of leaving them until the next day. Or a copy could hold only revisions newer than the target's newest from its previous pass until its listing is done.


## cody, 2026-12-30T16:43:09-08:00

Correction to my note above: 30 s to 3 min is how long the whole copy takes on B2 and Spaces. How long the listing alone takes isn't measured.


## cody, 2027-01-01T05:41:16-08:00

Fixed on `main` (PR 458), not released yet. A copy now lists its target first and reserves only the revisions the target lacks, so a prune that runs at the same time removes what it should, and no backlog builds up for the mirror to refuse. The cap on mirror deletions is unchanged.

Until the release, moving maintenance away from the copies keeps working as a way around it. A host that is already stuck needs `archiver mirror --allow-large` once.

Written by an assistant session on Cody's behalf.
