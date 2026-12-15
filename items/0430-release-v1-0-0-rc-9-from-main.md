# #430 Release v1.0.0-rc.9 from main

- Kind: issue, state: closed, by cody, created 2026-12-14T11:36:28-08:00
- Labels: none; milestone: none

Cut v1.0.0-rc.9 from main with the recovery kit SHA256SUMS manifest and the extras hardening from #428 / #429. Use Prepare Release from main with bump `rc` and target `main`, merge the qualified PR through the merge queue, then dispatch Publish Release and verify the tag and Docker images.

After release: the humblepixels/macmini-vms pin bump makes production write a v7 kit. Printed envelopes need reprinting for the new check step.
