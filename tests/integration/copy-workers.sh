#!/usr/bin/env bash
# Copy workers (ADR 11): under the daemon, a backup ends after the local backup and hands
# the copies to one worker per secondary, which catches its target up, retries a failed
# copy on its backoff instead of failing the backup, and follows stop/pause/resume. A
# secondary added later is registered by its worker, never by a backup (which would wait on
# it), and fails no maintenance.
#
#   docker run -i --rm --hostname cw-host --cap-drop ALL --cap-add DAC_OVERRIDE \
#     --entrypoint bash archiver:dev -s < tests/integration/copy-workers.sh

set -uo pipefail

SVC=/data/services/app
STORE=/backup-store
OFFSITE=/offsite-store
OFFSITE2=/offsite2-store
SECRETS_DIR=/run/secrets
RSA_PASSPHRASE=testpassphrase
LOG=/opt/archiver/logs/archiver.log
CLOG=/opt/archiver/logs/copies.log
HOST="$(hostname)"

log() { printf '>>> %s\n' "$*"; }
die() { printf 'FAIL: %s\n' "$*" >&2; tail -20 "$CLOG" >&2 2>/dev/null; archiver status >&2; exit 1; }
revisions() { ls "$1/snapshots/${HOST}-app" 2>/dev/null | wc -l; }
wait_for() { local _; for _ in $(seq 1 "$2"); do eval "$1" && return 0; sleep 1; done; return 1; }

# The repository a service directory backs up from: logs/.service-repos/<snapshot id>-<hash
# of the directory>.
repo_of() { printf '/opt/archiver/logs/.service-repos/%s-%s-%s' "$(hostname)" "$(basename "$1")" "$(printf %s "$1" | sha256sum | cut -c1-12)"; }
log "env-native config with a local primary and a local offsite"
mkdir -p /opt/archiver/keys "${SECRETS_DIR}" "$STORE" "$OFFSITE" "$OFFSITE2" "$SVC"
openssl genrsa -aes256 -passout "pass:${RSA_PASSPHRASE}" -out /opt/archiver/keys/private.pem -traditional 2048 2>/dev/null || die "genrsa"
openssl rsa -in /opt/archiver/keys/private.pem -passin "pass:${RSA_PASSPHRASE}" -pubout -out /opt/archiver/keys/public.pem 2>/dev/null || die "pubout"
chmod 600 /opt/archiver/keys/private.pem
printf 'testpassword' >"${SECRETS_DIR}/storage_password"
printf '%s' "${RSA_PASSPHRASE}" >"${SECRETS_DIR}/rsa_passphrase"
export SERVICE_DIRECTORIES="/data/services/*/"
export STORAGE_TARGET_1_NAME=local STORAGE_TARGET_1_TYPE=local STORAGE_TARGET_1_LOCAL_PATH="$STORE"
export STORAGE_TARGET_2_NAME=offsite STORAGE_TARGET_2_TYPE=local STORAGE_TARGET_2_LOCAL_PATH="$OFFSITE"
export STORAGE_TARGET_3_NAME=offsite2 STORAGE_TARGET_3_TYPE=local STORAGE_TARGET_3_LOCAL_PATH="$OFFSITE2"
echo "one" >"$SVC/file.txt"

log "without a daemon a backup copies inline, as before"
archiver backup >/dev/null 2>&1 || die "inline backup failed"
[ "$(revisions "$OFFSITE")" -eq 1 ] || die "inline copy did not reach offsite"

log "start the daemon (a far-off schedule, so only the workers act) with offsite2 unreachable"
mv "$OFFSITE2" "${OFFSITE2}.away" && touch "$OFFSITE2"
BACKUP_SCHEDULE="0 3 1 1 *" archiver daemon >/tmp/daemon.out 2>&1 &
DAEMON=$!
wait_for 'grep -q "Copy workers started" "$CLOG" 2>/dev/null' 60 || die "workers never started"
wait_for 'grep -q "offsite: caught up" <<<"$(archiver status)"' 30 || die "worker did not report caught up"
wait_for 'grep -q "offsite2: retrying in" <<<"$(archiver status)"' 30 || die "unreachable offsite2 not retrying"

