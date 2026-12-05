#!/usr/bin/env bash
# PRUNE_CALENDAR keeps the first revision of each period and deletes the rest, with the real
# duplicacy doing the deleting; `maintenance --dry-run` names the same revisions and deletes
# nothing; PRUNE_CALENDAR beside PRUNE_KEEP refuses to prune at all.
#
# A calendar needs revisions from past dates, which a test cannot make, so a duplicacy
# wrapper rewrites only the start times `list` prints (from /tmp/dates) and passes every
# command to the real binary: the revisions and the deletions are real.
#
#   docker run -i --rm --hostname pc-host --cap-drop ALL --cap-add DAC_OVERRIDE \
#     --entrypoint bash archiver:dev -s < tests/integration/prune-calendar.sh

set -uo pipefail

SVC=/data/services/app
STORE=/backup-store
SECRETS_DIR=/run/secrets
PASSPHRASE=testpassphrase
HOST="$(hostname)"
ID="${HOST}-app"

log() { printf '>>> %s\n' "$*"; }
die() { printf 'FAIL: %s\n' "$*" >&2; tail -25 /opt/archiver/logs/maintenance.log >&2 2>/dev/null; exit 1; }
present() { local r; for r in "$@"; do [ -e "$STORE/snapshots/$ID/$r" ] || return 1; done; }
absent() { local r; for r in "$@"; do [ ! -e "$STORE/snapshots/$ID/$r" ] || return 1; done; }

log "env-native config with a local primary and six revisions"
mkdir -p /opt/archiver/keys "${SECRETS_DIR}" "$STORE" "$SVC" /tmp/fakebin
openssl genrsa -aes256 -passout "pass:${PASSPHRASE}" -out /opt/archiver/keys/private.pem -traditional 2048 2>/dev/null || die "genrsa"
openssl rsa -in /opt/archiver/keys/private.pem -passin "pass:${PASSPHRASE}" -pubout -out /opt/archiver/keys/public.pem 2>/dev/null || die "pubout"
chmod 600 /opt/archiver/keys/private.pem
printf 'testpassword' >"${SECRETS_DIR}/storage_password"
printf '%s' "${PASSPHRASE}" >"${SECRETS_DIR}/rsa_passphrase"
export SERVICE_DIRECTORIES="/data/services/*/"
export STORAGE_TARGET_1_NAME=local STORAGE_TARGET_1_TYPE=local STORAGE_TARGET_1_LOCAL_PATH="$STORE"
export CHECK_BACKUPS=false PRUNE_BACKUPS=true PRUNE_EXHAUSTIVE_FREQUENCY=off TZ=America/Los_Angeles
unset PRUNE_KEEP
for i in 1 2 3 4 5 6; do
  sleep 1.1; echo "content $i $i" >"$SVC/file.txt"
  archiver backup >/dev/null 2>&1 || die "backup $i failed"
done
present 1 2 3 4 5 6 || die "expected revisions 1-6"

# Start times in UTC, as duplicacy prints them with TZ=UTC: Jan 1 failed in Los Angeles
# (Jan 2 stands in), Feb 1 ran twice, and revision 6 is today's.
cat >/tmp/dates <<'EOF'
1 2026-01-02 11:00
2 2026-01-09 11:00
3 2026-02-01 11:00
4 2026-02-01 23:00
5 2026-03-02 11:00
EOF
REAL="$(command -v duplicacy)"
cat >/tmp/fakebin/duplicacy <<EOF
#!/usr/bin/env bash
for a in "\$@"; do
  if [ "\$a" = "list" ]; then
    [ "\${TZ:-}" = UTC ] || { echo "list without TZ=UTC" >&2; exit 1; }
    "$REAL" "\$@" | awk 'NR==FNR { d[\$1] = \$2 " " \$3; next }
      /^Snapshot .* revision [0-9]+ created at / && (\$4 in d) { sub(/created at [0-9-]+ [0-9:]+/, "created at " d[\$4]) } { print }' /tmp/dates -
    exit "\${PIPESTATUS[0]}"
  fi
done
exec "$REAL" "\$@"
EOF
chmod +x /tmp/fakebin/duplicacy
export PATH="/tmp/fakebin:$PATH"

log "PRUNE_CALENDAR beside PRUNE_KEEP prunes nothing"
out=$(PRUNE_CALENDAR="monthly:forever" PRUNE_KEEP="-keep 0:1" archiver maintenance 2>&1) && { echo "$out"; die "maintenance passed with both policies"; }
grep -qF "Set PRUNE_CALENDAR or PRUNE_KEEP, not both" /opt/archiver/logs/maintenance.log || die "both policies not refused by name"
present 1 2 3 4 5 6 || die "a refused policy deleted revisions"

export PRUNE_CALENDAR="monthly:forever"
log "the dry run names revisions 2 and 4 and deletes nothing"
out=$(archiver maintenance --dry-run 2>&1) || { echo "$out"; die "dry run failed"; }
grep -qF "Would delete revisions 2,4 of $ID." <<<"$out" || { echo "$out"; die "dry run did not name revisions 2 and 4"; }
grep -qF "Dry run under PRUNE_CALENDAR=monthly:forever" <<<"$out" || { echo "$out"; die "dry run did not name its policy"; }
present 1 2 3 4 5 6 || die "the dry run deleted revisions"

log "maintenance deletes them, and keeps each month's first and the newest"
archiver maintenance >/tmp/maint.out 2>&1 || { cat /tmp/maint.out; die "maintenance failed"; }
absent 2 4 || die "revisions 2 and 4 were not pruned"
present 1 3 5 6 || die "the prune deleted a month's first revision or the newest"

log "a second dry run finds nothing more"
out=$(archiver maintenance --dry-run 2>&1) || { echo "$out"; die "second dry run failed"; }
grep -qF "No revisions to delete under the retention policy." <<<"$out" || { echo "$out"; die "the plan moved after pruning"; }

log "a dry run never creates a storage it would register"
out=$(STORAGE_TARGET_2_NAME=second STORAGE_TARGET_2_TYPE=local STORAGE_TARGET_2_LOCAL_PATH=/second-store archiver maintenance --dry-run 2>&1) && { echo "$out"; die "dry run passed with a missing secondary"; }
grep -qF "Cannot plan second" <<<"$out" || { echo "$out"; die "the missing secondary is not reported"; }
[ -e /second-store ] && die "the dry run created the secondary"

log "PASS"
