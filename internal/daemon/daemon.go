// Package daemon runs the container's schedules (ADR 14). It parses schedules with
// supercronic's own cron parser, so every schedule that ran under supercronic keeps its
// meaning, and it keeps supercronic's timing: a job never overlaps itself, and a run that
// overruns its next slot skips that slot rather than starting late.
package daemon

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/aptible/supercronic/cronexpr"
)

// Trigger tells a child process why its job is running.
type Trigger string

const (
	Cron    Trigger = "cron"
	Retry   Trigger = "retry"
	CatchUp Trigger = "resume"
)

// Job is one scheduled command.
type Job struct {
	Name      string // the command run, also its name in the log
	Env       string // the variable its schedule came from
	Spec      string
	Command   string // empty uses Name
	Args      []string
	NextRetry func() time.Time // nil for jobs that run only on cron
	Trigger   Trigger
	expr      *cronexpr.Expression
}

// Jobs reads the schedules from the environment. A malformed schedule, or one that can
// never fire, is an error: the container must refuse to start rather than never back up.
func Jobs(getenv func(string) string, now time.Time, environments ...[]string) ([]Job, error) {
	var jobs []Job
	definitions := []Job{
		{Name: "backup", Env: "BACKUP_SCHEDULE"},
		{Name: "maintenance", Env: "MAINTENANCE_SCHEDULE"},
		{Name: "kit-drill", Env: "KIT_DRILL_SCHEDULE"},
		{Name: "drill", Env: "RESTORE_DRILL_SCHEDULE"},
	}
	environ := os.Environ()
	if len(environments) > 0 {
		environ = environments[0]
	}
	names, err := NamedDrillNames(environ)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		key := "RESTORE_DRILL_" + name + "_SCHEDULE"
		if getenv(key) == "" {
			return nil, fmt.Errorf("invalid %s: a named drill requires a schedule", key)
		}
		definitions = append(definitions, Job{Name: "drill:" + name, Command: "drill", Args: []string{"--named", name}, Env: key})
	}
	for n := 1; getenv("STORAGE_TARGET_"+strconv.Itoa(n)+"_NAME") != ""; n++ {
		p := "STORAGE_TARGET_" + strconv.Itoa(n) + "_"
		name := getenv(p + "NAME")
		definitions = append(definitions, Job{Name: "deep-check:" + name, Command: "deep-check", Args: []string{name}, Env: p + "DEEP_CHECK"})
	}
	for _, j := range definitions {
		j.Spec = getenv(j.Env)
		if j.Spec == "" {
			continue
		}
		expr, err := expression(j.Spec, now)
		if err != nil {
			return nil, fmt.Errorf("invalid %s %q: %v", j.Env, j.Spec, err)
		}
		j.expr = expr
		jobs = append(jobs, j)
	}
	return jobs, nil
}

