# Maintenance and Verification

Storage checks and retention run on their own schedule; `archiver doctor` checks a deployment end to end, and restore drills prove the backups restore.

## Maintenance (check + prune)

Storage verification and retention run as their own pipeline, on their own schedule, so they can never extend or block a backup run:

```bash
MAINTENANCE_SCHEDULE="0 13 * * *"   # container env var (compose/K8s); unset = only via 'archiver maintenance'
CHECK_BACKUPS="true"                # verify each storage (duplicacy check -all -fossils -resurrect)
PRUNE_BACKUPS="true"                # enforce retention on each storage
PRUNE_KEEP="-keep 0:180 -keep 30:30 -keep 7:7 -keep 1:1"
PRUNE_EXHAUSTIVE_FREQUENCY="monthly"  # off | daily | weekly | monthly
```

The two pipelines run concurrently and rely on Duplicacy's own lock-free design — its two-step fossil collection makes a non-exclusive check/prune safe alongside a copy reading or writing the same storage — so neither blocks the other: a backup never waits on maintenance, and maintenance runs on its schedule regardless of an in-progress copy. In the rare case a copy leg loses a race with a concurrent prune (a retryable error, never corruption or a partial copy, since Duplicacy writes the destination snapshot last), the copy is retried once automatically.

**Default retention policy** keeps:
- All backups younger than 1 day old
- 1 backup every 1 day for backups older than 1 day (`-keep 1:1`)
- 1 backup every 7 days for backups older than 7 days (`-keep 7:7`)
- 1 backup every 30 days for backups older than 30 days (`-keep 30:30`)
- Delete all backups older than 180 days (`-keep 0:180`)

**Format:** `-keep n:m` means keep 1 snapshot every `n` days if the snapshot is at least `m` days old.

### Calendar retention

`PRUNE_CALENDAR` pins retention to calendar dates instead of ages, so the revision kept for a week is Monday's and the one kept for a year is Jan 1's:

```bash
PRUNE_CALENDAR="daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever"
```

Each tier is a period and how long its anchors stay (`<n>d`, `<n>w`, `<n>m`, `<n>y` or `forever`); leave out any tier you do not want. `daily` keeps every revision of the days it covers, manual runs included. The others keep the first revision of each week (from Monday), month, half-year (from Jan 1 and Jul 1) or year: when the anchor night's backup failed, the next revision in that period stands in, and when it ran twice, the first stays. A tier keeps a period's anchor while any part of the period is inside its span, so a span is a minimum. Dates are in `TZ`. Each snapshot ID's newest revision always stays.

`PRUNE_CALENDAR` replaces `PRUNE_KEEP`; setting both refuses to start. Switching from an age-based history needs no migration: each period keeps the earliest revision the old policy left in it. Before switching, preview what the first calendar prune would delete:

```bash
docker exec -e PRUNE_CALENDAR="daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever" -e PRUNE_KEEP= archiver archiver maintenance --dry-run
```

`archiver maintenance --dry-run` takes the maintenance lock, lists each existing storage maintenance prunes from a repository of its own, prints what the policy in force (calendar or `PRUNE_KEEP`, which then must be plain `-keep n:m` pairs) would delete, and checks, creates, deletes and records nothing. An unknown `TZ` refuses a calendar rather than counting its dates in UTC. Copy workers mirror the primary's deletions onto the secondaries, so a switch that deletes more than half of an ID's revisions there waits for `archiver mirror --allow-large`.

**Revisions in use are left for the next prune.** The primary's prune asks which revisions the policy deletes (Duplicacy's `prune -dry-run` under `PRUNE_KEEP`, or Archiver's calendar under `PRUNE_CALENDAR`), leaves out any a copy worker is still copying or a restore is still reading, and deletes the rest. A revision left out costs only its space until the next maintenance run. The prune still runs alongside a backup, which Duplicacy is designed for.

### Exhaustive prune frequency

