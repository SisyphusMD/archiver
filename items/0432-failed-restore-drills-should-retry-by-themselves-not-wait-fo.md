# #432 Failed restore drills should retry by themselves, not wait for the next schedule

- Kind: issue, state: closed, by cody, created 2026-12-16T12:47:54-08:00
- Labels: status:ready, type:feature; milestone: none

A restore drill that fails stays due, but it is only retried at its next scheduled time. On a monthly schedule a failure therefore goes unproven for up to a month, unless someone starts the drill by hand. The drill is meant to run without anyone.

**Wanted**
- A failed or interrupted scheduled restore drill, default or named, retries by itself after a delay instead of waiting for its next slot.
- Only the pending selections run again, as today.
- Retries are limited: the delay grows, and a drill that keeps failing settles on a slow pace. A long offsite restore must not run back to back or use up download allowances.
- The retry state survives a container restart, and a drill that failed before the upgrade is picked up too.
- Retries take turns through the existing drill lock and never hold up backups.
- `archiver status` shows when the next retry is.
- An option sets the delay or turns retries off.

**Check:** tests for a failure followed by a pass, repeated failures, a restart between attempts, a scheduled slot arriving before the retry, and retries turned off.

Needs an ADR, since ADR 52 chose "the next scheduled run" on purpose.
