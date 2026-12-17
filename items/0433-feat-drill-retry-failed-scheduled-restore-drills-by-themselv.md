# #433 feat(drill): retry failed scheduled restore drills by themselves

- Kind: pull, state: closed, by cody, created 2026-12-16T13:21:49-08:00
- Labels: merge-queue; milestone: none
- refs/pull/433/head -> main, merged: True

Closes #432.

A scheduled restore drill that failed stayed due until its next cron slot. On a monthly schedule that left a failure unproven for up to a month unless someone ran the drill by hand.

- Failed or interrupted scheduled drills, default and named, now retry only their pending selections. The waits are 24 hours, then 3 days, then 7 days each time, counted from the end of each run.
- An earlier cron slot replaces the retry. A manual pass clears it, and a manual failure never brings it forward.
- The attempt count and next retry survive restarts. A drill that failed under an older version is picked up too.
- `RESTORE_DRILL_RETRY` sets the first delay. `0` or `off` keeps today's behaviour.
- `archiver status` and `status --json` show the next retry.
- All selections are now recorded before the first restore, so a drill stopped on one storage no longer forgets the others.

ADR 56 amends ADR 52. Kit drills and deep checks are unchanged.

**Upgrade note:** a drill whose last scheduled run failed more than a day ago starts its retry soon after the upgrade.

**Tests:** failure then pass, growing delays, restarts, older state files, cron before a retry, retries off, manual runs, the wall clock stepping back, a stop partway through several storages, and shutdowns that must not count as attempts. Unit tests, vet and the race checks pass.

An independent review found four defects: an early wake, storages missed after a stop, a dropped cron run and shutdown counting. Each is fixed with a test that failed first.

Large diff: one behaviour across the scheduler, the saved drill state, the setting and status. Merging only part of it could retry without a saved delay or lose a pending restore. About half of the added lines are tests.


## forgejo-actions, 2026-12-16T13:29:55-08:00

<!-- ai-review -->
**AI review** of `78fee04b5d`: The PR is well-implemented with comprehensive tests covering all the scenarios from the issue. The scheduler logic correctly handles the interaction between cron and retry deadlines, the state persistence is sound, and the pointer-based drill state refactor is correct. F5 is withdrawn: the author's explanation is correct — a cron run that arrives before the retry deadline performs the same pending work (verified in `pick()`), so the retry is not lost but handled by the earlier trigger, which is the documented ADR 56 behavior.

### Withdrawn

- **F5** (blocking, `internal/daemon/daemon.go:163`) Retry with a past deadline is silently skipped when cron is in the future: Withdrawing. The author's reply is correct: `pick()` in `internal/restore/drill.go` returns pending selections on a cron run for the default drill (`o.Service == "" && o.Named == "" && len(pending) > 0`), and a named drill's regular selection covers all services including pending ones. So the cron run does the pending work; the retry is not lost. If the cron run is dropped (NotStarted), the state keeps its `NextRetry` and the next scheduler iteration re-evaluates. Forcing `next = retryAfter` would skip a nearer cron slot, contradicting ADR 56's "earlier of cron and its retry." `TestDrillRetrySkipAndResume` and `TestDrillRetryAndCronShareOneSchedule` cover this.
  - Reviewer: Agreed — the cron run performs the same pending work, so the retry deadline is not silently dropped. The ADR-documented "earlier of cron and retry" behavior is correct here. Withdrawing.
- **F4** (suggestion, `internal/daemon/daemon.go:155`) Past-slot skip sets next=now, making the next iteration's cron check a no-op: On re-examination the assignment is not dead. Without `next = now`, the next iteration calls `j.expr.Next(pastSlot)`, which can return another past slot (e.g. a per-minute cron when the daemon is several minutes behind). Setting `next = now` ensures `Next(now)` returns a future slot and the loop advances. The assignment is load-bearing. Withdrawing.
  - Reviewer: I was wrong — the assignment prevents the loop from repeatedly computing past slots when the cron fires more often than the daemon's catch-up interval. Withdrawing.
- **F1** (suggestion, `cmd/archiver/entrypoint.go:224`) Entrypoint catch-up drill runs without trigger, treated as manual: The author's reply is correct: the catch-up loop is reached only after the daemon branch has returned (manual mode, no schedule set). With no scheduler and no schedule, there is nothing to retry and no scheduled drill to count. ADR 56 limits retries to scheduled drills, and `interruptedRuns` now skips a named drill whose schedule was removed. With a schedule set, the daemon's own catch-up passes the trigger correctly.
  - Reviewer: Agreed — the loop is unreachable when a schedule exists, so the scenario cannot occur. Withdrawing.