A normal prune is snapshot-metadata work (fast); `-exhaustive` additionally lists every chunk on the storage to garbage-collect orphans — expensive on remote storages (a full sftp listing can take hours) while orphans are rare, so it runs on its own interval. `PRUNE_EXHAUSTIVE_FREQUENCY` is evaluated per storage at each maintenance run: once the interval has elapsed since the last exhaustive success, that run's prune includes `-exhaustive`. An infrequent maintenance schedule simply fires it belatedly at the next opportunity. Force it any time with `archiver maintenance exhaustive`.

### Multi-Repository Shared Storage

If multiple archiver deployments back up to the same storage target, **only ONE should maintain it** to avoid duplicate work and prune races:

1. Set `PRUNE_BACKUPS="false"` and `CHECK_BACKUPS="false"` in all but one deployment
2. The designated deployment maintains all snapshot IDs on the shared storage via the `-all` flag

See the [Duplicacy prune documentation](https://forum.duplicacy.com/t/prune-command-details/1005) for more details on the two-step fossil collection algorithm.

Maintenance runs from a repository of its own in `logs/.maintenance-repo/`, whose cache holds the pending fossil collections of the storages it prunes; mount the logs directory so they survive container restarts (otherwise their chunks wait for the next exhaustive prune). On its first run it takes over the collections earlier versions left in the service directories' repositories, but only from a repository Archiver itself owns and nobody else can write, never through a link: those collections feed a prune that runs as root.

### Secondary storages under copy workers

When copy workers run (a schedule and at least one secondary), maintenance keeps to the primary, and each worker maintains its own secondary once it has caught up:

- **Mirroring.** The primary's retention is the only one: after each catch-up, and whenever a maintenance run prunes the primary, the worker deletes on its secondary the revisions the primary has pruned, so an offsite never holds a revision the primary dropped or lacks one it kept. It touches only this deployment's snapshot IDs (`<hostname>-...`), never a snapshot ID's newest revision, nothing when the primary's listing fails or lacks the ID entirely, and refuses (with a notification) a pass that would delete more than half of an ID's revisions. After a deliberate retention change, `archiver mirror --allow-large` lets one pass delete the revisions that are refused at that moment, and prints them. It allows no other revision, so a wrong listing later gains nothing from it. It ends with the next mirror pass, even one that fails or is stopped, after 24 hours, and with a restart of the container; no deletion starts under it after that. `archiver status` shows it until then, `archiver mirror --cancel-allow-large` takes it back, and `copies.log` records each step. `archiver mirror --dry-run` shows what the next pass would delete. Every deletion is logged in `copies.log`.
- **Exhaustive prune** on `PRUNE_EXHAUSTIVE_FREQUENCY` (`archiver maintenance exhaustive` forces one on the workers' next pass too). Mirroring and the exhaustive prune run only with `PRUNE_BACKUPS="true"`, so the shared-storage rule above still applies.
- **Check** on each secondary's own interval, when its worker is otherwise idle (a backup interrupts it; it runs again later): `STORAGE_TARGET_N_CHECK_INTERVAL`, else `CHECK_INTERVAL`, else 1 day for local, B2 and S3 storages and 7 days for SFTP, where a check lists every chunk. Intervals take `d`, `h` or `m` (`7d`, `12h`). `archiver status` shows when each secondary was last checked and flags a check more than twice its interval overdue. Checks run only with `CHECK_BACKUPS="true"`.

Each worker keeps a small repository in `logs/.copy-repos/` whose cache holds Duplicacy's pending fossil collections; mount the logs directory so they survive container restarts (otherwise their chunks wait for the next exhaustive prune).

### Retiring a service

Removing a service from `SERVICE_DIRECTORIES` stops its backups but keeps its snapshots on every storage for good: prune never deletes a snapshot ID's newest revision, and passes over an ID with no new revision in seven days, and mirroring leaves alone an ID the primary has none of. `archiver doctor` lists such snapshot IDs. To delete one everywhere:

```bash
docker exec -it archiver archiver forget oldservice   # or the whole ID, <hostname>-oldservice
docker exec archiver archiver maintenance exhaustive  # frees its chunks
```

`forget` lists what each storage holds of those IDs and asks before deleting (`--yes` skips the question). It deletes their snapshot files, primary first, and refuses a name still in `SERVICE_DIRECTORIES` (a directory not mounted right now included). A revision a copy or restore is reading at that moment is left alone; run it again once that ends. The chunks only those snapshots used go in the next exhaustive prunes, in Duplicacy's two steps, so a backup running meanwhile is never harmed; on secondaries, each copy worker runs its exhaustive prune once caught up. The deletion cannot be undone.

## Checking a deployment (`archiver doctor`)

`docker exec archiver archiver doctor` checks the whole deployment in one pass and prints a line per check, `OK`, `WARN` or `FAIL`, saying what to do about anything wrong (exit 1 on any failure). It never creates a storage or writes data to one (it reads one small file to prove the RSA key decrypts it):

- **Configuration and secrets:** every setting and required secret, the RSA private key decrypting with `rsa_passphrase` and matching `public.pem`, the recovery kit password, and the notification destinations (`--notify` sends each a test).
- **Storages:** each reachable with its credentials and holding a Duplicacy storage that opens with the storage password, whose data decrypts with the mounted RSA key (checked on the smallest file up to 64 MB). A storage that does not exist yet is reported, never created.
- **Container:** the capabilities, the logs directory being a mounted volume (its state survives a recreate only then), free space for logs and the drill directory, the service directories, and the hooks (executable, and safe to run).
- **Freshness:** each service's newest revision on every storage (flagged when older than twice `BACKUP_SCHEDULE`'s interval), snapshots of services no longer configured (see [Retiring a service](#retiring-a-service)), the copy workers, the recovery kit on every storage, the envelope, and the last restore drill.

Run it after setting up or changing a deployment, and after restoring one.

## Restore drills

Set `RESTORE_DRILL_SCHEDULE` to a cron schedule to have Archiver regularly restore and verify real revisions. Leave it unset to disable the default drill.

```bash
RESTORE_DRILL_SCHEDULE="0 5 * * 0"   # weekly, Sunday 5am
RESTORE_DRILL_RETRY="24h"            # first retry delay for all restore schedules, or "off"
RESTORE_DRILL_TIMEOUT="24h"          # maximum time for the entire run, including waits and hooks
RESTORE_DRILL_SERVICES="1"           # services per storage per drill (default 1, in rotation), or "all"
RESTORE_DRILL_STORAGES="all"         # "all" (default), "primary", or storage names
RESTORE_DRILL_DIR="/tmp/archiver-drill"  # scratch space for the restored copy (default)
RESTORE_DRILL_EXCLUDE="media"        # service names never drilled (too big for the scratch space, say)
```

Archiver records the selections for all target storages before the first restore. If a scheduled default or named drill fails or is interrupted, only the pending services on each storage retry, including those the run never reached. The first retry waits 24 hours after the run ends. Further failures wait 3 days, then 7 days each time. An earlier cron slot runs the usual drill and replaces the retry when it records its result. `RESTORE_DRILL_TIMEOUT` ends the whole run like a stop, independently of the hook limit.

`RESTORE_DRILL_RETRY` sets the first delay in days, hours or minutes. For example, `6h` gives waits of 6, 18 and then 42 hours. Set `0` or `off` to wait for the next cron slot. Removing the schedule stops retries. The logs volume keeps each schedule's pending selections, attempt count and next retry across restarts. Resuming an interrupted run at startup counts as part of the same attempt.

A manual pass clears the retry when it finishes the pending work. A manual failure never shortens the wait. A skip for lack of space or a missing revision does not count as a pass and leaves a previous failure pending. `archiver status` shows the next retry time. In `status --json`, look for Unix seconds in `drill_next_retry` or `named_drills.<NAME>.next_retry` ([ADR 56](adr/0056-restore-drill-retries.md)).

Each regular default drill takes, on every chosen storage, the next service in rotation (so one service per week covers every service over time) and restores its newest revision into the drill directory. Duplicacy verifies every chunk as it downloads it, every restored entry is checked against the revision's record (type, size, modification time, mode, and link target for links), with no extra entries except Duplicacy's top-level `.duplicacy` directory. Ownership is not checked because drills restore without ownership. An optional service `drill` hook then runs in the scratch directory to check the application's data; a non-zero exit or exceeding `RESTORE_DRILL_HOOK_TIMEOUT` (six hours by default) fails the drill. The copy is deleted afterwards. Ordinary restore hooks never run, and the live service and its directory are never touched. A service whose revision would not fit the drill directory's free space is skipped with a warning; one with no revision on a storage yet (a secondary still catching up) is skipped too.

A failed drill notifies by default ("Restore Drill Failed"); a passing one is routine news (`NOTIFY_ON=everything`). `archiver status` shows each service's last drill per storage, and the healthcheck warns when the last drill failed or none has passed within twice the schedule's interval. Drills run alongside backups (the revision being restored is held in use so no prune removes it meanwhile); `archiver stop`, `pause` and `resume` act on them. `archiver drill [SERVICE] [STORAGE]` runs one now. The restored copy needs as much space as the revision, so point `RESTORE_DRILL_DIR` at a volume with room, or exclude large services. Drills write to `logs/drill.log`.

## Scheduled deep storage checks

Maintenance checks that required chunks exist. A deep check reads and verifies every
referenced chunk, including fossils, to find damage in place (ADR 50):

```sh
archiver deep-check local
archiver deep-check
```

A named storage runs even without a schedule. Without a name, only storages with
`STORAGE_TARGET_N_DEEP_CHECK` configured are checked. For example, `0 4 1 * *`
checks that target monthly. Unset disables scheduled deep checks. Invalid schedules
refuse container startup.

Deep checks use private repositories under `logs/.deep-check-repos/`, identified by
storage name and URLs. They open existing storages and never create them. Each runs
`duplicacy check -all -chunks -fossils -persist`, with scripts disabled, without an
exclusive check. A revision hold protects the snapshots against Archiver prunes.

A backup takes priority: a deep check detects the backup lock, interrupts Duplicacy
with SIGINT, and retries at its next scheduled slot. Backups never wait for deep checks.
`archiver stop deep-check`, `pause`, and `resume` also control them.
`DEEP_CHECK_TIMEOUT` defaults to `7d`, enough for a slow full offsite read, and includes
paused time. Timeout and stop preserve Duplicacy's verified-chunk progress. A crash or
kill retains the last progress Duplicacy saved, which can lag by up to five minutes.
A check that a container shutdown, crash or kill ended resumes as soon as the container
starts again (ADR 46), so an image update mid-check costs minutes, not the month until
the next slot.
Any check that finishes, including a failed check, clears only
`.duplicacy/cache/<storage>/verified_chunks`, so its next complete read starts fresh.

Failed and interrupted checks remain due until a pass. Damage raises a storage-specific
incident with up to three damaged chunks and three affected revisions when
Duplicacy provides them. Failures notify by default and repeat on `ALERT_REPEAT_INTERVAL`;
a passing check clears the incident. An interruption alone does not report storage damage.

`archiver status` and `status --json` show the last attempt and last success per storage.
The metrics endpoint and textfile export `archiver_deep_check_last_timestamp_seconds`,
`archiver_deep_check_last_ok` (1 passed, 0 failed or interrupted),
`archiver_deep_check_last_duration_seconds`, and
`archiver_deep_check_last_success_timestamp_seconds`, each labeled by `storage`.

## Kit drills

`archiver kit-drill [STORAGE]` fetches and decrypts the recovery kit from each offsite storage with the envelope's credentials, checking its entries and secrets against the current local payload. `KIT_DRILL_SCHEDULE` enables cron runs (unset: off), and `KIT_DRILL_TIMEOUT` defaults to six hours of active time. Failures notify per storage; a pass clears the incident. Kit drills share restore drills' lock and stop/pause/resume controls. See recovery.md, "Kit drills", for OneDrive's human sign-in step and the per-storage metrics.

Each kind has its own cron schedule: `RESTORE_DRILL_SCHEDULE`, each target's `STORAGE_TARGET_N_DEEP_CHECK`, and `KIT_DRILL_SCHEDULE`. Kit drills and deep checks retry failures and interruptions at their next scheduled slot. A first run waits for its first slot, except the kit drill's: once every offsite storage holds the current kit and one has no drill on record, it runs at container start or when a scheduled backup succeeds (ADR 54). Deep checks use `DEEP_CHECK_TIMEOUT` (default seven days); kit drills use `KIT_DRILL_TIMEOUT` (default six hours of active time). To alert through metrics instead, append `,-drills` to `NOTIFY_ON`; results and incidents remain recorded.

### Named restore drills

For a large service such as a whole object store, use a separate monthly drill:

```sh
RESTORE_DRILL_GARAGE_SCHEDULE="0 8 * * 6#1"
RESTORE_DRILL_GARAGE_SERVICES=garage
RESTORE_DRILL_GARAGE_STORAGES=alternate:backblaze,cowanserver
RESTORE_DRILL_GARAGE_TIMEOUT=7d
RESTORE_DRILL_EXCLUDE=garage
```

This drills `garage` on the first Saturday of each month at 08:00 in the container's
configured time zone. `archiver drill --named GARAGE` runs it immediately. Plain
`archiver drill` keeps the regular rotation. Regular runs of a named drill cover every listed
service regardless of regular exclusions and run the same drill hooks. Automatic
retries cover only the pending selections.

Names match `[A-Z0-9_]+` and cannot be SERVICES, STORAGES, DIR, EXCLUDE,
RETRY, TIMEOUT, HOOK, HOOK_TIMEOUT, HOOK_GRACE or SCHEDULE. A schedule and a nonempty comma-separated list
of configured services are required. Storages default to `all`; `primary` and
comma-separated storage names also work. The timeout defaults to 24h independently
of the regular drill's configured timeout.

`alternate` visits one configured storage per run in configuration order.
`alternate:backblaze,cowanserver` visits only those configured storages, in the listed
order, so the Garage example rotates through offsite copies only. Empty or unknown
names are rejected. Changing the ordered list resets the cursor to its first storage;
a failed or interrupted storage still in the list retries first. Its cursor
and pending storage survive restarts in the logs volume. It advances only when all
selected services pass or genuinely skip; a failure or interruption keeps the same
storage due. A skip following an unresolved failure does not advance it.

Default and named restore drills, their retries and kit drills share one lock and take turns. A scheduled
drill whose time comes while another runs waits for it and starts when it ends, however
long that takes (`archiver status` lists the drills waiting); if its own next time has passed by then, it runs once. `archiver stop`
drops a waiting drill along with the running one, and a drill still waiting when the
container stops runs at its next scheduled time. If a retry is dropped or cannot
save its result, the running daemon tries again in an hour unless cron runs first.
A drill run by hand while another runs is refused.

All `archiver_restore_drill_*` metrics now include `drill="default"` for the regular
drill and `drill="GARAGE"` for this example. Existing selectors without a drill label
still match, but Prometheus sees new series identities; dashboards should filter or
group by `drill` to avoid combining schedules. Status and incidents distinguish named
drills, and `NOTIFY_ON=-drills` suppresses their messages while retaining incidents.
