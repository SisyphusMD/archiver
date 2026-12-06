"""A publish rerun never rebuilds or re-points a published release."""

import importlib.util
import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location(
    "published_release", ROOT / ".forgejo/scripts/published-release.py")
published_release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(published_release)

SOURCE = "a" * 40


def digest(number):
    return f"sha256:{number:064x}"


class FakeForge:
    def __init__(self, tags, revisions=None, inventory_error=None):
        self.tags, self.inventory_error, self.resolved = tags, inventory_error, []
        self.revision_map = revisions or {}

    def inventory(self):
        if self.inventory_error:
            raise self.inventory_error
        return set(self.tags) | {"release-candidate", "release-candidate-slim", "sha256-" + "f" * 64}

    def digest(self, tag):
        self.resolved.append(tag)
        return self.tags[tag]

    def revisions(self, found):
        return self.revision_map.get(found, {SOURCE})


def plan(tags, version, suffix="", **kwargs):
    """(digest, tags to write); `owned` is checked separately."""
    return published_release.plan(FakeForge(tags, **kwargs), version, suffix, SOURCE)[:2]


def owned(tags, version, suffix=""):
    return published_release.plan(FakeForge(tags), version, suffix, SOURCE)[2]


class PlanTest(unittest.TestCase):
    def test_first_publication_owns_its_aliases(self):
        tags = {"0.11.8": digest(8), "0.11": digest(8), "0": digest(8)}
        self.assertEqual(plan(tags, "0.11.9"), ("", ["0.11.9", "0.11", "0"]))
        self.assertEqual(plan({}, "1.0.0"), ("", ["1.0.0", "1.0", "1"]))

    def test_first_publication_behind_a_newer_release_takes_only_its_version(self):
        tags = {"0.11.9": digest(9), "0.11": digest(9), "0": digest(9), "0.10.5": digest(5), "0.10": digest(5)}
        self.assertEqual(plan(tags, "0.11.8"), ("", ["0.11.8"]))
        self.assertEqual(plan(tags, "0.10.6"), ("", ["0.10.6", "0.10"]))

    def test_rerun_with_correct_aliases_writes_nothing(self):
        tags = {"0.11.8": digest(8), "0.11.9": digest(9), "0.11": digest(9), "0": digest(9)}
        self.assertEqual(plan(tags, "0.11.9"), (digest(9), []))

    def test_rerun_repairs_aliases_a_failed_run_left_behind(self):
        tags = {"0.11.8": digest(8), "0.11.9": digest(9), "0.11": digest(8)}
        self.assertEqual(plan(tags, "0.11.9"), (digest(9), ["0.11", "0"]))

    def test_rerun_of_an_older_release_leaves_newer_aliases_alone(self):
        tags = {"0.11.8": digest(8), "0.11.9": digest(9), "0.11": digest(9), "0": digest(9),
                "0.10.5": digest(5), "0.10": digest(5)}
        self.assertEqual(plan(tags, "0.11.8"), (digest(8), []))
        self.assertEqual(plan(tags, "0.10.5"), (digest(5), []))

    def test_prereleases_own_no_alias_and_never_block_one(self):
        tags = {"0.11.9": digest(9), "0.11": digest(9), "0": digest(9),
                "1.0.0-rc.7": digest(17), "1.0.0-rc.7-slim": digest(27)}
        self.assertEqual(plan(tags, "1.0.0-rc.8"), ("", ["1.0.0-rc.8"]))
        self.assertEqual(plan(tags, "1.0.0-rc.7"), (digest(17), []))
        self.assertEqual(plan(tags, "0.11.10"), ("", ["0.11.10", "0.11", "0"]))
        self.assertEqual(plan(tags, "1.0.0"), ("", ["1.0.0", "1.0", "1"]))

    def test_slim_variant_uses_its_own_tags(self):
        tags = {"1.0.0": digest(10), "1.0": digest(10), "1": digest(10),
                "1.0.0-slim": digest(20), "1.0-slim": digest(20)}
        self.assertEqual(plan(tags, "1.0.0", "-slim"), (digest(20), ["1-slim"]))
        self.assertEqual(plan(tags, "1.0.1", "-slim"), ("", ["1.0.1-slim", "1.0-slim", "1-slim"]))
        # A slim tag counts as its release, so an older full leg does not claim the aliases.
        self.assertEqual(plan({"1.0.1-slim": digest(21)}, "1.0.0"), ("", ["1.0.0"]))

    def test_mirror_gets_every_tag_the_release_owns_and_no_other(self):
        tags = {"0.11.8": digest(8), "0.11.9": digest(9), "0.11": digest(9), "0": digest(9)}
        self.assertEqual(owned(tags, "0.11.9"), ["0.11.9", "0.11", "0"])
        self.assertEqual(owned(tags, "0.11.8"), ["0.11.8"])
        self.assertEqual(owned(tags, "1.0.0-rc.8", "-slim"), ["1.0.0-rc.8-slim"])

    def test_published_image_from_another_commit_is_refused(self):
        tags = {"0.11.9": digest(9), "0.11": digest(9), "0": digest(9)}
        with self.assertRaisesRegex(RuntimeError, "not touching it"):
            plan(tags, "0.11.9", revisions={digest(9): {"b" * 40}})
        with self.assertRaisesRegex(RuntimeError, "not touching it"):
            plan(tags, "0.11.9", revisions={digest(9): {SOURCE, ""}})
        with self.assertRaisesRegex(RuntimeError, "not touching it"):
            plan(tags, "0.11.9", revisions={digest(9): set()})

    def test_unreadable_inventory_fails_instead_of_reading_as_unpublished(self):
        with self.assertRaises(OSError):
            plan({}, "0.11.9", inventory_error=OSError("HTTP 401"))

    def test_only_release_versions_and_known_variants(self):
        for version in ("v0.11.9", "0.11", "latest", "", "01.2.3"):
            with self.subTest(version=version), self.assertRaises(ValueError):
                plan({}, version)
        with self.assertRaises(ValueError):
            plan({}, "0.11.9", "-fat")


