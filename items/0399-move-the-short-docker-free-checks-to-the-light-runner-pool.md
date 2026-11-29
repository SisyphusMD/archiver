# #399 Move the short Docker-free checks to the light runner pool

- Kind: issue, state: closed, by cody, created 2026-11-28T19:14:59-08:00
- Labels: none; milestone: none

Part of bryantserver/k8s#2956: only short, light jobs go to the light runner pool (Cody, 2026-11-28: "only light jobs should go to light runners").

Move this repo's short, Docker-free checks to `runs-on: ${{ vars.LIGHT_RUNNER || 'ubuntu-latest' }}`: Validate CHANGELOG structure, Check pull-request job trust gates, Dockerfile download integrity, Test pipelines never end in grep -q. Each takes under 10 s in recent runs.
