package daemon

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// instantClock jumps straight to whatever time is waited for, so a schedule plays out
// without real waiting. A job advances it by its own duration.
type instantClock struct {
	mu       sync.Mutex
	now      time.Time
	stepBack time.Duration // wall clock correction during the first wait
}

func (c *instantClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *instantClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d - c.stepBack)
	c.stepBack = 0
	ch := make(chan time.Time, 1)
	ch <- c.now
	return ch
}

func (c *instantClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

var start = time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC)

func mustJobs(t *testing.T, m map[string]string) []Job {
	t.Helper()
	jobs, err := Jobs(env(m), start)
	if err != nil {
		t.Fatal(err)
	}
	return jobs
}

func TestJobs(t *testing.T) {
	if jobs := mustJobs(t, nil); len(jobs) != 0 {
		t.Fatalf("no schedules gave %d jobs", len(jobs))
	}
	jobs := mustJobs(t, map[string]string{"BACKUP_SCHEDULE": "0 3 * * *", "MAINTENANCE_SCHEDULE": "*/5 * * * * * *"})
	if len(jobs) != 2 || jobs[0].Name != "backup" || jobs[1].Name != "maintenance" {
		t.Fatalf("got %+v", jobs)
	}
	for _, tc := range []struct{ env, spec, want string }{
		{"BACKUP_SCHEDULE", "not a cron line", "invalid BACKUP_SCHEDULE"},
		{"MAINTENANCE_SCHEDULE", "0 3 * * * * * *", "invalid MAINTENANCE_SCHEDULE"},
		{"BACKUP_SCHEDULE", "0 0 30 2 *", "never fires"},
	} {
		_, err := Jobs(env(map[string]string{tc.env: tc.spec}), start)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s=%q: got %v, want an error containing %q", tc.env, tc.spec, err, tc.want)
		}
	}
}

// runs plays a schedule until it has started n runs, each lasting took, and returns their
// start times.
func runs(t *testing.T, spec string, took time.Duration, n int) []time.Time {
	t.Helper()
	clock := &instantClock{now: start}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var got []time.Time
	Run(ctx, clock, io.Discard, mustJobs(t, map[string]string{"BACKUP_SCHEDULE": spec}), nil, func(Job) int {
		got = append(got, clock.Now())
		clock.advance(took)
		if len(got) == n {
			cancel()
		}
		return 0
	})
	return got
}

func TestRunsOnSchedule(t *testing.T) {
	got := runs(t, "0 3 * * *", time.Hour, 2)
	want := []time.Time{start.Add(15 * time.Hour), start.Add(39 * time.Hour)}
	if len(got) != 2 || !got[0].Equal(want[0]) || !got[1].Equal(want[1]) {
		t.Fatalf("ran at %v, want %v", got, want)
	}
}

// A run that overruns later slots skips them rather than starting again at once, the
// behavior supercronic had.
func TestOverrunSkipsSlots(t *testing.T) {
	got := runs(t, "0 * * * *", 150*time.Minute, 2)
	want := []time.Time{start.Add(time.Hour), start.Add(4 * time.Hour)}
	if len(got) != 2 || !got[0].Equal(want[0]) || !got[1].Equal(want[1]) {
		t.Fatalf("ran at %v, want %v", got, want)
	}
}

// Shutdown waits for a running job instead of abandoning it.
func TestRunWaitsForRunningJob(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	finished := false
	done := make(chan struct{})
	go func() {
		Run(ctx, RealClock, io.Discard, mustJobs(t, map[string]string{"BACKUP_SCHEDULE": "* * * * * * *"}), nil, func(Job) int {
			cancel()
			<-release
			finished = true
			return 0
		})
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("Run returned while its job was still running")
	case <-time.After(1500 * time.Millisecond):
	}
	close(release)
	<-done
	if !finished {
		t.Fatal("job did not finish")
	}
}

func TestSocket(t *testing.T) {
	path := t.TempDir() + "/d.sock"
	var got []string
	ln, err := Serve(path, func(cmd string) string { got = append(got, cmd); return ReplyOK })
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if r, err := Send(path, CmdLocalChanged); err != nil || r != ReplyOK {
		t.Fatalf("reply %q, %v", r, err)
	}
	if len(got) != 1 || got[0] != CmdLocalChanged {
		t.Fatalf("handled %q", got)
	}
	if _, err := Serve(path, func(string) string { return ReplyOK }); err == nil {
		t.Fatal("a second daemon replaced a live socket")
	}
	if _, err := Send(t.TempDir()+"/none.sock", CmdStop); err == nil {
		t.Fatal("no daemon must be an error")
	}
}

