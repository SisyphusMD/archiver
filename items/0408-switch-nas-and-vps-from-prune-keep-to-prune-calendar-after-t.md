# #408 Switch nas and vps from PRUNE_KEEP to PRUNE_CALENDAR after the next release

- Kind: issue, state: open, by cody, created 2026-12-05T12:34:25-08:00
- Labels: status:blocked, type:chore; milestone: none

Follow-up to #405 / PR #406 (calendar retention, ADR 0055), merged 2026-12-05 with no release.

Trigger: the next release candidate that contains #406.

Plan: for each host (nas, then vps), run the read-only dry-run planner against that host's live storage with the chosen PRUNE_CALENDAR tiers, check the planned deletions by hand, then switch the host from PRUNE_KEEP to PRUNE_CALENDAR and verify the first real prune deletes only what the dry run listed. Each host's switch needs an explicit go; this is backup data.
