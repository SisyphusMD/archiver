"""Decide what a release publish may write, so a rerun never rebuilds a published version.

    published-release.py VERSION SUFFIX EXPECT_REVISION

Prints `digest=` (the digest already published for VERSION+SUFFIX, empty for a first
publication) and `tags=` (the tags this run points at the release: for a first publication the
version and the rolling aliases it is the newest release for; for a rerun only those aliases
that do not already name it) and `owned=` (the version and every rolling alias it is the newest
release for, which the public mirror copies). Reads FORGEJO_URL, REGISTRY_REPOSITORY (owner/name),
REGISTRY_USER and REGISTRY_PAT from the environment.
"""

import base64
import json
import os
import re
import sys
import urllib.parse
import urllib.request

STABLE = re.compile(r"(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)")
RELEASE = re.compile(STABLE.pattern + r"(-[0-9A-Za-z.-]+)?")
REVISION_LABEL = "org.opencontainers.image.revision"
INDEX_TYPES = (
    "application/vnd.oci.image.index.v1+json",
    "application/vnd.docker.distribution.manifest.list.v2+json",
)
MANIFEST_TYPES = (
    "application/vnd.oci.image.manifest.v1+json",
    "application/vnd.docker.distribution.manifest.v2+json",
)


def stable(version):
    match = STABLE.fullmatch(version)
    return tuple(map(int, match.groups())) if match else None


def releases(tags):
    """The versions in the inventory, from either variant (the release set is the same)."""
    found = set()
    for tag in tags:
        base = tag.removesuffix("-slim")
        if RELEASE.fullmatch(base):
            found.add(base)
    return found


def owned_aliases(version, published):
    """The rolling aliases VERSION is the newest stable release for; a prerelease owns none."""
    own = stable(version)
    if own is None:
        return []
    others = [release for release in map(stable, published) if release]
    aliases = []
    for alias, width in ((f"{own[0]}.{own[1]}", 2), (str(own[0]), 1)):
        if not any(other[:width] == own[:width] and other > own for other in others):
            aliases.append(alias)
    return aliases


def plan(forge, version, suffix, expect_revision):
    if not RELEASE.fullmatch(version):
        raise ValueError(f"{version!r} is not a release version")
    if suffix not in ("", "-slim"):
        raise ValueError(f"unknown variant suffix {suffix!r}")
    # The inventory is authoritative; an error reading it must never read as "not published".
    tags = forge.inventory()
    owned = [version + suffix] + [alias + suffix for alias in owned_aliases(version, releases(tags) | {version})]
    if version + suffix not in tags:
        return "", owned, owned
    digest = forge.digest(version + suffix)
    revisions = forge.revisions(digest)
    if not revisions or revisions != {expect_revision}:
        raise RuntimeError(
            f"{version}{suffix} is published as {digest} from {sorted(revisions)}, "
            f"not from {expect_revision}; not touching it"
        )
    stale = [alias for alias in owned[1:] if alias not in tags or forge.digest(alias) != digest]
    return digest, stale, owned


class Forge:
    def __init__(self, url, repository, user, token):
        self.url = url.rstrip("/")
        self.owner, self.name = repository.lower().split("/", 1)
        self.user, self.token = user, token
        self.bearer = None

    def _open(self, request):
        with urllib.request.urlopen(request, timeout=60) as response:
            return response.headers, response.read()

    def inventory(self):
        tags, page = set(), 1
        while True:
            query = urllib.parse.urlencode(
                {"type": "container", "q": self.name, "page": page, "limit": 50})
            request = urllib.request.Request(f"{self.url}/api/v1/packages/{self.owner}?{query}")
            request.add_header("Authorization", f"token {self.token}")
            entries = json.loads(self._open(request)[1])
            if not isinstance(entries, list):
                raise RuntimeError("package inventory is not a list")
            if not entries:
                return tags
            tags.update(entry["version"] for entry in entries if entry.get("name") == self.name)
            page += 1

    def _registry(self, path, accept):
        if self.bearer is None:
            scope = urllib.parse.quote(f"repository:{self.owner}/{self.name}:pull")
            request = urllib.request.Request(f"{self.url}/v2/token?scope={scope}")
            basic = base64.b64encode(f"{self.user}:{self.token}".encode()).decode()
            request.add_header("Authorization", f"Basic {basic}")
            self.bearer = json.loads(self._open(request)[1])["token"]
        request = urllib.request.Request(f"{self.url}/v2/{self.owner}/{self.name}/{path}")
        request.add_header("Authorization", f"Bearer {self.bearer}")
        request.add_header("Accept", ", ".join(accept))
        return self._open(request)

    def digest(self, tag):
        headers, _ = self._registry(f"manifests/{tag}", INDEX_TYPES + MANIFEST_TYPES)
        digest = headers.get("Docker-Content-Digest", "")
        if not digest.startswith("sha256:"):
            raise RuntimeError(f"no digest for {tag}")
        return digest

    def revisions(self, digest):
        """The source revision label of every platform image under DIGEST."""
        _, body = self._registry(f"manifests/{digest}", INDEX_TYPES + MANIFEST_TYPES)
        manifest = json.loads(body)
        images = [manifest]
        if manifest.get("manifests") is not None:
            images = []
            for entry in manifest["manifests"]:
                # BuildKit's attestation manifests sit in the index as unknown/unknown.
                if entry.get("platform", {}).get("os") == "unknown":
                    continue
                _, body = self._registry(f"manifests/{entry['digest']}", MANIFEST_TYPES)
                images.append(json.loads(body))
        found = set()
        for image in images:
            _, body = self._registry(f"blobs/{image['config']['digest']}", ("*/*",))
            labels = (json.loads(body).get("config") or {}).get("Labels") or {}
            found.add(labels.get(REVISION_LABEL, ""))
        return found


def main():
    version, suffix, expect_revision = sys.argv[1:4]
    forge = Forge(os.environ["FORGEJO_URL"], os.environ["REGISTRY_REPOSITORY"],
                  os.environ["REGISTRY_USER"], os.environ["REGISTRY_PAT"])
    digest, tags, owned = plan(forge, version, suffix, expect_revision)
    print("digest=" + digest)
    print("tags=" + " ".join(tags))
    print("owned=" + " ".join(owned))


if __name__ == "__main__":
    main()
