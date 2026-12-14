# #409 An SFTP target whose path is / panics Duplicacy at init

- Kind: issue, state: open, by cody, created 2026-12-05T15:42:38-08:00
- Labels: status:ready, type:bug; milestone: none

Found on humblepixels/macmini-vms#40 (forgejo.humblepixels.com), archiver 1.0.0-rc.7.

An SFTP account chrooted at its share (Synology "user root directory") makes the share itself the natural storage, so `STORAGE_TARGET_N_SFTP_PATH=/`. archiver builds `sftp://user@host:port///` from it (`internal/config/types.go`, `sftpType`: `//%s`). Duplicacy 3.3.0 `CreateSFTPStorage` strips trailing slashes in a loop (`for storageDir[len(storageDir)-1] == '/'`), reaches the empty string, and panics: `runtime error: index out of range [-1]` at duplicacy_sftpstorage.go:89. archiver reports only "Primary storage initialization failed".

Expected: either accept the root (pass `.` or the path without the extra slash, as Duplicacy treats a relative path from the login directory), or refuse `/` (and any path of only slashes) at configuration time with a message saying to use a folder. The VMs now use a folder in the share as a workaround.
