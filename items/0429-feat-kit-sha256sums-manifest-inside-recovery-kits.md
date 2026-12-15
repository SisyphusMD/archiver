# #429 feat(kit): SHA256SUMS manifest inside recovery kits

- Kind: pull, state: closed, by cody, created 2026-12-14T09:46:43-08:00
- Labels: merge-queue; milestone: none
- refs/pull/429/head -> main, merged: True

Closes #428

Large diff: the manifest touches kit build, recover, drill, envelope and docs together, and the extras hardening the review asked for (link bounds, deadline, AtomicWriter skip, normalised modes) has to land with it, or the v7 refresh ships a kit build that can hang.

Recovery kits now carry `SHA256SUMS` at the payload root: one `sha256sum -c` line for every regular file, not listing itself, with GNU escaping. A kit is AES-256-CBC, which has no integrity check, so a truncated or tampered kit could decrypt and untar into silently wrong secrets. Now:

- Stock recovery keeps working unchanged: `openssl enc -d … | tar -x`, then `sha256sum -c SHA256SUMS`. The docs, the generated README and the envelope page show the check.
- `archiver recover` and the kit drill refuse a missing, mismatched or unlisted entry, and any symlink, hard link or special member. A traversal entry is classified as unsafe.
- A kit without `SHA256SUMS` is refused by `recover`, with a message that says it can still be opened by hand per its README. The older pre-env-native guidance stays reachable.
- The manifest is derived from the same files as the content fingerprint, so an identical rebuild keeps both. Placement state v7 refreshes each storage once, then settles; a test seeds v6 and proves that, and it is checked against real rc.8 output.

Tests: a good kit passes `sha256sum -c`; one flipped ciphertext block still decrypts and extracts, then fails the check (integration). The refusals were shown failing first. Passed: `go test ./...` with Docker E2E, race and coverage, vet, gofmt, golangci-lint, ShellCheck, Bats, and the recovery-kit, recover, envelope, doctor and S3/SFTP drill integrations.

Extras (second commit): the build still follows links in `RECOVERY_KIT_EXTRA_PATHS`, as before. It now refuses dangling links (one retry after 100 ms), loops and special targets, naming the path. Limits: depth 32, 100000 entries, 1 GiB, and a two-minute payload deadline. When a limit is hit, the previous kit stays and scratch is cleaned. Entries starting with `..` (Kubernetes AtomicWriter internals) are skipped. Modes are normalised (0600 files, 0700 dirs). The deployment copy keeps its old tolerance.

Reviews: Antigravity (weak symlink test, pre-manifest kit guidance, three test gaps); all fixed. PR AI review F1 (symlinks in extras) and a house review of the extras round (deployment tolerance, unbounded walk, duplicates, mode drift, path hygiene): all fixed.

After release: printed envelopes should be reprinted, since the page now includes the checksum step. Old ones still decrypt.


## forgejo-actions, 2026-12-14T09:52:01-08:00

<!-- ai-review -->
**AI review** of `cae4301b1c`: The PR adds a SHA256SUMS manifest to recovery kits with thorough verification in recover, drill, and stock-openssl paths, plus extras hardening (link bounds, deadline, AtomicWriter skip, normalised modes). The implementation is well-tested and the security model is sound. One prior finding (F2) is resolved by the author's explanation of config-layer newline normalisation.

### Withdrawn

- **F1** (suggestion, `internal/kit/payload.go:237`) payloadEntries errors on symlinks during kit build, a behavior change for extras: Withdrawn in the prior round: `payloadEntries` walks the staged directory produced by `copyTreeIn`, which only creates regular files and directories. The `default` branch is a verification-path guard and cannot trigger during normal build.
- **F2** (suggestion, `internal/kit/payload.go:310`) Docs and schema say "colons or newlines" but copyExtras only splits on colons: Withdrawn: the author confirmed that `internal/config/settings.go:72-73` replaces `\n` with `:` in `RECOVERY_KIT_EXTRA_PATHS` before `copyExtras` receives the value, so the docs accurately describe user-facing behaviour and the colon-only split in `copyExtras` is correct.
  - Reviewer: Accepted. The config layer normalises newlines to colons before the value reaches `copyExtras`, so the docs and the code agree from the user's perspective. Withdrawing.

