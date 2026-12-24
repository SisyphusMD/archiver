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

♻ **Rebasing**: Whenever PR becomes conflicted, or you tick the rebase/retry checkbox.

🔕 **Ignore**: Close this PR and you won't be reminded about this update again.

---

 - [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box

---

Refs #349: standing issue for dependency updates.
<!--renovate-debug:eyJjcmVhdGVkSW5WZXIiOiI0NC4yNTEuMCIsImxhYmVscyI6WyJwYXRjaC11cGRhdGUiXSwidGFyZ2V0QnJhbmNoIjoibWFpbiIsInVwZGF0ZWRJblZlciI6IjQ1LjQ4LjUifQ==-->


## forgejo-actions, 2026-11-17T15:02:42-08:00

<!-- ai-review -->
**AI review** of `2029c29a20`: The one-line version bump to 3.3.1 is correct, but the pinned SHA256 checksum for the source tarball was not updated, so the download-integrity check will reject the new artifact and the image build will fail. The README still references 3.3.0 in two places (rule 10).

### Open

- **F1** (**blocking**, `Dockerfile:28`) DUPLICACY_SOURCE_SHA256 not updated for 3.3.1: The version was bumped to 3.3.1 but `ARG DUPLICACY_SOURCE_SHA256` still holds the hash for the 3.3.0 artifact (`dea27ecb…`). The 3.3.1 release notes confirm the tarball was rebuilt with Go 1.26.11, so its SHA256 differs. The `Dockerfile download integrity` CI check will reject the download and the image build will fail. The Renovate annotation on line 26 only tracks the ENV version, not the ARG hash, so this must be updated manually. Look up the published checksum for the v3.3.1 source tarball and update the ARG value.
  - Reviewer: Still open. The diff confirms the ARG line is unchanged (context line, no +/-). The 3.3.1 release notes state it was built with Go 1.26.11, so the tarball content and its SHA256 differ from 3.3.0. The `Dockerfile download integrity` CI check will fail. CONTRIBUTING.md explicitly states: 'Renovate applies merge-queue to patch and digest updates except for checksum-pinned downloads, which need a maintainer to update the checksums.' Please update the hash to the correct value for the v3.3.1 source tarball before merging.
- **F2** (suggestion, `README.md:1`) README still references Duplicacy 3.3.0: Rule 10 requires docs to change in the same PR as the behaviour they describe. The README links to `…/tree/v3.3.0` and names "Duplicacy 3.3.0" in both the intro paragraph and the Licensing section. Update those references to 3.3.1 so the docs match the code.
  - Reviewer: Still open. The README should be updated in this PR to match the new Duplicacy version. Renovate cannot do this automatically, so the maintainer should amend the PR or push a follow-up commit before merge.

### Withdrawn

- **F3** (suggestion, `.forgejo/scripts/prepare-release-tree.sh:1`) PR bundles a release-workflow redesign with a one-line dependency bump (rules 7, 8): Withdrawn: the actual diff contains only the single Dockerfile line change. No release-workflow files appear in the diff.
  - Reviewer: The diff I can see is limited to the one-line Dockerfile change. There are no release-workflow files in the diff, so the bundling concern does not apply. Withdrawing.
- **F4** (suggestion, `.forgejo/scripts/ai-review.py:286`) Unrelated ai-review.py redesign bundled with a dependency bump (rules 7, 8): Withdrawn: the diff provided contains only the Dockerfile change. There is no ai-review.py or ai-review.yml modification in this PR. The finding was based on content not present in the diff. (Not blocking: it did not cite a changed file and line.)
  - Reviewer: Re-examining the diff, it contains only the single Dockerfile ENV line change. No ai-review.py or ai-review.yml changes are present. Withdrawing this finding.


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjEiLCAiZmlsZSI6ICJEb2NrZXJmaWxlIiwgImxpbmUiOiAyOCwgInNldmVyaXR5IjogImJsb2NraW5nIiwgInN0YXR1cyI6ICJvcGVuIiwgInRpdGxlIjogIkRVUExJQ0FDWV9TT1VSQ0VfU0hBMjU2IG5vdCB1cGRhdGVkIGZvciAzLjMuMSIsICJkZXRhaWwiOiAiVGhlIHZlcnNpb24gd2FzIGJ1bXBlZCB0byAzLjMuMSBidXQgYEFSRyBEVVBMSUNBQ1lfU09VUkNFX1NIQTI1NmAgc3RpbGwgaG9sZHMgdGhlIGhhc2ggZm9yIHRoZSAzLjMuMCBhcnRpZmFjdCAoYGRlYTI3ZWNiXHUyMDI2YCkuIFRoZSAzLjMuMSByZWxlYXNlIG5vdGVzIGNvbmZpcm0gdGhlIHRhcmJhbGwgd2FzIHJlYnVpbHQgd2l0aCBHbyAxLjI2LjExLCBzbyBpdHMgU0hBMjU2IGRpZmZlcnMuIFRoZSBgRG9ja2VyZmlsZSBkb3dubG9hZCBpbnRlZ3JpdHlgIENJIGNoZWNrIHdpbGwgcmVqZWN0IHRoZSBkb3dubG9hZCBhbmQgdGhlIGltYWdlIGJ1aWxkIHdpbGwgZmFpbC4gVGhlIFJlbm92YXRlIGFubm90YXRpb24gb24gbGluZSAyNiBvbmx5IHRyYWNrcyB0aGUgRU5WIHZlcnNpb24sIG5vdCB0aGUgQVJHIGhhc2gsIHNvIHRoaXMgbXVzdCBiZSB1cGRhdGVkIG1hbnVhbGx5LiBMb29rIHVwIHRoZSBwdWJsaXNoZWQgY2hlY2tzdW0gZm9yIHRoZSB2My4zLjEgc291cmNlIHRhcmJhbGwgYW5kIHVwZGF0ZSB0aGUgQVJHIHZhbHVlLiIsICJyZXNwb25zZSI6ICJTdGlsbCBvcGVuLiBUaGUgZGlmZiBjb25maXJtcyB0aGUgQVJHIGxpbmUgaXMgdW5jaGFuZ2VkIChjb250ZXh0IGxpbmUsIG5vICsvLSkuIFRoZSAzLjMuMSByZWxlYXNlIG5vdGVzIHN0YXRlIGl0IHdhcyBidWlsdCB3aXRoIEdvIDEuMjYuMTEsIHNvIHRoZSB0YXJiYWxsIGNvbnRlbnQgYW5kIGl0cyBTSEEyNTYgZGlmZmVyIGZyb20gMy4zLjAuIFRoZSBgRG9ja2VyZmlsZSBkb3dubG9hZCBpbnRlZ3JpdHlgIENJIGNoZWNrIHdpbGwgZmFpbC4gQ09OVFJJQlVUSU5HLm1kIGV4cGxpY2l0bHkgc3RhdGVzOiAnUmVub3ZhdGUgYXBwbGllcyBtZXJnZS1xdWV1ZSB0byBwYXRjaCBhbmQgZGlnZXN0IHVwZGF0ZXMgZXhjZXB0IGZvciBjaGVja3N1bS1waW5uZWQgZG93bmxvYWRzLCB3aGljaCBuZWVkIGEgbWFpbnRhaW5lciB0byB1cGRhdGUgdGhlIGNoZWNrc3Vtcy4nIFBsZWFzZSB1cGRhdGUgdGhlIGhhc2ggdG8gdGhlIGNvcnJlY3QgdmFsdWUgZm9yIHRoZSB2My4zLjEgc291cmNlIHRhcmJhbGwgYmVmb3JlIG1lcmdpbmcuIn0sIHsiaWQiOiAiRjIiLCAiZmlsZSI6ICJSRUFETUUubWQiLCAibGluZSI6IDEsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJvcGVuIiwgInRpdGxlIjogIlJFQURNRSBzdGlsbCByZWZlcmVuY2VzIER1cGxpY2FjeSAzLjMuMCIsICJkZXRhaWwiOiAiUnVsZSAxMCByZXF1aXJlcyBkb2NzIHRvIGNoYW5nZSBpbiB0aGUgc2FtZSBQUiBhcyB0aGUgYmVoYXZpb3VyIHRoZXkgZGVzY3JpYmUuIFRoZSBSRUFETUUgbGlua3MgdG8gYFx1MjAyNi90cmVlL3YzLjMuMGAgYW5kIG5hbWVzIFwiRHVwbGljYWN5IDMuMy4wXCIgaW4gYm90aCB0aGUgaW50cm8gcGFyYWdyYXBoIGFuZCB0aGUgTGljZW5zaW5nIHNlY3Rpb24uIFVwZGF0ZSB0aG9zZSByZWZlcmVuY2VzIHRvIDMuMy4xIHNvIHRoZSBkb2NzIG1hdGNoIHRoZSBjb2RlLiIsICJyZXNwb25zZSI6ICJTdGlsbCBvcGVuLiBUaGUgUkVBRE1FIHNob3VsZCBiZSB1cGRhdGVkIGluIHRoaXMgUFIgdG8gbWF0Y2ggdGhlIG5ldyBEdXBsaWNhY3kgdmVyc2lvbi4gUmVub3ZhdGUgY2Fubm90IGRvIHRoaXMgYXV0b21hdGljYWxseSwgc28gdGhlIG1haW50YWluZXIgc2hvdWxkIGFtZW5kIHRoZSBQUiBvciBwdXNoIGEgZm9sbG93LXVwIGNvbW1pdCBiZWZvcmUgbWVyZ2UuIn0sIHsiaWQiOiAiRjMiLCAiZmlsZSI6ICIuZm9yZ2Vqby9zY3JpcHRzL3ByZXBhcmUtcmVsZWFzZS10cmVlLnNoIiwgImxpbmUiOiAxLCAic2V2ZXJpdHkiOiAic3VnZ2VzdGlvbiIsICJzdGF0dXMiOiAid2l0aGRyYXduIiwgInRpdGxlIjogIlBSIGJ1bmRsZXMgYSByZWxlYXNlLXdvcmtmbG93IHJlZGVzaWduIHdpdGggYSBvbmUtbGluZSBkZXBlbmRlbmN5IGJ1bXAgKHJ1bGVzIDcsIDgpIiwgImRldGFpbCI6ICJXaXRoZHJhd246IHRoZSBhY3R1YWwgZGlmZiBjb250YWlucyBvbmx5IHRoZSBzaW5nbGUgRG9ja2VyZmlsZSBsaW5lIGNoYW5nZS4gTm8gcmVsZWFzZS13b3JrZmxvdyBmaWxlcyBhcHBlYXIgaW4gdGhlIGRpZmYuIiwgInJlc3BvbnNlIjogIlRoZSBkaWZmIEkgY2FuIHNlZSBpcyBsaW1pdGVkIHRvIHRoZSBvbmUtbGluZSBEb2NrZXJmaWxlIGNoYW5nZS4gVGhlcmUgYXJlIG5vIHJlbGVhc2Utd29ya2Zsb3cgZmlsZXMgaW4gdGhlIGRpZmYsIHNvIHRoZSBidW5kbGluZyBjb25jZXJuIGRvZXMgbm90IGFwcGx5LiBXaXRoZHJhd2luZy4ifSwgeyJpZCI6ICJGNCIsICJmaWxlIjogIi5mb3JnZWpvL3NjcmlwdHMvYWktcmV2aWV3LnB5IiwgImxpbmUiOiAyODYsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiVW5yZWxhdGVkIGFpLXJldmlldy5weSByZWRlc2lnbiBidW5kbGVkIHdpdGggYSBkZXBlbmRlbmN5IGJ1bXAgKHJ1bGVzIDcsIDgpIiwgImRldGFpbCI6ICJXaXRoZHJhd246IHRoZSBkaWZmIHByb3ZpZGVkIGNvbnRhaW5zIG9ubHkgdGhlIERvY2tlcmZpbGUgY2hhbmdlLiBUaGVyZSBpcyBubyBhaS1yZXZpZXcucHkgb3IgYWktcmV2aWV3LnltbCBtb2RpZmljYXRpb24gaW4gdGhpcyBQUi4gVGhlIGZpbmRpbmcgd2FzIGJhc2VkIG9uIGNvbnRlbnQgbm90IHByZXNlbnQgaW4gdGhlIGRpZmYuIChOb3QgYmxvY2tpbmc6IGl0IGRpZCBub3QgY2l0ZSBhIGNoYW5nZWQgZmlsZSBhbmQgbGluZS4pIiwgInJlc3BvbnNlIjogIlJlLWV4YW1pbmluZyB0aGUgZGlmZiwgaXQgY29udGFpbnMgb25seSB0aGUgc2luZ2xlIERvY2tlcmZpbGUgRU5WIGxpbmUgY2hhbmdlLiBObyBhaS1yZXZpZXcucHkgb3IgYWktcmV2aWV3LnltbCBjaGFuZ2VzIGFyZSBwcmVzZW50LiBXaXRoZHJhd2luZyB0aGlzIGZpbmRpbmcuIn1d -->
