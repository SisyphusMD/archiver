package kit

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/logging"
)

func TestModeGrants(t *testing.T) {
	for _, c := range []struct {
		have, want os.FileMode
		ok         bool
	}{{0o644, 0o644, true}, {0o600, 0o644, false}, {0o640, 0o644, false}, {0o644, 0o600, true}, {0o604, 0o640, false}, {0o755, 0o644, true}} {
		if got := modeGrants(c.have, c.want); got != c.ok {
			t.Errorf("modeGrants(%o, %o) = %v, want %v", c.have, c.want, got, c.ok)
		}
	}
}

func TestSymbolicMode(t *testing.T) {
	for in, want := range map[string]os.FileMode{"rwxr-xr-x": 0o755, "rw-r--r--": 0o644, "rwsr-S--T": 0o740, "---------": 0} {
		if got := symbolicMode(in); got != want {
			t.Errorf("%s: %o, want %o", in, got, want)
		}
	}
}

func inode(t *testing.T, p string) uint64 {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Sys().(*syscall.Stat_t).Ino
}

// A share that ignores the chmod leaves the kit less readable than the storage's files:
// placed, but Unverified, and the run keeps it out of the state record so the next one
// re-places it.
func TestUnverifiedIsNotRecorded(t *testing.T) {
	f := newFixture(t, 1)
	os.Chmod(filepath.Join(f.store[0], "config"), 0o644)
	chmod = func(*os.File, os.FileMode) error { return nil }
	defer func() { chmod = (*os.File).Chmod }()
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)
	if code := f.execute(); code != Unverified {
		t.Fatalf("exit %d, want %d", code, Unverified)
	}
	if _, err := os.Stat(f.kit(0)); err != nil {
		t.Fatal("an unverified kit was not placed")
	}
	state, _ := os.ReadFile(filepath.Join(f.root, "logs", ".recovery-kit-state"))
	if strings.Contains(string(state), "store1") {
		t.Fatalf("an unverified placement was recorded: %q", state)
	}
	chmod = (*os.File).Chmod
	if code := f.execute(); code != OK {
		t.Fatalf("the retry: exit %d", code)
	}
}

func TestValidatePassword(t *testing.T) {
	if ValidatePassword("short", "storage-pw") == nil {
		t.Error("a short password passed")
	}
	if ValidatePassword("same-password", "same-password") == nil {
		t.Error("a password equal to the storage password passed")
	}
	if err := ValidatePassword("a-long-recovery-pw", "storage-pw"); err != nil {
		t.Error(err)
	}
}

type fixture struct {
	run   *Run
	vars  map[string]string
	root  string
	store []string
	out   bytes.Buffer
}

func newFixture(t *testing.T, stores int) *fixture {
	t.Helper()
	root := t.TempDir()
	f := &fixture{root: root, vars: map[string]string{"SERVICE_DIRECTORIES": "/data/a/:/data/b/"}}
	secrets := filepath.Join(root, "secrets")
	for _, d := range []string{secrets, filepath.Join(root, "keys"), filepath.Join(root, "logs")} {
		os.MkdirAll(d, 0o700)
	}
	os.WriteFile(filepath.Join(secrets, "storage_password"), []byte("storage-pw\n"), 0o600)
	os.WriteFile(filepath.Join(secrets, "rsa_passphrase"), []byte("rp"), 0o600)
	os.WriteFile(filepath.Join(secrets, "recovery_password"), []byte("recovery-pw-123"), 0o600)
	os.WriteFile(filepath.Join(root, "keys", "private.pem"), []byte("PRIVATE"), 0o600)
	os.WriteFile(filepath.Join(root, "keys", "public.pem"), []byte("PUBLIC"), 0o644)
	for i := 1; i <= stores; i++ {
		s := filepath.Join(root, "store"+string(rune('0'+i)))
		os.MkdirAll(s, 0o755)
		os.WriteFile(filepath.Join(s, "config"), nil, 0o644)
		f.store = append(f.store, s)
		p := "STORAGE_TARGET_" + string(rune('0'+i)) + "_"
		f.vars[p+"NAME"], f.vars[p+"TYPE"], f.vars[p+"LOCAL_PATH"] = "store"+string(rune('0'+i)), "local", s
	}
	f.run = &Run{
		Layout:       layout.Layout{Root: root, Lock: filepath.Join(root, "lock")},
		Source:       config.Source{Getenv: func(k string) string { return f.vars[k] }, SecretsDir: secrets},
		Hostname:     "h",
		Log:          &logging.Log{Dir: filepath.Join(root, "logs"), Basename: "archiver", Stdout: &f.out},
		DockerSocket: filepath.Join(root, "no-socket"),
		Rclone:       fakeRclone(t, root),
	}
	return f
}

