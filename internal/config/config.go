// Package config resolves Archiver's env-native configuration: plain environment variables
// for settings, and files for secrets (ADR 4). The storage names and the DUPLICACY_<NAME>_*
// variables they map to address existing storages and must never change (never-break list).
package config

import (
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/SisyphusMD/archiver/internal/checkin"
	"github.com/SisyphusMD/archiver/internal/daemon"
	"github.com/SisyphusMD/archiver/internal/localprune"
)

// Source is where configuration comes from. Tests supply their own.
type Source struct {
	Getenv     func(string) string
	SecretsDir string // /run/secrets unless SECRETS_DIR says otherwise
}

// FromEnvironment reads the process environment.
func FromEnvironment() Source {
	dir := os.Getenv("SECRETS_DIR")
	if dir == "" {
		dir = "/run/secrets"
	}
	return Source{Getenv: os.Getenv, SecretsDir: dir}
}

// Target is one STORAGE_TARGET_<N>_* storage. N is 1 for the primary.
type Target struct {
	N    int
	Name string
	Type string
	// Values are the type's settings and secrets by field name (Types); a secret passed as
	// a file path also has <NAME>_FILE.
	Values Values
	// CheckInterval is STORAGE_TARGET_<N>_CHECK_INTERVAL, empty for the default.
	CheckInterval string
	// CheckinURL is STORAGE_TARGET_<N>_CHECKIN_URL, pinged when the target is caught up.
	CheckinURL string
	// UploadLimit is STORAGE_TARGET_<N>_UPLOAD_LIMIT in kB/s, empty for none (ADR 44).
	UploadLimit string
	// CopyWindow is STORAGE_TARGET_<N>_COPY_WINDOW, such as 01:00-06:00; empty is always.
	CopyWindow string
	DeepCheck  string // STORAGE_TARGET_<N>_DEEP_CHECK: cron, empty disables it
}

// Get returns one of the target's values.
func (t Target) Get(name string) string { return t.Values[name] }

// Config is the resolved configuration.
type Config struct {
	ServiceDirectories []string // patterns, in order, before glob expansion
	Targets            []Target

	StoragePassword  string
	RSAPassphrase    string
	RecoveryPassword string

	NotificationService string // "Pushover" or "None", as configured
	PushoverUserKey     string
	PushoverAPIToken    string
	// Apprise and ntfy are enabled by their URLs (ADR 36). APPRISE_URL is a secret since
	// it may carry basic-auth credentials.
	AppriseURL  string
	AppriseTags string // APPRISE_TAGS: "failure=critical,problem=alerts,routine=quiet"
	NtfyURL     string // server and topic, e.g. https://ntfy.sh/archiver
	NtfyToken   string
	// NOTIFY_ON (failures, problems or everything) and each destination's override.
	NotifyOn         string
	AppriseNotifyOn  string
	NtfyNotifyOn     string
	PushoverNotifyOn string

	PruneBackups             bool
	CheckBackups             bool
	PruneKeep                string
	PruneKeepSet             bool   // PRUNE_KEEP was given, not defaulted
	PruneCalendar            string // PRUNE_CALENDAR: calendar retention in place of PRUNE_KEEP
	TZ                       string // TZ: the zone of schedules and of PRUNE_CALENDAR's dates
	PruneExhaustiveFrequency string
	Threads                  string
	CheckInterval            string // CHECK_INTERVAL: the default for every target
	AlertRepeatInterval      string // ALERT_REPEAT_INTERVAL: how often an ongoing failure re-notifies
	MetricsPort              string // METRICS_PORT: serve /metrics there (ADR 35); empty serves nothing
	WebPort                  string // WEB_PORT: serve the read-only status page there (ADR 38)
	CheckinURL               string // CHECKIN_URL: pinged after each backup run (ADR 37)
	Parallelism              string // BACKUP_PARALLELISM: services backed up at once
	HooksDir                 string // HOOKS_DIR: hooks kept outside the backed-up data (ADR 45)
	DeepCheckTimeout         string // DEEP_CHECK_TIMEOUT: limit per attempt, default 7d
	// Kit drills (ADR 51); schedules are managed by the daemon.
	KitDrillLimit string // KIT_DRILL_TIMEOUT
	// Restore drills (ADR 28); their schedule, RESTORE_DRILL_SCHEDULE, is the daemon's.
	NamedDrills    []NamedDrill
	DrillRetry     time.Duration
	DrillServices  string // RESTORE_DRILL_SERVICES: how many services per storage per run, or "all"
	DrillStorages  string // RESTORE_DRILL_STORAGES: "all", "primary" or storage names
	DrillDir       string // RESTORE_DRILL_DIR
	DrillLimit     string // RESTORE_DRILL_TIMEOUT: maximum run duration
	DrillHookGrace string // RESTORE_DRILL_HOOK_GRACE: cleanup time before killing the hook
	DrillHookLimit string // RESTORE_DRILL_HOOK_TIMEOUT: maximum drill hook duration
	DrillExclude   string // RESTORE_DRILL_EXCLUDE: service names never drilled
}