log "a backup hands its copies to the worker and ends"
sleep 1.1; echo "two" >"$SVC/file.txt"
archiver backup >/dev/null 2>&1 || die "backup failed"
grep -q "run in the background" "$LOG" || die "backup did not hand off its copies"
grep -q "Copying backup to offsite storage" "$LOG" && die "backup copied inline despite the workers"
wait_for '[ "$(revisions "$OFFSITE")" -eq 2 ]' 60 || die "worker did not copy revision 2 (an unreachable offsite2 must not hold it up)"

log "an unreachable offsite fails the copy, not the backup, and is retried"
mv "$OFFSITE" "${OFFSITE}.away" && touch "$OFFSITE"
sleep 1.1; echo "three" >"$SVC/file.txt"
archiver backup >/dev/null 2>&1 || die "a broken offsite failed the backup itself"
wait_for 'grep -q "offsite: retrying in" <<<"$(archiver status)"' 60 || die "status does not show the retry"
grep -q "\[WARNING\] \[Service: offsite\] Copy to offsite storage failed" "$CLOG" || die "failed copy not logged as a warning"

log "pause and resume reach the workers"
grep -q "Copies to the secondary storages paused" <<<"$(archiver pause)" || die "pause did not reach the workers"
grep -q "(paused)" <<<"$(archiver status)" || die "status does not show the pause"
grep -q "Copies to the secondary storages resumed" <<<"$(archiver resume)" || die "resume did not reach the workers"

log "once the offsites are back, a backup's wake catches them up"
rm "$OFFSITE" && mv "${OFFSITE}.away" "$OFFSITE"
rm "$OFFSITE2" && mv "${OFFSITE2}.away" "$OFFSITE2"
sleep 1.1; echo "four" >"$SVC/file.txt"
archiver backup >/dev/null 2>&1 || die "backup failed"
wait_for '[ "$(revisions "$OFFSITE")" -eq 4 ]' 60 || die "offsite not caught up to 4 revisions"
wait_for '[ "$(revisions "$OFFSITE2")" -eq 4 ]' 60 || die "offsite2 not caught up to 4 revisions"
wait_for 'grep -q "offsite: caught up" <<<"$(archiver status)"' 30 || die "status not caught up"
wait_for 'grep -q "offsite2: caught up" <<<"$(archiver status)"' 30 || die "offsite2 status not caught up"

log "the workers check their targets (local-type default: daily, so at once)"
wait_for 'grep -q "offsite: caught up.*checked" <<<"$(archiver status)"' 60 || die "offsite not checked by its worker"

log "mirroring: a revision local prunes is deleted from the secondaries too (ADR 12)"
(cd "$(repo_of "$SVC")" && DUPLICACY_LOCAL_PASSWORD=testpassword DUPLICACY_LOCAL_RSA_PASSPHRASE="${RSA_PASSPHRASE}" \
  duplicacy prune -storage local -id "${HOST}-app" -r 1 >/dev/null 2>&1) || die "local prune of revision 1 failed"
[ ! -e "$STORE/snapshots/${HOST}-app/1" ] || die "local still has revision 1"
grep -q "offsite: delete ${HOST}-app revisions 1$" <<<"$(archiver mirror --dry-run)" || die "dry run does not plan the deletion: $(archiver mirror --dry-run)"
[ -e "$OFFSITE/snapshots/${HOST}-app/1" ] || die "the dry run deleted something"
archiver daemon ctl local-changed >/dev/null || die "could not wake the workers"
wait_for '[ ! -e "$OFFSITE/snapshots/${HOST}-app/1" ] && [ ! -e "$OFFSITE2/snapshots/${HOST}-app/1" ]' 60 || die "revision 1 not mirrored off the secondaries"
[ -e "$OFFSITE/snapshots/${HOST}-app/2" ] && [ -e "$OFFSITE/snapshots/${HOST}-app/4" ] || die "mirroring deleted more than local had pruned"
grep -q "Mirror: deleting revisions 1 of ${HOST}-app from offsite storage" "$CLOG" || die "mirror deletion not logged"

log "with workers running, maintenance keeps to local"
archiver maintenance >/dev/null 2>&1 || die "maintenance failed"
grep -q "maintaining local only" /opt/archiver/logs/maintenance.log || die "maintenance did not leave the secondaries to the workers"
grep -q "Storage check completed for offsite" /opt/archiver/logs/maintenance.log && die "maintenance checked a secondary the workers keep"