// fakeRclone stands in for rclone with a local remote: lsjson fails for a missing local path,
// and copyto writes a temporary file and renames it over the destination, as rclone does. It
// records its arguments and RCLONE_ environment.
func fakeRclone(t *testing.T, root string) string {
	t.Helper()
	p := filepath.Join(root, "rclone")
	os.WriteFile(p, []byte(`#!/bin/sh
echo "$@" >> "$(dirname "$0")/rclone.args"
env | grep '^RCLONE_' | sort >> "$(dirname "$0")/rclone.env"
for a in "$@"; do src="$dst"; dst="$a"; done
if [ "$3" = lsjson ]; then
  case "$dst" in KIT:/*) [ -e "${dst#KIT:}" ] || exit 3 ;; esac
  exit 0
fi
path="${dst#KIT:}"
[ -d "$(dirname "$path")" ] || { echo "directory not found" >&2; exit 3; }
cp "$src" "$path.partial" && mv "$path.partial" "$path"
`), 0o755)
	return p
}

func (f *fixture) environ() []string {
	var env []string
	for k, v := range f.vars {
		env = append(env, k+"="+v)
	}
	return env
}

func (f *fixture) execute() int {
	f.run.Environ = f.environ()
	return f.run.Execute()
}

func (f *fixture) kit(i int) string {
	return filepath.Join(f.store[i], "archiver-recovery-kit-h.tar.enc")
}

// decrypt opens the kit as a recovery would: stock openssl with only the password.
func decrypt(t *testing.T, kit, into string) {
	t.Helper()
	os.MkdirAll(into, 0o700)
	dec := exec.Command("sh", "-c", `openssl enc -d -aes-256-cbc -pbkdf2 -pass pass:recovery-pw-123 -in "$1" | tar -xf - -C "$2"`, "sh", kit, into)
	if out, err := dec.CombinedOutput(); err != nil {
		t.Fatalf("decrypt: %v: %s", err, out)
	}
}

func TestExecute(t *testing.T) {
	f := newFixture(t, 2)
	if code := f.execute(); code != OK {
		t.Fatalf("exit %d: %s", code, f.out.String())
	}
	out := filepath.Join(f.root, "out")
	decrypt(t, f.kit(1), out)
	env, _ := os.ReadFile(filepath.Join(out, "archiver.env"))
	if !strings.HasPrefix(string(env), "SERVICE_DIRECTORIES=/data/a/:/data/b/\nDUPLICACY_THREADS=4\nSTORAGE_TARGET_1_LOCAL_PATH=") {
		t.Fatalf("archiver.env:\n%s", env)
	}
	for name, want := range map[string]string{"storage_password": "storage-pw", "recovery_password": "recovery-pw-123", "rsa_private_key": "PRIVATE"} {
		if b, _ := os.ReadFile(filepath.Join(out, "secrets", name)); string(b) != want {
			t.Errorf("secrets/%s = %q, want %q", name, b, want)
		}
	}
	readme, err := os.ReadFile(filepath.Join(f.store[0], "archiver-recovery-kit-h.README.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"openssl enc -d -aes-256-cbc -pbkdf2 -in archiver-recovery-kit-h.tar.enc", "sha256sum -c SHA256SUMS"} {
		if !bytes.Contains(readme, []byte(command)) {
			t.Errorf("README missing %q: %s", command, readme)
		}
	}
	state, _ := os.ReadFile(filepath.Join(f.root, "logs", ".recovery-kit-state"))
	if lines := strings.Split(string(state), "\n"); !strings.HasPrefix(lines[0], "v7:") || lines[1] != "store1" || lines[2] != "store2" {
		t.Fatalf("state %q", state)
	}

	// Unchanged: nothing is rewritten.
	before := inode(t, f.kit(0))
	if code := f.execute(); code != OK || inode(t, f.kit(0)) != before {
		t.Fatalf("an unchanged kit was rewritten (exit %d)", code)
	}
	if !strings.Contains(readLog(f), "Recovery kit is up to date on all storage targets.") {
		t.Error("no up-to-date message")
	}
	// A changed setting rewrites it; force rewrites it unchanged.
	f.vars["DUPLICACY_THREADS"] = "5"
	if f.execute(); inode(t, f.kit(0)) == before {
		t.Fatal("a changed setting did not rewrite the kit")
	}
	before = inode(t, f.kit(0))
	f.run.Force = true
	if f.execute(); inode(t, f.kit(0)) == before {
		t.Fatal("force did not rewrite the kit")
	}
}

func TestV6PlacementRefreshesOnce(t *testing.T) {
	f := newFixture(t, 2)
	place := func() [2]uint64 {
		t.Helper()
		if code := f.execute(); code != OK {
			t.Fatalf("placement: %d: %s", code, f.out.String())
		}
		return [2]uint64{inode(t, f.kit(0)), inode(t, f.kit(1))}
	}
	before := place()
	// Keep the exact fingerprint and both storage names so only the version forces a refresh.
	state, err := os.ReadFile(f.run.statePath())
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(state), ":")
	if !ok {
		t.Fatalf("invalid placement state %q", state)
	}
	if err := os.WriteFile(f.run.statePath(), []byte("v6:"+rest), 0o600); err != nil {
		t.Fatal(err)
	}
	after := place()
	if before[0] == after[0] || before[1] == after[1] {
		t.Fatalf("v6 kit left in place: before %v, after %v", before, after)
	}
	if got, err := os.ReadFile(f.run.statePath()); err != nil || string(got) != "v7:"+rest {
		t.Fatalf("upgraded state %q: %v", got, err)
	}
	if again := place(); again != after {
		t.Fatalf("unchanged v7 kit rewritten: %v -> %v", after, again)
	}
}

