# #434 Release v1.0.0-rc.10 from main

- Kind: issue, state: closed, by cody, created 2026-12-16T14:38:17-08:00
- Labels: status:in-progress, type:chore; milestone: none

Release the next 1.0.0 release candidate from `main`.

It ships the automatic retry of failed or interrupted scheduled restore drills (#432, ADR 56): the first after 24 hours, then 3 days, then weekly, with the next retry shown in `archiver status`.

**Done when** the release is published, and the two images are in the registry under its tag.