// Interrupted jobs run once at the start: a scheduled one before its schedule, an
// unscheduled one alone.
func TestCatchUp(t *testing.T) {
	clock := &instantClock{now: start}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var backups []time.Duration
	drills := 0
	Run(ctx, clock, io.Discard, mustJobs(t, map[string]string{"BACKUP_SCHEDULE": "0 3 * * *"}), []string{"backup", "drill"}, func(j Job) int {
		mu.Lock()
		defer mu.Unlock()
		if j.Name == "drill" {
			drills++
		} else {
			backups = append(backups, clock.Now().Sub(start))
		}
		// The drill's goroutine races the backup's schedule, which the clock lets run ahead.
		if len(backups) >= 2 && drills > 0 {
			cancel()
		}
		return 0
	})
	if drills != 1 || len(backups) < 2 || backups[0] != 0 || backups[1] != 15*time.Hour {
		t.Fatalf("backups at %v, %d drills", backups, drills)
	}
}

// A job its runner did not start has no exit to report, and keeps its schedule.
func TestNotStartedReportsNoExit(t *testing.T) {
	clock := &instantClock{now: start}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var log strings.Builder
	runs := 0
	Run(ctx, clock, &log, mustJobs(t, map[string]string{"RESTORE_DRILL_SCHEDULE": "0 * * * *"}), []string{"drill"}, func(Job) int {
		runs++
		if runs == 3 {
			cancel()
			return 0
		}
		return NotStarted
	})
	if got := strings.Count(log.String(), "exited"); got != 1 || !strings.Contains(log.String(), "drill exited 0") {
		t.Fatalf("%d exits reported for one run:\n%s", got, log.String())
	}
	if got := strings.Count(log.String(), "archiver daemon: starting drill\n"); got != 2 {
		t.Fatalf("%d scheduled starts, want 2:\n%s", got, log.String())
	}
}

func TestKitDrillSchedule(t *testing.T) {
	jobs := mustJobs(t, map[string]string{"KIT_DRILL_SCHEDULE": "0 4 * * 0"})
	if len(jobs) != 1 || jobs[0].Name != "kit-drill" {
		t.Fatalf("kit drill schedule: %+v", jobs)
	}
	_, err := Jobs(func(name string) string {
		if name == "KIT_DRILL_SCHEDULE" {
			return "bad cron"
		}
		return ""
	}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "KIT_DRILL_SCHEDULE") {
		t.Fatal("invalid kit drill cron must fail startup")
	}
}

func TestAllDrillKindsRetryAtNextSlot(t *testing.T) {
	for _, tc := range []struct{ key, name string }{{"RESTORE_DRILL_SCHEDULE", "drill"}, {"KIT_DRILL_SCHEDULE", "kit-drill"}, {"STORAGE_TARGET_1_DEEP_CHECK", "deep-check:local"}} {
		t.Run(tc.name, func(t *testing.T) {
			clock := &instantClock{now: start}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			jobs := mustJobs(t, map[string]string{tc.key: "0 * * * *", "STORAGE_TARGET_1_NAME": "local"})
			var got []time.Time
			Run(ctx, clock, io.Discard, jobs, nil, func(j Job) int {
				if j.Name != tc.name {
					t.Errorf("job %s", j.Name)
				}
				got = append(got, clock.Now())
				if len(got) == 3 {
					cancel()
					return 0
				}
				return 1
			})
			if len(got) != 3 || !got[1].Equal(start.Add(2*time.Hour)) || !got[2].Equal(start.Add(3*time.Hour)) {
				t.Fatalf("retry slots: %v", got)
			}
		})
	}
}