func TestKitManifestStableAcrossPlacements(t *testing.T) {
	f := newFixture(t, 1)
	extra := filepath.Join(f.root, "notes")
	os.MkdirAll(extra, 0o700)
	for _, name := range []string{"SHA256SUMS", "a b", "a\\b", "a\nb", "a\rb"} {
		if err := os.WriteFile(filepath.Join(extra, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = extra
	place := func() ([]byte, []byte) {
		t.Helper()
		if code := f.execute(); code != OK {
			t.Fatalf("placement: %d: %s", code, f.out.String())
		}
		dir := t.TempDir()
		decrypt(t, f.kit(0), dir)
		sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
		if err != nil {
			t.Fatal(err)
		}
		// Check coverage independently, including names that need escaping.
		cmd := exec.Command("sh", "-c", `find . -type f ! -path ./SHA256SUMS -print0 | LC_ALL=C sort -z | xargs -0 sha256sum`)
		cmd.Dir = dir
		if want, err := cmd.Output(); err != nil || !bytes.Equal(sums, want) {
			t.Fatalf("incomplete or unstable manifest: %v\n%s\nwant:\n%s", err, sums, want)
		}
		if _, err := VerifyManifest(dir); err != nil {
			t.Fatalf("recovery refused a good kit: %v", err)
		}
		state, err := os.ReadFile(f.run.statePath())
		if err != nil {
			t.Fatal(err)
		}
		return sums, state
	}
	sums, state := place()
	f.run.Force = true
	again, next := place()
	if !bytes.Equal(again, sums) || !bytes.Equal(next, state) {
		t.Fatal("rebuilding identical content changed SHA256SUMS or the placement fingerprint")
	}
}

func TestVerifyManifestRejectsLinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "outside")
	os.WriteFile(target, []byte("X=1\n"), 0o600)
	if err := os.Symlink(target, filepath.Join(dir, "archiver.env")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sha256sum", "./archiver.env")
	cmd.Dir = dir
	sums, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), sums, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyManifest(dir); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("expected an unsafe entry error for a link to a matching file outside the kit, got %v", err)
	}
}

func readLog(f *fixture) string {
	b, _ := os.ReadFile(filepath.Join(f.root, "logs", "archiver.log"))
	return string(b)
}

func TestSecondaryFailureAndRetry(t *testing.T) {
	f := newFixture(t, 2)
	marker := filepath.Join(f.root, "marker")
	f.run.PrimaryMarker = marker
	// Same path (the path is in the kit), missing for now.
	os.RemoveAll(f.store[1])
	if code := f.execute(); code != SecondaryFailed {
		t.Fatalf("exit %d, want %d", code, SecondaryFailed)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("the primary marker was not created")
	}
	before := inode(t, f.kit(0))
	os.MkdirAll(f.store[1], 0o755)
	os.WriteFile(filepath.Join(f.store[1], "config"), nil, 0o644)
	// The secondary is retried; the primary, recorded, is not rewritten.
	if code := f.execute(); code != OK || inode(t, f.kit(0)) != before {
		t.Fatalf("exit %d, or the recorded primary was rewritten", code)
	}
	if _, err := os.Stat(f.kit(1)); err != nil {
		t.Fatal("the failed secondary was not retried")
	}

	f.run.Force, f.run.Skip = true, []string{"store2"}
	os.RemoveAll(f.store[0])
	os.Remove(marker)
	if code := f.execute(); code != Failed {
		t.Fatalf("a failed primary: exit %d, want %d", code, Failed)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the primary marker was created although the primary failed")
	}
}

func TestNotConfigured(t *testing.T) {
	f := newFixture(t, 1)
	os.Remove(filepath.Join(f.root, "secrets", "recovery_password"))
	if code := f.execute(); code != OK {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(f.kit(0)); err == nil {
		t.Fatal("a kit without a recovery password")
	}
	if !strings.Contains(readLog(f), "Recovery kit not configured") {
		t.Error("no skip message")
	}
}

func TestSnapshot(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "storage_password"), []byte("pw\r\n\n"), 0o600)
	os.WriteFile(filepath.Join(d, "pushover_user_key"), nil, 0o600)
	os.WriteFile(filepath.Join(d, "storage_target_1_b2_id"), []byte("b2id"), 0o600)
	os.WriteFile(filepath.Join(d, "storage_target_2_s3_id"), []byte("not-s3"), 0o600) // target 2 is b2
	env := map[string]string{
		"SERVICE_DIRECTORIES":   "/a/\n/b/::",
		"ROTATE_BACKUPS":        "false",
		"STORAGE_TARGET_1_NAME": "one", "STORAGE_TARGET_1_TYPE": "b2",
		"STORAGE_TARGET_2_NAME": "two", "STORAGE_TARGET_2_TYPE": "b2",
		"STORAGE_TARGET_10_NAME":     "ten",
		"STORAGE_TARGET_1_S3_REGION": "",
		"UNRELATED":                  "x",
	}
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	s, err := config.Snapshot(config.Source{Getenv: func(k string) string { return env[k] }, SecretsDir: d}, environ)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, kv := range s.NonSecret {
		names = append(names, kv.Name+"="+kv.Value)
	}
	want := "DUPLICACY_THREADS=4 PRUNE_BACKUPS=false SERVICE_DIRECTORIES=/a/:/b/ STORAGE_TARGET_1_NAME=one STORAGE_TARGET_1_S3_REGION= STORAGE_TARGET_1_TYPE=b2 STORAGE_TARGET_2_NAME=two STORAGE_TARGET_2_TYPE=b2 STORAGE_TARGET_10_NAME=ten"
	if got := strings.Join(names, " "); got != want {
		t.Fatalf("settings\n got %s\nwant %s", got, want)
	}
	var secrets []string
	for _, kv := range s.Secrets {
		secrets = append(secrets, kv.Name+"="+kv.Value)
	}
	if got := strings.Join(secrets, " "); got != "STORAGE_PASSWORD=pw PUSHOVER_USER_KEY= STORAGE_TARGET_1_B2_ID=b2id" {
		t.Fatalf("secrets %s", got)
	}
}