- **F2** (suggestion, `internal/lockstate/drill.go:62`) PrepareRetry can overwrite a valid NextRetry from a prior FinishDrill: On re-examination the guard `s.NextRetry == 0` prevents overwriting a valid scheduled retry, and `!s.LastManual` prevents resurrecting manual failures. The upgrade path (NextRetry==0, LastFailed, !LastManual) is the only case that fires. No issue.
  - Reviewer: Agreed — the `NextRetry == 0` and `!LastManual` guards make the logic sound. Withdrawing.

### Resolved

- **F3** (suggestion, `internal/restore/drill.go:163`) Retry trigger check after lock acquisition may silently skip a due retry: The skipped-retry path now logs an Info line: 'Skipped the retry of restore drill %s: another run finished or postponed it.' The drill log is self-explanatory.
  - Reviewer: Fixed as suggested.


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjUiLCAiZmlsZSI6ICJpbnRlcm5hbC9kYWVtb24vZGFlbW9uLmdvIiwgImxpbmUiOiAxNjMsICJzZXZlcml0eSI6ICJibG9ja2luZyIsICJzdGF0dXMiOiAid2l0aGRyYXduIiwgInRpdGxlIjogIlJldHJ5IHdpdGggYSBwYXN0IGRlYWRsaW5lIGlzIHNpbGVudGx5IHNraXBwZWQgd2hlbiBjcm9uIGlzIGluIHRoZSBmdXR1cmUiLCAiZGV0YWlsIjogIldpdGhkcmF3aW5nLiBUaGUgYXV0aG9yJ3MgcmVwbHkgaXMgY29ycmVjdDogYHBpY2soKWAgaW4gYGludGVybmFsL3Jlc3RvcmUvZHJpbGwuZ29gIHJldHVybnMgcGVuZGluZyBzZWxlY3Rpb25zIG9uIGEgY3JvbiBydW4gZm9yIHRoZSBkZWZhdWx0IGRyaWxsIChgby5TZXJ2aWNlID09IFwiXCIgJiYgby5OYW1lZCA9PSBcIlwiICYmIGxlbihwZW5kaW5nKSA+IDBgKSwgYW5kIGEgbmFtZWQgZHJpbGwncyByZWd1bGFyIHNlbGVjdGlvbiBjb3ZlcnMgYWxsIHNlcnZpY2VzIGluY2x1ZGluZyBwZW5kaW5nIG9uZXMuIFNvIHRoZSBjcm9uIHJ1biBkb2VzIHRoZSBwZW5kaW5nIHdvcms7IHRoZSByZXRyeSBpcyBub3QgbG9zdC4gSWYgdGhlIGNyb24gcnVuIGlzIGRyb3BwZWQgKE5vdFN0YXJ0ZWQpLCB0aGUgc3RhdGUga2VlcHMgaXRzIGBOZXh0UmV0cnlgIGFuZCB0aGUgbmV4dCBzY2hlZHVsZXIgaXRlcmF0aW9uIHJlLWV2YWx1YXRlcy4gRm9yY2luZyBgbmV4dCA9IHJldHJ5QWZ0ZXJgIHdvdWxkIHNraXAgYSBuZWFyZXIgY3JvbiBzbG90LCBjb250cmFkaWN0aW5nIEFEUiA1NidzIFwiZWFybGllciBvZiBjcm9uIGFuZCBpdHMgcmV0cnkuXCIgYFRlc3REcmlsbFJldHJ5U2tpcEFuZFJlc3VtZWAgYW5kIGBUZXN0RHJpbGxSZXRyeUFuZENyb25TaGFyZU9uZVNjaGVkdWxlYCBjb3ZlciB0aGlzLiIsICJyZXNwb25zZSI6ICJBZ3JlZWQgXHUyMDE0IHRoZSBjcm9uIHJ1biBwZXJmb3JtcyB0aGUgc2FtZSBwZW5kaW5nIHdvcmssIHNvIHRoZSByZXRyeSBkZWFkbGluZSBpcyBub3Qgc2lsZW50bHkgZHJvcHBlZC4gVGhlIEFEUi1kb2N1bWVudGVkIFwiZWFybGllciBvZiBjcm9uIGFuZCByZXRyeVwiIGJlaGF2aW9yIGlzIGNvcnJlY3QgaGVyZS4gV2l0aGRyYXdpbmcuIn0sIHsiaWQiOiAiRjQiLCAiZmlsZSI6ICJpbnRlcm5hbC9kYWVtb24vZGFlbW9uLmdvIiwgImxpbmUiOiAxNTUsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiUGFzdC1zbG90IHNraXAgc2V0cyBuZXh0PW5vdywgbWFraW5nIHRoZSBuZXh0IGl0ZXJhdGlvbidzIGNyb24gY2hlY2sgYSBuby1vcCIsICJkZXRhaWwiOiAiT24gcmUtZXhhbWluYXRpb24gdGhlIGFzc2lnbm1lbnQgaXMgbm90IGRlYWQuIFdpdGhvdXQgYG5leHQgPSBub3dgLCB0aGUgbmV4dCBpdGVyYXRpb24gY2FsbHMgYGouZXhwci5OZXh0KHBhc3RTbG90KWAsIHdoaWNoIGNhbiByZXR1cm4gYW5vdGhlciBwYXN0IHNsb3QgKGUuZy4gYSBwZXItbWludXRlIGNyb24gd2hlbiB0aGUgZGFlbW9uIGlzIHNldmVyYWwgbWludXRlcyBiZWhpbmQpLiBTZXR0aW5nIGBuZXh0ID0gbm93YCBlbnN1cmVzIGBOZXh0KG5vdylgIHJldHVybnMgYSBmdXR1cmUgc2xvdCBhbmQgdGhlIGxvb3AgYWR2YW5jZXMuIFRoZSBhc3NpZ25tZW50IGlzIGxvYWQtYmVhcmluZy4gV2l0aGRyYXdpbmcuIiwgInJlc3BvbnNlIjogIkkgd2FzIHdyb25nIFx1MjAxNCB0aGUgYXNzaWdubWVudCBwcmV2ZW50cyB0aGUgbG9vcCBmcm9tIHJlcGVhdGVkbHkgY29tcHV0aW5nIHBhc3Qgc2xvdHMgd2hlbiB0aGUgY3JvbiBmaXJlcyBtb3JlIG9mdGVuIHRoYW4gdGhlIGRhZW1vbidzIGNhdGNoLXVwIGludGVydmFsLiBXaXRoZHJhd2luZy4ifSwgeyJpZCI6ICJGMSIsICJmaWxlIjogImNtZC9hcmNoaXZlci9lbnRyeXBvaW50LmdvIiwgImxpbmUiOiAyMjQsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiRW50cnlwb2ludCBjYXRjaC11cCBkcmlsbCBydW5zIHdpdGhvdXQgdHJpZ2dlciwgdHJlYXRlZCBhcyBtYW51YWwiLCAiZGV0YWlsIjogIlRoZSBhdXRob3IncyByZXBseSBpcyBjb3JyZWN0OiB0aGUgY2F0Y2gtdXAgbG9vcCBpcyByZWFjaGVkIG9ubHkgYWZ0ZXIgdGhlIGRhZW1vbiBicmFuY2ggaGFzIHJldHVybmVkIChtYW51YWwgbW9kZSwgbm8gc2NoZWR1bGUgc2V0KS4gV2l0aCBubyBzY2hlZHVsZXIgYW5kIG5vIHNjaGVkdWxlLCB0aGVyZSBpcyBub3RoaW5nIHRvIHJldHJ5IGFuZCBubyBzY2hlZHVsZWQgZHJpbGwgdG8gY291bnQuIEFEUiA1NiBsaW1pdHMgcmV0cmllcyB0byBzY2hlZHVsZWQgZHJpbGxzLCBhbmQgYGludGVycnVwdGVkUnVuc2Agbm93IHNraXBzIGEgbmFtZWQgZHJpbGwgd2hvc2Ugc2NoZWR1bGUgd2FzIHJlbW92ZWQuIFdpdGggYSBzY2hlZHVsZSBzZXQsIHRoZSBkYWVtb24ncyBvd24gY2F0Y2gtdXAgcGFzc2VzIHRoZSB0cmlnZ2VyIGNvcnJlY3RseS4iLCAicmVzcG9uc2UiOiAiQWdyZWVkIFx1MjAxNCB0aGUgbG9vcCBpcyB1bnJlYWNoYWJsZSB3aGVuIGEgc2NoZWR1bGUgZXhpc3RzLCBzbyB0aGUgc2NlbmFyaW8gY2Fubm90IG9jY3VyLiBXaXRoZHJhd2luZy4ifSwgeyJpZCI6ICJGMiIsICJmaWxlIjogImludGVybmFsL2xvY2tzdGF0ZS9kcmlsbC5nbyIsICJsaW5lIjogNjIsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiUHJlcGFyZVJldHJ5IGNhbiBvdmVyd3JpdGUgYSB2YWxpZCBOZXh0UmV0cnkgZnJvbSBhIHByaW9yIEZpbmlzaERyaWxsIiwgImRldGFpbCI6ICJPbiByZS1leGFtaW5hdGlvbiB0aGUgZ3VhcmQgYHMuTmV4dFJldHJ5ID09IDBgIHByZXZlbnRzIG92ZXJ3cml0aW5nIGEgdmFsaWQgc2NoZWR1bGVkIHJldHJ5LCBhbmQgYCFzLkxhc3RNYW51YWxgIHByZXZlbnRzIHJlc3VycmVjdGluZyBtYW51YWwgZmFpbHVyZXMuIFRoZSB1cGdyYWRlIHBhdGggKE5leHRSZXRyeT09MCwgTGFzdEZhaWxlZCwgIUxhc3RNYW51YWwpIGlzIHRoZSBvbmx5IGNhc2UgdGhhdCBmaXJlcy4gTm8gaXNzdWUuIiwgInJlc3BvbnNlIjogIkFncmVlZCBcdTIwMTQgdGhlIGBOZXh0UmV0cnkgPT0gMGAgYW5kIGAhTGFzdE1hbnVhbGAgZ3VhcmRzIG1ha2UgdGhlIGxvZ2ljIHNvdW5kLiBXaXRoZHJhd2luZy4ifSwgeyJpZCI6ICJGMyIsICJmaWxlIjogImludGVybmFsL3Jlc3RvcmUvZHJpbGwuZ28iLCAibGluZSI6IDE2MywgInNldmVyaXR5IjogInN1Z2dlc3Rpb24iLCAic3RhdHVzIjogInJlc29sdmVkIiwgInRpdGxlIjogIlJldHJ5IHRyaWdnZXIgY2hlY2sgYWZ0ZXIgbG9jayBhY3F1aXNpdGlvbiBtYXkgc2lsZW50bHkgc2tpcCBhIGR1ZSByZXRyeSIsICJkZXRhaWwiOiAiVGhlIHNraXBwZWQtcmV0cnkgcGF0aCBub3cgbG9ncyBhbiBJbmZvIGxpbmU6ICdTa2lwcGVkIHRoZSByZXRyeSBvZiByZXN0b3JlIGRyaWxsICVzOiBhbm90aGVyIHJ1biBmaW5pc2hlZCBvciBwb3N0cG9uZWQgaXQuJyBUaGUgZHJpbGwgbG9nIGlzIHNlbGYtZXhwbGFuYXRvcnkuIiwgInJlc3BvbnNlIjogIkZpeGVkIGFzIHN1Z2dlc3RlZC4ifV0= -->

