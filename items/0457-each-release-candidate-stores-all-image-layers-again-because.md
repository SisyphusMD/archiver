# #457 Each release candidate stores all image layers again, because the build cache tag is out of date

- Kind: issue, state: closed, by cody, created 2027-01-01T02:10:24-08:00
- Labels: status:in-progress, type:bug; milestone: none

Every release candidate stores all of its image layers again: 616 MB for rc.12, both variants and architectures together.

**Cause:** the publish job reads its build cache from the image tags `:0` and `:0-slim`. They last moved on November 20 with 0.11. Release candidates move only `:release-candidate` and `:release-candidate-slim`.

**Fix:** read the cache from the release candidate tags and from the major version of the release, so 1.0.0 and everything after it has a current cache too.

**Check after the next two releases:** the second one shares its Debian package layers with the first, unless a base image or a package list changed.

Found while measuring where the nightly off-site upload comes from (bryantserver/k8s#4905, step 6 of the approved backup plan, bryantserver/k8s#4883).

## cody, 2027-01-01T02:29:24-08:00

Status: the fix is written and reviewed, and its tests pass. It is not committed yet. Next, after 8:35 AM PT on January 1, when a drive trial on the cluster ends: build two releases in a row in a throwaway registry to prove that the second one stores only what changed, then the pull request. It needs no release of its own.

## cody, 2027-01-01T09:59:03-08:00

Merged on January 1, 2027. Still to check: after the next two releases, the second one should share its large layers with the first. That check is tracked in bryantserver/k8s#4905.
