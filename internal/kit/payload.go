package kit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/SisyphusMD/archiver/internal/config"
)

const manifestName = "SHA256SUMS"

// ErrMissingManifest also occurs on intact kits made before checksums were added.
var ErrMissingManifest = errors.New("missing SHA256SUMS")

// payload writes the kit's contents into dir and returns their fingerprint: a hash over every
// file's path and content (and the extras' modes), so any changed, added, renamed or removed
// value changes it.
func (r *Run) payload(ctx context.Context, dir string, s *config.Settings) (string, error) {
	keys := map[string]string{
		"rsa_private_key": r.Layout.RSAPrivateKey(),
		"rsa_public_key":  filepath.Join(r.Layout.Root, "keys", "public.pem"),
		"ssh_private_key": r.Layout.SSHPrivateKey(),
		"ssh_public_key":  r.Layout.SSHPrivateKey() + ".pub",
	}
	if err := s.WriteEnvAndSecrets(filepath.Join(dir, "archiver.env"), filepath.Join(dir, "secrets"), keys); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "RECREATE.txt"), []byte(r.recreateNotes(s)), 0o644); err != nil { //nolint:gosec // G306: not a secret: state or notes meant to be readable
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, ServicesFile), r.serviceOwners(s), 0o644); err != nil { //nolint:gosec // G306: not a secret: owners and modes
		return "", err
	}
	if err := copyVisibleContext(ctx, r.deploymentDir(), filepath.Join(dir, "deployment")); err != nil {
		return "", err
	}
	if err := r.copyExtras(ctx, dir, s); err != nil {
		return "", err
	}
	full, core, manifest, err := fingerprintsContext(ctx, dir)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), manifest, 0o600); err != nil {
		return "", err
	}
	r.core = core
	return full, ctx.Err()
}

func (r *Run) deploymentDir() string { return filepath.Join(r.Layout.Root, "deployment") }

// copyVisible copies src's visible top-level entries into dst, following symlinks: single-file
// binds and Kubernetes ConfigMap volumes present the real content behind links, and a
// ConfigMap's hidden ..data/..timestamp entries would duplicate every file. No dst is left
// when nothing visible is there.
func copyVisibleContext(ctx context.Context, src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return nil
	}
	var copied bool
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if _, err := os.Stat(filepath.Join(src, e.Name())); err != nil {
			continue // a dangling link
		}
		if err := os.MkdirAll(dst, 0o700); err != nil {
			return err
		}
		if err := copyTreeContext(ctx, filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()), nil); err != nil {
			return err
		}
		copied = true
	}
	if copied {
		return lockDown(ctx, dst)
	}
	return nil
}

type extraBudget struct {
	entries int
	bytes   int64
}

// A growing file or a virtual filesystem can supply more than Stat reported.
type extraWriter struct {
	out    *os.File
	budget *extraBudget
}

var errExtraSize = errors.New("recovery kit extras exceed 1 GiB")

func (w extraWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.budget.bytes {
		return 0, errExtraSize
	}
	n, err := w.out.Write(p)
	w.budget.bytes -= int64(n)
	return n, err
}

// Follow links only while copying local inputs. Deployment mounts can contain
// unrelated special files, but an explicitly requested extra must be complete.
func copyTreeContext(ctx context.Context, src, dst string, budget *extraBudget) error {
	return copyTreeIn(ctx, src, dst, map[[2]uint64]bool{}, budget, 0)
}

