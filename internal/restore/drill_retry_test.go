package restore

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SisyphusMD/archiver/internal/daemon"
	"github.com/SisyphusMD/archiver/internal/lockstate"
	"github.com/SisyphusMD/archiver/internal/resume"
)

func stopOnFirstStorage(t *testing.T, f *fixture) {
	t.Helper()
	l := f.env.Layout
	// Capture the on-disk selections a kill during the first restore would leave.
	stop := "init)\n  cp '" + l.DrillState() + "' '" + l.DrillState() + ".start'\n  touch '" + l.DrillStopFlag() + "'"
	script := strings.Replace(fakeDuplicacy, "init)", stop, 1)
	if err := os.WriteFile(f.env.Duplicacy, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestDrillInterruptedBeforeSecondStorage(t *testing.T) {
	for _, tc := range []struct {
		name    string
		trigger daemon.Trigger
		want    []string
	}{
		{"", daemon.Retry, []string{"app"}},
		{"GARAGE", daemon.CatchUp, []string{"app", "db"}},
	} {
		t.Run(string(tc.trigger), func(t *testing.T) {
			f := namedFixture(t)
			f.vars["RESTORE_DRILL_GARAGE_STORAGES"] = "all"
			f.vars["RESTORE_DRILL_SCHEDULE"] = "0 1 1 * *"
			delete(f.vars, "RESTORE_DRILL_EXCLUDE")
			stopOnFirstStorage(t, f)
			now := time.Unix(2e9, 0)
			o := DrillOptions{Named: tc.name, Trigger: daemon.Cron, Now: func() time.Time { return now }}
			if f.env.Drill(o) != 1 {
				t.Fatal("stopped drill passed")
			}
			l := f.env.Layout
			start, err := lockstate.ReadDrillState(l.DrillState() + ".start")
			if err != nil {
				t.Fatal(err)
			}
			d := start.ForDrill(tc.name)
			if !d.Results["local"]["app"].Interrupted || len(d.Results["off_site"]) != 0 || !slices.Equal(d.Pending["off_site"], tc.want) {
				t.Errorf("at first restore: pending=%v results=%v", d.Pending, d.Results)
			}
			if err := os.WriteFile(f.env.Duplicacy, []byte(fakeDuplicacy), 0700); err != nil {
				t.Fatal(err)
			}
			if tc.trigger == daemon.CatchUp {
				if err := lockstate.WriteDrillState(l.DrillState(), start); err != nil {
					t.Fatal(err)
				}
				if _, err := resume.Begin(l.RunRecord("drill"), resume.Record{Drill: tc.name}); err != nil {
					t.Fatal(err)
				}
			} else {
				now = time.Unix(f.drillState(t).NextRetry, 0)
			}
			o.Trigger = tc.trigger
			if f.env.Drill(o) != 0 {
				t.Fatal(f.out.String())
			}
			s := f.drillState(t)
			d = s.ForDrill(tc.name)
			for _, storage := range []string{"local", "off_site"} {
				if len(d.Results[storage]) != len(tc.want) || d.HasPending() {
					t.Fatalf("%s on %s: pending=%v results=%v", tc.trigger, storage, d.Pending, d.Results)
				}
				for _, name := range tc.want {
					if !d.Results[storage][name].OK {
						t.Fatalf("%s missed %s/%s: %+v", tc.trigger, storage, name, d)
					}
				}
			}
			if tc.name == "" {
				o.Trigger = daemon.Cron
				if f.env.Drill(o) != 0 {
					t.Fatal(f.out.String())
				}
				s = f.drillState(t)
				if !s.Results["local"]["db"].OK || !s.Results["off_site"]["db"].OK {
					t.Fatalf("rotation did not advance once per storage: %v", s.Results)
				}
			}
		})
	}
}

func TestDrillShutdownPreservesAttempt(t *testing.T) {
	f := drillFixture(t, "app")
	f.vars["RESTORE_DRILL_SCHEDULE"] = "0 1 1 * *"
	f.vars["RESTORE_DRILL_STORAGES"] = "primary"
	f.revs(1, "1")
	l := f.env.Layout
	now := time.Unix(2e9, 0)
	o := DrillOptions{Trigger: daemon.Cron, Now: func() time.Time { return now }}
	for attempt, days := range []int{1, 3} {
		stopOnFirstStorage(t, f)
		if err := os.WriteFile(l.ShutdownFlag(), nil, 0600); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if f.env.Drill(o) != 1 {
				t.Fatal("shutdown passed")
			}
			if _, ok := resume.Read(l.RunRecord("drill")); !ok {
				t.Fatal("missing resume record")
			}
			if s := f.drillState(t); s.RetryAttempts != attempt {
				t.Errorf("shutdown counted %d failures, want %d", s.RetryAttempts, attempt)
			}
			o.Trigger = daemon.CatchUp
		}
		if err := os.Remove(l.ShutdownFlag()); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f.env.Duplicacy, []byte(fakeDuplicacy), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(f.root, "store1", "files"), []byte("7"), 0600); err != nil {
			t.Fatal(err)
		}
		if f.env.Drill(o) != 1 {
			t.Fatal("mismatch passed")
		}
		s := f.drillState(t)
		if s.RetryAttempts != attempt+1 || s.NextRetry != now.Unix()+int64(days)*86400 {
			t.Fatalf("after resume: attempts=%d wait=%ds, want %d and %dd", s.RetryAttempts, s.NextRetry-now.Unix(), attempt+1, days)
		}
		now = time.Unix(s.NextRetry, 0)
		o.Trigger = daemon.Retry
	}
}