var globalSecret = regexp.MustCompile(`^(STORAGE_PASSWORD|RSA_PASSPHRASE|RECOVERY_PASSWORD|PUSHOVER_USER_KEY|PUSHOVER_API_TOKEN|APPRISE_URL|NTFY_TOKEN)$`)
var targetVar = regexp.MustCompile(`^STORAGE_TARGET_[0-9]+_(.+)$`)

// IsSecret reports whether a variable name is a secret, which is read only from a file: a
// global one, a storage type's secret field, its break-glass variant, or the break-glass SSH key.
func IsSecret(name string) bool {
	if globalSecret.MatchString(name) {
		return true
	}
	m := targetVar.FindStringSubmatch(name)
	if m == nil {
		return false
	}
	field := strings.TrimPrefix(m[1], "BREAKGLASS_")
	if m[1] == "BREAKGLASS_SSH_KEY" {
		return true
	}
	for _, t := range Types {
		for _, f := range t.Fields {
			if f.Secret && f.Name == field && (field == m[1] || f.BreakGlass) {
				return true
			}
		}
	}
	return false
}

// PurgedVar carries the names (never the values) of the raw secret variables
// PurgeRawSecrets removed, so a child archiver still warns about them.
const PurgedVar = "ARCHIVER_PURGED_SECRETS"

// PurgeRawSecrets removes secrets passed as plain environment variables from this process's
// environment, so no child (tar, openssl, rclone, ssh, a later archiver) inherits them; Load
// still warns about each. It runs first thing in main.
func PurgeRawSecrets() {
	names := map[string]bool{}
	for _, n := range strings.Split(os.Getenv(PurgedVar), ",") {
		if n != "" {
			names[n] = true
		}
	}
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if IsSecret(name) {
			os.Unsetenv(name)
			names[name] = true
		}
	}
	if len(names) > 0 {
		list := make([]string, 0, len(names))
		for n := range names {
			list = append(list, n)
		}
		sort.Strings(list)
		os.Setenv(PurgedVar, strings.Join(list, ","))
	}
}