class WorkflowTest(unittest.TestCase):
    """The publish job builds, signs and pushes only when the plan finds nothing published."""

    text = (ROOT / ".forgejo/workflows/docker-publish.yml").read_text()

    def step(self, name):
        match = re.search(r"\n      - name: " + re.escape(name) + r"\n(.*?)(?=\n      - |\n  [a-z-]+:\n)",
                          self.text, re.DOTALL)
        self.assertIsNotNone(match, name)
        return match.start(), match.group(1)

    def test_plan_runs_before_anything_is_built(self):
        plan_at, plan_step = self.step("Find what this release may publish")
        self.assertIn("id: plan", plan_step)
        self.assertIn(".forgejo/scripts/published-release.py", plan_step)
        for name in ("Build (multi-arch, OCI archive output)",
                     "Push the candidate to cluster Forgejo via skopeo"):
            at, body = self.step(name)
            self.assertLess(plan_at, at, name)
            self.assertIn("if: steps.plan.outputs.digest == ''", body, name)
        # The fallback build runs only after the gated build failed, never after it was skipped.
        _, fallback = self.step("Build without attestations (the attested build failed)")
        self.assertIn("if: steps.build.outcome == 'failure'", fallback)

    def test_existing_release_is_verified_not_signed_again(self):
        _, sign = self.step("Sign the release, or verify the published one (cosign)")
        self.assertIn("steps.plan.outputs.digest || steps.push.outputs.digest", sign)
        self.assertRegex(sign, r'if \[ -z "\$EXISTING" \]; then\n\s+docker run [^\n]*\n\s+sign ')
        self.assertIn(" verify --key", sign)
        # Signing secrets are needed only to sign; a rerun verifies with cosign.pub.
        self.assertRegex(sign, r'if \[ -z "\$EXISTING" \]; then\n\s+\[ -n "\$COSIGN_PRIVATE_KEY" \]')

    def test_tags_come_from_a_fresh_plan(self):
        _, tag = self.step("Tag the signed release")
        self.assertIn(".forgejo/scripts/published-release.py", tag)
        self.assertIn('= "$EXISTING" ]', tag)
        self.assertNotIn("META_TAGS", tag)

    def test_public_mirror_copies_only_owned_tags_from_the_signed_digest(self):
        _, ghcr = self.step("Mirror to GitHub Container Registry via skopeo (per tag)")
        self.assertIn("OWNED: ${{ steps.plan.outputs.owned }}", ghcr)
        self.assertIn('"docker://${SIGNED}"', ghcr)
        self.assertNotIn("META_TAGS", ghcr)

    def test_release_tags_publish_one_at_a_time(self):
        self.assertIn("group: ${{ github.workflow }}-${{ startsWith(github.ref, 'refs/tags/v') && 'release' || github.ref }}",
                      self.text)

    def test_registry_lookups_use_https(self):
        self.assertNotIn("FORGEJO_URL: ${{ github.server_url }}", self.text)
        self.assertEqual(self.text.count("FORGEJO_URL: https://forgejo.bryantserver.com"), 2)

    def test_only_one_build_output_reaches_the_registry(self):
        self.assertEqual(self.text.count("oci-archive:/data/image.tar"), 1)


if __name__ == "__main__":
    unittest.main()
