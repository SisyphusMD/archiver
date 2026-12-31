# Disaster Recovery

Your configuration and secrets are the keys to every backup. The recovery kit keeps them on every storage, the envelope makes sure you can reach one, and `archiver recover` rebuilds a lost host from them.

## Automatic Recovery Kit

Your configuration and secrets are the keys to every backup: lose them and the backups are unreadable. The recovery kit automates keeping them safe. It activates when the `recovery_password` secret is present (at `/run/secrets/recovery_password`, or via `RECOVERY_PASSWORD_FILE`) — the shipped compose template includes it.

**Where the password comes from.** `archiver init` generates it, includes it in the emitted secrets, and displays it once — **save it in your password manager**; it is the one credential you personally keep. An existing deployment enables the kit with one command plus a `secrets:` entry:

```bash
openssl rand -base64 24 > secrets/recovery_password    # save a copy in your password manager
```

It must be at least 8 characters and **differ from `STORAGE_PASSWORD`** (it is the only thing protecting the kit at rest, and the kit contains the storage password); archiver refuses a violating configuration. To rotate it, replace the secret file and update your password manager — the next backup re-encrypts and re-uploads everywhere automatically.

**What it does.** After each backup, Archiver assembles the settings, secrets,
keys, mounted deployment manifests and any extra files. The recreation notes
(`RECREATE.txt`) list the hostname, schedules, mounts and required capabilities.
The kit also records each service directory's owner and mode (`services.json`)
and file checksums (`SHA256SUMS`). Archiver encrypts the kit with the recovery
password using AES-256-CBC and PBKDF2.

Each storage holds `archiver-recovery-kit-<hostname>.tar.enc` **beside the
Duplicacy data**, with a companion README showing both recovery commands.
Download it with a file browser or the provider's web UI. Deployments sharing a
storage must use distinct hostnames. Once a storage has the current kit, later
backups leave it in place until the kit's contents change.

**Capturing your deployment manifest.** The kit cannot see files outside the container, so it cannot magically include your compose file or Kubernetes YAML — instead, anything mounted (read-only) at `/opt/archiver/deployment/` is captured **verbatim** into the kit. Each runtime uses its native mechanism:

- **Docker/Podman Compose**: `- ./compose.yaml:/opt/archiver/deployment/compose.yaml:ro` (in the shipped template — the manifest captures itself).
- **Kubernetes (incl. Flux/Argo GitOps)**: put the manifests in a ConfigMap and mount it at `/opt/archiver/deployment`. With kustomize, a `configMapGenerator` entry (`files: [archiver.yaml]`) keeps the ConfigMap — and therefore the kit — current on every git change automatically.
- **NixOS / systemd-managed containers**: bind the service definition, e.g. `"/etc/nixos/services/archiver.nix:/opt/archiver/deployment/archiver.nix:ro"`.

In GitOps setups your manifest is already replicated in git; the kit's copy is for the total-loss case where the git host is gone too. Without a mounted manifest the kit still stands alone: `RECREATE.txt` lists every fact archiver knows about how the container must be put together, and the compose template covers the rest.

**Carrying more in the kit.** List absolute container paths other than `/` in
`RECOVERY_KIT_EXTRA_PATHS`, separated by colons or newlines. Mount them
read-only. The kit's `extra/` can hold runbooks, restore scripts and `git bundle`
copies of your repositories. A content change re-uploads the whole kit.
Archiver stores files as `0600` and directories as `0700`. Set the execute
bit on any scripts you need to run directly after recovery.

Archiver follows symlinks even outside the listed directory, for example
into the Nix store. It saves the contents under the link's name. Inside
directories it skips names starting with `..` to avoid copying Kubernetes
volume internals such as `..data` and timestamped generations. Other dotfiles
are included. Archiver retries a dangling link once after 100 ms.

Archiver reports and skips a listed path if it is missing or cannot be
inspected. Once a path is found, an unreadable directory, a persistent
dangling link, a loop, a special file or reaching the same directory twice
within that path stops the build. The error names the path.

All extras together can contain up to 1 GiB of file data. Archiver checks
at most 100,000 entries, including listed roots and skipped names, and
descends at most 32 levels below each root. Kit refreshes allow two minutes
for staging and hashing. Exceeding a limit stops the build and leaves the
previous kit in place.

**Recover by hand.** Download the kit from any storage into a fresh private
directory. Substitute the downloaded filename below. Run both commands there.
OpenSSL prompts for the recovery password you saved at setup.

