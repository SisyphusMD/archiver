# #413 fix(release): a publish rerun never rebuilds a published version, 0.11 line (#412)

- Kind: pull, state: closed, by cody, created 2026-12-06T13:31:57-08:00
- Labels: risk:security, type:bug; milestone: none
- refs/pull/413/head -> release/0.11, merged: True

Closes #412

Port of #411 to the 0.11 line: a 0.11.x tag runs this branch's own `docker-publish.yml`, so the fix on main does not cover it.

This branch's publish job is simpler than main's (one image, no signing, pushed per tag straight from the build archive), so the port is:

- `Find what this release may publish` runs `.forgejo/scripts/published-release.py` (same script as main) before the build. The build runs only when the version is not published yet.
- The push step runs the plan again right before writing.
  - Already published: it checks the existing image's `org.opencontainers.image.revision` and copies the published digest to stale owned aliases only (`--preserve-digests`), with no rebuild.
  - Not yet published: it pushes the build to the version plus the aliases this version is the newest release for, so `0.11` and `0` never move back to an older release.
  - A version another run published in the meantime fails the step.
- The GHCR mirror copies only the tags this release owns, as rechecked in the push step.
- Release tags share one concurrency group, and registry lookups use the HTTPS registry origin.

Proof: `tests/test_published_release.py` (21 tests, added to the Bats job) covers the plan, the workflow wiring, and a run of the real push step against stub `docker` and `python3`. That run asserts a rerun never writes the version tag and writes nothing when no alias is stale. Against the current 0.11 workflow, 5 wiring tests fail. Making the rerun loop also write the version fails 2 of the step tests. A live read-only run of the script for 0.11.9 returns its existing digest with nothing to write.

Same limit as main: releases tagged before this one still rebuild if rerun.