// Load resolves the configuration. Secrets passed as plain environment variables are
// ignored, with a warning each: they would leak through /proc and docker inspect. Load does
// not validate; call Validate before using the result for a run.
func Load(src Source, environ []string) (*Config, []string, error) {
	var warnings []string
	var names []string
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		if name == PurgedVar {
			names = append(names, strings.Split(value, ",")...)
		} else {
			names = append(names, name)
		}
	}
	for _, name := range names {
		if IsSecret(name) {
			warnings = append(warnings, fmt.Sprintf("Ignoring %s from the environment: secrets are file-only. Put it in %s (or point %s_FILE at it) and remove the env var.",
				name, filepath.Join(src.SecretsDir, strings.ToLower(name)), name))
		}
	}

	var err error
	secret := func(name string) string {
		if err != nil {
			return ""
		}
		var v string
		v, err = readSecret(src, name)
		return v
	}

	c := &Config{
		ServiceDirectories:       splitServiceDirectories(src.Getenv("SERVICE_DIRECTORIES")),
		StoragePassword:          secret("STORAGE_PASSWORD"),
		RSAPassphrase:            secret("RSA_PASSPHRASE"),
		RecoveryPassword:         secret("RECOVERY_PASSWORD"),
		NotificationService:      src.Getenv("NOTIFICATION_SERVICE"),
		PushoverUserKey:          secret("PUSHOVER_USER_KEY"),
		PushoverAPIToken:         secret("PUSHOVER_API_TOKEN"),
		AppriseURL:               secret("APPRISE_URL"),
		AppriseTags:              src.Getenv("APPRISE_TAGS"),
		NtfyURL:                  src.Getenv("NTFY_URL"),
		NtfyToken:                secret("NTFY_TOKEN"),
		NotifyOn:                 strings.ToLower(src.Getenv("NOTIFY_ON")),
		AppriseNotifyOn:          strings.ToLower(src.Getenv("APPRISE_NOTIFY_ON")),
		NtfyNotifyOn:             strings.ToLower(src.Getenv("NTFY_NOTIFY_ON")),
		PushoverNotifyOn:         strings.ToLower(src.Getenv("PUSHOVER_NOTIFY_ON")),
		PruneKeep:                src.Getenv("PRUNE_KEEP"),
		PruneKeepSet:             src.Getenv("PRUNE_KEEP") != "",
		PruneCalendar:            src.Getenv("PRUNE_CALENDAR"),
		TZ:                       src.Getenv("TZ"),
		PruneExhaustiveFrequency: strings.ToLower(src.Getenv("PRUNE_EXHAUSTIVE_FREQUENCY")),
		Threads:                  src.Getenv("DUPLICACY_THREADS"),
		CheckInterval:            src.Getenv("CHECK_INTERVAL"),
		AlertRepeatInterval:      src.Getenv("ALERT_REPEAT_INTERVAL"),
		MetricsPort:              src.Getenv("METRICS_PORT"),
		WebPort:                  src.Getenv("WEB_PORT"),
		CheckinURL:               src.Getenv("CHECKIN_URL"),
		Parallelism:              src.Getenv("BACKUP_PARALLELISM"),
		HooksDir:                 src.Getenv("HOOKS_DIR"),
		KitDrillLimit:            src.Getenv("KIT_DRILL_TIMEOUT"),
		DrillServices:            src.Getenv("RESTORE_DRILL_SERVICES"),
		DrillStorages:            src.Getenv("RESTORE_DRILL_STORAGES"),
		DrillDir:                 src.Getenv("RESTORE_DRILL_DIR"),
		DrillExclude:             src.Getenv("RESTORE_DRILL_EXCLUDE"),
		DrillLimit:               src.Getenv("RESTORE_DRILL_TIMEOUT"),
		DrillHookGrace:           src.Getenv("RESTORE_DRILL_HOOK_GRACE"),
		DrillHookLimit:           src.Getenv("RESTORE_DRILL_HOOK_TIMEOUT"),
		DeepCheckTimeout:         src.Getenv("DEEP_CHECK_TIMEOUT"),
	}

	if err != nil {
		return nil, warnings, err
	}
	c.CheckBackups, c.PruneBackups, err = MaintenanceBooleans(src.Getenv)
	if err != nil {
		return nil, warnings, err
	}
	if c.PruneKeep == "" {
		c.PruneKeep = "-keep 0:180 -keep 30:30 -keep 7:7 -keep 1:1"
	}
	if c.PruneExhaustiveFrequency == "" {
		c.PruneExhaustiveFrequency = "monthly"
	}
	if c.DeepCheckTimeout == "" {
		c.DeepCheckTimeout = "7d"
	}
	if c.Threads == "" {
		c.Threads = "4"
	}

	// Targets are numbered from 1; the first missing name ends the list.
	for n := 1; ; n++ {
		p := "STORAGE_TARGET_" + strconv.Itoa(n) + "_"
		t := Target{N: n, Name: src.Getenv(p + "NAME")}
		if t.Name == "" {
			break
		}
		t.Type = src.Getenv(p + "TYPE")
		t.CheckInterval = src.Getenv(p + "CHECK_INTERVAL")
		t.CheckinURL = src.Getenv(p + "CHECKIN_URL")
		t.UploadLimit = strings.TrimSpace(src.Getenv(p + "UPLOAD_LIMIT"))
		t.CopyWindow = strings.TrimSpace(src.Getenv(p + "COPY_WINDOW"))
		t.DeepCheck = src.Getenv(p + "DEEP_CHECK")
		t.Values = Values{}
		for _, f := range Types[t.Type].Fields {
			if f.Secret {
				t.Values[f.Name] = secret(p + f.Name)
				if f.Path {
					t.Values[f.Name+"_FILE"] = secretPath(src, p+f.Name)
				}
				continue
			}
			v := src.Getenv(p + f.Name)
			if v == "" {
				v = f.Default
			}
			t.Values[f.Name] = v
		}
		c.Targets = append(c.Targets, t)
	}
	if err != nil {
		return nil, warnings, err
	}
	if environ == nil {
		environ = os.Environ()
	}
	c.DrillRetry, err = DrillRetry(src.Getenv("RESTORE_DRILL_RETRY"))
	if err != nil {
		return nil, warnings, err
	}
	c.NamedDrills, err = c.loadNamedDrills(src, environ)
	if err != nil {
		return nil, warnings, err
	}
	return c, warnings, nil
}

// secretPath is where a secret is read from: <NAME>_FILE if set, else <secrets dir>/<name>.
func secretPath(src Source, name string) string {
	if p := src.Getenv(name + "_FILE"); p != "" {
		return p
	}
	return filepath.Join(src.SecretsDir, strings.ToLower(name))
}

