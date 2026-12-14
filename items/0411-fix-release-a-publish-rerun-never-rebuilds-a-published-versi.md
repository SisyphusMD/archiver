# #411 fix(release): a publish rerun never rebuilds a published version (#410)

- Kind: pull, state: closed, by cody, created 2026-12-06T11:34:49-08:00
- Labels: risk:security, type:bug; milestone: none
- refs/pull/411/head -> main, merged: True

Closes #410

A release tag rerun no longer rebuilds. Each variant leg of `build-and-push` first runs `.forgejo/scripts/published-release.py`, which reads the package inventory (every page; an error fails the job) and decides:

- Not published yet: build, sign and tag as before, but `X.Y` and `X` move only where this version is the newest stable release for them. Prereleases own no rolling alias.
- Already published: the build, candidate push and signing are skipped. The script checks that every platform image's `org.opencontainers.image.revision` is the tagged commit, cosign verifies the existing signature with `cosign.pub`, and only owned aliases that do not already name the digest are re-pointed (registry to registry, `--preserve-digests`).

Also, from the cross-model review:

- Release tags share one concurrency group, and the tag step runs the plan again right before writing, so two releases cannot move an alias backwards between them. A version another run published in the meantime fails the job.
- The GHCR mirror copies only the tags this release owns, from the signed digest, so it never carries a newer release's alias without that release's signature.
- The cosign private key is required only when signing a new digest.
- Registry lookups use the HTTPS registry origin, not `github.server_url`, which is plain HTTP on some runners.

Proof:

- `tests/test_published_release.py` (18 tests, now run in the Bats job): first publication, reruns with correct and with stale aliases, older reruns, prereleases, slim, a foreign source commit, an unreadable inventory, plus the workflow wiring. Against the current workflow, 3 wiring tests fail; with this change, all pass.
- A live read-only run of the script: 1.0.0-rc.7, 1.0.0-rc.7-slim and 0.11.9 return their existing digests with nothing to write; 1.0.0-rc.8 would get only its own tag; 0.11.10 would get `0.11.10 0.11 0`; a wrong source commit and a bad token both fail.
- End to end: rerun the next release's publish job and check that its digest does not change.

Limit: a rerun uses its tagged commit's workflow, so releases tagged before this one still rebuild if rerun. release/0.11 needs the same change for its own tags.


## forgejo-actions, 2026-12-06T11:52:36-08:00

<!-- ai-review -->
**AI review** of `a991a96d3f`: Well-designed and thoroughly tested change that prevents a release publish rerun from rebuilding a published version. The plan script, workflow gating, alias ownership logic, and fail-closed error handling are all correct; the 18 tests cover the important cases including reruns, stale aliases, prereleases, slim variants, foreign commits, and the workflow wiring.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->

## cody, 2026-12-06T13:10:26-08:00

Follow-up in a991a96, from a second review pass (done while porting to release/0.11, #412):

- The GHCR mirror now takes its tag list from the plan rechecked in the tag step, not from the one taken before the build. A release published in between can therefore no longer move GHCR's aliases back.
- New tests run the tag step's real script against stub `docker` and `python3`, and assert the tags it writes: a rerun writes only stale aliases, never the version; a rerun with nothing stale writes nothing; a version published meanwhile writes nothing. If the loop also writes the version tag, three of them fail.
- The mirror step fails loudly if that tag list ever arrives empty.

Not done: retrying transient registry errors in the plan. A failed lookup fails the job closed, and with this change a rerun is safe, so rerunning is the retry.