func copyTreeIn(ctx context.Context, src, dst string, seen map[[2]uint64]bool, budget *extraBudget, depth int) error {
	extra := budget != nil
	if err := ctx.Err(); err != nil {
		return err
	}
	if extra {
		if budget.entries == 0 {
			return fmt.Errorf("recovery kit extras exceed 100000 entries at %s", src)
		}
		budget.entries--
		if depth > 0 && strings.HasPrefix(filepath.Base(src), "..") {
			return nil // Kubernetes AtomicWriter's hidden generations and ..data
		}
		if depth > 32 {
			return fmt.Errorf("recovery kit extra exceeds depth 32 at %s", src)
		}
	}
	fi, err := os.Stat(src)
	if extra && errors.Is(err, fs.ErrNotExist) {
		// A projected volume may have rotated between ReadDir and Stat.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
		fi, err = os.Stat(src)
	}
	if err != nil {
		if extra && errors.Is(err, syscall.ELOOP) {
			return fmt.Errorf("symlink loop: %w", err)
		}
		if extra && errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("dangling symlink: %w", err)
		}
		return err
	}
	if fi.IsDir() {
		return copyDirectory(ctx, src, dst, seen, budget, depth)
	}
	if !fi.Mode().IsRegular() {
		if extra {
			return fmt.Errorf("%s is not a regular file or directory (%s)", src, fi.Mode().Type())
		}
		return nil
	}
	in, err := os.OpenFile(src, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer in.Close()
	return copyRegular(ctx, in, dst, budget)
}

func copyDirectory(ctx context.Context, src, dst string, seen map[[2]uint64]bool, budget *extraBudget, depth int) error {
	dir, err := os.OpenFile(src, os.O_RDONLY|syscall.O_DIRECTORY, 0)
	if err != nil {
		if budget != nil {
			return fmt.Errorf("cannot read extra directory: %w", err)
		}
		return err
	}
	defer dir.Close()
	fi, err := dir.Stat()
	if err != nil {
		return err
	}
	st := fi.Sys().(*syscall.Stat_t)
	id := [2]uint64{uint64(st.Dev), st.Ino}
	if active, found := seen[id]; found {
		if budget == nil {
			return nil
		}
		if active {
			return fmt.Errorf("symlink loop at %s", src)
		}
		return fmt.Errorf("repeated directory at %s in the same recovery kit extra", src)
	}
	seen[id] = true
	if budget == nil {
		defer delete(seen, id) // deployment only skips ancestors
	}
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	// Don't allocate an entire directory before enforcing the entry limit.
	for {
		entries, err := dir.ReadDir(128)
		if err == io.EOF {
			seen[id] = false
			return nil
		}
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyTreeIn(ctx, filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()), seen, budget, depth+1); err != nil {
				return err
			}
		}
	}
}

func copyRegular(ctx context.Context, in *os.File, dst string, budget *extraBudget) error {
	extra := budget != nil
	fi, err := in.Stat()
	if !extra && (err != nil || !fi.Mode().IsRegular()) {
		return nil // deployment file swapped since Stat
	}
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s is no longer a regular file", in.Name())
	}
	mode := fi.Mode().Perm()
	if extra {
		if fi.Size() > budget.bytes {
			return fmt.Errorf("%s: %w", in.Name(), errExtraSize)
		}
		mode = 0o600
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	var dstWriter io.Writer = out
	if extra {
		dstWriter = extraWriter{out, budget}
	}
	if _, err := io.Copy(dstWriter, contextReader{ctx, in}); err != nil {
		out.Close()
		return fmt.Errorf("%s: %w", in.Name(), err)
	}
	return out.Close()
}

// lockDown is chmod -R u+rwX,go-rwx: owner read/write (and execute where anyone could),
// nothing for anyone else.
func lockDown(ctx context.Context, root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o600)
		if d.IsDir() || fi.Mode().Perm()&0o111 != 0 {
			mode = 0o700
		}
		return os.Chmod(p, mode) //nolint:gosec // G122: walks a private directory of its own
	})
}

// RemoveScratch removes a private kit tree. Read-only directories can prevent an
// unprivileged process from unlinking children. Never chmod a link from a kit.
func RemoveScratch(dir string) error {
	if err := os.RemoveAll(dir); !errors.Is(err, fs.ErrPermission) {
		return err
	}
	// Salvage every reachable subtree. The second removal reports any remaining error.
	_ = filepath.WalkDir(dir, makeScratchWritable)
	return os.RemoveAll(dir)
}