// Every storage type a configuration accepts can hold the kit: a type without an rclone
// remote fails here, not at a deployment's first kit refresh.
func TestEveryStorageTypeHasARemote(t *testing.T) {
	for _, name := range config.StorageTypes {
		if config.Types[name].Remote == nil {
			t.Errorf("storage type %q has no recovery-kit remote", name)
		}
	}
}

// Credentials reach rclone in its environment, never its arguments.
func TestRemoteCredentialsStayOffArgv(t *testing.T) {
	f := newFixture(t, 0)
	for _, tgt := range []config.Target{
		{Name: "b", Type: "b2", Values: config.Values{"B2_BUCKETNAME": "bkt", "B2_ID": "keyid", "B2_KEY": "b2-secret"}},
		{Name: "s", Type: "s3", Values: config.Values{"S3_BUCKETNAME": "bkt", "S3_ENDPOINT": "s3.example.com", "S3_ID": "akid", "S3_SECRET": "s3-secret"}},
	} {
		os.Remove(filepath.Join(f.root, "rclone.args"))
		os.Remove(filepath.Join(f.root, "rclone.env"))
		f.run.upload(tgt, filepath.Join(f.root, "keys", "public.pem"), filepath.Join(f.root, "keys", "public.pem"))
		args, _ := os.ReadFile(filepath.Join(f.root, "rclone.args"))
		env, _ := os.ReadFile(filepath.Join(f.root, "rclone.env"))
		if !strings.Contains(string(args), "--ignore-times") {
			t.Errorf("%s: a kit chosen for upload must always be sent: %s", tgt.Type, args)
		}
		if strings.Contains(string(args), "secret") {
			t.Errorf("%s: a credential on rclone's argv: %s", tgt.Type, args)
		}
		if !strings.Contains(string(args), "KIT:bkt/archiver-recovery-kit-h.tar.enc") {
			t.Errorf("%s: wrong destination: %s", tgt.Type, args)
		}
		want := map[string][]string{"b2": {"RCLONE_CONFIG_KIT_ACCOUNT=keyid", "RCLONE_CONFIG_KIT_KEY=b2-secret"},
			"s3": {"RCLONE_CONFIG_KIT_SECRET_ACCESS_KEY=s3-secret", "RCLONE_CONFIG_KIT_ENDPOINT=https://s3.example.com", "RCLONE_CONFIG_KIT_FORCE_PATH_STYLE=true", "RCLONE_CONFIG_KIT_REGION=us-east-1"}}[tgt.Type]
		for _, w := range want {
			if !strings.Contains(string(env), w+"\n") {
				t.Errorf("%s: rclone's environment lacks %s:\n%s", tgt.Type, w, env)
			}
		}
	}
}

// The local kit takes the storage's mode, through a fresh inode, and a failed upload leaves
// the previous kit in place.
func TestLocalPlacement(t *testing.T) {
	f := newFixture(t, 1)
	os.Chmod(filepath.Join(f.store[0], "config"), 0o644)
	os.WriteFile(f.kit(0), []byte("old"), 0o600)
	before := inode(t, f.kit(0))
	if code := f.execute(); code != OK {
		t.Fatalf("exit %d: %s", code, f.out.String())
	}
	if inode(t, f.kit(0)) == before {
		t.Error("replaced in place, not through a fresh inode")
	}
	if fi, _ := os.Stat(f.kit(0)); fi.Mode().Perm() != 0o644 {
		t.Errorf("mode %o, want the storage's 644", fi.Mode().Perm())
	}
	os.WriteFile(f.kit(0), []byte("current"), 0o644)
	f.vars["STORAGE_TARGET_1_LOCAL_PATH"] = filepath.Join(f.root, "gone")
	if code := f.execute(); code != Failed {
		t.Fatalf("a missing storage: exit %d", code)
	}
	if b, _ := os.ReadFile(f.kit(0)); string(b) != "current" {
		t.Fatal("a failed upload touched the kit")
	}
}

