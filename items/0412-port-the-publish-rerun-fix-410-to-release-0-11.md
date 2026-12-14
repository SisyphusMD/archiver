# #412 Port the publish-rerun fix (#410) to release/0.11

- Kind: issue, state: closed, by cody, created 2026-12-06T12:12:47-08:00
- Labels: risk:security, type:bug; milestone: none

A release tag runs the workflow of its own commit, so the fix for #410 on main does not cover tags cut from `release/0.11`. Rerunning a 0.11.x publish job would still rebuild and re-push that version.

Trigger: #411 merged on main.

Plan: cherry-pick #411 onto `release/0.11` and adapt it to that branch's `docker-publish.yml` (it may differ in variants, signing and mirror steps). Same tests, run there in CI; a read-only check that a published 0.11.x version plans no build and no tag writes.


## cody, 2026-12-06T13:32:07-08:00

Unblocked: #411 merged (main 96ba930). Port in progress as #413.

## cody, 2026-12-06T13:47:43-08:00

Fixed on release/0.11 by #413 (merge cdc988e): 0.11.x tags cut from now on skip the rebuild on a rerun. The #413 merge closed this issue.