// readSecret reads <NAME>_FILE if set, else <secrets dir>/<name>. A missing default file
// leaves the secret empty; an explicitly named file that is missing is an error. Trailing
// newlines go (as $(<file) drops them), then one carriage return (a CRLF-edited file).
func readSecret(src Source, name string) (string, error) {
	path := src.Getenv(name + "_FILE")
	explicit := path != ""
	if !explicit {
		path = filepath.Join(src.SecretsDir, strings.ToLower(name))
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if !explicit && os.IsNotExist(err) {
			return "", nil
		}
		if explicit && os.IsNotExist(err) {
			return "", fmt.Errorf("%s_FILE is set to '%s', but no such file exists", name, path)
		}
		return "", fmt.Errorf("read %s: %w", name, err)
	}
	v := strings.TrimRight(string(b), "\n")
	return strings.TrimSuffix(v, "\r"), nil
}

// splitServiceDirectories splits on colons and newlines, dropping empty entries.
// SplitServiceDirectories reads SERVICE_DIRECTORIES as a backup does.
func SplitServiceDirectories(raw string) []string { return splitServiceDirectories(raw) }

func splitServiceDirectories(raw string) []string {
	var out []string
	for p := range strings.SplitSeq(strings.ReplaceAll(raw, "\n", ":"), ":") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Validate reports the first configuration error a run must refuse to start with.
func (c *Config) Validate(secretsDir string) error {
	if len(c.ServiceDirectories) == 0 {
		return fmt.Errorf("SERVICE_DIRECTORIES is not set. Set the SERVICE_DIRECTORIES environment variable (colon-delimited).")
	}
	if err := c.ValidateStorage(secretsDir); err != nil {
		return err
	}
	if strings.ToLower(c.NotificationService) == "pushover" {
		for _, s := range []struct{ name, v string }{{"PUSHOVER_USER_KEY", c.PushoverUserKey}, {"PUSHOVER_API_TOKEN", c.PushoverAPIToken}} {
			if s.v == "" {
				return fmt.Errorf("Notification service is set to %s, but %s is not set. Provide it as a secret file.", c.NotificationService, s.name)
			}
		}
	}
	for _, v := range []struct{ name, val string }{
		{"NOTIFY_ON", c.NotifyOn}, {"APPRISE_NOTIFY_ON", c.AppriseNotifyOn},
		{"NTFY_NOTIFY_ON", c.NtfyNotifyOn}, {"PUSHOVER_NOTIFY_ON", c.PushoverNotifyOn},
	} {
		switch v.val {
		case "", "failures", "problems", "everything", "failures,-drills", "problems,-drills", "everything,-drills":
		default:
			return fmt.Errorf("%s must be failures, problems or everything, optionally followed by ,-drills (got '%s').", v.name, v.val)
		}
	}
	if _, err := c.AppriseTagMap(); err != nil {
		return err
	}
	if c.NtfyURL != "" {
		if u, err := url.Parse(c.NtfyURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || strings.Trim(u.Path, "/") == "" {
			return fmt.Errorf("NTFY_URL must be the server and topic, such as https://ntfy.sh/archiver (got '%s').", c.NtfyURL)
		}
	}
	if c.AppriseURL != "" {
		if u, err := url.Parse(c.AppriseURL); err != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return fmt.Errorf("APPRISE_URL must be an Apprise API notify URL, such as http://apprise:8000/notify/archiver.")
		}
	}
	switch c.PruneExhaustiveFrequency {
	case "off", "daily", "weekly", "monthly":
	default:
		return fmt.Errorf("PRUNE_EXHAUSTIVE_FREQUENCY must be one of: off, daily, weekly, monthly (got '%s').", c.PruneExhaustiveFrequency)
	}
	if err := CheckRetention(c.PruneCalendar, c.PruneKeepSet, c.TZ); err != nil {
		return err
	}
	if err := CheckPorts(c.MetricsPort, c.WebPort); err != nil {
		return err
	}
	if err := checkin.Valid(c.CheckinURL); err != nil {
		// Not repeated: a check-in URL carries the monitor's token, and this goes to the log.
		return fmt.Errorf("CHECKIN_URL: %v.", err)
	}
	for _, t := range c.Targets {
		if err := checkin.Valid(t.CheckinURL); err != nil {
			return fmt.Errorf("STORAGE_TARGET_%d_CHECKIN_URL: %v.", t.N, err)
		}
	}
	if c.AlertRepeatInterval != "0" {
		if _, err := ParseInterval(c.AlertRepeatInterval); err != nil {
			return fmt.Errorf("ALERT_REPEAT_INTERVAL: %v, or 0 for never", err)
		}
	}
	if _, err := ParseInterval(c.CheckInterval); err != nil {
		return fmt.Errorf("CHECK_INTERVAL: %v", err)
	}
	if _, err := c.KitDrillTimeout(); err != nil {
		return err
	}
	if _, err := c.DrillTimeout(); err != nil {
		return err
	}
	if _, err := c.DrillHookGracePeriod(); err != nil {
		return err
	}
	if _, err := c.DrillHookTimeout(); err != nil {
		return err
	}
	if _, err := ParseInterval(c.DeepCheckTimeout); err != nil {
		return fmt.Errorf("DEEP_CHECK_TIMEOUT: %v", err)
	}
	if err := c.ValidateNamedDrills(); err != nil {
		return err
	}
	if _, err := c.DrillCount(); err != nil {
		return err
	}
	if _, err := c.DrillTargets(); err != nil {
		return err
	}
	if c.DrillDir != "" && !filepath.IsAbs(c.DrillDir) {
		return fmt.Errorf("RESTORE_DRILL_DIR must be an absolute path (got '%s').", c.DrillDir)
	}
	if _, err := c.BackupParallelism(); err != nil {
		return err
	}
	for _, t := range c.Targets {
		if t.DeepCheck != "" {
			if err := daemon.ValidSchedule(t.DeepCheck, time.Now()); err != nil {
				return fmt.Errorf("STORAGE_TARGET_%d_DEEP_CHECK is not a cron schedule that fires", t.N)
			}
		}
		if _, err := ParseInterval(t.CheckInterval); err != nil {
			return fmt.Errorf("STORAGE_TARGET_%d_CHECK_INTERVAL: %v", t.N, err)
		}
		if t.UploadLimit != "" {
			n, err := strconv.Atoi(t.UploadLimit)
			if err != nil || n < 1 {
				return fmt.Errorf("STORAGE_TARGET_%d_UPLOAD_LIMIT must be a whole number of kilobytes per second, at least 1 (got '%s').", t.N, t.UploadLimit)
			}
			// Services backing up at once share the primary's limit, at least 1 kB/s each.
			if p, _ := c.BackupParallelism(); t.N == 1 && n < p {
				return fmt.Errorf("STORAGE_TARGET_1_UPLOAD_LIMIT (%d kB/s) is below BACKUP_PARALLELISM (%d): the services backing up at once share it, each needing at least 1 kB/s.", n, p)
			}
		}
		if t.CopyWindow != "" {
			if t.N == 1 {
				return fmt.Errorf("STORAGE_TARGET_1_COPY_WINDOW is set, but target 1 is the primary: backups go to it at BACKUP_SCHEDULE, and a copy window holds only copies to a secondary.")
			}
			if _, err := ParseWindow(t.CopyWindow); err != nil {
				return fmt.Errorf("STORAGE_TARGET_%d_COPY_WINDOW: %v", t.N, err)
			}
		}
	}
	return nil
}

// Window is a daily span of local time (TZ), such as 01:00-06:00; one whose end is earlier
// than its start runs past midnight (22:00-06:00).
type Window struct{ Start, End int } // minutes after midnight

// ParseWindow reads HH:MM-HH:MM.
func ParseWindow(s string) (Window, error) {
	var w Window
	a, b, ok := strings.Cut(strings.TrimSpace(s), "-")
	if ok {
		var e1, e2 error
		w.Start, e1 = clockMinutes(a)
		w.End, e2 = clockMinutes(b)
		ok = e1 == nil && e2 == nil
	}
	if !ok {
		return w, fmt.Errorf("'%s' is not a window of local times such as 01:00-06:00", s)
	}
	if w.Start == w.End {
		return w, fmt.Errorf("'%s' starts and ends at the same time; leave it unset to copy at any hour", s)
	}
	return w, nil
}

func clockMinutes(s string) (int, error) {
	h, m, ok := strings.Cut(strings.TrimSpace(s), ":")
	hh, e1 := strconv.Atoi(h)
	mm, e2 := strconv.Atoi(m)
	if !ok || e1 != nil || e2 != nil || len(m) != 2 || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, fmt.Errorf("bad time '%s'", s)
	}
	return hh*60 + mm, nil
}

