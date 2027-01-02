# #462 mirror --allow-large stays armed with no limit, no display and no way to take it back

- Kind: issue, state: closed, by cody, created 2027-01-01T15:10:38-08:00
- Labels: risk:backup, risk:data-loss, status:in-progress, type:bug; milestone: none

`archiver mirror --allow-large` arms an override that can stay armed unnoticed and that nobody can take back.

**What the code does (1.0.0-rc.9, `internal/copier/upkeep.go`, `cmd/archiver/workers.go`):**
- The command sets an in-memory flag on every copy worker of the host and wakes each, so a pass starts at once.
- A worker clears its own flag only at the end of a mirror pass that finished: every prune done and `last_mirror` recorded.
- A pass that fails (the secondary unreachable, a listing or prune error) or is stopped leaves that worker's flag armed with no time limit. The next pass that works, hours or days later, may then delete more than half of whatever it finds at that point, not what the operator looked at with `--dry-run` when arming it.
- There's no command to disarm it. It isn't in the state file, so only a container restart clears it.
- Neither `archiver status` nor `status --json` shows it.

**Why it matters:** the cap is the guard against a wrong primary listing or an unintended retention change. An override that outlives the moment it was meant for turns that guard off for an unknown later pass.

**Wanted:**
- Bind the override to one announced plan or make it expire. For example, `--allow-large` records the plan `--dry-run` would show (per worker, per snapshot ID, the revision numbers), and a pass deletes beyond the cap only revisions on that list. Or the flag expires after a set time (say one hour) or after one attempt, whether it finishes or not.
- Show it in `archiver status` and `status --json`, per worker: armed since when, and what for.
- A command to take it back, e.g. `archiver mirror --cancel-allow-large`.
- Log when it's armed, used, expired and cancelled in `copies.log`.

Related: #437 (the backlog that needed the override).

Written by an assistant session on Cody's behalf.

## cody, 2027-01-01T19:14:27-08:00

Merged in PR 463 on January 1. It reaches the NAS and the VPS with the next release, which has not been cut.

Before a release with it goes to the NAS, tell the session working on the backup overhaul (bryantserver/k8s#4883): it wants to check that release's image layer size and keep it out of a measured night.

Written by an assistant session on Cody's behalf.