```bash
openssl enc -d -aes-256-cbc -pbkdf2 -in archiver-recovery-kit-<hostname>.tar.enc | tar -xvf -
sha256sum -c SHA256SUMS
```

**Stop on any error, warning or missing file.** Try a fresh copy from another
storage in a new directory. A damaged kit can still decrypt and extract.
The root-level `SHA256SUMS` lists every regular file except itself, including
files under `deployment/` and `extra/`. Check that each file has an `OK` result.
Checksums detect corruption. Anyone who can replace both a file and its checksum
can make them agree.

After verification, follow `RECREATE.txt` to recreate the deployment with
`archiver.env`, `secrets/` and any mounted manifests. The secrets include the
recovery password so the new deployment can maintain its kit. Restore your data
with `archiver restore`.

**After upgrading**, the next kit run refreshes each available storage once.
Reprint and confirm the envelope so it includes the check. Older kits without
`SHA256SUMS` still open with OpenSSL and tar, but cannot be verified this way.
If only an older kit survives, follow its companion README for manual recovery
and check the files against an independent copy if available.

`archiver recovery-kit` uploads on demand (useful right after setup); `archiver recovery-kit force` re-uploads everywhere even if unchanged. An upload failure is logged and notified but never fails the backup. Under the daemon, a secondary that missed the kit (its upload failed, or it was down) gets it as soon as its copy worker catches up again, and the notification clears then; without the daemon it is retried on the next run. Kit placement is never a boot dependency; optional kit drills read it back to prove the recovery path.

On B2, each update creates a new file version; old versions age out per your bucket lifecycle rules (they are ciphertext, so lingering versions are harmless).

### Break-glass envelope

The kit needs two things to be useful: the recovery password, and a way to reach one storage. If both live only in systems the backups protect (a password manager hosted on the same servers, a login whose 2FA is there), recovery is circular. The envelope breaks the circle: one printed page, kept somewhere that does not share fate with the backups, from which any one storage is enough to recover with no help from anyone.

```bash
docker exec archiver archiver envelope              # writes /opt/archiver/envelope/envelope-<hostname>.{pdf,html}
docker cp archiver:/opt/archiver/envelope ./envelope && docker exec archiver rm -rf /opt/archiver/envelope
# print ./envelope/envelope-<hostname>.pdf, then:
docker exec archiver archiver envelope confirm
rm -rf ./envelope
```

The page holds the recovery password, the decryption and checksum commands,
and each storage location with a credential to read the kit. It includes text,
QR codes and space to write account recovery codes by hand. Each storage block
shows how to fetch the kit. Use `sftp` for SFTP or the printed `rclone copyto`
command for other providers. The command passes credentials through
`RCLONE_CONFIG_KIT_*` environment variables and needs no rclone config file.
OneDrive tokens change with use, so its block tells you to sign in and download
the kit instead. The envelope files are owner-only plaintext. Print one and
delete both.

**Break-glass credentials.** By default each storage's block carries its backup credential, marked **FULL ACCESS**, because whoever holds the page could also delete those backups. Where the provider allows a narrower credential, create one that can only read the bucket and give it to archiver as a secret file; the page then carries it instead (used only by the envelope and kit drills):

| Storage type | Secret files (`/run/secrets/...`) |
|---|---|
| B2 (`b2`, `b2-custom`) | `storage_target_N_breakglass_b2_id`, `storage_target_N_breakglass_b2_key` (a key with `listBuckets`, `listFiles`, `readFiles` on the bucket) |
| S3 (`s3`, `s3c`, `minio`, `minios`) | `storage_target_N_breakglass_s3_id`, `storage_target_N_breakglass_s3_secret` |
| SFTP (`sftp`, `sftpc`) | `storage_target_N_breakglass_ssh_key` (a private key for a read-only account, whose name goes in the `STORAGE_TARGET_N_BREAKGLASS_SFTP_USER` env var; otherwise the page carries the backup key, since the kit holding it is itself on that server) |
| Any other type | `storage_target_N_breakglass_<secret>` for each of its keys, passwords and tokens that has one: `wasabi_key`/`wasabi_secret`, `azure_key`, `swift_key`, `webdav_password`, `smb_password`, `storj_key`, `fabric_token` (the S3 and B2 variants use the rows above). The page uses them only when all of a target's are set. Drive tokens, app secrets, service-account keys and the Storj passphrase have none: the page carries the backup ones, marked **FULL ACCESS**. |