func TestDrillRetryAndCronShareOneSchedule(t *testing.T) {
	for _, tc := range []struct {
		name        string
		due         time.Duration
		resume      bool
		wantFirst   time.Duration
		wantTrigger Trigger
	}{
		{"before cron", time.Hour, false, time.Hour, Retry},
		{"overdue at startup", -time.Hour, false, 0, Retry},
		{"cron first", 18 * time.Hour, false, 12 * time.Hour, Cron},
		{"cron wins tie", 12 * time.Hour, false, 12 * time.Hour, Cron},
		{"interrupted and overdue", -time.Hour, true, 0, CatchUp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := &instantClock{now: start}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			jobs := mustJobs(t, map[string]string{"RESTORE_DRILL_SCHEDULE": "0 0 1 * *"})
			due := start.Add(tc.due)
			jobs[0].NextRetry = func() time.Time { return due }
			var catchUp []string
			if tc.resume {
				catchUp = []string{"drill"}
			}
			var runs []time.Duration
			Run(ctx, clock, io.Discard, jobs, catchUp, func(j Job) int {
				runs = append(runs, clock.Now().Sub(start))
				if len(runs) == 1 {
					if runs[0] != tc.wantFirst || j.Trigger != tc.wantTrigger {
						t.Errorf("first run after %v, trigger=%v", runs[0], j.Trigger)
					}
					clock.advance(48 * time.Hour)
					due = clock.Now().Add(24 * time.Hour)
					return 1
				}
				if len(runs) == 2 {
					if j.Trigger != Retry || runs[1] != runs[0]+72*time.Hour {
						t.Errorf("failed run was not replaced by its new retry: %v", runs)
					}
					due = time.Time{}
					return 0
				}
				if j.Trigger != Cron || clock.Now().Day() != 1 || clock.Now().Month() != time.November {
					t.Errorf("expected November cron after pass: %v", runs)
				}
				cancel()
				return 0
			})
			if len(runs) != 3 {
				t.Fatalf("runs: %v", runs)
			}
		})
	}
}

func TestDrillRetryRecheckedOnWake(t *testing.T) {
	clock := &instantClock{now: start}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	jobs := mustJobs(t, map[string]string{"RESTORE_DRILL_SCHEDULE": "0 0 1 * *"})
	due := start.Add(time.Hour)
	jobs[0].NextRetry = func() time.Time {
		if clock.Now().Before(due) {
			return due
		}
		return time.Time{} // a manual pass while the scheduler slept
	}
	Run(ctx, clock, io.Discard, jobs, nil, func(j Job) int {
		if j.Trigger != Cron || !clock.Now().Equal(start.Add(12*time.Hour)) {
			t.Errorf("stale retry ran at %s", clock.Now())
		}
		cancel()
		return 0
	})
}

func TestDrillWaitSurvivesClockStep(t *testing.T) {
	for _, trigger := range []Trigger{Cron, Retry} {
		t.Run(string(trigger), func(t *testing.T) {
			clock := &instantClock{now: start, stepBack: 30 * time.Minute}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			job := mustJobs(t, map[string]string{"RESTORE_DRILL_SCHEDULE": "0 0 1 * *"})[0]
			want := start.Add(12 * time.Hour)
			if trigger == Retry {
				want = start.Add(time.Hour)
				job.NextRetry = func() time.Time { return want }
			}
			schedule(ctx, clock, io.Discard, job, false, func(j Job) int {
				if j.Trigger != trigger || !clock.Now().Equal(want) {
					t.Errorf("got %s at %s, want %s at %s", j.Trigger, clock.Now(), trigger, want)
				}
				cancel()
				return 0
			})
			if ctx.Err() == nil {
				t.Fatal("schedule ended without dispatch")
			}
		})
	}
}

func TestDrillRetryAfterUnchangedOrPostponedDeadline(t *testing.T) {
	for _, tc := range []struct {
		name      string
		first     Trigger
		due, next time.Duration
		exit      int
	}{
		{"dropped cron", Cron, 15 * time.Hour, 15 * time.Hour, NotStarted},
		{"dropped resume", CatchUp, time.Hour, time.Hour, NotStarted},
		{"dropped retry", Retry, time.Hour, 2*time.Hour + time.Minute, NotStarted},
		{"unwritten result", Retry, time.Hour, 2*time.Hour + time.Minute, 1},
		{"manual postponement", Retry, time.Hour, 90 * time.Minute, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := &instantClock{now: start}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			job := mustJobs(t, map[string]string{"RESTORE_DRILL_SCHEDULE": "0 0 1 * *"})[0]
			due := start.Add(tc.due)
			job.NextRetry = func() time.Time { return due }
			runs := 0
			schedule(ctx, clock, io.Discard, job, tc.first == CatchUp, func(j Job) int {
				runs++
				if runs == 1 {
					if j.Trigger != tc.first {
						t.Fatalf("first trigger = %s, want %s", j.Trigger, tc.first)
					}
					clock.advance(time.Minute)
					if tc.exit == 0 {
						due = start.Add(tc.next) // postponed while waiting for the drill lock
					}
					return tc.exit
				}
				if j.Trigger != Retry || clock.Now().Sub(start) != tc.next {
					t.Errorf("got %s after %v, want retry after %v", j.Trigger, clock.Now().Sub(start), tc.next)
				}
				cancel()
				return 0
			})
			if runs != 2 {
				t.Fatalf("got %d runs, want 2", runs)
			}
		})
	}
}