(The model's first answer was rejected (the model's answer was cut off at 40000 output tokens); this is its second, with any finding the first had that it left out.)


Disagree? Reply on this PR with your reasoning; the reviewer re-reads every reply.
<!-- ai-review-state W3siaWQiOiAiRjEiLCAiZmlsZSI6ICJpbnRlcm5hbC9raXQvcGF5bG9hZC5nbyIsICJsaW5lIjogMjM3LCAic2V2ZXJpdHkiOiAic3VnZ2VzdGlvbiIsICJzdGF0dXMiOiAid2l0aGRyYXduIiwgInRpdGxlIjogInBheWxvYWRFbnRyaWVzIGVycm9ycyBvbiBzeW1saW5rcyBkdXJpbmcga2l0IGJ1aWxkLCBhIGJlaGF2aW9yIGNoYW5nZSBmb3IgZXh0cmFzIiwgImRldGFpbCI6ICJXaXRoZHJhd24gaW4gdGhlIHByaW9yIHJvdW5kOiBgcGF5bG9hZEVudHJpZXNgIHdhbGtzIHRoZSBzdGFnZWQgZGlyZWN0b3J5IHByb2R1Y2VkIGJ5IGBjb3B5VHJlZUluYCwgd2hpY2ggb25seSBjcmVhdGVzIHJlZ3VsYXIgZmlsZXMgYW5kIGRpcmVjdG9yaWVzLiBUaGUgYGRlZmF1bHRgIGJyYW5jaCBpcyBhIHZlcmlmaWNhdGlvbi1wYXRoIGd1YXJkIGFuZCBjYW5ub3QgdHJpZ2dlciBkdXJpbmcgbm9ybWFsIGJ1aWxkLiIsICJyZXNwb25zZSI6ICIifSwgeyJpZCI6ICJGMiIsICJmaWxlIjogImludGVybmFsL2tpdC9wYXlsb2FkLmdvIiwgImxpbmUiOiAzMTAsICJzZXZlcml0eSI6ICJzdWdnZXN0aW9uIiwgInN0YXR1cyI6ICJ3aXRoZHJhd24iLCAidGl0bGUiOiAiRG9jcyBhbmQgc2NoZW1hIHNheSBcImNvbG9ucyBvciBuZXdsaW5lc1wiIGJ1dCBjb3B5RXh0cmFzIG9ubHkgc3BsaXRzIG9uIGNvbG9ucyIsICJkZXRhaWwiOiAiV2l0aGRyYXduOiB0aGUgYXV0aG9yIGNvbmZpcm1lZCB0aGF0IGBpbnRlcm5hbC9jb25maWcvc2V0dGluZ3MuZ286NzItNzNgIHJlcGxhY2VzIGBcXG5gIHdpdGggYDpgIGluIGBSRUNPVkVSWV9LSVRfRVhUUkFfUEFUSFNgIGJlZm9yZSBgY29weUV4dHJhc2AgcmVjZWl2ZXMgdGhlIHZhbHVlLCBzbyB0aGUgZG9jcyBhY2N1cmF0ZWx5IGRlc2NyaWJlIHVzZXItZmFjaW5nIGJlaGF2aW91ciBhbmQgdGhlIGNvbG9uLW9ubHkgc3BsaXQgaW4gYGNvcHlFeHRyYXNgIGlzIGNvcnJlY3QuIiwgInJlc3BvbnNlIjogIkFjY2VwdGVkLiBUaGUgY29uZmlnIGxheWVyIG5vcm1hbGlzZXMgbmV3bGluZXMgdG8gY29sb25zIGJlZm9yZSB0aGUgdmFsdWUgcmVhY2hlcyBgY29weUV4dHJhc2AsIHNvIHRoZSBkb2NzIGFuZCB0aGUgY29kZSBhZ3JlZSBmcm9tIHRoZSB1c2VyJ3MgcGVyc3BlY3RpdmUuIFdpdGhkcmF3aW5nLiJ9XQ== -->

## cody, 2026-12-14T11:30:39-08:00

F2: no code change needed. The config layer normalises newlines before `copyExtras` sees the value: `internal/config/settings.go:72-73` replaces `\n` with `:` in `RECOVERY_KIT_EXTRA_PATHS` (documented at settings.go:55). So the "colons or newlines" wording matches behaviour, and `copyExtras` only ever receives a colon-separated value.
