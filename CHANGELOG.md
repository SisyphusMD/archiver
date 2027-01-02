# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

- `archiver mirror --allow-large` allows only the revisions whose deletion is refused at that moment, and prints them. It ends after one attempt, after 24 hours or with a restart. Before, it stayed armed without a limit when a pass failed, and a later pass could delete whatever it then found. `archiver status` shows it, and `archiver mirror --cancel-allow-large` takes it back (#462).
- A release stores only the image layers that changed (#457). The build cache pointed at the 0.x releases, so each release candidate stored all 616 MB again.
- A prune that runs while a copy is listing its target no longer leaves every old revision for the next day. The copy used to reserve all of them until it knew which ones the target lacked. Where both ran at the same time each day, nothing was pruned for days, and the mirror then refused the backlog as more than half of the revisions (#437).
- The pull-request smoke test no longer fails now and then although the container's output is right (#459).

## [1.0.0-rc.12] - 2026-12-31

- The check that pull-request jobs keep their trust gate is required before a merge. It also runs on the merge queue's branches and before a publish, and installs its package from the house mirror (SisyphusMD/project-rules#265).
- A kit drill that finds a kit different from the local one names the files that differ and says when the kit was made (#383).
- An SFTP storage whose path is `/` is refused with a clear message. Duplicacy crashed on it, and archiver only said that the storage could not be initialized (#409).
- Workflows no longer carry the `permissions` field, which Forgejo ignores and warns about (#449).
- The image workflows pin an `-immutable` skopeo tag, which upstream does not overwrite, so a routine rebuild no longer removes the pinned digest (#447).

## [1.0.0-rc.11] - 2026-12-21

- New metrics `archiver_service_recent_uploaded_bytes` and
  `archiver_service_recent_uploads` give each service's upload total and count
  over its last seven successful backups, so a weekly budget can sum exactly
  seven runs instead of a time window (#442).

### Dependencies

- chore(deps): update golang:1.27.5-trixie docker digest to 9e90ede
- chore(deps): update golang:1.27.5-trixie docker digest to 7431b4b
- chore(deps): update golang:1.27.5-trixie docker digest to 261318a
- chore(deps): update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.7

## [1.0.0-rc.10] - 2026-12-16

- Scheduled restore drills now retry only pending selections after 24 hours,
  then 3 days, then weekly. `archiver status` shows the next retry. Set
  `RESTORE_DRILL_RETRY` to change the first delay or `off` to wait for cron
  (#432, ADR 56).

### Dependencies

- chore(deps): update golang:1.27.5-trixie docker digest to 0927a69

## [1.0.0-rc.9] - 2026-12-14

- Recovery kits now include `SHA256SUMS`. Run `sha256sum -c SHA256SUMS` after
  extraction. `archiver recover` and kit drills stop on missing checksums,
  missing files or mismatches. Upgrading refreshes each kit once and marks
  older printed envelopes for replacement (#428).
- Recovery kits follow symlinks in `RECOVERY_KIT_EXTRA_PATHS` and store files
  as `0600` and directories as `0700`. Extras now require absolute paths and
  have size, depth and entry limits. Persistent dangling links, repeated
  directories and special files stop the build (#428).

## [1.0.0-rc.8] - 2026-12-10

- Copy workers retry mirror prunes with bounded backoff (15 s, 30 s, 60 s) when storage returns a transient error (HTTP 503/500/429, such as Backblaze B2 `ServiceUnavailable` during fossilize), reset copy failure state after each verified copy so `Storage Down` does not fire while copies keep succeeding, and track persistent prune failures under their own `Storage Prune Failing` / `Storage Prune Recovered` alert (#423).

- Pull requests merge through the merge queue: label a green PR `merge-queue` and the queue tests it on top of `main` and merges it (#420).
- Required build and test jobs also run on pushes to `gitea-mq/**` for the merge queue. Renovate labels eligible patch and digest updates `merge-queue`, leaving checksum-pinned downloads for manual review (#418).
- Rerunning a release's publish job no longer rebuilds and re-pushes its version with a new digest. A rerun verifies the published image's source commit and signature, skips the build and signing, re-points only the rolling aliases it is still the newest release for, and then finishes the mirrors; `X.Y` and `X` never move back to an older release, and release tags publish one at a time (#410).
- **Calendar retention: `PRUNE_CALENDAR`** keeps the first revision of each week, month, half-year and year (Mondays, the 1st, Jan 1 and Jul 1) instead of revisions by age, with every revision for its daily span (#405, ADR 55). `archiver maintenance --dry-run` shows what the policy in force would delete, and deletes nothing. `PRUNE_KEEP` stays the default; setting both refuses to start.
- issue-archive calls project-rules' shared workflow instead of carrying a copy of the job and script (#397).
- The CI and AI review callers hand the owner's read-only `PROJECT_RULES_TOKEN` to the shared jobs, which will read the owner's private `.project-rules` manifest (SisyphusMD/project-rules#143).
- CI and AI review call project-rules' shared workflows instead of carrying copies of the jobs (#394).
- Run the gate scripts and the rules from project-rules main instead of this repo's copies (copies drift) (#391).
- Bring the AI review copy up to project-rules 72f8fcc (an answer cut off while still reasoning is asked once more under the answer schema) (#384).
- Bring the AI review copy up to project-rules 64b857c (connect retry, malformed-answer re-ask, pinned checkout) (#381).
- Publish Release accepts a qualified release PR whichever Forgejo address its runner uses (#377).

- Installation, recovery, storage and migration commands use the Forgejo container registry (#364).

- Prepare releases through PRs and tag the exact verified merge for their release channel (#352).

- Forgejo pull requests get the standard project checks and a private vulnerability reporting
  address is listed in `SECURITY.md`.

### Added

- `archiver status` and `status --json` list the scheduled drills waiting their turn behind the running one.

### Changed

- **`archiver doctor` no longer warns that the recovery kit is not yet placed when only its `RECOVERY_KIT_EXTRA_PATHS` files changed since the last backup.** With extras that change daily (exported configs, git bundles) it warned most of every day; it still warns when settings, keys or notes changed. The next backup records what it needs, so nothing is re-uploaded for this.

### Dependencies

- chore(deps): update golang docker tag to v1.27.5
- chore(deps): update golang:1.27.4-trixie docker digest to 0265811
- fix(deps): update module github.com/aptible/supercronic to v0.2.52
- chore(deps): update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.6
- chore(deps): update golang:1.27.4-trixie docker digest to 4309855
- chore(deps): update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.5
- chore(deps): update golang:1.27.4-trixie docker digest to 0f82c58
- chore(deps): update debian docker tag to trixie-20261123-slim
- chore(deps): update golang:1.27.4-trixie docker digest to c393c00
- chore(deps): update quay.io/skopeo/stable:v1.24.1 docker digest to 4b44009
- chore(deps): update quay.io/podman/stable:v6.1.3 docker digest to 1d280cf
- chore(deps): update golang:1.27.4-trixie docker digest to f18c3d7
- chore(deps): update quay.io/skopeo/stable:v1.24.1 docker digest to 1b069d4
- chore(deps): update quay.io/podman/stable:v6.1.3 docker digest to bf1f228
- chore(deps): update quay.io/podman/stable docker tag to v6

## [1.0.0-rc.7] - 2026-11-13

### Changed

- **The first kit drill no longer waits for its first scheduled time** (ADR 54), which on a monthly schedule could leave the envelope's path unproven for weeks. With `KIT_DRILL_SCHEDULE` set, it runs at container start or when a scheduled backup succeeds, once every offsite storage holds the current kit and one has no drill on record. Failed drills stay on the schedule, and an interrupted restore drill goes first. Restore drills and deep checks still start at their first scheduled time, since they can take hours.

### Fixed

- **Scheduled drills whose times meet take turns.** Restore drills, named drills and kit drills share one lock, and a drill whose time came while another ran was refused, with no notification, and left for its next scheduled time: a month away for a monthly drill. It now waits and starts when the running drill ends. `archiver stop` drops a waiting drill with the running one; one still waiting when the container stops runs at its next scheduled time.
- **A deep check that a container restart stopped resumes when the container starts**, from the chunks it already verified, like interrupted backups, maintenance and drills (ADR 46). It used to stay failed and due until its next scheduled slot, so one image update during the monthly local check left it unverified, and its alert firing, for a month. A completed check, failed or passed, no longer leaves a resume record behind, and a record left by a storage since removed from the configuration is dropped instead of retried at every start.
- Without schedules, an interrupted named restore drill now runs again at container start; it tried to run `archiver drill:<name>`, which is not a command.
- **Secondaries' last check and prune come from their copy workers.** Since the workers took over checking and mirroring secondaries, status, the web page and `archiver_storage_last_{check,prune}_timestamp_seconds` kept showing maintenance's last run from before then, so a well-kept secondary read as unpruned for weeks. A secondary's check now counts its worker's last check, and its prune its last mirror pass.

### Dependencies

- chore(deps): update quay.io/skopeo/stable:v1.24.1 docker digest to 9fdeeda
- chore(deps): update docker:29.9.3-cli docker digest to 5a7af0d
- chore(deps): update quay.io/skopeo/stable:v1.24.1 docker digest to 4c650ae
- chore(deps): update quay.io/skopeo/stable:v1.24.1 docker digest to ed369b5
- chore(deps): update quay.io/skopeo/stable docker tag to v1.24.1
- chore(deps): update golang docker tag to v1.27.4
- chore(deps): update dependency rclone/rclone to v1.76.0
- chore(deps): docker CLI 29.9.3 archive checksums (Renovate cannot bump them)
- chore(deps): update golang:1.27.3-trixie docker digest to af1bfc2
- chore(deps): update docker/login-action action to v4.8.0
- chore(deps): update debian docker tag to trixie-20261104-slim
- chore(deps): update dependency moby/moby to v29.9.3
- chore(deps): update docker:29.9.3-cli docker digest to 2357639
- chore(deps): update golang:1.27.3-trixie docker digest to 2336eda
- chore(deps): update aquasec/trivy docker tag to v0.76.2
- chore(deps): update golang:1.27.3-trixie docker digest to ce01baa
- chore(deps): update golang:1.27.3-trixie docker digest to d9fa6e7
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 2681ecc
- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to f7a17ef
- chore(deps): update docker docker tag to v29.9.3
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 62da3f5

## [1.0.0-rc.6] - 2026-11-03

### Fixed

- **A secondary's "behind" count follows each backup even while its worker is busy.** A backup that finished during a long mirror or exhaustive prune, a copy, or a closed copy window left `archiver_copy_behind_revisions`, status and backup health at the count from before the backup until the prune ended, so a target could fall hours behind without a copy-lag alert. The worker now recounts from a listing of the primary when a backup wakes it. New metric `archiver_copy_busy_since_timestamp_seconds{target,activity}` says when the current copy, mirror, prune or check started, for alerting on one that runs too long.

### Dependencies

- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to d23d2b2
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 87a0dd8
- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to b6b2f33

## [1.0.0-rc.5] - 2026-11-01

### Changed

- **Duplicacy 3.3.0** (from 3.2.5): every chunk's ID is verified before it is uploaded, B2 storages use Backblaze's v4 API (keys restricted to several buckets work), and its dependencies with known vulnerabilities are upgraded upstream, so `build/duplicacy/dependencies.patch` is dropped (3.3.0 pins the same versions it set). The other patches carry over; `resume-point.patch` follows 3.3.0's new chunk lookup. Existing storages, snapshots and keys are unchanged.

### Fixed

- The break-glass envelope PDF stays on one sheet when it runs a few lines over: with three storages (local, B2 and an SFTP key with the full-access warning) its last line spilled onto a second page. Its spacing tightens just enough to fit; the text, and so the fingerprint of a confirmed envelope, is unchanged.

## [1.0.0-rc.4] - 2026-11-01

### Fixed

- `archiver recover` creates each service directory with the owner and mode it had, which the recovery kit now records in `services.json`: a snapshot holds a directory's contents but not the directory itself, so a recovered service directory used to be root's (a vps service needing uid 1000 would not start). The kit is re-uploaded once to add the record; older kits recover as before.

### Added

- `archiver forget NAME...` deletes a retired service's snapshots from every storage, and `archiver doctor` warns about snapshot IDs of this host that no configured service backs up. Nothing removed them before: prune never deletes an ID's newest revision and ignores IDs with no new revision in seven days, so a removed service's backups stayed on every storage for good.

- An "Unusually Large Backup" problem notification and log warning when a service's backup uploads at least four times the median of its last seven and over 20 GiB more, the sign of files that moved to other paths and stopped deduplicating; it clears with a recovery notice once uploads are normal again.

### Changed

- `archiver status` says a secondary's check "waits for the catch-up" instead of OVERDUE while its copy worker is still copying: workers check once caught up, so a long catch-up holds the check back by design.

### Removed

- The deprecated restore drill metric aliases `archiver_drill_last_ok` and `archiver_drill_last_timestamp_seconds`. Use `archiver_restore_drill_last_ok` and `archiver_restore_drill_last_timestamp_seconds` with `drill="default"`.

### Dependencies

- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to ad1d2e2
- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to 940f7a9
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to e946ec3
- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to bda3649
- chore(deps): update debian:trixie-20261027-slim docker digest to f6b08b0
- chore(deps): update golang:1.27.3-trixie docker digest to c65ecfe
- chore(deps): update golang:1.27.3-trixie docker digest to 80a86f2
- chore(deps): update golang:1.27.3-trixie docker digest to 7b072c5
- chore(deps): update golang:1.27.3-trixie docker digest to f077884
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 16feeb1
- chore(deps): update debian docker tag to trixie-20261027-slim
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to f701019
- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to 854d173
- chore(deps): update golang:1.27.3-trixie docker digest to c124b9a
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to e1fcbe2
- chore(deps): update quay.io/podman/stable:v5.8.9 docker digest to 2a53680
- fix(deps): update module github.com/aptible/supercronic to v0.2.51
- chore(deps): update quay.io/podman/stable docker tag to v5.8.9
- chore(deps): update docker docker tag to v29.9.2
- chore(deps): update debian docker tag to trixie-20261020-slim
- chore(deps): docker CLI 29.9.2 archive checksums (Renovate cannot bump them)
- chore(deps): update docker/login-action action to v4.7.0
- chore(deps): update dependency moby/moby to v29.9.2
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 2494063
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to fb39338

## [1.0.0-rc.3] - 2026-10-21

### Fixed

- A restore, drill or copy no longer fails on one dropped connection: Duplicacy retried a chunk download only on an unexpected end of data, so a single "connection reset by peer" ended a restore from B2 a day and 98% into its download. A reset, an aborted connection, a broken pipe or a timeout is now retried up to 8 times, waiting 2 seconds and doubling up to a minute (Duplicacy patch `download-retry-network.patch`).
- A recovery kit that missed a secondary (its upload failed, or the storage was down when a backup placed it) now reaches it as soon as that storage's copy worker catches up again, instead of at the next backup, and the "Recovery Kit Failed" incident clears then. Two placements never run at once: they share a lock, and the one started on recovery gives way to a backup's. The kit no longer reports itself "up to date on all storage targets" when it skipped a storage that was down.

### Dependencies

- chore(deps): update golang:1.27.3-trixie docker digest to fbb7ae4
- chore(deps): update aquasec/trivy docker tag to v0.76.1
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to b4d0cd2
- chore(deps): update golang:1.27.3-trixie docker digest to 6041061
- chore(deps): update golang:1.27.3-trixie docker digest to 290a54a
- chore(deps): update debian docker tag to trixie-20261020-slim
- chore(deps): update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.4
- chore(deps): update golang docker tag to v1.27.3
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 3cee4b4
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 6ca79dc

## [1.0.0-rc.2] - 2026-10-19

### Fixed

- The recovery kit no longer lands unreadable to a mirror/backup user on a Synology share (it still did on 1.0.0-rc.1). Inside the container a Synology ACL file shows a mode that depends on its owner, so the kit, read before its chown, never matched config's mode and was chmod'ed, which discards the inherited ACL and leaves a plain owner-only file; and the check passed, since config itself reads owner-only there. On a share whose `config` carries a Synology ACL the kit is now never chmod'ed, and a kit that ends up without an ACL is reported and re-placed on the next run. The placement-scheme version is bumped, so existing deployments re-place their kit once on the first backup (or `archiver recovery-kit`) run after upgrade.
- `--help` or `-h` after any command prints the usage, and `drill`, `kit-drill` and `deep-check` refuse an unknown option before running: `archiver drill --help` used to run a drill of a service named `--help` and raise a failed-drill incident.
- File Fabric: an upload the server refuses, or that cannot be sent, fails with an error once Duplicacy's retries run out instead of crashing the process (Duplicacy patch `filefabric-upload-error.patch`).
- OneDrive: a move retried after creating its missing destination reports the retry's failure instead of success, so prune never records a chunk as moved when it was not (Duplicacy patch `onedrive-move-retry.patch`).
- A restore into a service directory that dies while its `post-restore` (or `restore-service.sh`) hook runs keeps the restore lock until everything the hook ran in the foreground has been killed, so no backup starts while the hook's children still write to the directory. The hook runs in its own process group under a small guard; a daemon it starts in a session of its own is left running, as before.
- `archiver pause` no longer misses a program a backup, restore drill, kit drill or deep check starts at the same moment: the pause and each program start (duplicacy, hooks and the kit drill's programs) now take the same lock, replacing a 300 ms grace that a busy host could outrun, leaving that program running while the run reported paused.

### Dependencies

- chore(deps): docker CLI 29.9.1 archive checksums (Renovate cannot bump them)
- chore(deps): update dependency moby/moby to v29.9.1
- chore(deps): update golangci/golangci-lint docker tag to v2.15.0
- fix(deps): update module github.com/aptible/supercronic to v0.2.50
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 7e73552
- chore(deps): update aquasec/trivy docker tag to v0.76.0
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to edad588
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 22ea3c3

## [1.0.0-rc.1] - 2026-10-14

### Fixed

- `auto-restore-all` honors `DRY_RUN` instead of restoring files during a requested preview.
- Restore boolean settings now parse true/1/yes/on and false/0/no/off/empty case-insensitively, rejecting unknown values instead of enabling destructive options for `false`. Maintenance uses the same parser and keeps its enabled defaults.
- Drill hooks receive TERM and a configurable `RESTORE_DRILL_HOOK_GRACE` cleanup interval (default 60s) before remaining processes are killed and the scratch copy is removed, allowing hooks to clean up containers they started.

### Added

- Named restore drill schedules with independent service selections, timeouts, persisted alternate-storage rotation, status, incidents and drill-labelled metrics.

- **Drill scheduling guarantees (ADR 52):** restore drill selections that fail or are interrupted stay due until they pass, retrying at the next scheduled run before rotation continues. `RESTORE_DRILL_TIMEOUT` bounds the entire run (default 24 hours), alongside the hook limit.
- Restore drills export `archiver_restore_drill_last_timestamp_seconds`, `_last_ok`, `_last_duration_seconds` and `_last_success_timestamp_seconds`, matching deep check and kit drill metrics. `archiver_drill_last_ok` and `archiver_drill_last_timestamp_seconds` are deprecated aliases retained this release.
- `NOTIFY_ON` and destination overrides accept `,-drills` to suppress restore drill, deep check and kit drill notifications while keeping incidents, status, health and metrics. Default notifications are unchanged.
- Scheduled deep storage checks per target (`STORAGE_TARGET_N_DEEP_CHECK`, ADR 50), with resumable progress, backup priority, time limits, damage incidents, status and metrics.
- **Kit drills (ADR 51):** `archiver kit-drill [STORAGE]` and optional `KIT_DRILL_SCHEDULE` rehearse offsite recovery using the envelope's credentials and stock OpenSSL, verify every expected entry and current secret, and report per-storage incidents, status and metrics. `KIT_DRILL_TIMEOUT` defaults to six hours; OneDrive uses Archiver's token and leaves sign-in to a person.
- **Restore drill checks and hooks (ADRs 48, 49):** each restored entry is checked against its revision's record, including metadata and unexpected entries, then an optional owner-only `drill` executable checks the scratch copy with `ARCHIVER_DRILL_DIR`; a failed hook or its configurable `RESTORE_DRILL_HOOK_TIMEOUT` (default six hours) fails the drill.
- **A host-side `archiver` command (ADR 5):** `/opt/archiver/host/archiver` in the image, copied once to the host (`docker cp archiver:/opt/archiver/host/archiver /usr/local/bin/archiver`), runs Archiver's commands as `archiver status` through docker or podman, with `sudo` where the runtime needs root (Synology) and a terminal when there is one. CI now also runs the image under Podman with the hardened capabilities, a hook driving containers through Podman's socket, and that command.
- **Interrupted runs resume (ADR 46):** runs in progress are recorded on the logs volume. When the container starts after a crash, a kill or a shutdown mid-run, a service left between its hooks gets its `post-backup` hook (`ARCHIVER_BACKUP_RESULT=interrupted`), then the backup runs again at once, unfinished services first; interrupted maintenance and drills run again and a drill's leftover copies are deleted. A stop asked for with `archiver stop` is not resumed. Stops send duplicacy SIGINT, so it saves its resume point, and a patched Duplicacy (`build/duplicacy/resume-point.patch`) also saves it every five minutes and resumes incremental backups too, after checking the chunks it uploaded are still on the storage. `ARCHIVER_STATE_DIR` moved to the logs volume (`logs/.hook-state/`).
- **`archiver recover KIT`** (ADR 29): rebuilds a lost host from the recovery kit and its password: decrypts it (stock openssl, password on fd 3), writes `archiver.env`, owner-only `secrets/` and `RECREATE.txt` to `/opt/archiver/recovered`, places the keys, checks every storage, and restores every service of the kit's host into the directories `SERVICE_DIRECTORIES` places them in (`--yes`, `--hook`, `--out`), ending with how to recreate the deployment under the same hostname.
- **`archiver completion bash|zsh|fish` (ADR 44)** prints shell completions for every command and its arguments.
- **Upload limits and copy windows (ADR 44):** `STORAGE_TARGET_N_UPLOAD_LIMIT` caps the upload rate to a storage in kB/s (duplicacy `-limit-rate` for backups to the primary, shared by the services backing up at once; `-upload-limit-rate` for copies). `STORAGE_TARGET_N_COPY_WINDOW` (`01:00-06:00`, local time) holds a secondary's copy worker outside those hours: a copy running at the close ends and resumes when the window opens, status shows the worker waiting, `archiver_copy_held` reports it, a backup without the daemon skips that copy, and the recovery kit reaches that storage at a later run. Backups to the primary are never held.
- **A configuration reference and JSON schema generated from the code (ADRs 43, 44):** `docs/configuration.md` lists every setting with its default, accepted values and meaning, and every storage type's variables; `docs/archiver.schema.json` describes the same for editors and validators. A test fails when either is out of date or a setting the code accepts is missing.
- **A `-slim` image tag (ADR 41):** each release is also published as `:<version>-slim` (about 340 MB against 1.1 GB), with everything Archiver itself runs and none of the tools only hooks use; built, tested, signed and released alongside the full image. docs/installation.md, "Image Tags", says which tools each has.
- **Signed releases with an SBOM and provenance (ADR 40).** Release images are signed with cosign (verify with `cosign.pub` from this repository; see docs/installation.md, "Verifying Images") and carry an SBOM and a build provenance attestation. trivy scans each release and the newest one weekly, reporting without blocking.
- **Read-only status page (ADR 38):** `WEB_PORT` serves one page with backup health, each service's last backup, copy workers, maintenance, drills, open incidents and a log's last 200 lines, plus `/status.json`. No login of its own (a startup line warns): run it behind an authenticating reverse proxy.
- **Check-ins (ADR 37):** `CHECKIN_URL` is pinged after each successful backup run and its fail variant after a failed one (Uptime Kuma push URLs get `status=down`, others `/fail`); `STORAGE_TARGET_N_CHECKIN_URL` is pinged when that secondary is caught up or checked, and its fail variant when copies or its check fail.
- **Prometheus metrics (ADR 35):** `logs/archiver.prom` for node-exporter's textfile collector, rewritten after each backup and every minute by the daemon: backup health, each service's last backup (time, duration, result, revision, bytes uploaded), the copy workers, maintenance, drills and open incidents. `METRICS_PORT` serves the same on `/metrics`; nothing listens without it.
- **Storages are probed before use (ADR 34).** A quick read-only check before each backup, copy, check and prune: a primary that cannot be reached fails the backup at once with one PRIMARY DOWN notification and starts no service (also when it is lost mid-run), an unreachable secondary is skipped with one line, and maintenance goes on with the storages it can reach.
- **Backup health (ADR 32):** `archiver health --backups` says OK, DEGRADED or FAILING and why (exit 0, 1, 2) from each service's last backup, the copy workers and the open incidents; `archiver status` shows it first, and `archiver status --json` carries it with everything status shows. The healthcheck stays a liveness check.
- `archiver notify test` sends one message to every notification destination, saying which events it receives (ADR 36).
- **Restore preview and partial restores** (ADR 29): an interactive restore shows what it would add, replace and delete before restoring (skippable with `NO_PREVIEW=1`) and suggests another directory when the snapshot is a configured service's; `auto-restore` takes `DRY_RUN=1` to show that and restore nothing, and `RESTORE_PATHS` (also in the interactive advanced options) restores only the paths named.
- **`archiver doctor`** (ADR 30): one read-only pass over the configuration and secrets (keys decrypt and match, kit password, notifiers; `--notify` sends a test), every storage (reachable, opens with the password; a missing one is reported, never created), the container (capabilities, logs volume, free space, service directories, hooks) and freshness (newest revision per service per storage, copy workers, kit, envelope, last drill). Exit 1 on any failure.
- **Restore drills** (ADR 28): with `RESTORE_DRILL_SCHEDULE` set, Archiver restores each storage's newest revision of the next service in rotation (`RESTORE_DRILL_SERVICES`, `_STORAGES`, `_DIR`, `_EXCLUDE`) into a scratch directory, lets Duplicacy verify every chunk, checks the file count against the revision's listing, and deletes the copy. A failed drill notifies; `status` shows the last drill per service and storage; the healthcheck warns on a failed drill or none passing within twice the schedule's interval. `archiver drill [SERVICE] [STORAGE]` runs one now; `stop`, `pause` and `resume` act on drills.
- **`LOG_FORMAT=json`** prints the container's logs (`docker logs`) as one JSON object per line, with `time`, `level`, `service`, `log` (archiver, maintenance or copies) and `msg`, for log collectors such as Alloy or Loki. The default stays `text`, and the files in the logs volume are unchanged.
- **Apprise and ntfy** beside Pushover (ADR 36): `APPRISE_URL` (a secret, since it may carry basic auth) with optional `APPRISE_TAGS`, and `NTFY_URL` with an optional `ntfy_token` secret. `NOTIFY_ON` (`failures`, `problems`, `everything`) and per-destination overrides choose what each receives. A kind `APPRISE_TAGS` does not name is sent with the tag `all`, so it reaches every URL of the Apprise configuration (an Apprise API key given no tag notifies only its untagged URLs). An HTTP 424 from Apprise (some URL failed) is reported as a failed notification and not retried.
- **Hook tools in the image:** `btrfs-progs`, and Python 3 with the `lmdb` module, so a hook can take a read-only btrfs snapshot right before its service's backup and compact an LMDB index (such as Garage's) from it without starting a helper container. A btrfs snapshot needs the `SYS_ADMIN` capability, an opt-in docs/installation.md documents; Archiver itself still needs only `DAC_OVERRIDE` (and `CHOWN` and `FOWNER` to restore ownership). Also in 0.11.7.
- Every envelope block has a command that downloads the kit from any machine (`sftp` for SFTP, a self-contained `rclone copyto` line for the other types), and when Duplicacy cannot open a storage the error says whether its directory is missing or it cannot be reached. The B2 and S3 blocks gain the command too, so an envelope printed before this shows `OUT OF DATE` once: print it again.
- **Every Duplicacy storage type** (ADR 23): besides `local`, `sftp`, `b2` and `s3`, a target may be `sftpc`, `b2-custom`, `s3c`, `minio`, `minios`, `wasabi`, `azure`, `gcs`, `gcd` (Google Drive), `one`/`odb` (OneDrive), `dropbox`, `swift`, `webdav`/`webdav-http`, `smb`, `storj` or `fabric`, each with its own `STORAGE_TARGET_N_*` settings and secret files (docs/storage.md, "Storage types"). `init` asks for each type's settings, every type receives the recovery kit and has an envelope block, and checks default to weekly on file servers and consumer drives. Google Drive, OneDrive and Dropbox go through your own app, never duplicacy.com. B2 and S3 targets accept an optional `_PATH` inside the bucket. Existing configurations are unchanged.
- `archiver envelope` writes a printable break-glass page (PDF and HTML) with the recovery password, the decrypt command, and for each storage where the recovery kit sits a credential that can read it, as text and QR codes. A storage's optional break-glass credential (`STORAGE_TARGET_N_BREAKGLASS_*` secret files, for example a read-only B2 key) goes on the page instead of the backup credential, which is otherwise marked FULL ACCESS. `archiver envelope confirm` records what was printed; after each recovery-kit run, `archiver status` and healthcheck flag the page when something on it changes or a year has passed, with one notification.
- `RECOVERY_KIT_EXTRA_PATHS` puts more files in the recovery kit (under `extra/`): a runbook, restore helpers, git bundles. A missing path is reported as an error.
- The primary's prune leaves out revisions still in use: Duplicacy's own dry run decides what the retention policy deletes, and any revision a copy worker is copying or a restore is reading waits for the next prune instead of failing that copy or restore. Mirroring likewise keeps a revision a restore is reading from a secondary.
- Copy workers maintain their secondary storages. They mirror the primary's retention (deleting on each secondary the revisions the primary has pruned, with rails: only this deployment's snapshot IDs, never an ID's newest revision, nothing when the primary's listing fails, and a pass that would delete more than half of an ID's revisions is refused with a notification until `archiver mirror --allow-large`), run the exhaustive prune on `PRUNE_EXHAUSTIVE_FREQUENCY`, and check each secondary on its own interval (`STORAGE_TARGET_N_CHECK_INTERVAL`, `CHECK_INTERVAL`, default 1 day, 7 days for SFTP). `archiver mirror --dry-run` shows the next mirror pass. While workers run, maintenance keeps to the primary.
- Copy workers: on a schedule, each secondary storage has a worker that copies every revision it lacks, retries a failed copy after 1, 5 and 15 minutes and then every 30 minutes, and notifies once when the storage has been failing for 30 minutes, daily while it stays down, and once when it recovers. A backup no longer waits for copies, so a slow or unreachable offsite no longer delays the next backup or makes it fail. `archiver status` shows each storage's copy state, and `logs/copies.log` holds the workers' log. Without a schedule, backups still copy for themselves.
- `archiver migrate hooks` converts each service's `service-backup-settings.sh` into executable `pre-backup` and `post-backup` hooks and a `filters` file. The generated hooks call your existing functions, so they keep working unchanged.

### Removed
- **The bash implementation:** `archiver.sh` and `lib/` (all but the logo) are gone from the image. `docs/examples` (in the image at `/opt/archiver/examples`) now holds `pre-backup`, `post-backup`, `filters` and `post-restore` examples in place of `service-backup-settings.sh.example` and `restore-service.sh.example`.
- **The bash backup pipeline.** Every command runs in Go. A container whose services still hold `service-backup-settings.sh` refuses to start, naming them; convert them with `migrate hooks` as the container's command (`docker compose run --rm archiver migrate hooks`), which the entrypoint now accepts, and start again. `ARCHIVER_PIPELINE` is gone, and a restored `service-backup-settings.sh` in a configured service directory is always migrated. `archiver help` exits 0.
- **Bundles are no longer read.** A container that finds a mounted `bundle.tar.enc`, a `config.sh`, a `bundle_password` secret or `BUNDLE_PASSWORD` in its environment refuses to start and prints the conversion: one `docker run` of the 0.11 image (`run migrate`, from 0.11.4) writes the same configuration as `archiver.env` plus secret files, keeping snapshot IDs, storages and keys. `archiver bundle export`, `bundle import` and `migrate` are removed (`migrate hooks` stays), `init` writes env-native materials only, and the configuration is read from environment variables and secret files alone. See docs/upgrading.md, "Upgrading from a bundle".

### Security
- **Duplicacy's Go dependencies updated** (`build/duplicacy/dependencies.patch`): `golang.org/x/crypto`, `net`, `text` and `oauth2` move from their 2023 releases to the newest, fixing known vulnerabilities in the SSH client its SFTP storages use and in HTTP/2; Duplicacy now builds with Go 1.26's defaults (TLS 1.2 or newer, among others). Each patch in `build/duplicacy/` now says at its top what it changes, why and which test proves it, and `build/duplicacy/series` gives the order the build applies them in.
- **Base image Debian 13.7 (`trixie-20261005-slim`):** the image was on 13.3 from January, whose packages had 72 known HIGH or CRITICAL vulnerabilities fixed since; Renovate now proposes new dated Debian tags, which it could not parse before.
- **Final security audit (ADR 42) fixes.** Run records on the logs volume are trusted only as far as the configuration agrees: an interrupted backup's catch-up acts on configured service directories alone, with the snapshot ID derived as a backup derives it (a forged record could make it delete any directory or run a hook from anywhere), and a drill deletes leftovers only inside `RESTORE_DRILL_DIR`. State files are written through temporary files with random names, never a fixed `.tmp` a planted link could redirect, in Archiver and in the Duplicacy resume patch. The status page reads a log only inside the logs directory and only a regular file, at most 512 KiB of it (a planted link could have shown a secret, a FIFO hung the daemon). A future-dated send claim no longer silences alerts. Migrating a restored `service-backup-settings.sh` holds it to the hook rule (nobody else may be able to change it), and does not run it at all with `HOOKS_DIR` set; the generated hooks are refused when the old settings file they source (from the service directory, also with `HOOKS_DIR`) could be changed by others. A restore hook is killed if Archiver dies mid-restore, instead of running on without the restore lock (what it started in the background runs on, as before). In CI, registry and API tokens no longer appear on any command line (skopeo reads an auth file, trivy and curl read the environment or a private file, git pushes take their header from the environment).
- **A restore never writes through a symbolic link already in its destination.** Duplicacy wrote a snapshot's files through an existing link to a directory, and into an existing link to a file, so whoever could write the destination chose where restored files landed. A Duplicacy patch (`build/duplicacy/restore-links.patch`) now replaces such a link with the snapshot's directory or file when overwriting (`OVERWRITE`, or yes to overwrite in `archiver restore`), stops the restore otherwise, and does not restore a file below a linked directory outside the restored paths. The warning before a restore says so. Someone changing the destination during the restore is not guarded against; docs/restore.md says to restore where nothing else writes meanwhile.
- **Hooks someone other than their owner could change are refused, and Duplicacy's own scripts never run** (ADR 45). Hooks run as root: a `pre-backup`, `post-backup`, `post-restore` or `restore-service.sh` that is writable by group or others, or sits below a directory that is (sticky ones like `/tmp` excepted), now fails its service with an error naming the fix (`chmod go-w`); every duplicacy command runs with `-no-script`, so a `.duplicacy/scripts/pre-backup` planted in a service's repository no longer runs with every storage credential. New `HOOKS_DIR` keeps hooks outside the backed-up data. **Upgrade:** a deployment whose service directories or hooks are group-writable (a `UMASK=002` setup) must `chmod go-w` them, or move the hooks to `HOOKS_DIR`.
- **Raw secret environment variables are removed at start,** not just ignored: tar, openssl, rclone, ssh and every later archiver process no longer inherit a `STORAGE_PASSWORD` (or any other secret) set as a plain variable. The warning still names each one.
- **Storage settings with a control character are refused.** A newline in `SFTP_PATH` (or any other storage setting) reached the sftp batch the kit upload writes, where `!` lines run local commands.
- **Token copies under `logs/.tokens` are written as new 0600 files renamed into place,** so a symlink or readable file planted at the path never receives the token, and a directory others can write is refused.
- **`RECOVERY_KIT_EXTRA_PATHS` copies only regular files and directories:** a link to a device (`/dev/zero`) or a FIFO no longer fills the disk or blocks the kit, and a directory linked into itself is skipped.
- **The envelope's rclone fetch commands pass credentials in `RCLONE_CONFIG_KIT_*` variables** instead of on rclone's command line, where other users of the machine could read them from the process list.
- **A restore warns about links in its destination that lead outside it.** Duplicacy writes a snapshot's files through an existing symlinked directory rather than replacing it, so files can land in another service's directory; each such link is named before the restore starts.
- **Kit placement on local storage no longer follows symlinks.** Setting the kit's owner and mode went through a link, so a user who owns the storage directory could swap one in after the upload and take ownership of the secrets or keys; the kit is now adjusted through a descriptor opened without following links.
- The Pushover API token and user key no longer appear on `curl`'s command line, where any process in the container could read them from `/proc`. They now reach `curl` on stdin, like every other secret.

### Changed
- **A service's `filters` file is read after its `pre-backup` hook,** so the hook can choose what that run backs up (a snapshot it has just taken). `archiver migrate hooks` warns when a settings file changes `DUPLICACY_FILTERS_PATTERNS` while a backup runs, which `filters` alone cannot carry; the upgrade guide also covers settings files mounted read-only and scripts that sourced the old bash libraries.
- **The documentation is split into guides (ADR 43):** the README is an overview, a diagram of how a backup flows and a quick start; installation, configuring, storage, hooks, restoring, disaster recovery, maintenance, monitoring, commands and upgrading each have a page under `docs/`, with an "Upgrading to 1.0" checklist. A test fails on any broken link or anchor in them.
- **The recovery kit's RECREATE.txt lists each service's directory,** so `archiver recover` restores exactly those services to where they were and reports any it cannot find. The kit changes with it: every deployment uploads its kit once after upgrading, and again when its set of services changes.
- **Notifications are one per incident (ADRs 33, 36).** A failed backup, maintenance or kit sends one message with its errors when it ends, instead of one per ERROR line; a storage down, a failed check, a refused mirror or a failed drill is one alert. An ongoing incident repeats every `ALERT_REPEAT_INTERVAL` (default 24h, `0` never; the copy workers' fixed daily "Storage Still Down" is gone), and one recovery notice follows when it clears.
- **Routine notifications are opt-in:** with the default `NOTIFY_ON=failures`, "Backup Complete", "Maintenance Complete" and pause, resume and stop notices are no longer sent. Set `NOTIFY_ON=everything` (or `PUSHOVER_NOTIFY_ON=everything`) to keep receiving them.
- With copy workers running, a backup no longer contacts secondary storages at all. It used to register a new or changed secondary in each service's repository (waiting up to 5 minutes on an unreachable one); the workers and maintenance register storages in repositories of their own.
- **Services back up two at a time** by default (`BACKUP_PARALLELISM`, default 2), each with its own hooks, so one slow service no longer holds up the rest. Set `BACKUP_PARALLELISM=1` to keep backing them up one after another, in order, for example when one service's hook depends on another's having finished.
- The recovery kit is placed on every storage through a bundled, checksum-pinned `rclone` (ADR 24), replacing the per-type `curl` and `sftp` uploads. The kit, its name and its permissions on local and SFTP storages are unchanged, so existing kits stay current. The kit is now placed only beside an existing storage (its Duplicacy `config` must be there), so an unmounted path or a mistyped bucket fails instead of receiving a stray kit. SFTP host keys are trusted on first use, as before.
- Duplicacy is built from its pinned 3.2.5 source with one patch (ADR 26) instead of the released binary: a Dropbox storage can refresh its token through your own Dropbox app (Duplicacy settings `dropbox_client_id` / `dropbox_client_secret`, as for OneDrive) rather than duplicacy.com. Nothing else changes: same version, same storages and snapshots.
- The container's entrypoint is now `archiver entrypoint` (Go) under `tini`, which reaps processes that hooks leave behind and passes `docker stop` on. Start-up checks and messages, `init`, `run <command>`, log forwarding to `docker logs`, and the graceful stop on SIGTERM are unchanged; `/usr/local/bin/docker-entrypoint.sh` is gone, so an `entrypoint:` override naming it must drop it.
- `archiver envelope` and `envelope confirm`, and the envelope check after each recovery-kit refresh, now run in Go. The page, its fingerprint and both files are byte-for-byte what they were, so an envelope already confirmed printed stays current.
- `archiver init` now runs in Go, with the same questions and the same env-native materials (the RSA key is generated by `openssl` as before: PKCS#1, AES-256 encrypted with the generated passphrase). The passphrase reaches `openssl` on a file descriptor instead of through `expect`, which is no longer in the image. A yes/no answer is now read as a line.
- The recovery kit (`archiver recovery-kit [force]` and the kit step after each backup) now runs in Go. The kit holds the same files, records the same state, and decrypts with the same `openssl` command; existing kits are recognized as current, so nothing is re-uploaded.
- `archiver restore`, `auto-restore`, `auto-restore-all` and `snapshot-exists` now run in Go, with the same environment variables, prompts and exit codes. The restore hook is now an executable `post-restore` that receives `ARCHIVER_SERVICE`, `ARCHIVER_SERVICE_DIR`, `ARCHIVER_SNAPSHOT_ID`, `ARCHIVER_RESTORE_REVISION` and `ARCHIVER_RESTORE_STORAGE`; a `restore-service.sh` still runs when there is no `post-restore`. Restore hooks no longer receive storage credentials. A failing restore hook now makes `auto-restore` exit 1 instead of the hook's own exit code, which could read as 2 (unreachable) or 3 (busy). A restored `service-backup-settings.sh` in a configured service directory is migrated to executable hooks.
- `archiver maintenance` now runs in Go. Checks, prunes, the exhaustive schedule, the maintenance record, log lines, stop, notifications and exit codes behave as before.
- `archiver backup` now runs in Go. Hooks are executables that receive `ARCHIVER_SERVICE`, `ARCHIVER_SERVICE_DIR`, `ARCHIVER_SNAPSHOT_ID`, `ARCHIVER_STATE_DIR` and, for `post-backup`, `ARCHIVER_BACKUP_RESULT`; filters live in a plain `filters` file. Logs, lock file, stop, pause, resume, status, exit codes and notifications behave as before.
- Scheduled runs are started by `archiver daemon` instead of supercronic, which is no longer in the image. Schedules are read by the same parser, so every `BACKUP_SCHEDULE` and `MAINTENANCE_SCHEDULE` keeps its meaning, a run still never overlaps itself, and a run that overruns its next slot still skips it. A schedule that can never fire (such as `0 0 30 2 *`) now fails container start instead of being accepted. `docker logs` shows `archiver daemon:` lines with each next run time and each run's exit status in place of supercronic's, and `/tmp/archiver.crontab` no longer exists.
- `archiver status`, `archiver healthcheck`, and `archiver logs` now run in Go instead of bash. `status` and `healthcheck` print exactly what they did before, with the same exit codes; `logs` shows the same log without `tail`'s `==> file <==` headers. They only read the state the bash backup and maintenance pipelines keep.
- `archiver` is now a small Go program, the first step of the v1 rewrite. For now it runs the same bash commands as before, so every command, flag, exit code, and output is unchanged; scheduled runs, `docker stop`, and `init` go through it too. `archiver init` also works inside a running container.

### Fixed
- **Maintenance run on its own (without the copy workers) leaves secondary revisions in use alone:** it pruned secondary storages directly, so a restore or drill reading one could lose the revision under it; it now takes deletions from a dry run and skips revisions in use, as the primary's prune does.
- **SFTP host keys are remembered (security):** every repository Archiver uses, including those made for one restore, drill or check, now checks an SFTP server's key against one record on the logs volume (`logs/.ssh/`), and the recovery kit's known_hosts lives there too instead of in the container's home. Before, a restore or a check trusted whatever key answered, and every container recreation trusted afresh, so someone on the network path could impersonate the server. Keys pinned by existing repositories are carried into the record at container start, and a repository pinning a different key for a server is refused, not overwritten. Duplicacy is built with `build/duplicacy/host-keys-append.patch` so processes sharing the record append to it instead of overwriting each other's keys.
- **HOOKS_DIR is honored everywhere (security):** `archiver migrate hooks` no longer runs a service directory's `service-backup-settings.sh` when `HOOKS_DIR` is set unless that directory is named, the start-up and backup refusals then say to remove the file, and `archiver recover` without `--hook` never runs a restored one. Before, a service directory's owner could get a file run as root through either.
- **The status page and `/metrics` answer only to their own names (security):** a request addressed to a name other than an IP address, `localhost`, the container's hostname or one listed in the new `WEB_ALLOWED_HOSTS` is refused with `421`, so a web page can no longer rebind its name to Archiver and read them through a visitor's browser. If you reach either by name, list it.
- **The recovery kit's owner and mode are set only on the file just written (security):** on local storage, a hard link planted at the kit's name could make Archiver change another file's owner and mode.
- **OneDrive token copies are used only from a directory Archiver owns (security):** a `logs/.tokens` that someone with write access to the logs volume put in place is no longer written to or read from.
- **A restore that deletes extra files no longer deletes through a symbolic link (security):** Duplicacy's listing follows a link at the top of the destination, so with `DELETE_EXTRA` (or the interactive delete) a link a service's owner planted could make the restore delete another directory's files as root. Now the link itself is deleted and what it points to is kept (restore-links.patch).
- **A service directory's owner can no longer steer a backup through its `.duplicacy`.** Each service's Duplicacy repository (preferences, filters, cache, resume point, SFTP `known_hosts`) now lives in `logs/.service-repos/<snapshot id>-<hash of the directory>/` (one per service directory, so two with the same name never share one), an owner-only directory Archiver refuses to use if anyone else could have changed it, and points at the service directory from there; restores and drills likewise run from a scratch repository outside their destination. Before, the root backup followed whatever repository configuration it found in the service directory, carried on after a failed `duplicacy init`, and could be made to copy any file into the service directory through a planted link; maintenance took fossil collections from there for a root prune. A failed init now fails that service's backup, and maintenance takes the collections earlier versions left only from a repository Archiver itself owns, never through a link. **Upgrade:** snapshot IDs and storages are unchanged; the first backup after the upgrade rebuilds the cache (and an interrupted backup's resume point from an older version is not used). The old `.duplicacy` in each service directory is no longer read or backed up, and can be deleted once maintenance has run once.
- **A Google Drive shared drive works by its ID**, as `GCD_DRIVE` asks: Duplicacy 3.2.5 looked a shared drive up only by name and refused the ID its URL shows, while the recovery kit takes only the ID, so neither worked end to end (patched in the Duplicacy build; a name still works for Duplicacy).
- **A storage that cannot be opened is no longer blamed on a missing directory** on types where Duplicacy creates the directory itself (all but SFTP, WebDAV, SMB, File Fabric, OneDrive and Azure's container); Duplicacy's own error is shown instead.
- **`STORJ_SATELLITE` says what a private satellite needs:** `nodeid@host:port` (`host:port` works only for Storj's public satellites), and the bucket must exist first.
- A `SERVICE_DIRECTORIES` pattern holding `[[:]` crashed Archiver; it is now taken literally. An interval of over about 106,000 days (`CHECK_INTERVAL=110000d`) wrapped negative and was accepted; it is now refused. Both found by fuzzing (ADR 39).
- `archiver init` fails if it cannot make the generated private keys and `archiver.env` owner-only, instead of carrying on.
- **Maintenance no longer ends with "Maintenance completed successfully" after a failed check or prune;** its summary counts the errors, as the backup's does.
- **A failed storage check names every damaged revision** ("damaged revisions: nas-app revision 12, ...") in the log and the notification, for maintenance and for the copy workers' checks (`check -persist`).
- **An unwritable log (a full logs volume) now notifies,** once a run; before, every line failed silently apart from stdout.
- A restore that initializes a storage (connecting to one a backup or copy is creating at the same moment) now takes the same storage-creation lock they do, so the two can no longer write different storage configurations.
- A backup no longer starts while a restore into a service directory is running (the restore hook included); it is skipped with a notification, since it would have saved the directory half-restored. A restore already refused to start during a backup.
- A notification that fails on a network error, a rate limit or a Pushover server error is retried twice (after 5 and 10 seconds) instead of being lost, and only a refusal such as bad credentials still says to check the Pushover secrets.
- Maintenance runs from a repository of its own in `logs/.maintenance-repo/` instead of the first service directory with a repository, so adding a service that sorts first no longer strands the pending fossil collections of earlier prunes (their chunks waited for the next exhaustive prune). The first run takes over the collections service repositories hold, and maintenance no longer needs a backup to have run first.
- A backup that had errors no longer ends its session summary with "Backup completed successfully" (it gives the error count), and "Primary storage verified" is logged only when the verification passed.
- `archiver pause` now freezes everything a backup runs, including a hook's own programs (a dump, a `docker exec`), and nothing new starts until `archiver resume`. It used to stop only the programs running at that instant, so a pause landing between two steps let the next one run unpaused. `archiver stop` on the Go pipeline lets the backup stop itself, running its post-backup hooks and reporting its real error count; it used to end it from outside during copies and report no errors.
- `archiver restore`, `migrate`, `bundle export`/`import`, `stop`, `pause`, `resume` and `logs` now exit with their command's status. A failure, such as a restore that could not run, used to exit 0.
- Ctrl+C now ends `archiver logs` at once. It used to leave the viewer running when attached with `docker exec -it`.

### Dependencies

- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 97772f3
- chore(deps): update golang:1.27.2-trixie docker digest to 4766793
- chore(deps): every pinned image, action and download at its newest version or digest (postgres 18 keeps its data at /var/lib/postgresql)
- chore(deps): base image Debian trixie-20261005-slim (13.7; 72 fixable HIGH/CRITICAL vulnerabilities in 13.3), and a Renovate rule so dated Debian tags get proposed
- chore(deps): update ghcr.io/sigstore/cosign/cosign docker tag to v3.0.6
- chore(deps): update aquasec/trivy docker tag to v0.69.3
- chore(deps): update dependency rclone/rclone to v1.75.2
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to e5d5d28
- chore(deps): update golang docker tag to v1.27.2
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 92e2b4f
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 35f65ee
- chore(deps): update golang:1.27.1-trixie docker digest to 8f58fd6
- chore(deps): update golang:1.27.1-trixie docker digest to 0982f93
- chore(deps): update golang:1.27.1-trixie docker digest to 9d41bc0
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 966b7d7
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to dcb4735
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 249b92d
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 8482f70
- chore(deps): update golang:1.27.1-trixie docker digest to 3b77fc6
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 3a14eeb

## [0.11.2] - 2026-09-29

### Fixed
- A backup that is refused because the previous run still holds the lock now sends a notification with the running backup's PID, stage, and start time. A scheduled backup could be skipped this way when offsite copies ran past the next scheduled start, and the only trace was a line in `docker logs`.

## [0.11.1] - 2026-09-29

### Security
- Hooks no longer inherit storage credentials. The storage password, the RSA passphrase, and B2/S3 keys that are exported for Duplicacy used to stay in the environment of every post-backup hook and of every pre-backup hook after the first service, so any program a hook started could read them. They are now withheld from hooks and still reach Duplicacy.

### Fixed
- A restore in a container without the `CHOWN` or `FOWNER` capability now completes, with restored files owned by root, as its warning already said. It used to abort at the first file not owned by root, so a disaster-recovery restore from a minimal container failed.
- A stopped backup now exits non-zero. A stop that landed while a service's hooks were running could end the run with exit 0 because the stop handler was killed by its own signal. Copies and prune were already skipped.
- A stopped maintenance run now exits non-zero instead of 0.
- The recovery kit is now named after the same host as the snapshot IDs, so an inherited `HOSTNAME` (a Kubernetes Job's stable name) wins over the pod's kernel hostname. Each Job run used to leave a kit under a new name. Kits left under old pod names can be deleted.
- Pull skopeo for the publish steps through the NAS image mirror, which keeps every quay.io/skopeo digest it has served. quay garbage-collects a tag's previous digest when it re-pushes the tag, so a direct pin could 404 and fail a publish after its release tag was cut.

### Dependencies

- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to a45bb18
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 3f6fe53

## [0.11.0] - 2026-09-27

### Security
- Storage credentials (the storage password, the RSA passphrase, and B2/S3 keys) are no longer written in plaintext to `.duplicacy/preferences` inside every backed-up service directory and every restore destination, and no longer passed on a `duplicacy set` command line that any process could read from `/proc`. They now reach Duplicacy only through its `DUPLICACY_<NAME>_*` environment variables. Service directories are rewritten without them on the next backup. A directory restored by an older version keeps its old `.duplicacy/preferences` until you delete it, so delete it.
- Image builds now verify every downloaded binary (Duplicacy, supercronic, and the docker CLI) against a pinned SHA-256 for each architecture instead of trusting HTTPS alone, so a replaced release asset fails the build.

### Fixed
- The post-backup hook now runs whenever the pre-backup hook ran, including after a failed backup and after a stop (`archiver stop` or `docker stop`) that lands mid-backup. Both cases used to skip it, leaving whatever the pre-backup hook had stopped (a database, a stack) stopped. Once a stop is requested, no further service's pre-backup hook starts.
- A `SERVICE_DIRECTORIES` entry that matches no directory now logs an error and fails the run instead of being dropped silently, and a path containing a space is no longer split into two paths that do not exist. A directory whose name cannot form a Duplicacy snapshot ID (only letters, digits, `_` and `-` are allowed) is reported with a clear error before its hooks run. Runs that used to skip such a directory without a word now exit non-zero until the entry is fixed.
- Hook exit codes now count. A pre-backup function that returns non-zero (a database dump that failed) skips that service's backup for the run, so its newest revision stays the last good one instead of one auto-restore would pick with a broken dump inside; the run reports an error and every other service still backs up. It used to be ignored, and the run reported success. A non-zero post-backup function is reported as an error, and a `service-backup-settings.sh` with a syntax error is an error that skips its service instead of silently backing it up with no hooks. Hooks that deliberately swallow a failure (log a warning and return 0) behave exactly as before.
- The README's Kubernetes CronJob example now sets a stable pod `hostname`. Without it, every Job run backed up under a new snapshot ID.

### Dependencies

- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 064d2ce
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to 6cc6b50
- chore(deps): update quay.io/skopeo/stable:v1.22.3 docker digest to ffc4a6b
- chore(deps): update quay.io/skopeo/stable docker tag to v1.22.3
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 2b7d76d
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 0d85390
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 3dba657
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 0b7500a
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 545723e
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 3af38d0
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to b9ca6a5
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to db41084
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to e5d9c4a
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 8d25aab
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 9fb5c29
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 2a0046b
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to b7659e5
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to b1e0c6c
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 0f75798
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 4fcfc74
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to be235f6
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 11203e8
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 17da3ac
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 64ac45c
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 02053f3
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 8870d39

## [0.10.5] - 2026-08-17

### Fixed
- The recovery kit still landed unreadable to a mirror/backup user on an ACL-backed share (e.g. a Synology volume) after 0.10.4: the staged copy did inherit the destination directory's ACL, and the `chmod` that stamps the kit with the storage's own mode then discarded it. On such a share the ACL *is* the access model — from inside the container every file in the store reads as a plain owner-only mode with no ACL visible at all — so the kit was chmod'ed to the mode it already carried, lost the inherited ACL for nothing, and verified clean because its mode still equalled that of the storage's `config`. The kit is now chmod'ed only when that would actually change its mode, so a placement already matching the storage keeps whatever access the directory granted it. The placement-scheme version is bumped, so existing deployments re-place their already-placed kit once on the first backup (or `archiver recovery-kit`) run after upgrade — no `recovery-kit force` needed.

### Dependencies

- chore(deps): update dependency aptible/supercronic to v0.2.49

## [0.10.4] - 2026-08-11

### Fixed
- The recovery kit is now staged beside its destination and renamed over the live kit only after it verifies byte-for-byte, so a failed or truncated copy can never leave a storage target without a kit. The staged file is also a **fresh inode**, so it inherits the destination directory's ACLs — the previous in-place overwrite reused the original inode and its owner-only ACL state indefinitely, which is how a kit stayed unreadable to a mirror/backup user on an ACL-backed share (e.g. a Synology volume) even after 0.10.2 and 0.10.3 matched its POSIX mode from the storage's `config`. A placement that ends up less readable than that `config` is no longer recorded as uploaded: it is reported and re-placed on the next run rather than frozen as up to date, which is what previously let a single bad placement persist silently until someone ran `recovery-kit force`. SFTP uploads now read the mode back after their best-effort `chmod` and are held to the same check. The placement-scheme version is bumped, so existing deployments re-place their already-placed kit once on the first backup (or `archiver recovery-kit`) run after upgrade — no `recovery-kit force` needed.

### Dependencies

- chore(deps): update docker/login-action action to v4.5.2
- chore(deps): update dependency aptible/supercronic to v0.2.48
- chore(deps): update docker/login-action action to v4.5.1
- chore(deps): update bats/bats docker tag to v1.14.0

## [0.10.3] - 2026-07-24

### Fixed
- The recovery-kit permissions change in 0.10.2 only took effect on **local** storage targets; on **SFTP** targets the kit was still placed with the connecting user's umask, so where that user's umask is restrictive (e.g. `server` with `077`) the kit landed owner-only and a separate mirror/backup user still could not read it — the very outlier 0.10.2 set out to eliminate. The SFTP upload now reads the mode of the storage's own `config` file and applies it to the kit and its README with a best-effort `chmod` after upload (a server that forbids `SETSTAT` still yields a successful upload), matching what the local path already does. The placement-scheme version is bumped again, so existing deployments re-stamp their already-placed kit once on the first backup (or `archiver recovery-kit`) run after upgrade — no `recovery-kit force` needed.

## [0.10.2] - 2026-07-22

### Changed
- The automatic recovery kit is no longer written as a locked-down `root:600` file. It is already encrypted and lives inside the datastore, so on local and SFTP storage targets it now takes the same ownership and permissions as that storage's own Duplicacy files (matched from the storage's `config` file on local targets; inherited from the connecting user's umask on SFTP) rather than being a permissions outlier a backup or mirror user cannot read. Object-store targets (B2/S3) are unaffected — they have no POSIX permissions. Existing deployments correct their already-placed kit automatically on the first backup (or `archiver recovery-kit`) run after upgrade: the kit's placement-scheme version is folded into the change-detection fingerprint, so the one-time re-stamp fires even though the kit content is unchanged — no `recovery-kit force` needed.

### Dependencies

- chore(deps): update actions/checkout action to v7.0.1
- chore(deps): update dependency moby/moby to v29.6.2

## [0.10.1] - 2026-07-12

### Changed
- The backup and maintenance pipelines no longer serialize on per-storage locks — they run concurrently, relying on Duplicacy's own lock-free design. Its two-step fossil collection makes a non-exclusive `check`/`prune` safe alongside a `copy` reading or writing the same storage (verified against the Duplicacy v3.2.5 source: a copy reads a mid-prune fossil via a `.fsl` fallback and writes the destination snapshot last, so a concurrent non-exclusive prune can at worst make a copy abort loudly — never corrupt a storage, delete referenced data, or leave a partial secondary). The practical win: maintenance now runs on its own schedule without waiting for an in-progress copy to finish (previously a copy held the primary storage for its whole duration, so maintenance serialized behind it), and a copy never waits on maintenance. A copy leg that loses that rare race is retried once automatically before being reported as an error. The per-storage lock files (`/var/lock/archiver-storage-*`) and their healthcheck reporting are removed. Note: this relies on the maintenance pipeline never using `prune -exclusive` (it uses non-exclusive prune, and `-exhaustive` — which is safe — never implies `-exclusive`).

## [0.10.0] - 2026-07-12

### Breaking
- **Backups and maintenance are now two independent pipelines.** The backup run is hooks → backup → copies, nothing else; storage check and prune moved to a separate maintenance pipeline with its own schedule, lock, and log (`maintenance.log`). Nightly-cost consequence: the multi-hour storage-wide chunk listings that used to run inside every backup (check on every storage plus `prune -exhaustive` on every storage — up to three full sftp/B2 enumerations per storage per night) are gone from the backup path entirely; secondaries are verified by the copy itself (its destination enumeration re-uploads anything missing, healing instead of just reporting). The two pipelines coordinate through per-storage locks, so a check/prune never overlaps a copy on the same storage (the copy-vs-prune concurrency duplicacy does not document as safe is excluded structurally); the waiting side logs who holds the storage. A maintenance overrun can never delay the next backup.
- **`CRON_SCHEDULE` was renamed to `BACKUP_SCHEDULE`**, and the new `MAINTENANCE_SCHEDULE` drives the maintenance pipeline (unset = maintenance only runs via `archiver maintenance`). A container started with `CRON_SCHEDULE` set fails fast with a rename message — silently ignoring it would mean no scheduled backups. The scheduled crontab now invokes the synchronous verbs (`archiver backup` / `archiver maintenance`), so supercronic sees real job durations and adds its own overlap-skip on top of the pipeline locks. A scheduled deployment without `MAINTENANCE_SCHEDULE` gets a prominent startup warning, and healthcheck warns when any storage has gone more than 8 days without a successful check or prune.
- **`ROTATE_BACKUPS` was renamed to `PRUNE_BACKUPS`** (old name still translated silently for old bundle configs, with a startup warning when set as an env var), joined by `CHECK_BACKUPS` (default true) so shared-storage deployments can disable either phase independently, and `PRUNE_EXHAUSTIVE_FREQUENCY` (off/daily/weekly/monthly, default monthly): the expensive `-exhaustive` chunk-listing garbage collection now runs on its own interval per storage instead of on every prune, tracked in a state file and fired belatedly at the next maintenance run if the schedule is sparser than the frequency. `archiver maintenance exhaustive` forces it.
- **`archiver start` and `archiver restart` were removed** (they error with guidance): `archiver backup --detach` is the background form, with the visible already-running refusal. The `prune|retain` arguments to `backup` were removed likewise. `archiver stop` takes a target: `backup`, `maintenance`, or `all` (default).

### Added
- `archiver maintenance [exhaustive]` — the maintenance pipeline verb: per storage, `check -all -fossils -resurrect` (when `CHECK_BACKUPS`) then `prune -all` with the retention policy (when `PRUNE_BACKUPS`), recording per-storage last-success timestamps that `archiver status` displays and healthcheck monitors. Also available to external schedulers as `run maintenance` (synchronous, exit code propagates).
- **Secondary copies now run in parallel.** Each `duplicacy copy` to a secondary is launched concurrently (still direct children, so pause/stop keep working); on an upload-capped link one storage's bandwidth-free destination enumeration overlaps another's upload, so the copy phase approaches max(legs) instead of sum(legs).
- Phase durations in the logs: each service backup, each copy, and each check/prune logs how long it took, so slow nights are diagnosable from the summary instead of by archaeology.

### Deprecated
- Bundle mode remains supported through 0.10.x.

### Fixed
- `archiver backup --detach` (the background form, formerly `archiver start`) now refuses visibly when a backup is already running (non-zero exit and the same "A backup is already running (PID …)" message the synchronous path prints). Previously the dispatcher backgrounded `main.sh` with its output discarded and printed the success line unconditionally, so a refused start looked like a successful one. A stale lock (dead PID) still starts normally.
- The copy phase now holds the primary storage's lock (as source) for its whole duration, not just each destination's lock, so a maintenance prune can no longer fossilize chunks a concurrent copy is still reading from the primary — closing the one copy-vs-prune overlap the per-storage locks had left open.
- The container clears any leftover pipeline lock and stop-flag files at startup, so a lock left by an unclean prior shutdown can neither fake a live holder (which would refuse every scheduled backup after a PID recycle) nor abort the first backup via a stale stop flag. A stale pipeline lock now reports as a healthcheck warning (self-healing, reaped on the next run) rather than flipping the container UNHEALTHY.

### Dependencies

- chore(deps): update docker/login-action action to v4.4.0

## [0.9.2] - 2026-07-11

### Added
- Automatic recovery kit: with the `recovery_password` secret present (at `/run/secrets/recovery_password` or via `RECOVERY_PASSWORD_FILE`), after each backup archiver assembles a kit holding the full effective configuration (every non-secret setting, every secret, and the keys — exactly what `archiver migrate` emits), generated recreation notes (`RECREATE.txt`: hostname, schedule, every container path that needs a mount, required capabilities), and the deployment manifests when mounted read-only at `/opt/archiver/deployment` (a compose bind, a Kubernetes ConfigMap — e.g. a kustomize `configMapGenerator` under Flux/Argo — or a NixOS bind; captured verbatim), encrypts it to that password (AES-256, pbkdf2), and uploads it as a plain file beside the duplicacy data on every storage target (`archiver-recovery-kit-<hostname>.tar.enc` plus a companion README with the decrypt command). `archiver init` now generates the recovery password, includes it in the emitted materials, and displays it once for the user's password manager, and the shipped compose template mounts both the secret and its own `compose.yaml` — so new deployments maintain a kit by default; existing deployments enable it with `openssl rand -base64 24 > secrets/recovery_password` plus a `secrets:` entry (`archiver migrate` prints this hint when unconfigured). Disaster recovery needs only one reachable storage location — even just a provider web UI — plus the single recovery password: `openssl enc -d -aes-256-cbc -pbkdf2 -in <file> | tar -xvf -` on any machine yields `archiver.env` + `secrets/` + `RECREATE.txt` (+ `deployment/`), everything required to recreate the deployment (the recovery password itself is included, so the recreated deployment maintains its kit immediately). The kit is re-uploaded only when its content actually changes or a target is missing it; the fingerprint deliberately ignores runtime state (for example the `prune|retain` rotation override), so an unchanged config is a nightly no-op. `archiver recovery-kit` pushes on demand and `archiver recovery-kit force` re-pushes everywhere. Upload failures are logged and notified but never fail the backup, and failed targets are retried on the next run. The recovery password must be at least 8 characters and differ from `STORAGE_PASSWORD` (it is the only thing protecting the kit at rest, and the kit contains the storage password). Unlike the bundle, the kit is write-only: nothing at runtime ever reads it back, so it is never a boot dependency.
- The shipped compose template now consumes the emitted `archiver.env` directly via `env_file:` instead of inlining values — nothing to transcribe at setup or recovery, and the file holds no secrets so it can be committed to git alongside the compose file (inlining under `environment:` remains equivalent).

### Fixed
- Removed the `/opt/archiver/bundle` entry from the image's `VOLUME` declaration. Docker Compose carries the previous container's mount over for image-declared volume paths when recreating, so converting a bundle-mode deployment to env-native with `up --force-recreate` inherited the old bundle mount and crash-looped on the bundle-without-password fail-fast. Until you run an image with this fix, convert with `docker compose down && docker compose up -d` instead. Env-native containers also no longer accumulate a useless anonymous volume at that path.

### Dependencies

- chore(deps): update actions/checkout action to v7
- chore(deps): update docker/setup-qemu-action action to v4.2.0
- chore(deps): update bats/bats docker tag to v1.13.0
- chore(deps): update dependency moby/moby to v29.6.1
- chore(deps): update docker/setup-buildx-action action to v4.2.0
- chore(deps): update docker/metadata-action action to v6.2.0
- chore(deps): update docker/build-push-action action to v7.3.0

## [0.9.1] - 2026-07-10

### Changed
- `archiver init` now writes its output (the `env-native/` materials and the escrow `bundle.tar.enc`) to a neutral `/opt/archiver/setup` directory — mount that for init (`-v ./archiver-setup:/opt/archiver/setup`). Bundle-mode deployments still mount the bundle at `/opt/archiver/bundle` at run time; only the init output location moved, so the primary setup flow is no longer branded by the transitional bundle path. init also no longer claims the bundle is required to run Archiver (it is the disaster-recovery escrow).
- Image-build robustness: the three binary downloads (duplicacy, docker-cli, supercronic) retry on transient network errors instead of failing the whole build on a single reset, and the docker-cli archive is downloaded to a file before extraction.

## [0.9.0] - 2026-07-10

### Breaking
- **`BUNDLE_PASSWORD` is no longer read from the environment and must be provided as a file** (a Docker or Kubernetes secret). Every existing deployment that passes it via `environment:` or `env_file` must migrate before upgrading: write the password to a file, mount it at `/run/secrets/bundle_password` (a Docker Compose or Swarm `secrets:` entry named `bundle_password` lands there automatically — see the `secrets:` block in the repo's `compose.yaml`), or point `BUNDLE_PASSWORD_FILE` at another path, and remove `BUNDLE_PASSWORD` from the environment. A container that still has it set fails fast at startup with this migration message rather than silently ignoring it (which would otherwise drop a bundle deployment into env-native mode and fail later with a confusing "no bundle" error). Why: the bundle password decrypts the entire bundle, including the RSA private key, and an environment variable leaks through `docker inspect` and `/proc`.

### Added
- Env-native configuration as a dual-mode alternative to the encrypted bundle, so a deployment can be driven entirely by environment variables plus file-based secrets (for example a Kubernetes ConfigMap + Secret) with no bundle at all. Configuration is now resolved in layers of increasing precedence: the decrypted bundle's `config.sh` (optional baseline, still the cold-restore path), plain environment variables for non-secret settings, then files for secrets. Non-secret settings (`SERVICE_DIRECTORIES`, the `STORAGE_TARGET_N_*` non-secret fields, `ROTATE_BACKUPS`, `PRUNE_KEEP`, `DUPLICACY_THREADS`, `NOTIFICATION_SERVICE`) can be set as env vars and override the bundle. Secrets (`STORAGE_PASSWORD`, `RSA_PASSPHRASE`, `PUSHOVER_USER_KEY`, `PUSHOVER_API_TOKEN`, and each target's `B2_ID`/`B2_KEY`/`S3_ID`/`S3_SECRET`) are read only from files, never from a raw env var: each comes from `<NAME>_FILE` if set, otherwise `/run/secrets/<lowercased name>`, and a secret passed as a raw env var is purged, with a logged warning naming the file path to use instead. The RSA keypair (and optional SFTP key) are supplied the same way and materialized into `/opt/archiver/keys` at startup, with mounted key files overriding bundle-extracted keys. This lets you migrate off the bundle one value at a time: set an env var or mount a secret and it shadows the bundle, and once every value is shadowed you can drop the bundle. With no env or secret overrides and a bundle present, behavior is unchanged.
- `SERVICE_DIRECTORIES` accepts a colon-delimited scalar (for example `/srv/*/:/home/user/data/`) in addition to the bundle's bash-array form, so it fits in a single env var or a YAML block. Newlines are also accepted as separators.
- `archiver migrate [OUTPUT_DIR]` converts a bundle-based deployment to env-native materials: it writes the effective non-secret settings to an env file and every secret (plus the keys) to its own file, ready to load as a Docker Compose `environment:` block or a Kubernetes ConfigMap, and as Docker/Kubernetes secrets or openbao entries. The bundle is left untouched.
- `bundle export` is now mode-agnostic: it serializes the effective (env-merged) configuration into the bundle, so a fully env-native deployment can regenerate a portable, self-contained encrypted bundle for cold restore / disaster recovery.
- `archiver init` now also writes ready-to-deploy env-native materials to `env-native/` in the bundle directory (`archiver.env` + `secrets/`, via the same serializer as `archiver migrate`), alongside the encrypted bundle. A new deployment can go straight to env-native without ever hand-transcribing configuration; the emitted files are plaintext secrets, so move them into a secret store and delete the directory. The shipped `compose.yaml` template now leads with the env-native service; bundle mode is the commented alternative.
- Broad new test coverage, all in CI: secondary-storage copy path incl. restore-from-secondary and copy-failure reporting; multi-service glob expansion with per-service failure isolation; lock concurrency (busy refusal, stale-lock recovery); real-entrypoint `docker stop` during a backup; pause/resume/stop-while-paused against the live process tree; stop during a non-final service; per-service `service-backup-settings.sh` (filters, hook order, isolation); healthcheck states; restore extras (revision pinning, `IGNORE_OWNERSHIP`, `restore-service.sh` hook); malformed `CRON_SCHEDULE` fail-fast; real s3 (MinIO sidecar, TLS) and sftp (sshd sidecar) backup+restore runtime round-trips; and new bats suites for `lockfile.sh`, `SERVICE_DIRECTORIES` expansion, config serialization round-trips, and `format_duration`.

### Deprecated
- Deploying from the encrypted bundle is now the transitional path: env-native configuration (environment variables plus file-based secrets) is the primary, first-class configuration source, and a future release will drop bundle support entirely. The bundle remains fully supported throughout 0.9.x, both for deployment and as the `bundle export` cold-restore artifact.

### Changed
- Startup diagnostics for the file-only secret model: a mounted bundle whose password cannot be resolved now fails fast naming the expected password path (instead of a misleading "no bundle" error, or silently starting env-native and never backing up when keys are also mounted); an explicitly set `BUNDLE_PASSWORD_FILE` or `<NAME>_FILE` pointing at a missing file is a hard error instead of a silent fallback; secret files with Windows line endings (CRLF) are handled instead of failing later as a wrong password; and missing B2/S3 credentials name the secret file to provide.
- The bundle password is no longer left in the container's process environment after the bundle import completes, and no longer appears on the openssl command line (visible in `/proc` while it runs) during bundle import/export. The `ENV BUNDLE_PASSWORD=""` stub left in the image (visible in `docker inspect`) is gone.
- `archiver bundle import` now works from a plain `docker exec` (it resolves the default bundle path and the password file itself, matching `bundle export`).
- The interactive `archiver restore` honors `IGNORE_OWNERSHIP=1` like the non-interactive restore paths.
- `archiver migrate` and `archiver init` write their env-native materials with restrictive permissions from the start (umask), and both warn that the output holds plaintext secrets to be moved into a secret store.
- `config-loader` now fails fast with a clear message when `STORAGE_PASSWORD` is shorter than 8 characters (a Duplicacy storage-init requirement), instead of letting it surface later as an opaque "storage initialization failed".
- `bundle import` now treats the SSH keypair as optional (only sftp targets need it); the RSA keypair is what it requires. This lets a bundle exported from an env-native deployment that has no SSH key re-import cleanly.
- Restore now logs a warning (instead of doing it silently) when it would preserve original ownership but the container lacks `CHOWN`/`FOWNER`, so restored files would land owned by root. This makes it safe to run a backup-only deployment with just `DAC_OVERRIDE` and add `CHOWN` + `FOWNER` only when restoring. The restore is never blocked; set `IGNORE_OWNERSHIP=1` to restore without preserving ownership.

### Fixed
- A failed primary backup is now detected and reported. The backgrounded backup pipeline captured the log reader's PID instead of duplicacy's, so a duplicacy failure was invisible: the run logged the backup as completed, sent a success notification, and exited 0. A failed backup now logs an error, is counted in the completion notification, skips that service's copy/wrap-up, and makes `archiver backup` exit non-zero.
- `archiver stop` requested during the final service's backup now actually stops the run. Previously that path swallowed the stop: the run continued into the storage check, `prune -exhaustive`, and copies to secondary storages, then recorded a successful completion. A stop during any service's backup now terminates duplicacy directly (previously it killed the log reader and waited for duplicacy to die of a broken pipe), skips the storage wrap-up, and records "Backup stopped" without counting the stop as an error.
- When no service completes a backup, the storage wrap-up (check/prune) is skipped instead of silently running from whatever repository directory the last failed service left as the working directory.
- Stale-lock recovery now actually re-takes the lock. Previously a run that cleaned up a dead-PID lock file proceeded without holding the lock itself, so `stop`/`status`/`pause` could not see it and a concurrent backup would have been admitted against the same storage.
- A backup refused because one is already running now says so (`A backup is already running (PID ...)`) instead of exiting 1 silently.
- The container's SIGTERM handler (`docker stop`) now waits for the interrupted backup to record its stop and release the lock before exiting, instead of racing PID-namespace teardown against that cleanup (which could SIGKILL it mid-flight and lose the stop record/notification).
- `archiver healthcheck` no longer reports a healthy env-native deployment as UNHEALTHY: the absence of `config.sh` is only an error when there is no RSA key either. It also detected "run finished despite errors" by grepping for a log line that nothing ever emitted, so any transient error in the recent log window flipped the container UNHEALTHY; it now matches the real end-of-run marker.
- Env-native SFTP deployments can now restore: the entrypoint places `/run/secrets/ssh_public_key` (override `SSH_PUBLIC_KEY_FILE`) alongside the private key, and `archiver migrate` exports it. The SFTP restore path requires both key halves; previously only the private key was placed, so backup worked but restore failed.

### Dependencies

- chore(deps): update dependency aptible/supercronic to v0.2.47

## [0.8.12] - 2026-07-07

### Changed
- Replaced the in-container Debian `cron` daemon with [supercronic](https://github.com/aptible/supercronic) for scheduled backups (`CRON_SCHEDULE`). supercronic runs jobs as the container user instead of forking with `setgid`, so the `SETGID` capability is **no longer required** and has been removed from the documented hardened cap set (`compose.yaml`, `README.md`) — the set is now `DAC_OVERRIDE` + `CHOWN` + `FOWNER`. It also passes the container environment straight through (Debian cron scrubs it). The entrypoint validates the schedule with `supercronic -test` (fail-fast on a malformed `CRON_SCHEDULE`) and runs supercronic backgrounded so the SIGTERM graceful-stop path is preserved. Added `tzdata` so a non-UTC `TZ` resolves. A new CI scheduler smoke test asserts a job fires under `cap_drop: ALL` with no `SETGID`. **Action for hardened deployments:** drop `SETGID` from your `cap_add` when you upgrade to this image.
- Consolidated the per-storage-type credential and URL construction — previously duplicated across the primary-backup, add-copy, and restore code paths — into two shared helpers in `config-loader.sh`: `build_storage_url` and `export_duplicacy_storage_secrets`. No behavior change. Adds bats coverage of the `DUPLICACY_<NAME>_*` credential mapping across all four storage types (the surface the 0.8.10/0.8.11 do-spaces incidents traced to), so a single definition is now the source of truth for both backup and restore.

### Fixed
- Restore silently lost original file ownership under the recommended hardened cap set: the example `compose.yaml` / `README.md` did `cap_drop: ALL` and added back only `DAC_OVERRIDE` + `SETGID`, but restore preserves ownership by default (`-ignore-owner` is opt-in) and Duplicacy recreates the original UID/GID via `chown()`, which requires `CAP_CHOWN` (and `CAP_FOWNER` to set mode/timestamps on other-UID files). `DAC_OVERRIDE` bypasses permission checks but not `chown`, so a restore completed with every file owned by root. Added `CHOWN` + `FOWNER` to the documented cap set. (Default Docker caps already include `CHOWN`; this only affected the hardened `cap_drop: ALL` template.)

## [0.8.11] - 2026-06-05

### Fixed
- The 0.8.10 do-spaces restore fix was still broken in `auto-restore`: `sanitize_storage_name` logs a "name was sanitized" WARN via `log_message`, and `auto-restore.sh` redefines `log_message` to also echo to **stdout** — so callers doing `name="$(sanitize_storage_name …)"` captured that log line into the name, re-corrupting `DUPLICACY_<NAME>_*`. The function now redirects its `log_message` to stderr, so only the sanitized name reaches stdout. Kept as one shared function (called by both backup and restore) so the sanitization is guaranteed identical on both paths.

## [0.8.10] - 2026-06-05

### Fixed
- Restore from a storage whose name contains a character invalid in a shell identifier (e.g. a hyphen, like `do-spaces`) failed: `duplicacy-restore.sh` built `DUPLICACY_<NAME>_S3_ID`/`_SECRET`/`_PASSWORD` from the **raw** name, so `export` rejected it ("not a valid identifier"), the credentials never reached duplicacy, and it fell through to an interactive prompt → EOF → that target was skipped. Now sanitizes the storage name (matching `duplicacy-backup.sh`) before building the env-var names and `-storage-name`.

## [0.8.9] - 2026-06-04

### Fixed
- `auto-restore-all.sh` shipped without its execute bit (mode 0644 in the repo, preserved into the image by `COPY`), so `archiver auto-restore-all` failed with "Permission denied" when the dispatcher `exec`'d it — breaking the tier-3 full-host restore path. Restored the script's exec bit and hardened the Dockerfile to `chmod +x lib/scripts/*.sh` so a missing source bit can't recur.

## [0.8.8] - 2026-06-03

### Added
- `RUN_RESTORE_SERVICE` env toggle on `auto-restore` (and, via pass-through, `auto-restore-all`): when non-empty, runs the service's `./restore-service.sh` after a successful file restore — non-interactively reloading databases and restarting the stack, mirroring what the interactive `restore` command prompts for. Its exit code propagates, so a failed reload surfaces as a failed restore (and a failed service in the `auto-restore-all` summary). Required for full-host DR where databases are backed up as dumps (not raw data dirs) and so must be reloaded post-restore. The interactive `restore` command also honors the toggle to skip its y/N prompt.

## [0.8.7] - 2026-06-03

### Added
- `auto-restore-all` command: non-interactive restore of every service in `SERVICE_DIRECTORIES` in one pass. Iterates the service registry and runs `auto-restore` at the latest revision (trying all storage targets) for each, then aggregates — exits 0 only if every service restored, 1 if any failed, 3 if the backup lock is held. Optional env (`REVISION`, `STORAGE_TARGET`, `OVERWRITE`, `DELETE_EXTRA`, `HASH_COMPARE`, `IGNORE_OWNERSHIP`) passes through to each per-service restore. Available as `archiver auto-restore-all` and entrypoint `run auto-restore-all`. Built for full-host disaster recovery onto a blank box.

### Dependencies

- chore(deps): update actions/checkout action to v6.0.3
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to c7d3c51
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 159006f
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 2bfc4bc
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 8f55827
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 5a74dfa
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 8c42892
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to fd4978c
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 61e442c
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 684d92c
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 59ebcd2
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 49e7bdf
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 4d6a1f3
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to bc173ba
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 96db676
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 9d905e2
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to b63ff3b
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 179b9ff
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 4139c95
- chore(deps): update quay.io/skopeo/stable:v1.22.2 docker digest to 4d60d6c

## [0.8.6] - 2026-05-05 - CI and Dockerfile modernization

No behavioral changes to the archiver application itself — only the CI pipeline, release flow, and image build process. Aligns archiver with the same externalized-repo conventions used by sibling projects on `forgejo.bryantserver.com`.

### Added
- `release.yml` workflow for cutting releases via `workflow_dispatch` with `bump=patch|minor|major`. Promotes `[Unreleased]` to a versioned section, bumps image refs in `compose.yaml` and `README.md`, runs a smoke test, then tags + pushes — replaces the prior manual `git tag` flow.
- `.renovaterc.json` introduced. Tracks the Dockerfile base image, ENV-pinned upstream versions (`DUPLICACY_VERSION` via github-releases against `gilbertchen/duplicacy`, `DOCKER_CLI_VERSION` via github-releases against `moby/moby`), Forgejo Action versions, and the inline skopeo image referenced by `docker-publish.yml`.

### Changed
- CI: `docker-publish.yml` split from a monolithic `build-and-push` job into separate jobs (`shellcheck`, `validate-changelog`, `pr-validate`, `build-and-push`, `create-release`, `summary`). Each concern has its own gate; failures surface to the new aggregator job rather than silently passing.
- CI: cluster push now builds to a local OCI archive and uses `skopeo copy` per tag rather than `docker buildx build --push`. Forgejo 15.0.1 nil-derefs in `EndUploadBlob` when buildx's parallel multi-arch push hits the `UQE_package_blob_blake2b`/`sha512` unique constraint — byte-identical blobs across amd64/arm64 (e.g. arch-independent `COPY` layers) race two PUTs of the same digest. Skopeo walks manifests serially with `TryReusingBlob` HEAD-checks, so byte-identical blobs across arches dedupe before PUT.
- CI: NAS Forgejo mirror now uses `skopeo sync` (full repo, self-healing) instead of `docker buildx imagetools create`. Same Forgejo 15.0.1 bug class as the cluster push.
- CI: GitHub Container Registry mirror now uses `skopeo copy` per tag instead of `docker buildx imagetools create`. Different registry (no Forgejo nil-deref bug there), but skopeo's HEAD-first dedup is safer against any concurrent-PUT race in the GHCR backend.
- CI: build cache moved from `type=registry,ref=...:buildcache` (separate cache push that hits the same Forgejo bug) to `type=inline` (cache annotations embedded on the published image manifest; `cache-from: ...:0.8` reads the previous release's inline cache on subsequent builds).
- CI: skopeo invocation stages the OCI archive into a docker-managed named volume via `docker cp` rather than bind-mounting from `${{ github.workspace }}` — the runner-container's view of the workspace path differs from the docker host's, so a child container's `-v <archive>:<target>` silently creates an empty dir at the host path instead of finding the archive.
- CI: release creation now reconciles every `v*.*.*` tag on every release run across all three registries (cluster Forgejo, NAS Forgejo, GitHub). A release that failed to publish on any registry (transient 5xx, NAS down, mirror lag) is picked up by the next successful release run rather than staying absent forever. Includes per-tag `target_commitish` from `git rev-parse "${tag}^{}"` for metadata normalization and defense against mirror-lag races where a reconciled tag isn't yet on the destination.
- CI: cluster Forgejo release is now attributed to a real-user PAT (`CLUSTER_REPO_WRITE_PAT`) instead of the auto-injected `GITHUB_TOKEN`, so release commits and tags carry a stable author identity rather than appearing as "ghost".
- CI: secret naming aligned with the bryantserver externalized-repo convention. `BRYANTSERVER_REGISTRY_PAT` → `CLUSTER_REGISTRY_PUSH_PAT`, `NAS_FORGEJO_PAT` → `NAS_FORGEJO_WRITE_PAT`. New: `CLUSTER_REPO_WRITE_PAT` for `release.yml`'s commit/tag/push and create-release attribution. `GHCR_PUSH_PAT` and `GH_RELEASE_PAT` unchanged (already convention-shaped).
- CI: tag patterns reduced to SemVer-only (was also `:main`/`:pr-N` from `type=ref,event=branch`/`event=pr`). PR builds now validate via the `pr-validate` job (build + smoke + arm64 dry-run) without polluting the registry with branch-name and PR-number tags.
- CI: Forgejo Action versions digest-pinned (`@v4`/`@v5` → `@<digest>`); Renovate tracks both major version and digest.
- Dockerfile: base image digest-pinned (`debian:trixie-20260112-slim` → `...@sha256:...`).
- Dockerfile: removed `wget`, `gnupg`, and `lsb-release` from the apt install list. No longer needed once curl replaces wget for the duplicacy download and the docker-ce-cli apt repo dance is gone.
- Dockerfile: Docker CLI install switched from the `docker-ce-cli` debian package (with `epoch:upstream-revision` versioning that has no clean Renovate datasource) to the static binary archive at `download.docker.com/linux/static/stable/<arch>/docker-<version>.tgz`. ENV pin becomes clean SemVer (`29.4.2` instead of `5:29.1.4-1`), Renovate-tracked via `extractVersion=^docker-v(?<version>.+)$` against `moby/moby` GitHub releases. Trade-off: lose apt's auto security-patch flow within a release stream; gain explicit Renovate-managed bumps. Acceptable for a CLI talking to a host-mounted socket.
- Dockerfile: `DUPLICACY_VERSION` Renovate-tracked via `extractVersion=^v(?<version>.+)$` against `gilbertchen/duplicacy` GitHub releases. Renovate auto-opens PRs for new duplicacy releases.
- Dockerfile: switched `wget` → `curl` for the duplicacy binary download, since curl is already installed and wget is no longer needed.

### Notes
- All 27 prior releases (v0.1.0 through v0.8.5) will be retroactively reconciled on the cluster + NAS Forgejos and GitHub on the next release run to set per-tag `target_commitish`. They previously had blank or `"main"` values; cosmetic backfill, no functional change.

## [0.8.5] - 2026-04-30 — Forgejo as primary registry

### Changed
- **Distribution**: Container images are now published to both `forgejo.bryantserver.com/sisyphusmd/archiver` and `ghcr.io/sisyphusmd/archiver`. Forgejo is the primary registry; `ghcr.io` remains available as a mirror. Existing image tags through 0.8.4 are unchanged on both registries.
- **Repository**: Project source-of-truth has moved to [forgejo.bryantserver.com/SisyphusMD/archiver](https://forgejo.bryantserver.com/SisyphusMD/archiver). The GitHub repository at [github.com/SisyphusMD/archiver](https://github.com/SisyphusMD/archiver) is now a read-only push-mirror.
- **Documentation**: README and configuration guides updated to reference the Forgejo image path as primary.

## [0.8.4] - 2026-04-24

### Changed
- **`archiver run backup` CLI now exits `1` on per-service errors.** Previously exited 0 regardless, surfacing failures only via log output and the optional Pushover notification. This makes the CLI suitable for external schedulers that key off the exit code — e.g., Kubernetes `Job` / `CronJob` (where the `Complete` / `Failed` status condition is derived from container exit code) or CI pipelines. The long-lived container deployment (`archiver start`, with the internal cron) is unaffected: per-service iteration and notification behavior are unchanged, and the backgrounded backup cycle's exit code remains unobserved by the daemon.

### Migration
- Shell wrappers around `archiver run backup` that relied on exit 0 and chained subsequent commands: wrap with `|| true` if the old continue-on-error behavior is desired.
- No action needed for containerized `archiver start` deployments.

## [0.8.3] - 2026-04-23

### Fixed
- **Container Detection in Kubernetes**: The container-deployment guard now recognizes Kubernetes Pods running on containerd or CRI-O, which create neither `/.dockerenv` nor `/run/.containerenv`. Detection now also checks `$KUBERNETES_SERVICE_HOST` (set automatically in every Pod) and `/proc/self/cgroup` (catches standalone containerd, CRI-O, LXC, rkt). Previously, running `archiver:0.8.2 run backup` from a Kubernetes `CronJob` or `Job` failed at startup with "Only container deployment is supported" unless the image was rebuilt with a `touch /.dockerenv` kludge.

### Changed
- **Internal**: Renamed `lib/core/require-docker.sh` → `lib/core/require-container.sh` and the associated `REQUIRE_DOCKER_CORE` / `REQUIRE_DOCKER_SH_SOURCED` constants. No user-visible change; the script is sourced internally.

## [0.8.2] - 2026-04-21

### Added
- **`run backup` Mode**: New synchronous backup path for external schedulers (Kubernetes `CronJob`, GitHub Actions scheduled workflows, systemd timers, etc.). `docker run ... archiver:0.8.2 run backup` decrypts the bundle, runs a backup synchronously, and exits with the backup's result code so the scheduler can report success/failure accurately. Accepts the same optional `prune` / `retain` flags as `archiver start`. This complements — and does not replace — `archiver start`, which remains async and is the right choice for the in-container cron daemon and for fire-and-forget use from a long-lived container.

## [0.8.1] - 2026-04-21

### Added
- **`run` Entrypoint Mode**: New container mode for one-shot non-interactive command invocation, designed for Kubernetes Jobs / init containers and other CI flows. `docker run ... archiver:0.8.1 run <subcommand>` decrypts the bundle, execs the subcommand, and the container's exit code equals the subcommand's exit code. Whitelisted subcommands: `auto-restore`, `snapshot-exists`, `healthcheck`. Long-running or async commands (`start`, `stop`, `pause`, etc.) are intentionally rejected with exit code `2`.

### Changed
- **Internal**: Renamed `lib/features/duplicacy.sh` to `lib/features/duplicacy-backup.sh` for symmetry with `lib/features/duplicacy-restore.sh` (introduced in 0.8.0). No user-visible change.
- **Internal**: Extracted bundle decrypt + import logic in `docker-entrypoint.sh` into a `prepare_bundle()` helper, reused by both the default daemon path and the new `run` mode. Behavior of existing `init` and daemon modes is unchanged.

## [0.8.0] - 2026-04-21

### Added
- **Non-interactive Restore Commands**: Two new subcommands for automated disaster recovery flows (e.g. Kubernetes init containers)
  - `archiver snapshot-exists` — probes every configured storage target for `SNAPSHOT_ID` and short-circuits on the first hit; exit codes `0=exists`, `1=not found`, `2=undetermined`, `3=lock held`
  - `archiver auto-restore` — iterates storage targets in order and restores from the first target that has the requested snapshot; env-driven (`SNAPSHOT_ID`, `LOCAL_DIR` required; `REVISION`, `STORAGE_TARGET`, `OVERWRITE`, `DELETE_EXTRA`, `HASH_COMPARE`, `IGNORE_OWNERSHIP`, `RESTORE_THREADS` optional)
- **Shared Restore Library**: Extracted duplicacy restore plumbing (storage target resolution, repo init, revision listing, restore) into `lib/features/duplicacy-restore.sh`, shared by interactive `restore`, `snapshot-exists`, and `auto-restore`

### Fixed
- **`archiver healthcheck` Exit Code**: The dispatcher previously clobbered the healthcheck's exit status to `0`, causing Docker healthchecks based on `archiver healthcheck` to always report healthy. It now propagates the underlying exit code

## [0.7.1] - 2026-04-14

### Added
- **Podman Support**: Container detection now recognizes Podman (`/run/.containerenv`) in addition to Docker (`/.dockerenv`), removing the need to mount a fake `.dockerenv` file
- **Host Management Tools**: Added `systemd` and `zfsutils-linux` packages to the container image
  - `systemctl` — manage host services from restore scripts (start, stop, mask, unmask, etc.)
  - `zfs` — take ZFS snapshots before restore operations (requires `/dev/zfs` mount)
  - Requires `SYSTEMCTL_FORCE_BUS=1` env var and D-Bus socket + systemd unit directory mounts
- **Security Hardening**: Added `cap_drop: ALL` with explicit `cap_add` to compose.yaml and README examples
  - `DAC_OVERRIDE` — required for writing to directories owned by other UIDs
  - `SETGID` — required for cron to execute scheduled jobs
  - `no-new-privileges:true` — recommended security option
- **Socket Documentation**: Documented mounting options for Podman socket, systemd D-Bus socket, systemd unit directory, and ZFS device node with per-socket security warnings

### Changed
- Updated available tools list in example scripts and migration guide to include `systemctl` and `zfs`

## [0.7.0] - 2026-01-22

### ⚠️ BREAKING CHANGES
- **Docker-Only Deployment**: Direct installation on host systems is no longer supported. See [migration guide](docs/guides/migration/legacy-to-docker.md).

### Added
- **Graceful Stop**: Stop command respects backup stage, completing service cleanup before termination
  - New `archiver stop --immediate` flag for emergency termination
  - Sends summary notification with runtime and error count
- **Docker Compose Graceful Shutdown**: Added `stop_grace_period: 2m` to ensure proper service cleanup when stopping containers
- **Migration Documentation**: Comprehensive guides for migrating legacy installations (v0.3.2+) to Docker v0.7.0
  - Legacy to Docker migration guide
  - Configuration editing in Docker
  - Local storage setup
  - SSH key management

### Improved
- **Prune Operation**: Now uses `-exhaustive` flag to remove orphaned chunks from manually deleted snapshots and incomplete backups
- **Notifications**: Include hostname and timestamp; respect TZ environment variable
- **Bundle Export**: Offers to reuse BUNDLE_PASSWORD environment variable
- **Storage Names**: Automatically sanitize storage names with hyphens for Bash compatibility
- **Code Organization**: Restructured lib directory into core/features/scripts

### Changed
- Streamlined documentation for Docker-only workflow
- **SFTP SSH Key Path**: Hardcoded to `/opt/archiver/keys/id_ed25519` for Docker consistency
  - Removed `STORAGE_TARGET_X_SFTP_KEY_FILE` configuration variable
  - Migrating users: Old variable in config.sh will be safely ignored

### Removed
- Legacy/direct installation support and related commands

## [0.6.5] - 2026-01-14

### Added
- **Container Tools**: Added text editors and network utilities to Docker image
  - `nano` - Simple text editor for quick file edits
  - `vim` - Full-featured text editor
  - `iputils-ping` - Network connectivity testing

### Changed
- **Documentation**: Updated README to prioritize `archiver logs` command over `docker logs`
- **Examples**: Updated service script examples with complete list of available tools

## [0.6.4] - 2026-01-14

### Fixed
- **Docker Container Issues**:
  - Added `procps` package to Docker image to provide `pkill` and `pgrep` commands
  - Fixes "command not found" errors when stopping backup processes
  - Resolves container shutdown hangs caused by orphaned processes
  - Improved graceful shutdown by explicitly terminating log tailer process
- **Bundle Export**: Fixed bundle backup verification to prevent data loss
  - Now verifies the backup file exists before continuing with export
  - Exits with error if backup operation fails instead of proceeding
- **Docker Logs**: Changed log tailer to show only new logs (`tail -n 0`)
  - Prevents `docker logs` from hanging with large log files (100k+ lines)
  - Improves performance for long-running backups with extensive logging

### Changed
- **Docker Volume Mount**: Updated documentation to mount bundle directory instead of single file
  - Resolves "Device or resource busy" errors during bundle export
  - Allows proper file operations within mounted directory

## [0.6.3] - 2026-01-13

### Changed
- **Duplicacy Update**: Updated Duplicacy to v3.2.5 (from v3.2.3)

## [0.6.2] - 2026-01-13

### Added
- **SQLite3 Support**: sqlite3 package now included in container image
  - Enables database operations and backups directly from service scripts
  - Useful for services using SQLite databases

### Documentation
- Added comprehensive list of available tools and packages in example service scripts
- Documents all available tools: duplicacy, docker, sqlite3, curl, wget, ssh, openssl, etc.
- Clarifies Docker socket requirement for docker commands

## [0.6.1] - 2026-01-13

### Added
- **Docker CLI Support**: Docker CLI now included in container image
  - Enables service-specific backup scripts to control other Docker containers
  - Version-locked to Docker CLI 29.1.4-1 for reproducible builds
  - Required for backup scripts that need to exec commands in other containers or manage container state

### Documentation
- Added requirement to mount Docker socket (`/var/run/docker.sock`) for service scripts that need Docker access
- Added security warning about Docker socket access implications

## [0.6.0] - 2026-01-13

### Added
- **Local Disk Storage Backend**: Support for local disk as a storage target alongside SFTP, B2, and S3
  - Ideal as primary backup target with fast local backups
  - Can be combined with remote storage for off-site redundancy
- **Performance Optimization**: Configurable thread count for duplicacy operations
  - New `DUPLICACY_THREADS` configuration variable (default: 4)
  - Parallel upload/download threads for faster backups
  - Applied to backup, copy, restore, check, and prune operations
- **Interactive Restore Options**: Advanced restore configuration wizard
  - Hash-based file detection option
  - Overwrite existing files option
  - Delete files not in snapshot option
  - Ignore ownership option
  - Continue on errors option
  - Customizable thread count for restore operations
- **Graceful Container Shutdown**: Docker containers handle SIGTERM properly
  - Running backups are stopped gracefully on `docker stop`
  - Prevents data corruption from forced termination

### Improved
- Restore operations now have configurable performance and behavior options
- Backup operations complete faster with parallel threading
- Docker container lifecycle management with proper signal handling

## [0.5.1] - 2026-01-13

### Added
- SSH public key display after bundle export for easy SFTP server configuration

### Fixed
- Symlink for `archiver.log` now uses relative path, resolving correctly when logs directory is mounted outside container
- Bundle backup (`.old` file) handling improved to remove existing backup before creating new one

## [0.5.0] - 2026-01-11

### Added
- **Docker Support**: Run Archiver in containers on any platform
  - Interactive setup mode generates bundle file without Linux installation
  - Automated backups with cron scheduling or manual execution
  - Multi-architecture images (linux/amd64, linux/arm64) published to GHCR
- **Bundle Commands**: `archiver bundle export` and `archiver bundle import` for managing configuration
- **Health Check**: `archiver healthcheck` command for monitoring system health

### Changed
- **BREAKING**: Renamed export/import to bundle terminology
  - `archiver export` → `archiver bundle export`
  - `archiver import` → `archiver bundle import`
  - Directory: `exports/` → `bundle/`
  - Environment: `EXPORT_PASSWORD` → `BUNDLE_PASSWORD`
- Bundle file is now always `bundle.tar.enc` (previous version saved as `.old`, no timestamps)
- Cron jobs now scheduled for invoking user instead of root user
- Logs now show storage target name (e.g., "Service: Synology") instead of generic "Archiver" during copy/wrap-up operations

### Fixed
- Setup script now handles special characters (like `$`) in passwords and API keys correctly
- Setup script now creates bundle file even if one wasn't imported
- Setup script improved S3 region prompt with better examples and optional handling
- Setup script and bundle-export script now work correctly in Docker (no SUDO_USER dependency)
- Cron schedule now properly created from setup script for the correct user
- Log viewer now properly exits when backup completes instead of hanging
- Restored files now have correct ownership matching the invoking user
- Directory ownership fixed when restoring to non-existent directory
- Removed obsolete `PRUNE_KEEP_ARRAY` from log output
- Better error messages when running setup on unsupported platforms

### Improved
- Setup script auto-imports existing bundle files
- Version pinning for reliable installations
- Platform detection provides helpful Docker guidance for non-Linux systems
- Cron instructions now show correct commands for user crontab

### Migration Notes

#### Migrating from v0.4.x to v0.5.0 (Bundle Terminology)

The export/import functionality has been renamed to use "bundle" terminology:

1. **Export file location changed**: `exports/` directory is now `bundle/`
2. **Commands renamed**:
   - `archiver export` → `archiver bundle export`
   - `archiver import` → `archiver bundle import`
3. **Bundle file naming**: Files are now always named `bundle.tar.enc` (previous versions saved as `.old`, no timestamps)
4. **Environment variable**: For Docker, `EXPORT_PASSWORD` is now `BUNDLE_PASSWORD`

**Action Required for existing export files**:
- Rename your `exports/` directory to `bundle/`
- Rename your export file to `bundle.tar.enc`
- Use the new `archiver bundle export` and `archiver bundle import` commands going forward

#### Migrating from Traditional Installation to Docker

Docker installation is now the recommended deployment method. Legacy installation will be **deprecated in v0.7.0**.

**Steps to migrate**:

1. **Export your configuration** (from your current traditional install):
   ```bash
   archiver bundle export
   ```
   This creates `bundle/bundle.tar.enc` with your config and keys encrypted.

2. **Save your bundle password**: Remember the password you used to encrypt the bundle - you'll need it for Docker.

3. **Set up Docker Compose**:
   ```yaml
   services:
     archiver:
       container_name: archiver
       image: ghcr.io/sisyphusmd/archiver:0.5.0
       restart: unless-stopped
       environment:
         TZ: "UTC" # Examples: "America/New_York", "Europe/London", "Asia/Tokyo"
         BUNDLE_PASSWORD: "your-bundle-password-here"
         CRON_SCHEDULE: "0 3 * * *"  # Optional - backup will wait for manual invocation if not set
       volumes:
         - /path/to/bundle.tar.enc:/opt/archiver/bundle/bundle.tar.enc
         - /path/to/logs:/opt/archiver/logs # Optional - for log persistence
         - /path/to/service_directories:/path/to/service_directories # Container path must match SERVICE_DIRECTORIES in your config.sh
       hostname: backup-server # Optional - used in backup snapshot IDs
   ```

4. **Important**: Volume paths inside the container must match the `SERVICE_DIRECTORIES` paths in your `config.sh`. If your config has `/home/user/data`, mount it to the same path: `-/home/user/data:/home/user/data`

5. **Start the container**:
   ```bash
   docker compose up -d
   ```

6. **Verify**: Check logs with `docker logs -f archiver`

**Note**: You can run both traditional and Docker installations side-by-side during migration for testing.

## [0.4.1] - 2025-06-07
### Fixed
- Added missing restore function for S3 storage backend.
- Fixed ownership of new local directory when restoring.

## [0.4.0] - 2025-06-06
### Added
- S3 storage backend support added alongside existing SFTP and B2 backends.

### Improved
- Setup script explicitly checks for export file existence, skipping import gracefully if no exports exist.

## [0.3.2] - 2024-06-06
### Improved
- Added import and export functions to backup your config.sh and keys files
- Setup script will auto-import any export file placed in the archiver repo directory
- Setup script also ensures you have an export file, and places it in an 'exports' directory

## [0.3.1] - 2024-06-06
### Fixed
- Fixed pruning (backup rotations)

## [0.3.0] - 2024-06-05
## **!!!BREAKING CHANGE!!!**
- Calling the script with no argument will no longer initiate a backup
- Must use the full command with argument: 'archiver start'
- If you have cronjobs scheduled without the 'start' argument, they will no longer initiate a backup without editing to include 'start'
  - You can edit your cronjobs with the following command: 'sudo crontab -e'
  - i.e. '0 3 * * * archiver start'

### Improved
- Massive argument improvements:
  - Arguments are now single words, not prefaced by '--'
    - archiver start|stop|pause|resume|restart|logs|status|setup|uninstall|restore|help
  - 'archiver' command with no argument (or with 'help' argument) prints a guide to available arguments
  - 'start':
    - 'archiver start' is now required to initiate a backup
      - may need to edit 'sudo crontab -e' if it previously did not include the 'start' argument
    - 'archiver start logs' to initiate a backup and view logs
    - 'archiver start prune|retain' prune and retain will override the behavior to prune or retain backups for this run only
    - logs and prune|retain can be combined
  - 'stop|pause|resume':
    - 'archiver stop|pause|resume' manually stops, pauses, or resumes a running backup
    - 'archiver resume' can be combined with 'logs'
  - 'logs'
    - 'archiver logs' will display the logs of a running backup (but no longer starts a new backup)
  - 'status'
    - 'archiver status' prints whether or not there is a currently running backup process
  - 'restart'
    - 'archiver restart' will stop any running backup and start a new one from the beginning
    - similar to 'archiver start' can be used with logs|prune|retain
  - 'restore'
    - 'archiver restore' will run the restore script
  - 'help'
    - 'archiver help' will display information about available commands and arguments
  - 'setup|uninstall'
    - 'archiver setup|uninstall' will run the setup or uninstall scripts
    - although, on first run, setup will require './archiver.sh setup' from the archiver dir, given archiver will not be in the PATH yet
    - uninstall function coming soon

## [0.2.3] - 2024-06-04
### Fixed
- Fixed LOCKFILE being left by main.sh.

### Improved
- Setup script places archiver in PATH.
  - Please run './setup.sh' again from the archiver repo directory to make this change.
    - You can skip all sections of the setup script by typing 'n' when prompted. The script will make this change regardless.
  - You should now run Archiver backups with the command 'archiver'.
  - This is global, no more need to change to your archiver directory.
  - It accepts arguments, such as 'archiver --view-logs' and 'archiver --stop'. More arguments to come soon.
  - Cron can also call 'archiver' directly: (e.g. '0 3 * * * archiver').
    - To edit your prior cronjob, run 'sudo crontab -e', and replace the path to the archiver script with simply 'archiver'.

## [0.2.2] - 2024-06-03
### Improved
- Scripts will auto-escalate to sudo now. So README no longer recommends to run with sudo.
- Logs all go to a single file now for easier viewing.
- Reorganized directory structure.
- Stop is now an argument './archiver.sh --stop'.

## [0.2.1] - 2024-06-02
### Improved
- The LOCKFILE mechanism is much more robust now.
- Setting the stage for all commands to be through "sudo archiver --argument" rather than through calling various scripts.

## [0.2.0] - 2024-06-01
### Improved
- Major improvements to speed. Backup to primary storage for all repositories completes first, then each secondary storage copies sequentially.

## [0.1.1] - 2024-06-01
### Fixed
- Fixed the Duplicacy Prune function. Backup rotations work now.

## [0.1.0] - 2024-05-31
### Added
- Initial release of the project.