// Only the host-key types already trusted are offered, and an RSA key allows SHA-2 too.
func TestTrustedAlgorithms(t *testing.T) {
	d := t.TempDir()
	known := filepath.Join(d, "known_hosts")
	os.WriteFile(known, []byte("[nas.lan]:2222 ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIGnJ+7uNcHwJy3bXTBWdzEw1v4s4m0U5n6aRZkLGvH0U\n"+
		"other ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQC7\n"), 0o600)
	if got := trusted(known, "[nas.lan]:2222"); got != "ssh-ed25519" {
		t.Errorf("nas.lan: %q", got)
	}
	if got := trusted(known, "other"); got != "rsa-sha2-512 rsa-sha2-256 ssh-rsa" {
		t.Errorf("other: %q", got)
	}
	if got := trusted(known, "unknown"); got != "" {
		t.Errorf("unknown: %q", got)
	}
}

func TestKitExtraSymlinks(t *testing.T) {
	// GNU tar applies the process umask during extraction as a non-root user.
	old := syscall.Umask(0o022)
	defer syscall.Umask(old)
	f, archive := drillFixture(t, "minio")
	extra := filepath.Join(f.root, "inputs")
	if err := os.Mkdir(extra, 0o700); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(f.root, "extras")
	if err := os.Symlink(extra, root); err != nil {
		t.Fatal(err)
	}
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = root
	// Two store generations expose the same files at different physical paths.
	pointAt := func(generation string) {
		t.Helper()
		store := filepath.Join(f.root, generation)
		if err := os.Mkdir(store, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(store, "run"), []byte("restore"), 0o550); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(store, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(store, 0o700) })
		for name, target := range map[string]string{"script": filepath.Join(store, "run"), "tools": "../" + generation} {
			link := filepath.Join(extra, name)
			if err := os.Symlink(target, link+".new"); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(link+".new", link); err != nil {
				t.Fatal(err)
			}
		}
	}
	pointAt("one")
	before := buildDrillKit(t, f, archive)
	dir := t.TempDir()
	decrypt(t, archive, dir)
	defer RemoveScratch(dir)
	if _, err := VerifyManifest(dir); err != nil {
		t.Fatal(err)
	}
	for name, mode := range map[string]os.FileMode{"script": 0o600, "tools": os.ModeDir | 0o700, "tools/run": 0o600} {
		path := filepath.Join(dir, "extra", "extras", name)
		fi, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode() != mode {
			t.Errorf("%s mode %v, want %v", name, fi.Mode(), mode)
		}
		if mode.IsRegular() {
			if b, err := os.ReadFile(path); err != nil || string(b) != "restore" {
				t.Errorf("%s content %q: %v", name, b, err)
			}
		}
	}
	pointAt("two")
	if err := os.Chmod(filepath.Join(extra, "script"), 0o644); err != nil {
		t.Fatal(err)
	}
	if buildDrillKit(t, f, filepath.Join(f.root, "second.enc")) != before {
		t.Error("retargeting the links to the same bytes with different modes changed the fingerprint")
	}
	if f.run.Drill("store1") != OK {
		t.Fatal(f.out.String())
	}
}

func TestKitExtraRefusesInvalidEntries(t *testing.T) {
	for _, tc := range []struct{ name, target, want string }{
		{"dangling", "missing", "dangling symlink"},
		{"self", "self", "symlink loop"},
		{"ancestor", ".", "symlink loop"},
		{"device", "/dev/null", "regular file"},
		{"fifo", "", "regular file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, 1)
			root := t.TempDir()
			path := filepath.Join(root, tc.name)
			if tc.target == "" {
				if err := syscall.Mkfifo(path, 0o600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Symlink(tc.target, path); err != nil {
				t.Fatal(err)
			}
			sources := []string{root, path}
			if tc.name == "dangling" {
				sources = append(sources, path+"/")
			}
			for _, source := range sources {
				f.vars["RECOVERY_KIT_EXTRA_PATHS"] = source
				f.out.Reset()
				code := f.execute()
				msg := f.out.String()
				if code != Failed || !strings.Contains(msg, path) || !strings.Contains(msg, tc.want) || exists(f.kit(0)) {
					t.Errorf("extra %s: want refusal naming %s and %q, got exit %d: %s", source, path, tc.want, code, msg)
				}
			}
		})
	}
}

func TestKitExtraAtomicWriter(t *testing.T) {
	f := newFixture(t, 1)
	root := filepath.Join(f.root, "volume")
	os.MkdirAll(filepath.Join(root, "..2026"), 0o700)
	os.WriteFile(filepath.Join(root, "..2026", "key"), []byte("value"), 0o600)
	os.Symlink("..2026", filepath.Join(root, "..data"))
	os.Symlink("..data/key", filepath.Join(root, ".key"))
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = root
	if f.execute() != OK {
		t.Fatal(f.out.String())
	}
	out := t.TempDir()
	decrypt(t, f.kit(0), out)
	dir := filepath.Join(out, "extra", "volume")
	if b, err := os.ReadFile(filepath.Join(dir, ".key")); err != nil || string(b) != "value" {
		t.Fatalf("missing projected key: %q, %v", b, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("AtomicWriter internals leaked: %v, %v", entries, err)
	}
}

func TestKitExtraRotation(t *testing.T) {
	f := newFixture(t, 1)
	link := filepath.Join(f.root, "key")
	os.Symlink("current", link)
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = link
	settings, err := config.Snapshot(f.run.Source, f.environ())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		time.AfterFunc(time.Millisecond, func() {
			if err := os.WriteFile(filepath.Join(f.root, "current"), []byte("new"), 0o600); err != nil {
				t.Error(err)
			}
		})
		if err := f.run.copyExtras(t.Context(), dir, settings); err != nil {
			t.Fatal(err)
		}
	})
	if b, err := os.ReadFile(filepath.Join(dir, "extra", "key")); err != nil || string(b) != "new" {
		t.Fatalf("rotated key: %q, %v", b, err)
	}
}

