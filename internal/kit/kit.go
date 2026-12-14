// Package kit implements the recovery kit (ADR 10): the configuration as provided (settings,
// every secret, the keys), recreation notes, any mounted deployment manifests and the
// RECOVERY_KIT_EXTRA_PATHS files, encrypted with the recovery password into one file placed
// beside the backups on every storage. One reachable storage and the password recover
// everything: `openssl enc -d -aes-256-cbc -pbkdf2 -in <kit> | tar -xvf -` followed by
// `sha256sum -c SHA256SUMS`. Nothing reads the kit back during placement. Optional kit
// drills rehearse reading it without making it a dependency of a backup.
//
// The kit is re-placed only when its content or placement scheme changes, a storage
// lacks it, or a refresh is forced.
package kit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/logging"
)

// Exit codes of a kit run.
const (
	OK              = 0
	Failed          = 1 // the primary failed, or the kit could not be built
	Unverified      = 2 // placed everywhere, but a placement is less readable than the storage's own files
	SecondaryFailed = 3 // on the primary, but a secondary upload failed
	Busy            = 4 // with TryLock: another placement holds the kit lock, so nothing ran
)

// stateVersion versions the placement scheme inside the recorded fingerprint: bumping it
// re-places every kit once, content unchanged.
const stateVersion = "7"

// Bound local staging and hashing separately from encryption and uploads.
const payloadDeadline = 2 * time.Minute

// Run is one kit refresh.
type Run struct {
	Layout   layout.Layout
	Source   config.Source
	Environ  []string
	Hostname string
	Force    bool
	// Skip names (sanitized) the secondaries a copy worker reports failing: the backup must not
	// wait on them. Unrecorded, they get the kit on a later run.
	Skip []string
	// Held is set by Execute: the secondaries left alone because their copy window was
	// closed (ADR 44). They too get the kit on a later run.
	Held []string
	// TryLock gives up with Busy, instead of waiting, while another placement runs.
	TryLock bool
	// PrimaryMarker, when set, is created once the primary holds the current kit, so the
	// backup can tell a later failure or timeout is a secondary's.
	PrimaryMarker string
	// EnvelopeCheck runs the envelope check; nil skips it.
	EnvelopeCheck func() error
	Log           *logging.Log
	DockerSocket  string // tests point it elsewhere
	Rclone        string // the rclone binary; tests stand in a fake

	ctx context.Context
	cfg *config.Config
	// core is the last payload's fingerprint without its extra files.
	core string
	// gate, when set, starts each program (the kit drill's pause gate).
	gate func(start func() error) error
}

func (r *Run) getenv(name string) string { return r.Source.Getenv(name) }

// KitName is the kit's file name, after the same host as the snapshot IDs: an inherited
// HOSTNAME wins over the kernel's, or every Kubernetes Job run would leave a new kit behind.
func (r *Run) KitName() string    { return "archiver-recovery-kit-" + r.Hostname + ".tar.enc" }
func (r *Run) readmeName() string { return "archiver-recovery-kit-" + r.Hostname + ".README.txt" }

func (r *Run) statePath() string { return r.Layout.KitState() }

func (r *Run) coreStatePath() string { return r.Layout.KitCoreState() }

func (r *Run) info(msg string)    { r.Log.Message(logging.Info, "", msg) }
func (r *Run) warning(msg string) { r.Log.Message(logging.Warning, "", msg) }
func (r *Run) error(msg string)   { r.Log.Message(logging.Error, "", msg) }

func (r *Run) cleanPayload(work string) {
	if err := RemoveScratch(work); err != nil {
		r.warning("Recovery kit: cannot remove private scratch directory: " + err.Error())
	}
}

// ValidatePassword reports why a recovery password cannot protect the kit, if it cannot.
func ValidatePassword(recovery, storage string) error {
	if len(recovery) < 8 {
		return fmt.Errorf("RECOVERY_PASSWORD must be at least 8 characters; use a long generated password (it is the only thing protecting the recovery kit at rest).")
	}
	if recovery == storage {
		return fmt.Errorf("RECOVERY_PASSWORD must differ from STORAGE_PASSWORD: the recovery kit contains the storage password, so protecting it with the same value defeats the kit.")
	}
	return nil
}