func makeScratchWritable(p string, d fs.DirEntry, err error) error {
	if err == nil && d.IsDir() {
		_ = os.Chmod(p, 0o700) //nolint:gosec // G122, G302: only directories in private scratch
	}
	return nil
}

// copyExtras copies RECOVERY_KIT_EXTRA_PATHS into the kit's extra/, so a recovery has them
// before anything else is restored. A missing path is an error worth a notification, but the
// kit still goes out without it.
func (r *Run) copyExtras(ctx context.Context, dir string, s *config.Settings) error {
	raw, _ := s.Get("RECOVERY_KIT_EXTRA_PATHS")
	if raw == "" {
		return nil
	}
	extra := filepath.Join(dir, "extra")
	budget := extraBudget{entries: 100_000, bytes: 1 << 30}
	var copied bool
	for _, p := range strings.Split(raw, ":") {
		if err := ctx.Err(); err != nil {
			return err
		}
		if p == "" {
			continue
		}
		p = filepath.Clean(p)
		if !filepath.IsAbs(p) || p == "/" {
			return fmt.Errorf("RECOVERY_KIT_EXTRA_PATHS entry %q must be an absolute path other than /", p)
		}
		// A dangling link exists and gets the same retry as links inside directories.
		if _, err := os.Lstat(p); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				r.error(fmt.Sprintf("Recovery kit: RECOVERY_KIT_EXTRA_PATHS entry %s does not exist; the kit goes out without it.", p))
			} else {
				r.warning(fmt.Sprintf("Recovery kit: cannot inspect RECOVERY_KIT_EXTRA_PATHS entry %s: %v; the kit goes out without it.", p, err))
			}
			continue
		}
		if err := os.MkdirAll(extra, 0o700); err != nil {
			return err
		}
		dest := filepath.Join(extra, filepath.Base(p))
		for n, base := 2, dest; exists(dest); n++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			dest = base + "." + strconv.Itoa(n)
		}
		if err := copyTreeContext(ctx, p, dest, &budget); err != nil {
			return err
		}
		copied = true
	}
	if copied {
		return lockDown(ctx, extra)
	}
	return nil
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// payloadEntries records directories with an empty value. Never follow links from a
// decrypted kit or read a special file in place of a regular one.
func payloadEntries(ctx context.Context, dir string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		switch {
		case d.IsDir():
			files[name] = ""
		case d.Type().IsRegular():
			// Streamed: an extra may be a large git bundle.
			files[name], err = hashFileContext(ctx, path)
		default:
			return errors.New("unsafe recovery kit entry")
		}
		return err
	})
	return files, err
}