func (w Window) String() string {
	return fmt.Sprintf("%02d:%02d-%02d:%02d", w.Start/60, w.Start%60, w.End/60, w.End%60)
}

// Open reports whether t falls inside the window.
func (w Window) Open(t time.Time) bool {
	m := t.Hour()*60 + t.Minute()
	if w.Start < w.End {
		return m >= w.Start && m < w.End
	}
	return m >= w.Start || m < w.End
}

// Next is the window's next change after t: when it closes if t is inside it, else when it
// opens. It steps minute by minute rather than building the boundary's date, which a
// daylight saving change can skip (spring) or repeat (autumn).
func (w Window) Next(t time.Time) time.Time {
	open := w.Open(t)
	c := t.Truncate(time.Minute)
	for range 50 * 60 {
		c = c.Add(time.Minute)
		if w.Open(c) != open {
			return c
		}
	}
	return c
}

// ValidateStorage checks only what reaching the storages needs: the targets' settings and
// credentials, the storage password and the RSA passphrase. A restore needs no more.
func (c *Config) ValidateStorage(secretsDir string) error {
	// Here rather than in Validate alone: a restore validates only this, and a missing
	// hooks mount would otherwise skip its restore hook as though there were none.
	if c.HooksDir != "" {
		if !filepath.IsAbs(c.HooksDir) {
			return fmt.Errorf("HOOKS_DIR must be an absolute path (got '%s').", c.HooksDir)
		}
		if fi, err := os.Stat(c.HooksDir); err != nil || !fi.IsDir() {
			return fmt.Errorf("HOOKS_DIR '%s' is not a directory; mount it or unset HOOKS_DIR.", c.HooksDir)
		}
	}
	if len(c.Targets) == 0 {
		return fmt.Errorf("No storage targets specified. Provide at least one via the STORAGE_TARGET_N_* environment variables.")
	}
	secretFile := func(v string) string { return filepath.Join(secretsDir, strings.ToLower(v)) }
	for _, t := range c.Targets {
		p := "STORAGE_TARGET_" + strconv.Itoa(t.N) + "_"
		if t.Name == "" || t.Type == "" {
			return fmt.Errorf("Missing storage name or type for storage target %d. Please check your configuration.", t.N)
		}
		missing := func(kind, setting string) error {
			return fmt.Errorf("Missing %s configuration setting %s for the %s storage. Please check your 'STORAGE_TARGET_%d' configuration.", kind, setting, t.Name, t.N)
		}
		missingSecret := func(kind, setting string) error {
			return fmt.Errorf("Missing %s secret %s for the %s storage. Secrets are file-only (never env vars): provide %s or set %s%s_FILE.", kind, setting, t.Name, secretFile(p+setting), p, setting)
		}
		if !slices.Contains(StorageTypes, t.Type) {
			return fmt.Errorf("The storage type %s is not supported. Please check your %sTYPE configuration.", t.Type, p)
		}
		for _, f := range Types[t.Type].Fields {
			// A setting reaches command lines and sftp batch files, where a newline would
			// start a command of its own.
			if !f.Secret && strings.IndexFunc(t.Values[f.Name], unicode.IsControl) >= 0 {
				return fmt.Errorf("%s%s contains a control character (such as a newline); remove it.", p, f.Name)
			}
			// Duplicacy 3.3.0 strips every trailing slash and crashes when nothing is left.
			if f.Name == "SFTP_PATH" {
				if v := strings.TrimSpace(t.Values[f.Name]); v != "" && strings.Trim(v, "/") == "" {
					return fmt.Errorf("%s%s is '%s', the root of the server or of the account's share, which Duplicacy cannot use; set a folder in it.", p, f.Name, v)
				}
			}
			if f.Optional || f.Default != "" || t.Values[f.Name] != "" {
				continue
			}
			if f.Secret {
				return missingSecret(strings.ToUpper(t.Type), f.Name)
			}
			return missing(strings.ToUpper(t.Type), f.Name)
		}
		if req := Types[t.Type].Require; req != nil {
			if name := req(t.withDefaults()); name != "" {
				return missing(strings.ToUpper(t.Type), name)
			}
		}
	}
	for _, s := range []struct{ name, v string }{{"STORAGE_PASSWORD", c.StoragePassword}, {"RSA_PASSPHRASE", c.RSAPassphrase}} {
		if s.v == "" {
			return fmt.Errorf("The required secret %s is not set. Provide it via %s_FILE or %s.", s.name, s.name, secretFile(s.name))
		}
	}
	// Duplicacy rejects a shorter one only at init, with an opaque message. Bytes count,
	// as they always have.
	if len(c.StoragePassword) < 8 {
		return fmt.Errorf("STORAGE_PASSWORD must be at least 8 characters (a Duplicacy requirement); got %d.", len(c.StoragePassword))
	}
	return nil
}

