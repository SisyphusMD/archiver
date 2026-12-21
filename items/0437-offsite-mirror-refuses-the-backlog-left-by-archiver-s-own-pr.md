# #437 Offsite mirror refuses the backlog left by archiver's own prune hold

- Kind: issue, state: open, by cody, created 2026-12-17T10:09:23-08:00
- Labels: status:ready, type:bug; milestone: none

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
