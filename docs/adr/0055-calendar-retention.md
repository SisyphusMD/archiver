# 55. Archiver chooses calendar retention's deletions itself

- Status: Accepted
- Date: 2026-12-05

## Context

`PRUNE_KEEP` is Duplicacy's age-based `-keep n:m`, so which revision survives a tier depends
on when backups ran: the yearly one drifts from Jan 1 and the weekly one from Monday. Cody
asked for retention anchored to dates instead (#405): Mondays for a month, the 1st for half a
year, Jan 1 and Jul 1 for two years, Jan 1 forever. Duplicacy has no such policy. Until now
Archiver only filtered Duplicacy's own choice (ADR 19); nothing in it chose deletions.

## Options

1. Keep age-based retention only.
2. Approximate calendar tiers with `-keep` and better-timed schedules.
3. Archiver plans calendar retention from the revisions' start times and deletes through the
   existing prune path.

## Decision

Option 3, as a separate opt-in `PRUNE_CALENDAR`; `PRUNE_KEEP` stays Duplicacy's syntax and the
default, and setting both refuses to start. The plan replaces only Duplicacy's dry run: the
in-use gate and holds (ADR 19), `prune -r` per snapshot ID and the mirror rails (ADR 12) are
unchanged. Each period keeps its earliest revision, so a missed or doubled night needs no
special case and an age-thinned history migrates as it is.

## Consequences

- Archiver now owns retention logic whose mistakes delete backups. It fails closed: a failed
  listing or an unreadable start time deletes nothing for that ID, an ID's newest revision
  always stays, and no policy string means "keep nothing".
- Anchors never move: pruning nightly and pruning once after years keep the same revisions,
  which a test proves.
- Dates follow `TZ`; Duplicacy lists in UTC for Archiver to convert.
- `archiver maintenance --dry-run` shows what either policy would delete before any switch.