// Clock is the time source, replaced in tests.
type Clock interface {
	Now() time.Time
	After(time.Duration) <-chan time.Time
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

// RealClock is the wall clock, in the container's TZ.
var RealClock Clock = realClock{}

// Run starts each job on its schedule until ctx ends, then waits for running jobs to
// finish; it never cuts one short, since stopping a run is `archiver stop`'s job. The jobs
// named in catchUp, interrupted by the last shutdown or crash (ADR 46), run once at the
// start too: before their schedule, so never alongside it, or alone when unscheduled.
func Run(ctx context.Context, clock Clock, log io.Writer, jobs []Job, catchUp []string, run func(Job) int) {
	var wg sync.WaitGroup
	scheduled := map[string]bool{}
	for _, j := range jobs {
		scheduled[j.Name] = true
		wg.Add(1)
		go func() {
			defer wg.Done()
			schedule(ctx, clock, log, j, slices.Contains(catchUp, j.Name), run)
		}()
	}
	for _, name := range catchUp {
		if !scheduled[name] {
			wg.Add(1)
			go func() {
				defer wg.Done()
				runNow(ctx, log, Job{Name: name}, run)
			}()
		}
	}
	wg.Wait()
}

func runNow(ctx context.Context, log io.Writer, j Job, run func(Job) int) {
	if ctx.Err() != nil {
		return
	}
	fmt.Fprintf(log, "archiver daemon: starting %s now: the last one was interrupted\n", j.Name)
	j.Trigger = CatchUp
	exited(log, j, run(j))
}

// NotStarted is what run returns for a job it did not start, which then has no exit to
// report. No exit status is negative but the -1 of a run that a signal ended.
const NotStarted = -2

func exited(log io.Writer, j Job, code int) {
	if code != NotStarted {
		fmt.Fprintf(log, "archiver daemon: %s exited %d\n", j.Name, code)
	}
}

func (j Job) retryAt() time.Time {
	if j.NextRetry == nil {
		return time.Time{}
	}
	return j.NextRetry()
}

func schedule(ctx context.Context, clock Clock, log io.Writer, j Job, catchUp bool, run func(Job) int) {
	if catchUp {
		runNow(ctx, log, j, run)
	}
	var dispatched, retryAfter time.Time
	next := clock.Now()
	for ctx.Err() == nil {
		next = j.expr.Next(next)
		now := clock.Now()
		if !next.IsZero() && next.Before(now) {
			fmt.Fprintf(log, "archiver daemon: %s ran past its %s slot; skipping it\n", j.Name, next.Format(time.RFC3339))
			next = now
			continue
		}
		retry := j.retryAt()
		due := retry
		if retry.Equal(dispatched) && retry.Before(retryAfter) {
			due = retryAfter
		}
		j.Trigger = Cron
		if !due.IsZero() && (next.IsZero() || due.Before(next)) {
			j.Trigger = Retry
			next = due
			if next.Before(now) {
				next = now
			}
		}
		if next.IsZero() {
			fmt.Fprintf(log, "archiver daemon: %s schedule %q has no further runs\n", j.Name, j.Spec)
			return
		}
		fmt.Fprintf(log, "archiver daemon: next %s at %s\n", j.Name, next.Format(time.RFC3339))
		// A monotonic timer can expire before the wall deadline after a clock step.
		for now.Before(next) {
			select {
			case <-ctx.Done():
				return
			case <-clock.After(next.Sub(now)):
				now = clock.Now()
			}
		}
		// select picks at random when both are ready; a shutdown must never start a run.
		if ctx.Err() != nil {
			return
		}
		if j.Trigger == Retry && !retry.Equal(j.retryAt()) {
			continue // a manual drill changed the pending work while we slept
		}
		fmt.Fprintf(log, "archiver daemon: starting %s\n", j.Name)
		exited(log, j, run(j))
		if j.Trigger == Retry {
			// A dropped wait or failed state write leaves the same deadline due.
			// Give it another chance without delaying a newly scheduled retry.
			dispatched, retryAfter = retry, clock.Now().Round(0).Add(time.Hour)
		}
	}
}

// Interval is the time between a schedule's next two runs after now, the period the
// healthcheck allows for a scheduled job; ok is false for a schedule that does not parse or
// has fewer than two runs left.
// Missed counts the runs spec scheduled after since and by now, up to limit; ok is false
// for a spec that does not parse.
func Missed(spec string, since, now time.Time, limit int) (n int, ok bool) {
	expr, err := cronexpr.ParseStrict(spec)
	if err != nil {
		return 0, false
	}
	for t := expr.Next(since); !t.IsZero() && !t.After(now) && n < limit; t = expr.Next(t) {
		n++
	}
	return n, true
}

func Interval(spec string, now time.Time) (time.Duration, bool) {
	expr, err := cronexpr.ParseStrict(spec)
	if err != nil {
		return 0, false
	}
	a := expr.Next(now)
	b := expr.Next(a)
	if a.IsZero() || b.IsZero() {
		return 0, false
	}
	return b.Sub(a), true
}

func expression(spec string, now time.Time) (*cronexpr.Expression, error) {
	expr, err := cronexpr.ParseStrict(spec)
	if err != nil {
		return nil, err
	}
	if expr.Next(now).IsZero() {
		return nil, fmt.Errorf("it never fires")
	}
	return expr, nil
}

// ValidSchedule applies the same cron validation as Jobs.
func ValidSchedule(spec string, now time.Time) error { _, err := expression(spec, now); return err }