// Execute refreshes the kit where needed and returns OK, Failed, Unverified or
// SecondaryFailed. Failed and unverified storages stay out of the state record, so the next
// run retries them.
func (r *Run) Execute() int {
	cfg, _, err := config.Load(r.Source, r.Environ)
	if err != nil {
		r.error(err.Error())
		return Failed
	}
	r.cfg = cfg
	if cfg.RecoveryPassword == "" {
		r.info("Recovery kit not configured (no recovery_password secret); skipping.")
		return OK
	}
	unlock, held := r.lock()
	if !held {
		return Busy
	}
	defer unlock()
	if err := ValidatePassword(cfg.RecoveryPassword, cfg.StoragePassword); err != nil {
		r.error(err.Error())
		return Failed
	}
	settings, err := config.Snapshot(r.Source, r.Environ)
	if err != nil {
		r.error(err.Error())
		return Failed
	}
	work, err := os.MkdirTemp("", "archiver-recovery-kit.")
	if err != nil {
		r.error("Recovery kit: mktemp failed.")
		return Failed
	}
	defer r.cleanPayload(work)
	_ = os.Chmod(work, 0o700) //nolint:gosec // G302: deliberate mode: owner-only, or a log or lock that is not secret
	ctx, cancel := context.WithTimeout(r.context(), payloadDeadline)
	fp, err := r.payload(ctx, work, settings)
	cancel()
	if err != nil {
		r.error("Recovery kit: payload serialization failed: " + err.Error())
		return Failed
	}
	fp = "v" + stateVersion + ":" + fp

	// What a printed envelope would say now: status compares it with what was confirmed.
	if r.EnvelopeCheck != nil {
		if err := r.EnvelopeCheck(); err != nil {
			r.warning("Envelope: could not check the printed envelope against the configuration.")
		}
	}

	recorded := r.readState(fp)
	var pending []config.Target
	var placed []string
	for _, t := range cfg.Targets {
		name := t.StorageName()
		if slices.Contains(r.Skip, name) {
			r.warning(fmt.Sprintf("Recovery kit: skipping %s, which its copy worker reports failing; it is placed after the storage recovers.", name))
			continue
		}
		// A storage holding the current kit keeps it, window or not; a forced refresh leaves
		// one outside its window as it is.
		if slices.Contains(recorded, name) && (!r.Force || windowClosed(t)) {
			placed = append(placed, name)
			continue
		}
		if r.outsideWindow(t) {
			continue
		}
		pending = append(pending, t)
	}
	if len(pending) == 0 || pending[0].N != 1 {
		r.primaryHasKit()
	}
	if len(pending) == 0 {
		r.recordCore(placed, nil)
		if len(r.Skip) > 0 || len(r.Held) > 0 {
			r.info("Recovery kit is up to date on every storage target it can reach now.")
		} else {
			r.info("Recovery kit is up to date on all storage targets.")
		}
		return OK
	}

	kit, readme := filepath.Join(work, r.KitName()), filepath.Join(work, r.readmeName())
	if err := r.encrypt(work, kit); err != nil {
		r.error("Recovery kit: encryption failed: " + err.Error())
		return Failed
	}
	if err := os.WriteFile(readme, []byte(r.readme()), 0o644); err != nil { //nolint:gosec // G306: not a secret: state or notes meant to be readable
		r.error("Recovery kit: " + err.Error())
		return Failed
	}

	failures, unverified, primaryFailed := 0, 0, false
	var touched []string // storages whose kit an upload may have replaced, or left half-written
	for _, t := range pending {
		name := t.StorageName()
		// Again as each upload starts: building the kit or a slow upload before it can
		// outlast the window.
		if r.outsideWindow(t) {
			continue
		}
		switch r.upload(t, kit, readme) {
		case OK:
			if t.N == 1 {
				r.primaryHasKit()
			}
			r.info(fmt.Sprintf("Recovery kit updated on storage '%s' (%s).", name, r.KitName()))
			placed = append(placed, name)
		case Unverified:
			r.info(fmt.Sprintf("Recovery kit placed on storage '%s' but not verified readable; re-placing on the next run.", name))
			unverified++
			touched = append(touched, name)
		default:
			touched = append(touched, name)
			r.error(fmt.Sprintf("Recovery-kit upload to storage '%s' failed; will retry on the next run.", name))
			failures++
			primaryFailed = primaryFailed || t.N == 1
		}
	}
	r.writeState(fp, placed)
	r.recordCore(placed, touched)
	switch {
	case primaryFailed:
		return Failed
	case failures > 0:
		return SecondaryFailed
	case unverified > 0:
		return Unverified
	}
	return OK
}