// GNU sha256sum prefixes an escaped line with a backslash. An unescaped newline
// in a filename could otherwise introduce another checksum record.
var escapeName = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`)

// checksumManifest also feeds the core fingerprint, which must stay independent of
// extras even though the manifest itself covers them.
func checksumManifest(files map[string]string, core io.Writer) []byte {
	var names []string
	for name, sum := range files {
		if sum != "" && name != manifestName {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var manifest bytes.Buffer
	for _, name := range names {
		escaped := escapeName.Replace(name)
		line := files[name] + "  ./" + escaped + "\n"
		if escaped != name {
			line = `\` + line
		}
		manifest.WriteString(line)
		if !strings.HasPrefix(name, "extra/") {
			_, _ = io.WriteString(core, line)
		}
	}
	return manifest.Bytes()
}

// Rebuild the exact manifest instead of opening paths supplied by it. This also
// rejects missing, duplicate and unlisted files, which sha256sum -c alone cannot do.
func manifestDigest(files map[string]string) string {
	sum := sha256.Sum256(checksumManifest(files, io.Discard))
	return hex.EncodeToString(sum[:])
}

// VerifyManifest checks a privately unpacked kit. The verified manifest identifies
// the same paths and bytes for a resumed recovery without rereading large extras.
func VerifyManifest(dir string) (string, error) {
	files, err := payloadEntries(context.Background(), dir)
	if err != nil {
		return "", err
	}
	if _, ok := files[manifestName]; !ok {
		return "", ErrMissingManifest
	}
	if files[manifestName] != manifestDigest(files) {
		return "", errors.New("SHA256SUMS does not match the recovery kit files")
	}
	return files[manifestName], nil
}

// Keep the recorded fingerprint format, using the normalized modes in the kit.
func fingerprintsContext(ctx context.Context, dir string) (full, core string, manifest []byte, err error) {
	files, err := payloadEntries(ctx, dir)
	if err != nil {
		return "", "", nil, err
	}
	h, c := sha256.New(), sha256.New()
	manifest = checksumManifest(files, c)
	h.Write(manifest)
	var modes []string
	for name, sum := range files {
		if sum != "" && strings.HasPrefix(name, "extra/") {
			if err := ctx.Err(); err != nil {
				return "", "", nil, err
			}
			fi, err := os.Stat(filepath.Join(dir, name))
			if err != nil {
				return "", "", nil, err
			}
			modes = append(modes, fmt.Sprintf("%o %s\n", fi.Mode().Perm(), name))
		}
	}
	sort.Strings(modes)
	for _, m := range modes {
		_, _ = io.WriteString(h, m)
	}
	return hex.EncodeToString(h.Sum(nil)), hex.EncodeToString(c.Sum(nil)), manifest, nil
}

// recreateNotes are the deterministic recreation notes (no timestamps: they count toward the
// fingerprint): every fact Archiver knows about how the container must be put together, so the
// kit stands alone when no manifest was mounted.
func (r *Run) recreateNotes(s *config.Settings) string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	w("How to recreate this Archiver deployment (generated from the running container)")
	w("================================================================================")
	w("")
	w("1. Load archiver.env as environment variables (compose 'env_file:', or a")
	w("   Kubernetes ConfigMap via --from-env-file) and mount the secrets/ files under")
	w("   /run/secrets. Template: https://github.com/SisyphusMD/archiver/blob/main/compose.yaml")
	if hasVisible(r.deploymentDir()) {
		w("")
		w("2. deployment/ in this kit holds the manifest files that were mounted at")
		w("   %s — your actual compose/nix/k8s definition. Prefer those.", r.deploymentDir())
	}
	if v, _ := s.Get("RECOVERY_KIT_EXTRA_PATHS"); v != "" {
		w("")
		w("- extra/ in this kit holds the files this deployment chose to carry for a recovery")
		w("  (RECOVERY_KIT_EXTRA_PATHS): runbooks, scripts, repositories. Start there.")
	}
	w("")
	w("Facts this deployment depended on:")
	w("  - hostname: %s   (keep it: snapshot IDs and this kit's filename derive from it)", r.Hostname)
	// One per line, so a directory may hold spaces.
	dirs := r.serviceDirs(s)
	w("%s", ServicesHeader)
	for _, d := range dirs {
		w("      %s", d)
	}
	for _, name := range []string{"BACKUP_SCHEDULE", "MAINTENANCE_SCHEDULE", "RESTORE_DRILL_SCHEDULE", "TZ"} {
		if v := r.getenv(name); v != "" {
			w("  - %s: %s", name, v)
		}
	}
	w("  - container paths that need host mounts:")
	sd, _ := s.Get("SERVICE_DIRECTORIES")
	for _, p := range strings.Split(sd, ":") {
		if p != "" {
			w("      %s   (data to back up)", p)
		}
	}
	for n := 1; ; n++ {
		p := "STORAGE_TARGET_" + strconv.Itoa(n) + "_"
		name, _ := s.Get(p + "NAME")
		if name == "" {
			break
		}
		if t, _ := s.Get(p + "TYPE"); t == "local" {
			path, _ := s.Get(p + "LOCAL_PATH")
			w("      %s   (local storage target '%s')", path, name)
		}
	}
	if fi, err := os.Stat(r.dockerSocket()); err == nil && fi.Mode()&fs.ModeSocket != 0 {
		w("  - /var/run/docker.sock was mounted (service pre/post hooks use docker)")
	}
	w("  - capabilities: cap_drop ALL; cap_add DAC_OVERRIDE (backup);")
	w("    plus CHOWN + FOWNER to restore files under their original ownership")
	return b.String()
}

// serviceDirs is each service's directory, absolute and sorted.
func (r *Run) serviceDirs(s *config.Settings) []string {
	// Each service's directory, so a recovery restores exactly these and to where they
	// were: a snapshot ID cannot say which host owns it when one host's name prefixes
	// another's, nor which of two globs a name came from. Only services a backup accepts
	// (a valid snapshot ID); a literal path is listed even while it is not mounted, so a
	// service missing for a moment does not drop out of the recovery.
	sdirs, _ := s.Get("SERVICE_DIRECTORIES")
	found, unmatched := config.ExpandServiceDirectories(strings.Split(sdirs, ":"))
	for _, u := range unmatched {
		if !config.HasMeta(u) {
			found = append(found, config.Unescape(u))
		}
	}
	seen := map[string]bool{}
	var dirs []string
	for _, d := range found {
		// Absolute, as backups resolve a relative entry.
		if abs, err := filepath.Abs(d); err == nil {
			d = abs
		}
		name := filepath.Base(d)
		if config.ValidSnapshotID(r.Hostname+"-"+name) && !seen[name] {
			seen[name] = true
			dirs = append(dirs, d)
		}
	}
	sort.Strings(dirs)
	return dirs
}

// ServiceDir is a service directory's owner and mode, which a snapshot does not hold: it
// records what is inside the directory, not the directory itself.
type ServiceDir struct {
	Dir  string `json:"dir"`
	UID  int    `json:"uid"`
	GID  int    `json:"gid"`
	Mode uint32 `json:"mode"` // permission bits with setuid, setgid and sticky, as chmod takes them
}

// ServicesFile names the kit's record of the service directories' owners and modes.
const ServicesFile = "services.json"

// serviceOwners records each service directory that exists, so a recovery onto a fresh host
// recreates it as it was rather than root's.
func (r *Run) serviceOwners(s *config.Settings) []byte {
	out := []ServiceDir{}
	for _, d := range r.serviceDirs(s) {
		fi, err := os.Stat(d)
		if err != nil || !fi.IsDir() {
			continue
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			continue
		}
		out = append(out, ServiceDir{Dir: d, UID: int(st.Uid), GID: int(st.Gid), Mode: st.Mode & 0o7777})
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	return append(b, '\n')
}

// ServicesHeader opens RECREATE.txt's list of service directories, one per following line
// indented by six spaces.
const ServicesHeader = "  - services backed up (one directory per line):"

func hasVisible(dir string) bool {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") {
			return true
		}
	}
	return false
}

func (r *Run) dockerSocket() string {
	if r.DockerSocket != "" {
		return r.DockerSocket
	}
	return "/var/run/docker.sock"
}

func (r *Run) readme() string {
	return fmt.Sprintf(`This is the automatic recovery kit for the Archiver deployment on host '%[1]s'.

%[2]s is an encrypted snapshot of everything needed to recreate the
deployment: archiver.env (the non-secret settings), secrets/ (every secret and key file),
RECREATE.txt (recreation notes), services.json (each service directory's owner and mode),
and deployment/ (the deployment manifests, if they were mounted). It is refreshed automatically whenever any of that changes.

Download the .tar.enc file into a fresh private directory. Run both commands there.
OpenSSL prompts for the recovery password you saved at setup.

  openssl enc -d -aes-256-cbc -pbkdf2 -in %[2]s | tar -xvf -
  sha256sum -c SHA256SUMS

If either command fails or a file is missing, stop and try a fresh copy.
After verification, start with RECREATE.txt or see docs/configuring.md and docs/recovery.md in
https://github.com/SisyphusMD/archiver
`, r.Hostname, r.KitName())
}

func hashFileContext(ctx context.Context, p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, contextReader{ctx, f}); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(b)
}
