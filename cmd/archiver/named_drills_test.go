package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/daemon"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/lockstate"
	"github.com/SisyphusMD/archiver/internal/restore"
	"github.com/SisyphusMD/archiver/internal/resume"
)

func TestNamedDrillSchedulingAndCatchUp(t *testing.T) {
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	if err := os.MkdirAll(l.LogDir(), 0700); err != nil {
		t.Fatal(err)
	}
	noteDrillSchedule(l, []daemon.Job{{Name: "backup"}}, time.Hour)
	if _, err := os.Stat(l.DrillState()); !os.IsNotExist(err) {
		t.Fatalf("backup-only scheduling created drill state: %v", err)
	}
	s := lockstate.DrillState{LastPass: 42, Named: map[string]*lockstate.DrillState{"GARAGE": {NextStorage: 1}}}
	if err := lockstate.WriteDrillState(l.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	jobs := []daemon.Job{{Name: "drill"}, {Name: "drill:GARAGE"}}
	noteDrillSchedule(l, jobs, time.Hour)
	got, err := lockstate.ReadDrillState(l.DrillState())
	if err != nil {
		t.Fatal(err)
	}
	if got.Scheduled == 0 || got.LastPass != 42 || got.Named["GARAGE"].Scheduled == 0 || got.Named["GARAGE"].NextStorage != 1 {
		t.Fatalf("%+v", got)
	}
	run, err := resume.Begin(l.RunRecord("drill"), resume.Record{Drill: "GARAGE"})
	if err != nil {
		t.Fatal(err)
	}
	defer run.End()
	if kinds := interruptedRuns(l, jobs); len(kinds) != 1 || kinds[0] != "drill:GARAGE" {
		t.Fatalf("%v", kinds)
	}
	if kinds := interruptedRuns(l, jobs[:1]); len(kinds) != 0 {
		t.Fatalf("removed schedule resumed: %v", kinds)
	}
	run.Replace(resume.Record{})
	if kinds := interruptedRuns(l, nil); len(kinds) != 0 {
		t.Fatalf("removed default schedule resumed: %v", kinds)
	}
}

func TestInterruptedDeepChecksCatchUp(t *testing.T) {
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	if err := os.MkdirAll(l.LogDir(), 0700); err != nil {
		t.Fatal(err)
	}
	// Records are filed under the sanitized storage name and carry the configured one.
	for configured, file := range map[string]string{"local-backups": "local_backups", "backblaze": "backblaze"} {
		if _, err := resume.Begin(l.RunRecord("deep-check-"+file), resume.Record{Services: map[string]string{configured: resume.Pending}}); err != nil {
			t.Fatal(err)
		}
	}
	got := interruptedRuns(l, nil)
	if len(got) != 2 || got[0] != "deep-check:backblaze" || got[1] != "deep-check:local-backups" {
		t.Fatalf("%v", got)
	}
	env := map[string]string{"STORAGE_TARGET_1_NAME": "local-backups", "STORAGE_TARGET_1_DEEP_CHECK": "0 6 1 * *"}
	jobs, err := daemon.Jobs(func(k string) string { return env[k] }, time.Now(), nil)
	if err != nil || len(jobs) != 1 || jobs[0].Name != got[1] {
		t.Fatalf("scheduled deep check %v does not match catch-up name %q: %v", jobs, got[1], err)
	}
	// Without a matching schedule (or without the daemon) the catch-up name must still run.
	for kind, want := range map[string]string{
		"deep-check:local-backups": "deep-check local-backups",
		"drill:GARAGE":             "drill --named GARAGE",
		"maintenance":              "maintenance",
	} {
		if args := strings.Join(catchUpArgs(kind), " "); args != want {
			t.Errorf("catchUpArgs(%q) = %q, want %q", kind, args, want)
		}
	}
}

func TestDrillRetriesOnRestart(t *testing.T) {
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	if err := os.MkdirAll(l.LogDir(), 0700); err != nil {
		t.Fatal(err)
	}
	s := lockstate.DrillState{
		LastRun: 100, LastFailed: true, Pending: map[string][]string{"local": {"app"}},
		Named: map[string]*lockstate.DrillState{
			"DB":  {RetryAttempts: 3, NextRetry: 99999, Pending: map[string][]string{"remote": {"db"}}},
			"OLD": {LastRun: 200, LastFailed: true, Pending: map[string][]string{"local": {"db"}}},
		},
	}
	if err := lockstate.WriteDrillState(l.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		jobs := []daemon.Job{{Name: "drill"}, {Name: "drill:DB"}, {Name: "kit-drill"}, {Name: "deep-check:remote"}}
		noteDrillSchedule(l, jobs, time.Hour)
		if jobs[0].NextRetry().Unix() != 3700 || jobs[1].NextRetry().Unix() != 99999 || jobs[2].NextRetry != nil || jobs[3].NextRetry != nil {
			t.Fatal("restore retry times or scope changed")
		}
		got, err := lockstate.ReadDrillState(l.DrillState())
		if err != nil || got.RetryAttempts != 1 || got.NextRetry != 3700 || got.Named["DB"].RetryAttempts != 3 || got.Named["OLD"].NextRetry != 0 {
			t.Fatalf("old failure or saved retry lost: %+v, %v", got, err)
		}
	}
	jobs := []daemon.Job{{Name: "drill"}, {Name: "drill:DB"}}
	noteDrillSchedule(l, jobs, 0)
	got, err := lockstate.ReadDrillState(l.DrillState())
	if err != nil || got.NextRetry != 0 || got.Named["DB"].NextRetry != 0 || !got.HasPending() || jobs[0].NextRetry != nil || jobs[1].NextRetry != nil {
		t.Fatalf("disabled retries: %+v, %v", got, err)
	}
}

func TestDaemonRejectsInvalidDrillRetry(t *testing.T) {
	t.Setenv("RESTORE_DRILL_RETRY", "-1h")
	if runDaemon([]string{"--check"}) == 0 {
		t.Fatal("bad restore retry accepted at startup")
	}
}

func TestKilledDrillRetriesFromExit(t *testing.T) {
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	if err := os.MkdirAll(l.LogDir(), 0700); err != nil {
		t.Fatal(err)
	}
	var s lockstate.DrillState
	s.ForDrill("DB").Pending = map[string][]string{"local": {"db"}}
	if err := lockstate.WriteDrillState(l.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	if _, err := resume.Begin(l.RunRecord("drill"), resume.Record{Drill: "DB"}); err != nil {
		t.Fatal(err)
	}
	end := time.Unix(2e9, 0)
	interruptedDrill(l, "DB", end, time.Hour)
	got, err := lockstate.ReadDrillState(l.DrillState())
	if err != nil || got.NextRetry != 0 || got.Named["DB"].NextRetry != end.Add(time.Hour).Unix() || !got.Named["DB"].LastFailed {
		t.Fatalf("interrupted child: %+v, %v", got, err)
	}

	// Restart before the fallback retry. A failed resume completes the same attempt.
	jobs := []daemon.Job{{Name: "drill:DB"}}
	noteDrillSchedule(l, jobs, time.Hour)
	if kinds := interruptedRuns(l, jobs); len(kinds) != 1 || kinds[0] != jobs[0].Name {
		t.Fatalf("interrupted drills: %v", kinds)
	}
	for _, secret := range []string{"storage_password", "rsa_passphrase"} {
		if err := os.WriteFile(filepath.Join(l.Root, secret), []byte("password1"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	vars := map[string]string{
		"SERVICE_DIRECTORIES":         filepath.Join(l.Root, "db"),
		"STORAGE_TARGET_1_NAME":       "local",
		"STORAGE_TARGET_1_TYPE":       "local",
		"STORAGE_TARGET_1_LOCAL_PATH": t.TempDir(),
		"RESTORE_DRILL_DB_SCHEDULE":   "0 1 1 * *",
		"RESTORE_DRILL_DB_SERVICES":   "db",
		"RESTORE_DRILL_DIR":           t.TempDir(),
		"RESTORE_DRILL_RETRY":         "1h",
	}
	if err := os.Mkdir(vars["SERVICE_DIRECTORIES"], 0700); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	e := restore.Env{
		Layout: l, Stdout: &out, Stderr: &out, Duplicacy: "/bin/false",
		Source:  config.Source{Getenv: func(k string) string { return vars[k] }, SecretsDir: l.Root},
		Environ: []string{"RESTORE_DRILL_DB_SERVICES=db"},
	}
	now := end.Add(time.Minute)
	if e.Drill(restore.DrillOptions{Named: "DB", Trigger: daemon.CatchUp, Now: func() time.Time { return now }}) != 1 {
		t.Fatal("failed restore passed")
	}
	got, err = lockstate.ReadDrillState(l.DrillState())
	if err != nil || got.Named["DB"].Results["local"]["db"].At != now.Unix() {
		t.Fatalf("resume did not try db: %s, %v", out.String(), err)
	}
	if d := got.Named["DB"]; d.RetryAttempts != 1 || d.NextRetry != now.Add(time.Hour).Unix() {
		t.Fatalf("after resume: attempts=%d wait=%ds, want 1 and 3600s", d.RetryAttempts, d.NextRetry-now.Unix())
	}
}