**Keeping it current.** `archiver envelope confirm` records a fingerprint of the
printed page using the recovery password. After each kit run Archiver checks
whether the recovery instructions, credentials or storage details have changed.
If so, `archiver status` shows `Envelope: OUT OF DATE`, healthcheck warns and
Archiver sends one notification. A year after confirmation it reminds you to
check that the envelope is still there and readable.

### Kit drills

`archiver kit-drill [STORAGE]` rehearses the envelope recovery path for every offsite storage, including a remote primary. A named storage limits the run; local-type targets are left out. Set `KIT_DRILL_SCHEDULE` to a cron expression to run it regularly (unset means off); an invalid expression refuses startup. `KIT_DRILL_TIMEOUT` bounds the active time of the whole run, default `6h`.

The drill uses the envelope's rclone remote or SFTP command. It uses the
break-glass credential when complete, otherwise the backup credential the
envelope prints. It decrypts with stock `openssl enc -d -aes-256-cbc -pbkdf2`,
passing the password on a file descriptor. It requires a complete, matching
`SHA256SUMS` and checks every entry against the current local payload, including
secrets, keys, deployment manifests and extras. OpenSSL's random salt can give
identical kits different encrypted bytes, so the drill checks the decrypted
files. It deletes private temporary files when it finishes. After an
interruption it cleans up the recorded scratch directory on restart.

OneDrive personal and business use Archiver's own rotating token. Status explicitly says that signing in to the provider is left to a person; this drill proves the kit is present, current and decrypts, while the human sign-in step still needs rehearsal.

The first proof does not wait for the first scheduled time (ADR 54). With `KIT_DRILL_SCHEDULE` set, once every offsite storage holds the current kit and one has no drill on record, the drill runs at container start or when a scheduled backup succeeds. Setting the schedule changes the kit's settings, so a new schedule usually drills after the next backup, or the one after that if a secondary is still catching up. A backup run by hand does not trigger it: that deployment gets its first drill at the next start or scheduled time.

Failures name the storage and raise an incident, with notifications on by default. When a kit differs from the local one, the message lists the files that changed, are missing or are only in the kit, and when the kit was made. A kit made before the latest local change may only be waiting for the next backup. If the drill still fails after one, the copy on that storage was replaced or not updated. A later pass clears that storage's incident. A failed or interrupted drill is retried at the next scheduled time; a container shutdown resumes an interrupted run at startup. `archiver stop drill`, `pause` and `resume` control kit drills through the lock shared with restore drills. Only one drill can run at a time.

`archiver status` and `status --json` show the last kit drill per storage. `METRICS_PORT` exports `archiver_kit_drill_last_timestamp_seconds`, `archiver_kit_drill_last_ok`, `archiver_kit_drill_last_duration_seconds` and `archiver_kit_drill_last_success_timestamp_seconds`, each labeled by `storage`.

## Recovering a Lost Host (`archiver recover`)

When the host is gone, all you need is the recovery kit (on every storage, and fetched with the envelope's command) and its password. On the new host, start a one-off container with the service directories mounted where the old deployment had them, the kit, and an empty directory for the recovered configuration:

```bash
docker run -it --rm --hostname <old hostname> \
  -v ./archiver-recovered:/opt/archiver/recovered \
  -v ./archiver-recovery-kit-<old hostname>.tar.enc:/kit.tar.enc:ro \
  -v /srv:/srv \
  forgejo.bryantserver.com/sisyphusmd/archiver:1 recover /kit.tar.enc
```

Archiver asks for the password or reads a mounted `recovery_password` secret.
It decrypts the kit in a private temporary directory and verifies `SHA256SUMS`
before writing the configuration or installing keys. It stops if the manifest is
absent, a file is missing, a checksum differs, or a file is unlisted. The stock
`sha256sum -c` command checks only the files listed in the manifest.

After verification, Archiver writes `archiver.env`, `secrets/` (owner-only) and
`RECREATE.txt` to `/opt/archiver/recovered`, puts the keys in place and checks
every storage. After you confirm (`--yes` skips the question), it restores each
service to its directory from `SERVICE_DIRECTORIES`. A pattern like `/srv/*/`
places each service beside its siblings, even if those directories no longer
exist. Archiver gives each directory it creates the owner and mode the kit
recorded. Without `CHOWN` it warns and leaves the directory owned by root.
Use `--hook` to run each service's restore hook.

To recreate the deployment, use `archiver.env` as its environment, mount
`secrets/` at `/run/secrets` and keep the old hostname so new backups continue
the same snapshots. Move the plaintext secrets into your secret store and delete
the recovered directory afterwards.
