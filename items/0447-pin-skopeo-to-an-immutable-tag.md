# #447 Pin skopeo to an immutable tag

- Kind: issue, state: closed, by cody, created 2026-12-21T17:12:36-08:00
- Labels: none; milestone: none

**Problem:** the image workflows pin a plain `quay.io/skopeo/stable` version tag by digest. quay deletes a tag's old digest when it rebuilds the tag, so a run can fail on an image that no longer exists.

**Plan:** pin `v1.25.1-immutable`, which upstream does not overwrite. This is this repo's part of bryantserver/k8s#5025.

**Done when:** every skopeo pin here uses the `-immutable` tag and its multi-arch digest.

**Requested by:** Cody, through the k8s audit: "Stop deferring work. Do it now and continue through the massive remaining work of this audit".
