# #422 chore(deps): update dependency rclone/rclone to v1.76.1

- Kind: pull, state: open, by renovate, created 2026-12-09T13:03:23-08:00
- Labels: none; milestone: none
- renovate/rclone-rclone-1.76.x -> main, merged: False

This PR contains the following updates:

| Package | Update | Change |
|---|---|---|
| [rclone/rclone](https://github.com/rclone/rclone) | patch | `1.76.0` → `1.76.1` |

---

### Release Notes

<details>
<summary>rclone/rclone</summary>

### [`v1.76.1`](https://github.com/rclone/rclone/releases/tag/v1.76.1): rclone v1.76.1

[Compare Source](https://github.com/rclone/rclone/compare/v1.76.0...v1.76.1)

This is the v1.76.1 release of rclone.

Full details of the changes can be found in [the changelog](https://rclone.org/changelog/#v1-76-1-2026-12-09).

</details>

---

### Configuration

📅 **Schedule**: (UTC)

- Branch creation
  - At any time (no schedule defined)
- Automerge
  - At any time (no schedule defined)

🚦 **Automerge**: Disabled by config. Please merge this manually once you are satisfied.

♻ **Rebasing**: Whenever PR becomes conflicted, or you tick the rebase/retry checkbox.

🔕 **Ignore**: Close this PR and you won't be reminded about this update again.

---

 - [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box

---

Refs #349: standing issue for dependency updates.
<!--renovate-debug:eyJjcmVhdGVkSW5WZXIiOiI0NS4yNS4yIiwibGFiZWxzIjpbInBhdGNoLXVwZGF0ZSJdLCJ0YXJnZXRCcmFuY2giOiJtYWluIiwidXBkYXRlZEluVmVyIjoiNDUuNDguNSJ9-->


## forgejo-actions, 2026-12-09T13:03:42-08:00

<!-- ai-review -->
**AI review** of `8af65b46d3`: Renovate patch bump of rclone 1.76.0→1.76.1. The SHA256 checksums are intentionally left for the maintainer per the documented workflow for checksum-pinned downloads in CONTRIBUTING.md; no other issues found.

### Withdrawn

- **F1** (blocking, `Dockerfile:54`) SHA256 checksums not updated for rclone 1.76.1: RCLONE_VERSION is bumped to 1.76.1 (line 53) but RCLONE_SHA256_AMD64 (line 54) and RCLONE_SHA256_ARM64 (line 55) still hold the 1.76.0 digests. The Dockerfile's download step verifies these checksums, so the build will fail. Per CONTRIBUTING.md, checksum-pinned downloads need a maintainer to update the checksums. Replace both ARG values with the correct SHA256 digests for the rclone 1.76.1 linux-amd64 and linux-arm64 binaries before merging.
  - Reviewer: Withdrawing. CONTRIBUTING.md explicitly documents this workflow: 'Renovate applies merge-queue to patch and digest updates except for checksum-pinned downloads, which need a maintainer to update the checksums.' The PR is intentionally incomplete by project design—the maintainer adds the digests before the merge-queue label is applied. This is a project decision that requires the PR to land in this intermediate state, so the finding does not apply as a defect in the change.


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjEiLCAiZmlsZSI6ICJEb2NrZXJmaWxlIiwgImxpbmUiOiA1NCwgInNldmVyaXR5IjogImJsb2NraW5nIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiU0hBMjU2IGNoZWNrc3VtcyBub3QgdXBkYXRlZCBmb3IgcmNsb25lIDEuNzYuMSIsICJkZXRhaWwiOiAiUkNMT05FX1ZFUlNJT04gaXMgYnVtcGVkIHRvIDEuNzYuMSAobGluZSA1MykgYnV0IFJDTE9ORV9TSEEyNTZfQU1ENjQgKGxpbmUgNTQpIGFuZCBSQ0xPTkVfU0hBMjU2X0FSTTY0IChsaW5lIDU1KSBzdGlsbCBob2xkIHRoZSAxLjc2LjAgZGlnZXN0cy4gVGhlIERvY2tlcmZpbGUncyBkb3dubG9hZCBzdGVwIHZlcmlmaWVzIHRoZXNlIGNoZWNrc3Vtcywgc28gdGhlIGJ1aWxkIHdpbGwgZmFpbC4gUGVyIENPTlRSSUJVVElORy5tZCwgY2hlY2tzdW0tcGlubmVkIGRvd25sb2FkcyBuZWVkIGEgbWFpbnRhaW5lciB0byB1cGRhdGUgdGhlIGNoZWNrc3Vtcy4gUmVwbGFjZSBib3RoIEFSRyB2YWx1ZXMgd2l0aCB0aGUgY29ycmVjdCBTSEEyNTYgZGlnZXN0cyBmb3IgdGhlIHJjbG9uZSAxLjc2LjEgbGludXgtYW1kNjQgYW5kIGxpbnV4LWFybTY0IGJpbmFyaWVzIGJlZm9yZSBtZXJnaW5nLiIsICJyZXNwb25zZSI6ICJXaXRoZHJhd2luZy4gQ09OVFJJQlVUSU5HLm1kIGV4cGxpY2l0bHkgZG9jdW1lbnRzIHRoaXMgd29ya2Zsb3c6ICdSZW5vdmF0ZSBhcHBsaWVzIG1lcmdlLXF1ZXVlIHRvIHBhdGNoIGFuZCBkaWdlc3QgdXBkYXRlcyBleGNlcHQgZm9yIGNoZWNrc3VtLXBpbm5lZCBkb3dubG9hZHMsIHdoaWNoIG5lZWQgYSBtYWludGFpbmVyIHRvIHVwZGF0ZSB0aGUgY2hlY2tzdW1zLicgVGhlIFBSIGlzIGludGVudGlvbmFsbHkgaW5jb21wbGV0ZSBieSBwcm9qZWN0IGRlc2lnblx1MjAxNHRoZSBtYWludGFpbmVyIGFkZHMgdGhlIGRpZ2VzdHMgYmVmb3JlIHRoZSBtZXJnZS1xdWV1ZSBsYWJlbCBpcyBhcHBsaWVkLiBUaGlzIGlzIGEgcHJvamVjdCBkZWNpc2lvbiB0aGF0IHJlcXVpcmVzIHRoZSBQUiB0byBsYW5kIGluIHRoaXMgaW50ZXJtZWRpYXRlIHN0YXRlLCBzbyB0aGUgZmluZGluZyBkb2VzIG5vdCBhcHBseSBhcyBhIGRlZmVjdCBpbiB0aGUgY2hhbmdlLiJ9XQ== -->
