# #346 chore(deps): update dependency gilbertchen/duplicacy to v3.3.1

- Kind: pull, state: open, by renovate, created 2026-11-17T10:02:24-08:00
- Labels: none; milestone: none
- renovate/gilbertchen-duplicacy-3.3.x -> main, merged: False

This PR contains the following updates:

| Package | Update | Change |
|---|---|---|
| [gilbertchen/duplicacy](https://github.com/gilbertchen/duplicacy) | patch | `3.3.0` → `3.3.1` |

---

### Release Notes

<details>
<summary>gilbertchen/duplicacy</summary>

### [`v3.3.1`](https://github.com/gilbertchen/duplicacy/releases/tag/v3.3.1): Duplicacy Command Line Version 3.3.1

[Compare Source](https://github.com/gilbertchen/duplicacy/compare/v3.3.0...v3.3.1)

- Built with Go 1.26.11, which now rejects certificates issued by known-compromised intermediate CAs and fixes several compiler bugs

</details>

---

### Configuration

📅 **Schedule**: (UTC)

- Branch creation
  - At any time (no schedule defined)
- Automerge
  - At any time (no schedule defined)

🚦 **Automerge**: Disabled by config. Please merge this manually once you are satisfied.

♻ **Rebasing**: Whenever PR is behind base branch, or you tick the rebase/retry checkbox.

🔕 **Ignore**: Close this PR and you won't be reminded about this update again.

---

 - [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box

---

Refs #349: standing issue for dependency updates.
<!--renovate-debug:eyJjcmVhdGVkSW5WZXIiOiI0NC4yNTEuMCIsInVwZGF0ZWRJblZlciI6IjQ0LjI1MS4wIiwidGFyZ2V0QnJhbmNoIjoibWFpbiIsImxhYmVscyI6WyJwYXRjaC11cGRhdGUiXX0=-->


## forgejo-actions, 2026-11-17T15:02:42-08:00

<!-- ai-review -->
**AI review** of `0b60731787`: The version bump to 3.3.1 is correct but the SHA256 checksum for the source tarball was not updated, which will cause the Dockerfile download integrity check to fail and the image build to break. The README also still references 3.3.0.

### Open

- **F1** (**blocking**, `Dockerfile:28`) DUPLICACY_SOURCE_SHA256 not updated for 3.3.1: The version was bumped to 3.3.1 but `ARG DUPLICACY_SOURCE_SHA256` still holds the hash for the 3.3.0 artifact (`dea27ecb…`). The 3.3.1 release notes confirm the tarball was rebuilt with Go 1.26.11, so its SHA256 differs. The `Dockerfile download integrity` CI check will reject the download and the image build will fail. The Renovate annotation on line 26 only tracks the ENV version, not the ARG hash, so this must be updated manually. Look up the published checksum for the v3.3.1 source tarball and update the ARG value.
  - Reviewer: Still open. The diff confirms the ARG line is unchanged (context line, no +/-). The 3.3.1 release notes state it was built with Go 1.26.11, so the tarball content and its SHA256 differ from 3.3.0. The `Dockerfile download integrity` CI check will fail. Please update the hash to the correct value for the v3.3.1 source tarball.
- **F2** (suggestion, `README.md:1`) README still references Duplicacy 3.3.0: Rule 10 requires docs to change in the same PR as the behaviour they describe. The README links to `…/tree/v3.3.0` and names "Duplicacy 3.3.0" in both the intro paragraph and the Licensing section. Update those references to 3.3.1 so the docs match the code.
  - Reviewer: Still open. The README should be updated in this PR to match the new Duplicacy version. Renovate cannot do this automatically, so the maintainer should amend the PR or push a follow-up commit before merge.

### Withdrawn

- **F3** (suggestion, `.forgejo/scripts/prepare-release-tree.sh:1`) PR bundles a release-workflow redesign with a one-line dependency bump (rules 7, 8): Withdrawn: the actual diff contains only the single Dockerfile line change. No release-workflow files appear in the diff.
  - Reviewer: The diff I can see is limited to the one-line Dockerfile change. There are no release-workflow files in the diff, so the bundling concern does not apply. Withdrawing.
- **F4** (suggestion, `.forgejo/scripts/ai-review.py:286`) Unrelated ai-review.py redesign bundled with a dependency bump (rules 7, 8): Withdrawn: the diff provided contains only the Dockerfile change. There is no ai-review.py or ai-review.yml modification in this PR. The finding was based on content not present in the diff. (Not blocking: it did not cite a changed file and line.)
  - Reviewer: Re-examining the diff, it contains only the single Dockerfile ENV line change. No ai-review.py or ai-review.yml changes are present. Withdrawing this finding.


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjEiLCAiZmlsZSI6ICJEb2NrZXJmaWxlIiwgImxpbmUiOiAyOCwgInNldmVyaXR5IjogImJsb2NraW5nIiwgInN0YXR1cyI6ICJvcGVuIiwgInRpdGxlIjogIkRVUExJQ0FDWV9TT1VSQ0VfU0hBMjU2IG5vdCB1cGRhdGVkIGZvciAzLjMuMSIsICJkZXRhaWwiOiAiVGhlIHZlcnNpb24gd2FzIGJ1bXBlZCB0byAzLjMuMSBidXQgYEFSRyBEVVBMSUNBQ1lfU09VUkNFX1NIQTI1NmAgc3RpbGwgaG9sZHMgdGhlIGhhc2ggZm9yIHRoZSAzLjMuMCBhcnRpZmFjdCAoYGRlYTI3ZWNiXHUyMDI2YCkuIFRoZSAzLjMuMSByZWxlYXNlIG5vdGVzIGNvbmZpcm0gdGhlIHRhcmJhbGwgd2FzIHJlYnVpbHQgd2l0aCBHbyAxLjI2LjExLCBzbyBpdHMgU0hBMjU2IGRpZmZlcnMuIFRoZSBgRG9ja2VyZmlsZSBkb3dubG9hZCBpbnRlZ3JpdHlgIENJIGNoZWNrIHdpbGwgcmVqZWN0IHRoZSBkb3dubG9hZCBhbmQgdGhlIGltYWdlIGJ1aWxkIHdpbGwgZmFpbC4gVGhlIFJlbm92YXRlIGFubm90YXRpb24gb24gbGluZSAyNiBvbmx5IHRyYWNrcyB0aGUgRU5WIHZlcnNpb24sIG5vdCB0aGUgQVJHIGhhc2gsIHNvIHRoaXMgbXVzdCBiZSB1cGRhdGVkIG1hbnVhbGx5LiBMb29rIHVwIHRoZSBwdWJsaXNoZWQgY2hlY2tzdW0gZm9yIHRoZSB2My4zLjEgc291cmNlIHRhcmJhbGwgYW5kIHVwZGF0ZSB0aGUgQVJHIHZhbHVlLiIsICJyZXNwb25zZSI6ICJTdGlsbCBvcGVuLiBUaGUgZGlmZiBjb25maXJtcyB0aGUgQVJHIGxpbmUgaXMgdW5jaGFuZ2VkIChjb250ZXh0IGxpbmUsIG5vICsvLSkuIFRoZSAzLjMuMSByZWxlYXNlIG5vdGVzIHN0YXRlIGl0IHdhcyBidWlsdCB3aXRoIEdvIDEuMjYuMTEsIHNvIHRoZSB0YXJiYWxsIGNvbnRlbnQgYW5kIGl0cyBTSEEyNTYgZGlmZmVyIGZyb20gMy4zLjAuIFRoZSBgRG9ja2VyZmlsZSBkb3dubG9hZCBpbnRlZ3JpdHlgIENJIGNoZWNrIHdpbGwgZmFpbC4gUGxlYXNlIHVwZGF0ZSB0aGUgaGFzaCB0byB0aGUgY29ycmVjdCB2YWx1ZSBmb3IgdGhlIHYzLjMuMSBzb3VyY2UgdGFyYmFsbC4ifSwgeyJpZCI6ICJGMiIsICJmaWxlIjogIlJFQURNRS5tZCIsICJsaW5lIjogMSwgInNldmVyaXR5IjogInN1Z2dlc3Rpb24iLCAic3RhdHVzIjogIm9wZW4iLCAidGl0bGUiOiAiUkVBRE1FIHN0aWxsIHJlZmVyZW5jZXMgRHVwbGljYWN5IDMuMy4wIiwgImRldGFpbCI6ICJSdWxlIDEwIHJlcXVpcmVzIGRvY3MgdG8gY2hhbmdlIGluIHRoZSBzYW1lIFBSIGFzIHRoZSBiZWhhdmlvdXIgdGhleSBkZXNjcmliZS4gVGhlIFJFQURNRSBsaW5rcyB0byBgXHUyMDI2L3RyZWUvdjMuMy4wYCBhbmQgbmFtZXMgXCJEdXBsaWNhY3kgMy4zLjBcIiBpbiBib3RoIHRoZSBpbnRybyBwYXJhZ3JhcGggYW5kIHRoZSBMaWNlbnNpbmcgc2VjdGlvbi4gVXBkYXRlIHRob3NlIHJlZmVyZW5jZXMgdG8gMy4zLjEgc28gdGhlIGRvY3MgbWF0Y2ggdGhlIGNvZGUuIiwgInJlc3BvbnNlIjogIlN0aWxsIG9wZW4uIFRoZSBSRUFETUUgc2hvdWxkIGJlIHVwZGF0ZWQgaW4gdGhpcyBQUiB0byBtYXRjaCB0aGUgbmV3IER1cGxpY2FjeSB2ZXJzaW9uLiBSZW5vdmF0ZSBjYW5ub3QgZG8gdGhpcyBhdXRvbWF0aWNhbGx5LCBzbyB0aGUgbWFpbnRhaW5lciBzaG91bGQgYW1lbmQgdGhlIFBSIG9yIHB1c2ggYSBmb2xsb3ctdXAgY29tbWl0IGJlZm9yZSBtZXJnZS4ifSwgeyJpZCI6ICJGMyIsICJmaWxlIjogIi5mb3JnZWpvL3NjcmlwdHMvcHJlcGFyZS1yZWxlYXNlLXRyZWUuc2giLCAibGluZSI6IDEsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiUFIgYnVuZGxlcyBhIHJlbGVhc2Utd29ya2Zsb3cgcmVkZXNpZ24gd2l0aCBhIG9uZS1saW5lIGRlcGVuZGVuY3kgYnVtcCAocnVsZXMgNywgOCkiLCAiZGV0YWlsIjogIldpdGhkcmF3bjogdGhlIGFjdHVhbCBkaWZmIGNvbnRhaW5zIG9ubHkgdGhlIHNpbmdsZSBEb2NrZXJmaWxlIGxpbmUgY2hhbmdlLiBObyByZWxlYXNlLXdvcmtmbG93IGZpbGVzIGFwcGVhciBpbiB0aGUgZGlmZi4iLCAicmVzcG9uc2UiOiAiVGhlIGRpZmYgSSBjYW4gc2VlIGlzIGxpbWl0ZWQgdG8gdGhlIG9uZS1saW5lIERvY2tlcmZpbGUgY2hhbmdlLiBUaGVyZSBhcmUgbm8gcmVsZWFzZS13b3JrZmxvdyBmaWxlcyBpbiB0aGUgZGlmZiwgc28gdGhlIGJ1bmRsaW5nIGNvbmNlcm4gZG9lcyBub3QgYXBwbHkuIFdpdGhkcmF3aW5nLiJ9LCB7ImlkIjogIkY0IiwgImZpbGUiOiAiLmZvcmdlam8vc2NyaXB0cy9haS1yZXZpZXcucHkiLCAibGluZSI6IDI4NiwgInNldmVyaXR5IjogInN1Z2dlc3Rpb24iLCAic3RhdHVzIjogIndpdGhkcmF3biIsICJ0aXRsZSI6ICJVbnJlbGF0ZWQgYWktcmV2aWV3LnB5IHJlZGVzaWduIGJ1bmRsZWQgd2l0aCBhIGRlcGVuZGVuY3kgYnVtcCAocnVsZXMgNywgOCkiLCAiZGV0YWlsIjogIldpdGhkcmF3bjogdGhlIGRpZmYgcHJvdmlkZWQgY29udGFpbnMgb25seSB0aGUgRG9ja2VyZmlsZSBjaGFuZ2UuIFRoZXJlIGlzIG5vIGFpLXJldmlldy5weSBvciBhaS1yZXZpZXcueW1sIG1vZGlmaWNhdGlvbiBpbiB0aGlzIFBSLiBUaGUgZmluZGluZyB3YXMgYmFzZWQgb24gY29udGVudCBub3QgcHJlc2VudCBpbiB0aGUgZGlmZi4gKE5vdCBibG9ja2luZzogaXQgZGlkIG5vdCBjaXRlIGEgY2hhbmdlZCBmaWxlIGFuZCBsaW5lLikiLCAicmVzcG9uc2UiOiAiUmUtZXhhbWluaW5nIHRoZSBkaWZmLCBpdCBjb250YWlucyBvbmx5IHRoZSBzaW5nbGUgRG9ja2VyZmlsZSBFTlYgbGluZSBjaGFuZ2UuIE5vIGFpLXJldmlldy5weSBvciBhaS1yZXZpZXcueW1sIGNoYW5nZXMgYXJlIHByZXNlbnQuIFdpdGhkcmF3aW5nIHRoaXMgZmluZGluZy4ifV0= -->