// lock takes the kit lock for one placement. held is false only with TryLock, when another
// placement has it. Without a lock directory it places unlocked.
func (r *Run) lock() (unlock func(), held bool) {
	if r.Layout.Lock == "" {
		return func() {}, true
	}
	f, err := os.OpenFile(r.Layout.KitLock(), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}, true
	}
	how := syscall.LOCK_EX
	if r.TryLock {
		how |= syscall.LOCK_NB
	}
	for {
		err = syscall.Flock(int(f.Fd()), how)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, false
		}
		return func() {}, true
	}
	return func() { f.Close() }, true
}

// Placed lists the storages recorded as holding the kit, for whichever configuration placed
// it last.
func Placed(l layout.Layout) []string {
	b, err := os.ReadFile(l.KitState())
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) < 2 {
		return nil
	}
	return lines[1:]
}

// outsideWindow reports whether t is a secondary whose copy window is closed now, noting it
// in Held. Nothing is sent to it outside its hours, the kit included.
func (r *Run) outsideWindow(t config.Target) bool {
	if slices.Contains(r.Held, t.StorageName()) {
		return true
	}
	if !windowClosed(t) {
		return false
	}
	r.Held = append(r.Held, t.StorageName())
	r.info(fmt.Sprintf("Recovery kit: %s is outside its copy window (%s); it gets the kit at a later run.", t.StorageName(), t.CopyWindow))
	return true
}

// windowClosed reports whether t is a secondary whose copy window is closed now.
func windowClosed(t config.Target) bool {
	w, err := config.ParseWindow(t.CopyWindow)
	return t.N > 1 && err == nil && !w.Open(time.Now())
}

func (r *Run) primaryHasKit() {
	if r.PrimaryMarker != "" {
		_ = os.WriteFile(r.PrimaryMarker, nil, 0o600)
	}
}

// CurrentOn reports the storages holding the kit for the configuration as it is now:
// configured is false without a recovery password. It builds the kit's contents locally to
// fingerprint them and uploads nothing.
func (r *Run) CurrentOn() (names []string, configured bool, err error) {
	cfg, _, err := config.Load(r.Source, r.Environ)
	if err != nil {
		return nil, false, err
	}
	r.cfg = cfg
	if cfg.RecoveryPassword == "" {
		return nil, false, nil
	}
	settings, err := config.Snapshot(r.Source, r.Environ)
	if err != nil {
		return nil, true, err
	}
	work, err := os.MkdirTemp("", "archiver-recovery-kit.")
	if err != nil {
		return nil, true, err
	}
	defer r.cleanPayload(work)
	_ = os.Chmod(work, 0o700) //nolint:gosec // G302: deliberate mode: owner-only, or a log or lock that is not secret
	fp, err := r.payload(r.context(), work, settings)
	if err != nil {
		return nil, true, err
	}
	return r.readState("v" + stateVersion + ":" + fp), true, nil
}

// recordCore records the storages holding a kit with the current core: the ones that hold the
// current kit, and those recorded before with this core that no upload touched now (skipped,
// outside their window, or not due because only extra files changed).
func (r *Run) recordCore(current, touched []string) {
	fp := "v" + stateVersion + ":" + r.core
	names := slices.Clone(current)
	for _, n := range r.readStateAt(r.coreStatePath(), fp) {
		if n != "" && !slices.Contains(names, n) && !slices.Contains(touched, n) {
			names = append(names, n)
		}
	}
	r.writeStateAt(r.coreStatePath(), fp, names)
}

