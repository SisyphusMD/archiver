# #449 Remove the permissions field that Forgejo ignores from workflows

- Kind: issue, state: closed, by cody, created 2026-12-29T13:34:40-08:00
- Labels: type:chore; milestone: none

Forgejo does not support the `permissions` field in workflows. It ignores the field and shows a warning on every run.

Still there: `docker-publish.yml`, `fuzz-weekly.yml`, `scan-weekly.yml`.

**Done when** no workflow under `.forgejo/workflows` has the field. Nothing needs a grant in its place, because the field never did anything here. Workflows under `.github/` keep it, since GitHub uses it.