## cody, 2026-12-16T13:46:40-08:00

**F1:** not applied. That loop runs only in manual mode, after the branch that starts the daemon has returned (`entrypoint.go`, "Without the daemon"). No schedule is set there, so there is no scheduler to retry anything and no scheduled drill to count. ADR 56 limits retries to scheduled drills, and `interruptedRuns` skips a named drill whose schedule was removed. With a schedule set, the daemon's own catch-up passes the trigger, as you note.

**F3:** fixed. The skipped retry now writes one line to the drill log.

## cody, 2026-12-16T14:03:15-08:00

Correction to my earlier reply about the skipped-retry message: it does not go to the drill log. At that point `drill.log` still belongs to the previous run, so the line now goes to the container log on stdout, at info level. Both ways a retry can become unnecessary have a test: another run finished it, or moved it back.

## cody, 2026-12-16T14:21:43-08:00

F5: the waiting work is not lost when cron comes first, so I am keeping this as it is.

- **The cron run does the pending work.** For the default drill, `pick` in `internal/restore/drill.go` (line 518) returns the storage's pending selections when there are any, on a cron run as on a retry. A named drill runs its full selection, which includes them. Running the retry an hour later as well would repeat the same restore.
- **A cron run that is dropped changes nothing.** The state keeps its `NextRetry`, so the next pass of the loop compares the retry (`retryAfter`) with the following cron slot again. If cron keeps coming sooner, each of those runs attempts the pending work.
- **Forcing `next = retryAfter` would skip a cron slot** that comes sooner. That delays the pending work and drops a regular run.

This is the documented behavior: ADR 56 says each job waits for the earlier of cron and its retry, and that an unchanged deadline is tried again in an hour unless cron comes first. `TestDrillRetryAfterUnchangedOrPostponedDeadline` and `TestDrillRetryAndCronShareOneSchedule` cover the scheduler side. `TestDrillRetrySkipAndResume` covers a cron run with pending work.