func TestScheduledDrillRetry(t *testing.T) {
	f := drillFixture(t, "app", "db")
	f.vars["RESTORE_DRILL_SCHEDULE"] = "0 1 1 * *"
	f.revs(1, "1")
	f.revs(2, "1")
	bad := filepath.Join(f.root, "store2", "files")
	if err := os.WriteFile(bad, []byte("7"), 0600); err != nil {
		t.Fatal(err)
	}
	start := time.Unix(2e9, 0)
	now := start
	o := DrillOptions{Trigger: daemon.Cron, Now: func() time.Time {
		now = now.Add(6 * time.Hour)
		return now
	}}
	if f.env.Drill(o) != 1 {
		t.Fatal("mismatch passed")
	}
	s := f.drillState(t)
	if s.LastRun <= start.Add(24*time.Hour).Unix() || s.NextRetry != s.LastRun+86400 || s.RetryAttempts != 1 {
		t.Fatalf("long drill did not back off from its end: %+v", s)
	}
	local := s.Results["local"]["app"]
	now = time.Unix(s.NextRetry, 0)
	o.Now = func() time.Time { return now }
	o.Trigger = daemon.Retry
	for i, days := range []int64{3, 7, 7} {
		if f.env.Drill(o) != 1 {
			t.Fatal("mismatch passed on retry")
		}
		s = f.drillState(t)
		if s.NextRetry != now.Unix()+days*86400 || s.RetryAttempts != i+2 {
			t.Fatalf("retry %d: %+v", i+1, s)
		}
		now = time.Unix(s.NextRetry, 0)
	}
	if err := os.Remove(bad); err != nil {
		t.Fatal(err)
	}
	if f.env.Drill(o) != 0 {
		t.Fatal(f.out.String())
	}
	s = f.drillState(t)
	if s.HasPending() || s.NextRetry != 0 || s.RetryAttempts != 0 || s.LastPass != now.Unix() || !s.Results["off_site"]["app"].OK {
		t.Fatalf("pass left a retry: %+v", s)
	}
	if len(s.Results["local"]) != 1 || s.Results["local"]["app"] != local || s.Rotation["local"] != 1 || s.Rotation["off_site"] != 1 {
		t.Fatalf("retry did extra work: %+v", s)
	}
}

func TestNamedDrillRetryOnlyFailedService(t *testing.T) {
	f := namedFixture(t)
	f.vars["RESTORE_DRILL_RETRY"] = "90m"
	hook := filepath.Join(f.root, "services", "app", "drill")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(2e9, 0)
	o := DrillOptions{Trigger: daemon.Cron, Named: "GARAGE", Now: func() time.Time { return now }}
	if f.env.Drill(o) != 1 {
		t.Fatal("failed hook passed")
	}
	s := f.drillState(t)
	n := s.Named[o.Named]
	if n.NextRetry != now.Add(90*time.Minute).Unix() || s.NextRetry != 0 || len(n.Pending["local"]) != 1 {
		t.Fatalf("named retry: %+v", n)
	}
	db := n.Results["local"]["db"]
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	now = time.Unix(n.NextRetry, 0)
	o.Trigger = daemon.Retry
	if f.env.Drill(o) != 0 {
		t.Fatal(f.out.String())
	}
	n = f.drillState(t).Named[o.Named]
	if !n.Results["local"]["app"].OK || n.Results["local"]["db"] != db || n.NextStorage != 1 || n.NextRetry != 0 {
		t.Fatalf("named retry: %+v", n)
	}
}

