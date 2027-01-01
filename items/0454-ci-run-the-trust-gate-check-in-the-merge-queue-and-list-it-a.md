# #454 ci: run the trust gate check in the merge queue and list it as required (it was skipped there, SisyphusMD/project-rules#265)

- Kind: pull, state: closed, by cody, created 2026-12-31T04:59:49-08:00
- Labels: merge-queue; milestone: none
- refs/pull/454/head -> main, merged: True

Refs SisyphusMD/project-rules#265.

`Check pull-request job trust gates` runs on every pull request, but `main` did not require it, so a pull request that dropped a job's trust gate could merge. This lists it with the required checks.

It also makes the job run on the merge queue's branches. It was skipped there, and a skipped required check counts as passed, so the merged result would have gone unchecked. The condition is the one its neighbours use, which also runs it on release tags, so the publish job now waits for it too.

The job installed PyYAML from public PyPI. As a required check that would let a PyPI outage stop every merge, so it uses the house index like the shared lint job.

Requiring it in branch protection follows this merge, after a deliberate failing run on a throwaway pull request.


## forgejo-actions, 2026-12-31T05:00:11-08:00

<!-- ai-review -->
**AI review** of `80ee8c5edc`: Focused CI config change that makes the workflow-guard job run on merge-queue branches and release tags, adds it as a dependency of the publish job, switches its pip source to the house index, and lists it as required in CONTRIBUTING.md — all directly serving project-rules#265.

No findings.

Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W10= -->