// Placement is CurrentOn plus sameCore: the storages whose kit differs from the current one at
// most in its extra files, because they changed since it was placed.
func (r *Run) Placement() (current, sameCore []string, configured bool, err error) {
	current, configured, err = r.CurrentOn()
	if err != nil || !configured {
		return current, nil, configured, err
	}
	return current, r.readStateAt(r.coreStatePath(), "v"+stateVersion+":"+r.core), true, nil
}

// readState returns the storages recorded as holding the kit with fingerprint fp: line 1 of
// the state file is a fingerprint, the following lines storage names.
func (r *Run) readState(fp string) []string { return r.readStateAt(r.statePath(), fp) }

func (r *Run) readStateAt(path, fp string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) == 0 || lines[0] != fp {
		return nil
	}
	return lines[1:]
}

func (r *Run) writeState(fp string, names []string) { r.writeStateAt(r.statePath(), fp, names) }

func (r *Run) writeStateAt(path, fp string, names []string) {
	content := fp + "\n"
	for _, n := range names {
		content += n + "\n"
	}
	if len(names) == 0 {
		content += "\n" // the recorded format: an empty line for no storages
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		r.warning("Recovery kit: could not record where the kit is placed: " + err.Error())
		return
	}
	_ = os.Chmod(path, 0o600)
}

// encrypt writes the payload as one tar, encrypted the way stock `openssl enc -d -aes-256-cbc
// -pbkdf2` reverses with only the password. The password reaches openssl on fd 3, never argv.
func (r *Run) encrypt(work, out string) error {
	members := []string{"archiver.env", "secrets", "RECREATE.txt", ServicesFile}
	for _, m := range []string{"deployment", "extra"} {
		if fi, err := os.Stat(filepath.Join(work, m)); err == nil && fi.IsDir() {
			members = append(members, m)
		}
	}
	members = append(members, manifestName)
	tar := exec.Command("tar", append([]string{"-C", work, "-cf", "-"}, members...)...)
	enc := exec.Command("openssl", "enc", "-aes-256-cbc", "-pbkdf2", "-pass", "fd:3", "-out", out)
	pr, pw, err := os.Pipe()
	if err != nil {
		return err
	}
	defer pr.Close()
	enc.ExtraFiles = []*os.File{pr}
	var tarErr, encErr bytes.Buffer
	tar.Stderr, enc.Stderr = &tarErr, &encErr
	pipe, err := tar.StdoutPipe()
	if err != nil {
		pw.Close()
		return err
	}
	enc.Stdin = pipe
	if err := tar.Start(); err != nil {
		pw.Close()
		return err
	}
	if err := enc.Start(); err != nil {
		pw.Close()
		_ = tar.Process.Kill()
		_ = tar.Wait()
		return err
	}
	_, _ = io.WriteString(pw, r.cfg.RecoveryPassword+"\n")
	pw.Close()
	errEnc := enc.Wait()
	errTar := tar.Wait()
	if errTar != nil {
		return fmt.Errorf("tar: %v: %s", errTar, strings.TrimSpace(tarErr.String()))
	}
	if errEnc != nil {
		return fmt.Errorf("openssl: %v: %s", errEnc, strings.TrimSpace(encErr.String()))
	}
	return nil
}

func (r *Run) start(cmd *exec.Cmd) error {
	if r.gate == nil {
		return cmd.Start()
	}
	return r.gate(cmd.Start)
}

func (r *Run) run(cmd *exec.Cmd) error {
	if err := r.start(cmd); err != nil {
		return err
	}
	return cmd.Wait()
}

func (r *Run) output(cmd *exec.Cmd) ([]byte, error) {
	if r.gate == nil {
		return cmd.Output()
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	err := r.run(cmd)
	return out.Bytes(), err
}

func (r *Run) context() context.Context {
	if r.ctx != nil {
		return r.ctx
	}
	return context.Background()
}