// Retention names the retention policy in force, for logs.
func (c *Config) Retention() string {
	if c.PruneCalendar != "" {
		return "PRUNE_CALENDAR=" + c.PruneCalendar
	}
	return "PRUNE_KEEP=" + c.PruneKeep
}

// CheckRetention refuses a PRUNE_CALENDAR that does not parse, one set beside PRUNE_KEEP
// (which revisions survive two policies at once would be anyone's guess), and one whose TZ
// is unknown: Go would quietly count its dates in UTC.
func CheckRetention(calendar string, keepSet bool, tz string) error {
	if calendar == "" {
		return nil
	}
	if keepSet {
		return fmt.Errorf("Set PRUNE_CALENDAR or PRUNE_KEEP, not both: they are two retention policies.")
	}
	if _, err := localprune.ParseCalendar(calendar); err != nil {
		return fmt.Errorf("PRUNE_CALENDAR: %v.", err)
	}
	if _, err := CalendarZone(tz); err != nil {
		return err
	}
	return nil
}

// CalendarZone is the zone PRUNE_CALENDAR counts dates in: TZ, or the local zone when unset.
func CalendarZone(tz string) (*time.Location, error) {
	if tz == "" {
		return time.Local, nil
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("TZ '%s' is not a known time zone, and PRUNE_CALENDAR counts its dates in it.", tz)
	}
	return loc, nil
}

