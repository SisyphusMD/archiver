# #410 A rerun of a release's publish job rebuilds and re-pushes a published version

- Kind: issue, state: closed, by cody, created 2026-12-06T11:34:27-08:00
- Labels: risk:security, type:bug; milestone: none

## Problem

A release tag push runs `build-and-push` in `.forgejo/workflows/docker-publish.yml`. Rerunning that job (or the whole run) for a tag that already published builds the image again, signs the new digest and copies it over every tag the release owns: `X.Y.Z` and, for a stable release, `X.Y` and `X` (and the `-slim` twins). The mirrors then copy those tags to the NAS registry and GHCR. A numbered release can therefore silently get a second digest, so anyone who pinned or verified the first one sees the tag change under them. Rerunning an older stable tag also moves `X.Y` and `X` back to it.

`publish-release.yml` is not affected: it only pushes the release's Git tag and already treats an existing, matching tag as done.

## Fix

Before building, each variant leg reads the registry's package inventory (every page; an unreadable inventory fails the job rather than reading as "never published"):

- Version not published yet: build, sign and tag as today, except that `X.Y` and `X` move only where this version is the newest release for them. Prereleases own no rolling alias.
- Version already published: skip the build, the candidate push and the signing. Check that the existing image's `org.opencontainers.image.revision` label is the tagged commit and that `cosign.pub` verifies its signature, then point only the rolling aliases this version is still the newest release for, copying registry to registry so the digest stays the same. The trivy scan, mirrors and release reconciliation then run as before, so a rerun still repairs a failed mirror.

The decision lives in a small script with unit tests (first publication, rerun with correct aliases, rerun repairing aliases a failed run left behind, aliases owned by a newer release or another line, prereleases, the slim suffix, an unreadable inventory) and a test that the workflow puts the build, sign and tag steps behind it.

Limit: a rerun uses the workflow of its tagged commit, so releases tagged before this fix still rebuild if rerun.


## cody, 2026-12-06T11:34:34-08:00

In progress: fix on branch fix/410-publish-rerun, PR to follow.

## cody, 2026-12-06T13:32:16-08:00

Fixed on main by #411 (merge 96ba930); releases tagged from main from now on skip the rebuild on a rerun. The release/0.11 line is #412. End-to-end check: rerun the next release's publish job and confirm its digest does not change.