func TestDrillManualPassCancelsQueuedRetry(t *testing.T) {
	f := drillFixture(t, "app", "db")
	f.vars["RESTORE_DRILL_SCHEDULE"] = "0 1 1 * *"
	f.revs(1, "1")
	now := time.Unix(2e9, 0)
	s := lockstate.DrillState{Pending: map[string][]string{"local": {"app"}}, RetryAttempts: 3, NextRetry: now.Add(7 * 24 * time.Hour).Unix()}
	if err := lockstate.WriteDrillState(f.env.Layout.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	o := DrillOptions{Service: "app", Storage: "local", Now: func() time.Time { return now }}
	bad := filepath.Join(f.root, "store1", "files")
	if err := os.WriteFile(bad, []byte("7"), 0600); err != nil {
		t.Fatal(err)
	}
	if f.env.Drill(o) != 1 || f.drillState(t).NextRetry < s.NextRetry {
		t.Fatal("failed manual drill shortened the wait")
	}
	if err := os.Remove(bad); err != nil {
		t.Fatal(err)
	}
	if f.env.Drill(o) != 0 || f.drillState(t).NextRetry != 0 {
		t.Fatal("manual pass left a retry")
	}
	now = time.Unix(s.NextRetry, 0)
	f.out.Reset()
	if f.env.Drill(DrillOptions{Trigger: daemon.Retry, Now: o.Now}) != 0 || f.drillState(t).LastRun == now.Unix() {
		t.Fatal("a queued retry ran after a manual pass")
	}
	if !strings.Contains(f.out.String(), "no retry is due any more") {
		t.Fatal("the skipped retry left no trace in the container log")
	}
}

func TestDrillRetrySkipsWhenMovedBack(t *testing.T) {
	f := drillFixture(t, "app")
	f.vars["RESTORE_DRILL_SCHEDULE"] = "0 1 1 * *"
	f.revs(1, "1")
	now := time.Unix(2e9, 0)
	s := lockstate.DrillState{Pending: map[string][]string{"local": {"app"}}, RetryAttempts: 1, LastRun: now.Add(-time.Hour).Unix(), NextRetry: now.Add(time.Hour).Unix()}
	if err := lockstate.WriteDrillState(f.env.Layout.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	if code := f.env.Drill(DrillOptions{Trigger: daemon.Retry, Now: func() time.Time { return now }}); code != 0 {
		t.Fatalf("exit %d: %s", code, f.out.String())
	}
	if got := f.drillState(t); got.LastRun != s.LastRun || got.NextRetry != s.NextRetry || len(got.Pending) != 1 {
		t.Fatalf("the skipped retry changed the state: %+v", got)
	}
	if !strings.Contains(f.out.String(), "no retry is due any more") {
		t.Fatal("the skipped retry left no trace in the container log")
	}
}

func TestDrillRetrySkipAndResume(t *testing.T) {
	f := drillFixture(t, "app", "db")
	f.vars["RESTORE_DRILL_SCHEDULE"] = "0 1 1 * *"
	// An earlier cron slot still takes a fresh selection on the other storage,
	// even if the killed process left its cleanup record behind.
	s := lockstate.DrillState{Pending: map[string][]string{"local": {"app"}}, NextRetry: 2e9 + 3600}
	if err := lockstate.WriteDrillState(f.env.Layout.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	if _, err := resume.Begin(f.env.Layout.RunRecord("drill"), resume.Record{}); err != nil {
		t.Fatal(err)
	}
	f.revs(1, "1")
	bad := filepath.Join(f.root, "store1", "files")
	if err := os.WriteFile(bad, []byte("7"), 0600); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(2e9, 0)
	o := DrillOptions{Trigger: daemon.Cron, Now: func() time.Time { return now }}
	if f.env.Drill(o) != 1 || !f.drillState(t).Results["off_site"]["app"].Skipped {
		t.Fatal("cron did not run the regular selection")
	}
	f.revs(1, "")
	now = now.Add(24 * time.Hour)
	o.Trigger = daemon.Retry
	if f.env.Drill(o) != 0 {
		t.Fatal("a skip failed")
	}
	s = f.drillState(t)
	if s.NextRetry <= now.Unix() || s.LastPass != 0 || !s.HasPending() {
		t.Fatalf("skip treated as a pass: %+v", s)
	}
	if _, err := resume.Begin(f.env.Layout.RunRecord("drill"), resume.Record{}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(bad); err != nil {
		t.Fatal(err)
	}
	f.revs(1, "1")
	now = now.Add(time.Hour)
	o.Trigger = daemon.CatchUp
	if f.env.Drill(o) != 0 {
		t.Fatal(f.out.String())
	}
	s = f.drillState(t)
	if s.NextRetry != 0 || s.LastPass != now.Unix() || len(s.Results["off_site"]) != 1 {
		t.Fatalf("resume failed to replace the retry or advanced another storage: %+v", s)
	}
}
