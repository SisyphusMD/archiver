"""A publish rerun never rebuilds or re-points a published release."""

import importlib.util
import os
import re
import subprocess
import tempfile
import textwrap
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
        # The plan rechecked at tagging, not the one taken before the build.
        self.assertIn("OWNED: ${{ steps.tag.outputs.owned }}", ghcr)
        self.assertIn('"docker://${SIGNED}"', ghcr)
        self.assertNotIn("META_TAGS", ghcr)

    def test_release_tags_publish_one_at_a_time(self):
        self.assertIn(
            "group: ${{ github.workflow }}-${{ startsWith(github.ref, 'refs/heads/gitea-mq/') && "
            "github.run_id || startsWith(github.ref, 'refs/tags/v') && 'release' || github.ref }}",
            self.text,
        )

    def test_registry_lookups_use_https(self):
        self.assertNotIn("FORGEJO_URL: ${{ github.server_url }}", self.text)
        self.assertEqual(self.text.count("FORGEJO_URL: https://forgejo.bryantserver.com"), 2)

    def test_only_one_build_output_reaches_the_registry(self):
        self.assertEqual(self.text.count("oci-archive:/data/image.tar"), 1)


STUB_DOCKER = """#!/bin/sh
printf '%s\\n' "$*" >> "$DOCKER_LOG"
[ "$1" = create ] && echo stage
exit 0
"""
STUB_PYTHON = """#!/bin/sh
printf '%s\\n' "$*" >> "$PYTHON_LOG"
printf '%s\\n' "$FAKE_PLAN"
"""


def run_step(test, name, env):
    """Run a workflow step's script with docker and python3 stubbed; return (code, docker calls, outputs)."""
    _, body = test.step(name)
    script = textwrap.dedent(body.split("run: |\n", 1)[1])
    script = re.sub(r"\$\{\{[^}]*\}\}", "x", script)
    with tempfile.TemporaryDirectory() as work:
        work = Path(work)
        (work / "bin").mkdir()
        for tool, stub in (("docker", STUB_DOCKER), ("python3", STUB_PYTHON)):
            (work / "bin" / tool).write_text(stub)
            (work / "bin" / tool).chmod(0o755)
        (work / ".forgejo/scripts").mkdir(parents=True)
        (work / ".forgejo/scripts/registry-auth.sh").write_text("exit 0\n")
        (work / "docker.log").touch()
        (work / "python.log").touch()
        (work / "output").touch()
        result = subprocess.run(
            ["bash", "-c", script], cwd=work, capture_output=True, text=True, check=False,
            env={**os.environ, **env, "PATH": f"{work / 'bin'}:{os.environ['PATH']}",
                 "DOCKER_LOG": str(work / "docker.log"), "PYTHON_LOG": str(work / "python.log"),
                 "GITHUB_OUTPUT": str(work / "output"), "FORGEJO_URL": "http://127.0.0.1:9"})
        # The step asks the plan about this exact version, variant and commit.
        test.assertEqual((work / "python.log").read_text().split(),
                         ["-I", ".forgejo/scripts/published-release.py", "0.11.9", *([env["SUFFIX"]] if env.get("SUFFIX") else []), SOURCE])
        return (result.returncode, (work / "docker.log").read_text().splitlines(),
                (work / "output").read_text())


class StepRunTest(unittest.TestCase):
    """The tag step, run for real against stubs, writes exactly the tags the plan allows."""

    step = WorkflowTest.step
    text = WorkflowTest.text
    REPO = "forgejo.bryantserver.com/sisyphusmd/archiver"
    SIGNED = REPO + "@" + "sha256:" + "9" * 64

    def tag(self, existing, plan):
        env = {"REPO": self.REPO, "TAG": "v0.11.9", "SUFFIX": "", "SOURCE": SOURCE,
               "EXISTING": existing, "SIGNED": self.SIGNED, "FAKE_PLAN": plan, "REGISTRY_PAT": "p"}
        code, calls, output = run_step(self, "Tag the signed release", env)
        written = [call.split()[-1].removeprefix("docker://") for call in calls if " copy " in f" {call} "]
        return code, written, output

    def test_rerun_writes_only_stale_aliases_never_the_version(self):
        plan = f"digest={self.SIGNED.split('@')[1]}\ntags=0.11 0\nowned=0.11.9 0.11 0"
        code, written, output = self.tag(self.SIGNED.split("@")[1], plan)
        self.assertEqual(code, 0)
        self.assertEqual(written, [f"{self.REPO}:0.11", f"{self.REPO}:0"])
        self.assertIn("owned=0.11.9 0.11 0", output)

    def test_rerun_with_nothing_stale_writes_nothing(self):
        digest_ = self.SIGNED.split("@")[1]
        code, written, _ = self.tag(digest_, f"digest={digest_}\ntags=\nowned=0.11.9")
        self.assertEqual((code, written), (0, []))

    def test_first_publication_writes_the_planned_tags(self):
        code, written, _ = self.tag("", "digest=\ntags=0.11.9 0.11\nowned=0.11.9 0.11")
        self.assertEqual((code, written), (0, [f"{self.REPO}:0.11.9", f"{self.REPO}:0.11"]))

    def test_version_published_meanwhile_writes_nothing(self):
        code, written, _ = self.tag("", f"digest=sha256:{'1' * 64}\ntags=0.11 0\nowned=0.11.9 0.11 0")
        self.assertNotEqual(code, 0)
        self.assertEqual(written, [])


class ReleaseCacheTests(unittest.TestCase):
    def test_the_cache_follows_candidates_and_stable_releases(self):
        text = (ROOT / ".forgejo/workflows/docker-publish.yml").read_text()
        step = text.split("        id: cache\n", 1)[1]
        script = textwrap.dedent(step.split("        run: |\n", 1)[1].split("\n\n", 1)[0])
        for tag, major in (("v1.0.0-rc.13", "1"), ("v0.11.2", "0"), ("v12.0.3", "12")):
            with tempfile.NamedTemporaryFile("r") as out:
                subprocess.run(["bash", "-c", script], check=True,
                               env={**os.environ, "TAG": tag, "GITHUB_OUTPUT": out.name})
                self.assertEqual(out.read(), f"major={major}\n")
        caches = re.findall(r"cache-from: \|\n((?: +type=registry,\S.*\n)+)", text)
        self.assertEqual(len(caches), 2)
        self.assertLess(text.index("        id: cache\n"), text.index("cache-from: |"))
        for cache in caches:
            self.assertEqual(re.findall(r"IMAGE_NAME }}:(.+)", cache), [
                "release-candidate", "release-candidate-slim",
                "${{ steps.cache.outputs.major }}", "${{ steps.cache.outputs.major }}-slim"])


if __name__ == "__main__":
    unittest.main()
