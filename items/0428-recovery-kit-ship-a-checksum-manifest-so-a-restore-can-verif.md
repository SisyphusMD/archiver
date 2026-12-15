# #428 Recovery kit: ship a checksum manifest so a restore can verify the kit

- Kind: issue, state: closed, by cody, created 2026-12-13T15:02:31-08:00
- Labels: none; milestone: none

## Why

A recovery kit is decrypted with `openssl enc -d -aes-256-cbc -pbkdf2` (`internal/kit/kit.go:392`). CBC has no integrity check. If an encrypted kit is truncated, corrupted or tampered with, it can still decrypt and untar, and the result is silently wrong: a damaged secret or a partial `extra/` tree. That would only show up later, mid-rebuild. The kit drill (`internal/kit/drill.go`) checks each file's SHA-256 against the live payload, but after a fire there is no live payload to compare with.

HP's one-command rebuild (humblepixels/macmini-vms#379, part of #191) has to verify each kit before it trusts it. This is the archiver change that plan names.

## Plan

- Add a checksum manifest inside the encrypted payload, for example `SHA256SUMS` at the tar root: one line for every regular file in the kit, in `sha256sum -c` format, and the manifest itself not listed.
- Stock recovery keeps working unchanged: `openssl enc -d ... | tar -x`, then `sha256sum -c SHA256SUMS`.
- Document that check in `docs/recovery.md` and on the envelope page next to the decrypt command, and make `archiver recover` run it and refuse on a mismatch or a missing entry.
- Make the kit drill check the manifest too.
- The manifest is part of the payload, so the content fingerprint that decides re-upload is unchanged in meaning: it is derived from the same files.
- Not in scope: changing the cipher. Moving to an AEAD would break the stock-openssl path that recovery depends on.

## Done when

A kit made by the new release carries the manifest. `sha256sum -c` passes on a good kit and fails on one with a flipped ciphertext block (integration test). The docs and the envelope show the check.

## cody, 2026-12-14T11:36:41-08:00

Merged by the queue in #429 (219fa98); cfde9df and cae4301 are on main. Release v1.0.0-rc.9 is #430 (Prepare Release dispatched). After it: pin bump in humblepixels/macmini-vms, a fresh v7 kit from core, and envelope reprints.