// ParseInterval reads an interval such as "7d", "12h" or "90m"; empty is zero (unset).
func ParseInterval(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	if days, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(days)
		// Beyond what a duration holds (about 290 years) it would wrap negative.
		if err != nil || n <= 0 || n > int(math.MaxInt64/int64(24*time.Hour)) {
			return 0, fmt.Errorf("'%s' is not an interval (use e.g. 1d, 7d, 12h)", s)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("'%s' is not an interval (use e.g. 1d, 7d, 12h)", s)
	}
	return d, nil
}

// TargetCheckInterval is how often a secondary is checked (ADR 17): its own setting, else
// CHECK_INTERVAL, else a week for SFTP (where a check lists every chunk, for hours) and a
// day for every other type. Zero when CHECK_BACKUPS is off.
func (c *Config) TargetCheckInterval(t Target) time.Duration {
	if !c.CheckBackups {
		return 0
	}
	for _, s := range []string{t.CheckInterval, c.CheckInterval} {
		if d, err := ParseInterval(s); err == nil && d > 0 {
			return d
		}
	}
	if d := Types[t.Type].CheckInterval; d > 0 {
		return d
	}
	return 24 * time.Hour
}

// CheckPorts validates METRICS_PORT and WEB_PORT (ADRs 35, 38): ports, and not the same one.
func CheckPorts(metrics, web string) error {
	if err := checkPort("METRICS_PORT", metrics); err != nil {
		return err
	}
	if err := checkPort("WEB_PORT", web); err != nil {
		return err
	}
	if m, w := portNumber(metrics), portNumber(web); m != 0 && m == w {
		return fmt.Errorf("METRICS_PORT and WEB_PORT are both %s; give them different ports.", web)
	}
	return nil
}

func portNumber(port string) int {
	n, _ := strconv.Atoi(port)
	return n
}

func checkPort(name, port string) error {
	if port == "" {
		return nil
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("%s must be a port number, 1 to 65535 (got '%s').", name, port)
	}
	return nil
}

// AlertRepeat is how often an ongoing failure is notified again (ADR 33): a day unless
// ALERT_REPEAT_INTERVAL says otherwise; zero is never.
func (c *Config) AlertRepeat() time.Duration {
	if c.AlertRepeatInterval == "0" {
		return 0
	}
	if d, err := ParseInterval(c.AlertRepeatInterval); err == nil && d > 0 {
		return d
	}
	return 24 * time.Hour
}

// ExhaustiveInterval is PRUNE_EXHAUSTIVE_FREQUENCY as a duration; zero is never.
func (c *Config) ExhaustiveInterval() time.Duration {
	switch c.PruneExhaustiveFrequency {
	case "daily":
		return 24 * time.Hour
	case "weekly":
		return 7 * 24 * time.Hour
	case "monthly":
		return 30 * 24 * time.Hour
	}
	return 0
}

// Pushover reports whether notifications go to Pushover.
func (c *Config) Pushover() bool { return strings.ToLower(c.NotificationService) == "pushover" }

// BackupParallelism is how many services a backup processes at once: BACKUP_PARALLELISM,
// 2 by default. 1 backs them up one after another.
func (c *Config) BackupParallelism() (int, error) {
	if c.Parallelism == "" {
		return 2, nil
	}
	n, err := strconv.Atoi(c.Parallelism)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("BACKUP_PARALLELISM must be a whole number of at least 1 (got '%s').", c.Parallelism)
	}
	return n, nil
}

// AppriseTagMap reads APPRISE_TAGS ("failure=critical,problem=alerts,routine=quiet"): the
// Apprise tag each kind of notification is sent with. A kind left out is sent with "all",
// which reaches every URL of the Apprise configuration, tagged or not.
func (c *Config) AppriseTagMap() (map[string]string, error) {
	m := map[string]string{}
	for _, part := range strings.Split(c.AppriseTags, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || v == "" || (k != "failure" && k != "problem" && k != "routine") {
			return nil, fmt.Errorf("APPRISE_TAGS entries are kind=tag with kind failure, problem or routine (got '%s').", part)
		}
		m[k] = v
	}
	return m, nil
}