func TestKitExtraRepeatedDirectory(t *testing.T) {
	f := newFixture(t, 1)
	dir, target := t.TempDir(), t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	os.Symlink(target, a)
	os.Symlink(target, b)
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = dir
	if f.execute() != Failed || !strings.Contains(f.out.String(), "repeated directory") || exists(f.kit(0)) {
		t.Errorf("sibling aliases did not stop the build: %s", f.out.String())
	}
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = a + ":" + b
	if f.execute() != OK {
		t.Fatal("separately listed aliases should both be copied:", f.out.String())
	}
}

func TestKitExtraDepth(t *testing.T) {
	f := newFixture(t, 1)
	root := t.TempDir()
	level32 := root + strings.Repeat("/d", 32)
	if err := os.MkdirAll(level32, 0o700); err != nil {
		t.Fatal(err)
	}
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = root
	if f.execute() != OK {
		t.Fatal(f.out.String())
	}
	before := inode(t, f.kit(0))
	os.WriteFile(filepath.Join(level32, "too-deep"), nil, 0o600)
	if f.execute() != Failed || !strings.Contains(f.out.String(), "depth") || inode(t, f.kit(0)) != before {
		t.Fatalf("depth overflow did not protect the existing kit: %s", f.out.String())
	}
}

func TestKitPayloadDeadline(t *testing.T) {
	f := newFixture(t, 1)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	os.MkdirAll(f.run.Layout.Lock, 0o700)
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = filepath.Join(f.root, "link")
	os.Symlink("missing", f.vars["RECOVERY_KIT_EXTRA_PATHS"])
	getenv := f.run.Source.Getenv
	synctest.Test(t, func(t *testing.T) {
		f.run.Source.Getenv = func(k string) string {
			if k == "BACKUP_SCHEDULE" { // fetched while writing RECREATE.txt
				time.Sleep(2*time.Minute - time.Millisecond)
			}
			return getenv(k)
		}
		if f.execute() != Failed || !strings.Contains(f.out.String(), "deadline exceeded") || exists(f.kit(0)) {
			t.Errorf("deadline did not interrupt the link retry: %s", f.out.String())
		}
	})
	if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
		t.Fatalf("scratch left behind: %v, %v", entries, err)
	}
	if !exists(f.run.Layout.KitLock()) {
		t.Fatal("test did not exercise the kit lock")
	}
	unlock, ok := (&Run{Layout: f.run.Layout, TryLock: true}).lock()
	if !ok {
		t.Fatal("kit lock remained held")
	}
	unlock()
}

func TestKitExtraPaths(t *testing.T) {
	f := newFixture(t, 1)
	child := filepath.Join(t.TempDir(), "child")
	os.Mkdir(child, 0o700)
	t.Chdir(child)
	for _, p := range []string{"/", ".", "..", "relative", "other/.."} {
		f.out.Reset()
		f.vars["RECOVERY_KIT_EXTRA_PATHS"] = p
		if f.execute() != Failed || !strings.Contains(f.out.String(), "absolute path") {
			t.Errorf("invalid path %q: %s", p, f.out.String())
		}
	}
	file := filepath.Join(f.root, "notes")
	os.WriteFile(file, []byte("notes"), 0o600)
	link := filepath.Join(f.root, "link")
	os.Symlink(file, link)
	for _, p := range []string{link + "/", f.root + "/absent/../link"} {
		f.vars["RECOVERY_KIT_EXTRA_PATHS"] = p
		if f.execute() != OK {
			t.Fatal(f.out.String())
		}
		out := t.TempDir()
		decrypt(t, f.kit(0), out)
		if b, err := os.ReadFile(filepath.Join(out, "extra", "link")); err != nil || string(b) != "notes" {
			t.Errorf("unclean path %q: %q, %v", p, b, err)
		}
	}
}

func TestKitExtraLstatError(t *testing.T) {
	f := newFixture(t, 1)
	file := filepath.Join(f.root, "notes")
	os.WriteFile(file, []byte("notes"), 0o600)
	bad := filepath.Join(file, "child")
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = bad + ":" + file
	if f.execute() != OK || !strings.Contains(readLog(f), "[WARNING]") || !strings.Contains(readLog(f), bad) {
		t.Fatalf("failed to warn and continue after ENOTDIR: %s", f.out.String())
	}
	out := t.TempDir()
	decrypt(t, f.kit(0), out)
	if !exists(filepath.Join(out, "extra", "notes")) {
		t.Error("the good extra was dropped")
	}
}