log "stop reaches the workers"
grep -q "Copies to the secondary storages stopped" <<<"$(archiver stop)" || die "stop did not reach the workers"

kill -TERM "$DAEMON"; wait "$DAEMON"

log "a secondary added later is registered by its worker alone, never in a backup's repository, and maintenance passes"
FOURTH=/fourth-store
mkdir -p "$FOURTH"
export STORAGE_TARGET_4_NAME=fourth STORAGE_TARGET_4_TYPE=local STORAGE_TARGET_4_LOCAL_PATH="$FOURTH"
BACKUP_SCHEDULE="0 3 1 1 *" archiver daemon >/tmp/daemon2.out 2>&1 &
DAEMON=$!
wait_for 'grep -q "fourth: caught up" <<<"$(archiver status)"' 60 || die "the new secondary's worker did not catch it up"
archiver maintenance >/dev/null 2>&1 || { tail -20 /opt/archiver/logs/maintenance.log; die "maintenance failed once a worker had registered a new secondary"; }
sleep 1.1; echo "five" >"$SVC/file.txt"
archiver backup >/dev/null 2>&1 || die "backup failed with a new secondary"
PREFS="$(repo_of "$SVC")/.duplicacy/preferences"
grep -q '"name": "local"' "$PREFS" || die "no service repository preferences at $PREFS"
grep -q '"name": "fourth"' "$PREFS" && die "the backup registered the new secondary itself"
wait_for '[ -e "$FOURTH/snapshots/${HOST}-app/5" ]' 60 || die "the worker did not copy the backup to the new secondary"

log "a mirror deletion of most revisions is refused until it is allowed, for those revisions only (#462)"
wait_for '[ -e "$OFFSITE/snapshots/${HOST}-app/5" ] && [ -e "$OFFSITE2/snapshots/${HOST}-app/5" ]' 60 || die "revision 5 not on the older secondaries"
(cd "$(repo_of "$SVC")" && DUPLICACY_LOCAL_PASSWORD=testpassword DUPLICACY_LOCAL_RSA_PASSPHRASE="${RSA_PASSPHRASE}" \
  duplicacy prune -storage local -id "${HOST}-app" -r 2 -r 3 -r 4 >/dev/null 2>&1) || die "local prune of revisions 2 to 4 failed"
archiver daemon ctl local-changed >/dev/null || die "could not wake the workers"
wait_for 'grep -q "offsite: .*MIRROR REFUSED: ${HOST}-app" <<<"$(archiver status)"' 60 || die "the large deletion was not refused"
[ -e "$OFFSITE/snapshots/${HOST}-app/2" ] || die "a refused deletion happened"
ALLOWED="$(archiver mirror --allow-large)" || die "allow-large failed: $ALLOWED"
grep -q "^offsite: one pass within 24 hours may delete ${HOST}-app revisions 2,3,4$" <<<"$ALLOWED" || die "allow-large does not say what it allows: $ALLOWED"
wait_for '[ ! -e "$OFFSITE/snapshots/${HOST}-app/2" ] && [ ! -e "$OFFSITE/snapshots/${HOST}-app/3" ] && [ ! -e "$OFFSITE/snapshots/${HOST}-app/4" ]' 60 || die "the allowed deletion did not happen"
[ -e "$OFFSITE/snapshots/${HOST}-app/5" ] || die "the newest revision is gone"
wait_for '! grep -q "MIRROR DELETION ALLOWED" <<<"$(archiver status)"' 60 || die "the allowance outlived its pass: $(archiver status)"
CANCELLED="$(archiver mirror --cancel-allow-large)" || die "cancel-allow-large failed: $CANCELLED"
grep -q "^offsite: nothing was allowed" <<<"$CANCELLED" || die "cancel found an allowance that had ended: $CANCELLED"
kill -TERM "$DAEMON"; wait "$DAEMON"
echo "=== COPY-WORKERS OK: inline without a daemon, handed off with one, retried without failing the backup, checked, mirrored, a large mirror deletion only as allowed, maintenance local-only, pause/resume/stop reach the workers, a new secondary is registered by its worker alone and fails no maintenance ==="