// DrillRetry is the first delay after a scheduled restore drill leaves work pending.
func DrillRetry(value string) (time.Duration, error) {
	switch value {
	case "":
		return 24 * time.Hour, nil
	case "0", "off":
		return 0, nil
	}
	d, err := ParseInterval(value)
	if err != nil {
		return 0, fmt.Errorf("invalid RESTORE_DRILL_RETRY: use a positive interval (e.g. 1d, 12h, 90m), 0 or off, got %q", value)
	}
	return d, nil
}

// DrillCount is how many services a drill restores from each storage: RESTORE_DRILL_SERVICES,
// 1 by default; 0 means all of them.
func (c *Config) DrillCount() (int, error) {
	switch v := strings.TrimSpace(c.DrillServices); v {
	case "":
		return 1, nil
	case "all":
		return 0, nil
	default:
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 0, fmt.Errorf("RESTORE_DRILL_SERVICES must be a whole number of at least 1 or 'all' (got '%s').", c.DrillServices)
		}
		return n, nil
	}
}

// DrillTargets are the storages a drill restores from: RESTORE_DRILL_STORAGES, every storage
// by default, "primary" for the first, or storage names separated by commas or spaces.
func (c *Config) DrillTargets() ([]Target, error) {
	v := strings.TrimSpace(c.DrillStorages)
	switch v {
	case "", "all":
		return c.Targets, nil
	case "primary":
		if len(c.Targets) == 0 {
			return nil, nil
		}
		return c.Targets[:1], nil
	}
	var out []Target
	for _, name := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' }) {
		found := false
		for _, t := range c.Targets {
			if t.Name == name {
				out = append(out, t)
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("RESTORE_DRILL_STORAGES names '%s', which is not a configured storage (STORAGE_TARGET_N_NAME).", name)
		}
	}
	return out, nil
}

// DrillDirectory is where drills restore: RESTORE_DRILL_DIR, /tmp/archiver-drill by default.
func (c *Config) DrillDirectory() string {
	if c.DrillDir != "" {
		return c.DrillDir
	}
	return "/tmp/archiver-drill"
}

// DrillExcluded reports whether RESTORE_DRILL_EXCLUDE names service.
func (c *Config) DrillExcluded(service string) bool {
	for _, n := range strings.FieldsFunc(c.DrillExclude, func(r rune) bool { return r == ',' || r == ' ' }) {
		if n == service {
			return true
		}
	}
	return false
}

var snapshotID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ValidSnapshotID reports whether Duplicacy accepts id as a snapshot ID: letters, digits,
// '_' and '-' only. A backup refuses a service whose ID breaks this.
func ValidSnapshotID(id string) bool { return snapshotID.MatchString(id) }

// DrillHookTimeout is the maximum duration of a drill hook, six hours by default.
func (c *Config) DrillHookTimeout() (time.Duration, error) {
	if c.DrillHookLimit == "" {
		return 6 * time.Hour, nil
	}
	d, err := ParseInterval(c.DrillHookLimit)
	if err != nil {
		return 0, fmt.Errorf("RESTORE_DRILL_HOOK_TIMEOUT: %w", err)
	}
	return d, nil
}

// Offsite is the targets a kit drill covers: every one that is not a local path.
func (c *Config) Offsite() []Target {
	var targets []Target
	for _, t := range c.Targets {
		if t.Type != "local" {
			targets = append(targets, t)
		}
	}
	return targets
}

// KitDrillTimeout bounds one run across every selected offsite storage.
func (c *Config) KitDrillTimeout() (time.Duration, error) {
	if c.KitDrillLimit == "" {
		return 6 * time.Hour, nil
	}
	d, err := ParseInterval(c.KitDrillLimit)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("KIT_DRILL_TIMEOUT must be a positive interval (got %q)", c.KitDrillLimit)
	}
	return d, nil
}

// DrillTimeout bounds the entire restore drill, including waits and hooks.
func (c *Config) DrillTimeout() (time.Duration, error) {
	if c.DrillLimit == "" {
		return 24 * time.Hour, nil
	}
	d, err := ParseInterval(c.DrillLimit)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("RESTORE_DRILL_TIMEOUT must be a positive interval (got %q)", c.DrillLimit)
	}
	return d, nil
}

// DrillHookGracePeriod bounds cleanup after TERM, independently of the run timeout.
func (c *Config) DrillHookGracePeriod() (time.Duration, error) {
	if c.DrillHookGrace == "" {
		return time.Minute, nil
	}
	d, err := ParseInterval(c.DrillHookGrace)
	if err != nil {
		return 0, fmt.Errorf("RESTORE_DRILL_HOOK_GRACE: %w", err)
	}
	return d, nil
}