func TestKitExtraUnreadableDirectory(t *testing.T) {
	f := newFixture(t, 1)
	target := t.TempDir()
	os.Chmod(target, 0)
	defer os.Chmod(target, 0o700)
	if _, err := os.ReadDir(target); err == nil {
		t.Skip("process can read mode 000")
	}
	link := filepath.Join(f.root, "link")
	os.Symlink(target, link)
	f.vars["RECOVERY_KIT_EXTRA_PATHS"] = link
	if f.execute() != Failed || !strings.Contains(f.out.String(), "cannot read extra directory") ||
		!strings.Contains(f.out.String(), link) || exists(f.kit(0)) {
		t.Fatalf("unreadable directory: %s", f.out.String())
	}
}

func TestKitExtraBudget(t *testing.T) {
	src := filepath.Join(t.TempDir(), "file")
	os.WriteFile(src, []byte("x"), 0o600)
	for _, tc := range []struct {
		budget extraBudget
		want   string
	}{
		{extraBudget{entries: 1, bytes: 2}, "entries"},
		{extraBudget{entries: 2, bytes: 1}, "1 GiB"},
	} {
		dir := t.TempDir()
		if err := copyTreeContext(t.Context(), src, filepath.Join(dir, "first"), &tc.budget); err != nil {
			t.Fatal(err)
		}
		second := filepath.Join(dir, "second")
		err := copyTreeContext(t.Context(), src, second, &tc.budget)
		if err == nil || !strings.Contains(err.Error(), tc.want) || exists(second) {
			t.Errorf("second entry should exceed %s limit: %v", tc.want, err)
		}
	}
}

func TestKitExtraByteLimitDuringCopy(t *testing.T) {
	// Like a growing file, procfs returns more bytes than Stat reports.
	const src = "/proc/self/cmdline"
	if fi, err := os.Stat(src); err != nil || fi.Size() != 0 {
		t.Skip("requires procfs")
	}
	dst := filepath.Join(t.TempDir(), "out")
	err := copyTreeContext(t.Context(), src, dst, &extraBudget{entries: 1, bytes: 1})
	if err == nil || !strings.Contains(err.Error(), "1 GiB") {
		t.Fatalf("unchecked stream: %v", err)
	}
	if fi, err := os.Stat(dst); err == nil && fi.Size() > 1 {
		t.Fatalf("wrote %d bytes with one byte left", fi.Size())
	}
}

func TestDeploymentSkipsSwappedFiles(t *testing.T) {
	in, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "out")
	for _, state := range []string{"directory", "closed descriptor"} {
		if state == "closed descriptor" {
			in.Close()
		}
		if err := copyRegular(t.Context(), in, dst, nil); err != nil || exists(dst) {
			t.Errorf("deployment, %s: %v", state, err)
		}
		if err := copyRegular(t.Context(), in, dst, &extraBudget{}); err == nil || exists(dst) {
			t.Errorf("extra accepted %s", state)
		}
	}
}

func TestRemoveScratchContinuesAfterUnreadableDirectory(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	os.Chmod(target, 0o755)
	os.Symlink(target, filepath.Join(root, "link"))
	os.Mkdir(filepath.Join(root, "a"), 0o700)
	last := filepath.Join(root, "z")
	os.Mkdir(last, 0o500)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if filepath.Base(path) == "a" {
			return makeScratchWritable(path, nil, fs.ErrPermission)
		}
		return makeScratchWritable(path, d, err)
	})
	if err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]os.FileMode{last: 0o700, target: 0o755} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != want {
			t.Errorf("%s: want %o, got %v, %v", p, want, fi, err)
		}
	}
}

func TestDeploymentSkipsSpecialFilesAndCycles(t *testing.T) {
	deployment, staged := t.TempDir(), t.TempDir()
	src, dst := filepath.Join(deployment, "config"), filepath.Join(staged, "config")
	if err := os.Mkdir(src, 0o700); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(src, "a.conf"), []byte("a"), 0o644)
	if err := syscall.Mkfifo(filepath.Join(src, "pipe"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.Symlink("/dev/zero", filepath.Join(src, "zero"))
	os.Symlink(src, filepath.Join(src, "loop"))
	if err := copyVisibleContext(t.Context(), deployment, staged); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.conf")); string(b) != "a" {
		t.Fatal("the regular file was not copied")
	}
	for _, n := range []string{"pipe", "zero", "loop"} {
		if _, err := os.Lstat(filepath.Join(dst, n)); err == nil {
			t.Errorf("%s was copied", n)
		}
	}
}

// A symlink where the kit belongs is never followed: its target keeps its owner and mode,
// and the placement is Unverified (retried next run).
func TestLocalAccessFollowsNoLink(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config"), []byte("c"), 0o666)
	secret := filepath.Join(t.TempDir(), "secret")
	os.WriteFile(secret, []byte("s"), 0o600)
	os.Symlink(secret, filepath.Join(dir, "kit.tar.enc"))
	r := &Run{Log: &logging.Log{Dir: t.TempDir(), Basename: "archiver"}}
	tgt := config.Target{N: 1, Values: config.Values{"LOCAL_PATH": dir}}
	if code := r.localAccess(tgt, []string{"kit.tar.enc"}); code != Unverified {
		t.Fatalf("exit %d, want Unverified", code)
	}
	if fi, _ := os.Stat(secret); fi.Mode().Perm() != 0o600 {
		t.Fatalf("the link's target became %o", fi.Mode().Perm())
	}
}

