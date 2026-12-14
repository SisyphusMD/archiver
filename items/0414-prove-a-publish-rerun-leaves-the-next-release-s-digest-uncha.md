# #414 Prove a publish rerun leaves the next release's digest unchanged

- Kind: issue, state: open, by cody, created 2026-12-06T13:48:27-08:00
- Labels: status:blocked, type:chore; milestone: none

#411 (main) and #413 (release/0.11) make a rerun of a release's publish job skip the build for a version that is already published. Unit tests and a stubbed run of the real tag/push step cover it, but no actual rerun has happened yet.

Trigger: the next archiver release, on either line. Its tag is the first to run the fixed workflow.

Plan: once its publish run has finished, record the release's digest for each tag it owns (and `-slim` on main), rerun the `build-and-push` job, then check:

- the job logs say the version is already published, and no build or candidate push ran;
- every tag the release owns still names the same digest on Forgejo and on GHCR;
- on main, cosign verifies the unchanged digest with `cosign.pub`.
