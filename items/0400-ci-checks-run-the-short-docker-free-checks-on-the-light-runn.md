# #400 ci(checks): run the short Docker-free checks on the light runner pool (only light jobs belong there, #399)

- Kind: pull, state: closed, by cody, created 2026-11-28T19:15:54-08:00
- Labels: none; milestone: none
- refs/pull/400/head -> main, merged: True

Closes #399

Part of bryantserver/k8s#2956: only short, light jobs go to the light runner pool (Cody: "only light jobs should go to light runners").

Moved to `runs-on: ${{ vars.LIGHT_RUNNER || 'ubuntu-latest' }}`, each under 10 s in recent runs, no Docker, services or container:
- Validate CHANGELOG structure (4 s max)
- Check pull-request job trust gates (10 s max)
- Dockerfile download integrity (3 s max)
- Test pipelines never end in grep -q (4 s max)

Left on ubuntu-latest:
- Shellcheck: runs the shellcheck image through `uses: docker://`.
- Bats, Go, Fuzz, PR build, the integration suites, release and scan workflows: Docker, image builds or minutes long.
- publish-release.yml: pushes the release tag, not a check.


## forgejo-actions, 2026-11-28T19:22:09-08:00

<!-- ai-review -->
**AI review** of `6e2db79e60`: Clean, minimal PR that moves exactly the four short Docker-free CI jobs named in issue #399 to the light runner pool. The change is four `runs-on` lines, correctly scoped, with a safe fallback expression, and no unrelated modifications.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->

## cody, 2026-11-28T20:02:27-08:00

Status 2026-11-28 ~20:10 PT (session closed by Cody's request): CI was broken repo-wide by project-rules #171 until #175 merged (main now a65370f3). Left: update this branch onto its base so CI reruns against fixed main, confirm the moved jobs ran on a light runner and every required check is green, then merge via /forgejo-merge and prune the branch/worktree. Order per bryantserver/k8s#2956: project-rules #173 first, then archiver, homebrew-tap, whiskerless, dreame-valetudo, cody/agents (dispatch Cross-repo tests once after merge and confirm it ran on light), k8s last (message the Casa merge-order session first).

## cody, 2026-11-28T20:22:14-08:00

Status: every check is green except AI review, which errors on the SisyphusMD owner exemption (project-rules#178 is unreadable here: the org has no ISSUE_READ_TOKEN secret; another session owns that fix). Left: once that is fixed, re-trigger AI review (close and reopen), confirm the moved jobs ran on a light runner, merge via /forgejo-merge, prune the branch and worktree.


## cody, 2026-11-28T20:24:48-08:00

The owner exemption is reverted; re-running the AI review on this head.


## cody, 2026-11-28T20:43:20-08:00

Merged (main 443ac6e). The four moved checks ran on light runners in this PR run.
