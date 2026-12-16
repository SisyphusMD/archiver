# 56. Retry pending restore drills between cron runs

- Status: Accepted
- Date: 2026-12-16

## Context

Under [ADR 52](0052-drill-schedules-metrics-notifications.md), a failed monthly
restore drill can leave a backup unproven for a month. An offsite restore can
take days and incur download charges each time it runs.

## Options

1. Wait for cron or an operator to run the drill.
2. Retry the whole drill at a fixed interval. This repeats successful downloads
   and can advance the rotation on unaffected storages.
3. Retry only pending selections, with increasing delays in the existing job.

## Decision

Option 3 amends ADR 52 for scheduled default and named restore drills. Kit drills
and deep checks are out of scope.

After each unsuccessful run, wait 24 hours, then 3 days, then 7 days each time.
A day gives a temporary outage time to clear. Weekly attempts limit repeat
downloads during a prolonged failure. Count from the end of each run so even
a multi-day restore gets the full delay. `RESTORE_DRILL_RETRY` sets the first
delay. The multipliers are 1, 3 and 7. Set `0` or `off` to keep cron-only retries.

Each job waits for the earlier of cron and its retry. Cron wins a tie and runs
the usual selection. Both take the same turn and drill lock, alongside backups.
Before the first restore, the drill saves the selections for all target
storages with their rotation positions. A retry reads only pending services,
including those the previous run never reached. A skip still follows ADR 28
and cannot clear an open failure.

## Consequences

- Each schedule saves its attempt count and next retry with its pending work.
  On upgrade, pending failures without a retry use the last run's end time.
- An interrupted run resumes once at startup under ADR 46 as part of the same
  attempt. If the daemon recorded a killed child's failure, the resume replaces
  that result. Removing a schedule stops its automatic retries.
- A dropped cron run leaves any retry due. If a dispatched retry leaves its
  deadline unchanged, the running daemon tries again in an hour unless cron
  runs first. This also covers a dropped wait or a failed state write.
- A manual pass that clears the pending work cancels the retry. A manual failure
  cannot move it earlier. Status shows the next retry for each active schedule.