// A hard link where the kit belongs names another file, which keeps its owner and mode: only
// the fresh file rclone wrote is changed.
func TestLocalAccessChangesNoHardLink(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config"), []byte("c"), 0o666)
	secret := filepath.Join(dir, "secret")
	os.WriteFile(secret, []byte("s"), 0o600)
	if err := os.Link(secret, filepath.Join(dir, "kit.tar.enc")); err != nil {
		t.Skip("no hard links here:", err)
	}
	r := &Run{Log: &logging.Log{Dir: t.TempDir(), Basename: "archiver"}}
	tgt := config.Target{N: 1, Values: config.Values{"LOCAL_PATH": dir}}
	if code := r.localAccess(tgt, []string{"kit.tar.enc"}); code != Unverified {
		t.Fatalf("exit %d, want Unverified", code)
	}
	if fi, _ := os.Stat(secret); fi.Mode().Perm() != 0o600 {
		t.Fatalf("the linked file became %o", fi.Mode().Perm())
	}
}

// On an ACL-backed share the kit is never chmod'ed, even when the mode shown differs from
// config's: the chmod would discard the inherited ACL that lets a mirror user read it.
func TestLocalAccessKeepsTheShareACL(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config"), []byte("c"), 0o700)
	os.WriteFile(filepath.Join(dir, "kit.tar.enc"), []byte("k"), 0o600)
	synoACL = func(string) bool { return true }
	chmod = func(*os.File, os.FileMode) error { t.Fatal("the kit was chmod'ed on an ACL-backed share"); return nil }
	defer func() { synoACL, chmod = synoACLDefault, (*os.File).Chmod }()
	r := &Run{Log: &logging.Log{Dir: t.TempDir(), Basename: "archiver"}}
	tgt := config.Target{N: 1, Values: config.Values{"LOCAL_PATH": dir}}
	if code := r.localAccess(tgt, []string{"kit.tar.enc"}); code != OK {
		t.Fatalf("exit %d, want OK", code)
	}
}

// A kit that lands without the ACL its config carries is Unverified, so it is re-placed.
func TestLocalAccessCatchesALostACL(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	os.WriteFile(cfg, []byte("c"), 0o700)
	os.WriteFile(filepath.Join(dir, "kit.tar.enc"), []byte("k"), 0o700)
	synoACL = func(p string) bool { return p == cfg }
	defer func() { synoACL = synoACLDefault }()
	r := &Run{Log: &logging.Log{Dir: t.TempDir(), Basename: "archiver"}}
	tgt := config.Target{N: 1, Values: config.Values{"LOCAL_PATH": dir}}
	if code := r.localAccess(tgt, []string{"kit.tar.enc"}); code != Unverified {
		t.Fatalf("exit %d, want Unverified", code)
	}
}

var synoACLDefault = synoACL

// A placement started while another holds the kit lock: one that waits gets it once the
// other ends; one with TryLock gives way at once.
func TestKitLock(t *testing.T) {
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	held := &Run{Layout: l}
	unlock, ok := held.lock()
	if !ok {
		t.Fatal("a free lock was not taken")
	}
	if _, ok := (&Run{Layout: l, TryLock: true}).lock(); ok {
		t.Fatal("TryLock took a lock another placement holds")
	}
	got := make(chan bool)
	go func() { u, ok := (&Run{Layout: l}).lock(); u(); got <- ok }()
	select {
	case <-got:
		t.Fatal("a waiting placement ran while the lock was held")
	case <-time.After(200 * time.Millisecond):
	}
	unlock()
	if !<-got {
		t.Fatal("a waiting placement never got the lock")
	}
}

func TestPlaced(t *testing.T) {
	l := layout.Layout{Root: t.TempDir()}
	if got := Placed(l); got != nil {
		t.Fatalf("no state: %q", got)
	}
	if err := os.MkdirAll(l.LogDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	r := &Run{Layout: l}
	r.writeState("v6:abc", []string{"local", "backblaze"})
	if got := strings.Join(Placed(l), ","); got != "local,backblaze" {
		t.Fatalf("placed %q", got)
	}
	r.writeState("v6:abc", nil)
	if got := Placed(l); len(got) != 0 {
		t.Fatalf("placed nowhere, read %q", got)
	}
}

// A snapshot holds what is inside a service directory, not the directory: the kit records
// its owner and mode for a recovery onto a fresh host.
func TestServiceOwnersRecorded(t *testing.T) {
	f := newFixture(t, 1)
	app := filepath.Join(f.root, "svc", "app")
	if err := os.MkdirAll(app, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(app, 0o750|os.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	f.vars["SERVICE_DIRECTORIES"] = app + ":" + filepath.Join(f.root, "svc", "gone")
	if code := f.execute(); code != OK {
		t.Fatalf("exit %d: %s", code, f.out.String())
	}
	out := filepath.Join(f.root, "out")
	decrypt(t, f.kit(0), out)
	b, err := os.ReadFile(filepath.Join(out, ServicesFile))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []ServiceDir
	if err := json.Unmarshal(b, &dirs); err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0].Dir != app || dirs[0].Mode != 0o2750 || dirs[0].UID != os.Getuid() || dirs[0].GID != os.Getgid() {
		t.Fatalf("%s", b)
	}
}
