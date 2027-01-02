// Command archiver is the image's CLI and its entrypoint: every command runs here (ADR 8,
// ADR 10).
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/SisyphusMD/archiver/internal/backuphealth"
	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/daemon"
	"github.com/SisyphusMD/archiver/internal/doctor"
	"github.com/SisyphusMD/archiver/internal/forget"
	"github.com/SisyphusMD/archiver/internal/health"
	"github.com/SisyphusMD/archiver/internal/hooks"
	"github.com/SisyphusMD/archiver/internal/kit"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/lockstate"
	"github.com/SisyphusMD/archiver/internal/logging"
	"github.com/SisyphusMD/archiver/internal/logview"
	"github.com/SisyphusMD/archiver/internal/metrics"
	"github.com/SisyphusMD/archiver/internal/pipeline"
	"github.com/SisyphusMD/archiver/internal/restore"
	"github.com/SisyphusMD/archiver/internal/resume"
	"github.com/SisyphusMD/archiver/internal/runlock"
	"github.com/SisyphusMD/archiver/internal/setup"
	"github.com/SisyphusMD/archiver/internal/status"
	"github.com/SisyphusMD/archiver/internal/web"
)

const (
	selfPath = "/usr/local/bin/archiver"
)

// ported maps each command that takes no arguments to its entry point, which returns the
// exit status; a command line with any gets the usage.
var ported = map[string]func() int{
	"status": func() int {
		if err := status.Write(os.Stdout, layout.Default(), os.Getenv, time.Now()); err != nil {
			fmt.Fprintln(os.Stderr, "archiver:", err)
			return 1
		}
		return 0
	},
	"healthcheck": func() int {
		return health.Run(os.Stdout, layout.Default(), os.Getenv, time.Now())
	},
	"logs":             followLogs,
	"restore":          func() int { return restoreEnv().Interactive() },
	"auto-restore":     func() int { return restoreEnv().Auto() },
	"auto-restore-all": func() int { return restoreEnv().AutoAll() },
	"snapshot-exists":  func() int { return restoreEnv().SnapshotExists() },
}

func main() {
	config.PurgeRawSecrets()
	if len(os.Args) >= 2 && os.Args[1] == "entrypoint" {
		os.Exit(entrypointCommand(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "daemon" {
		os.Exit(runDaemon(os.Args[2:]))
	}
	if code, ok := flagGuard(os.Args[1:]); ok {
		os.Exit(code)
	}
	if len(os.Args) >= 2 && os.Args[1] == "backup" {
		if code, ok := backupCommand(os.Args[2:]); ok {
			os.Exit(code)
		}
	}
	if len(os.Args) >= 2 {
		if code, ok := runControl(os.Args[1], os.Args[2:]); ok {
			os.Exit(code)
		}
	}
	if len(os.Args) >= 2 && os.Args[1] == "maintenance" {
		if code, ok := maintenanceCommand(os.Args[2:]); ok {
			os.Exit(code)
		}
	}
	if len(os.Args) >= 3 && os.Args[1] == "recover" {
		if code, ok := recoverCommand(os.Args[2:]); ok {
			os.Exit(code)
		}
	}
	if len(os.Args) == 3 && os.Args[1] == "status" && os.Args[2] == "--json" {
		if err := status.WriteJSON(os.Stdout, layout.Default(), os.Getenv, time.Now()); err != nil {
			fmt.Fprintln(os.Stderr, "archiver:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if len(os.Args) == 3 && os.Args[1] == "health" && os.Args[2] == "--backups" {
		os.Exit(backupHealth())
	}
	if len(os.Args) == 3 && os.Args[1] == "notify" && os.Args[2] == "test" {
		os.Exit(notifyTest())
	}
	if len(os.Args) >= 2 && os.Args[1] == "doctor" && (len(os.Args) == 2 || (len(os.Args) == 3 && os.Args[2] == "--notify")) {
		os.Exit(doctorCommand(len(os.Args) == 3))
	}
	if len(os.Args) >= 2 && os.Args[1] == "deep-check" && len(os.Args) <= 3 {
		os.Exit(deepCheckCommand(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "kit-drill" && len(os.Args) <= 3 {
		r, _ := kitRun(config.FromEnvironment())
		storage := ""
		if len(os.Args) == 3 {
			storage = os.Args[2]
		}
		os.Exit(r.Drill(storage))
	}
	if len(os.Args) >= 2 && os.Args[1] == "drill" && len(os.Args) <= 4 {
		mode := os.Getenv("ARCHIVER_DRILL_RUN")
		_ = os.Unsetenv("ARCHIVER_DRILL_RUN")
		o := restore.DrillOptions{Trigger: daemon.Trigger(mode)}
		if len(os.Args) >= 3 && os.Args[2] == "--named" && (len(os.Args) != 4 || os.Args[3] == "") {
			fmt.Fprintln(os.Stderr, "usage: archiver drill --named NAME")
			os.Exit(2)
		}
		if len(os.Args) == 4 && os.Args[2] == "--named" {
			o.Named = os.Args[3]
		} else if len(os.Args) >= 3 {
			o.Service = os.Args[2]
		}
		if len(os.Args) == 4 && o.Named == "" {
			o.Storage = os.Args[3]
		}
		os.Exit(restoreEnv().Drill(o))
	}
	// Extra arguments were always ignored.
	if len(os.Args) >= 2 && os.Args[1] == "init" {
		os.Exit(initCommand())
	}
	if len(os.Args) >= 2 && os.Args[1] == "envelope" {
		if code, ok := envelopeCommand(os.Args[2:]); ok {
			os.Exit(code)
		}
	}
	if len(os.Args) >= 2 && os.Args[1] == "recovery-kit" {
		if code, ok := recoveryKitCommand(os.Args[2:]); ok {
			os.Exit(code)
		}
	}
	if len(os.Args) >= 2 && os.Args[1] == hooks.GuardCommand {
		os.Exit(hooks.Guard(os.Args[2:]))
	}
	if len(os.Args) == 2 && os.Args[1] == "recovery-kit-step" {
		os.Exit(recoveryKitStep())
	}
	if len(os.Args) >= 2 && os.Args[1] == "forget" {
		os.Exit(forgetCommand(os.Args[2:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "mirror" {
		os.Exit(mirrorCommand(os.Args[2:]))
	}
	if len(os.Args) >= 3 && os.Args[1] == "migrate" && os.Args[2] == "hooks" {
		os.Exit(migrateHooks(os.Args[3:]))
	}
	if len(os.Args) >= 2 && os.Args[1] == "completion" {
		os.Exit(completionCommand(os.Args[2:]))
	}
	if len(os.Args) == 2 {
		if run, ok := ported[os.Args[1]]; ok {
			os.Exit(run())
		}
	}
	os.Exit(usage(os.Args[1:]))
}

// followLogs runs the log viewer until the backup ends or a signal stops it, and then exits
// with 128 plus that signal's number, as a shell reports a command a signal ended.
func followLogs() int {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigs)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	caught := make(chan syscall.Signal, 1)
	go func() {
		if s, ok := (<-sigs).(syscall.Signal); ok {
			caught <- s
		}
		cancel()
	}()
	code := logview.Follow(ctx, os.Stdout, layout.Default(), logview.Options{})
	if code == logview.Interrupted {
		select {
		case s := <-caught:
			return 128 + int(s)
		default:
		}
	}
	return code
}

// runDaemon runs the schedules until SIGTERM or SIGINT. With --check it only validates
// them, so the entrypoint can refuse to start before anything else comes up.
func runDaemon(args []string) int {
	if len(args) == 2 && args[0] == "ctl" {
		return daemonCtl(args[1]) //nolint:gosec // G602: the length is checked just above
	}
	check := len(args) == 1 && args[0] == "--check"
	if len(args) > 0 && !check {
		fmt.Fprintln(os.Stderr, "usage: archiver daemon [--check | ctl local-changed|stop|pause|resume]")
		return 2
	}
	jobs, err := daemon.Jobs(os.Getenv, time.Now())
	var retry time.Duration
	if err == nil {
		retry, err = config.DrillRetry(os.Getenv("RESTORE_DRILL_RETRY"))
	}
	if err == nil {
		err = config.CheckPorts(os.Getenv("METRICS_PORT"), os.Getenv("WEB_PORT"))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "archiver:", err)
		return 1
	}
	if check {
		cfg, _, err := config.Load(config.FromEnvironment(), os.Environ())
		if err == nil {
			err = cfg.ValidateNamedDrills()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	noteDrillSchedule(layout.Default(), jobs, retry)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	l := layout.Default()
	workers := &copyWorkers{}
	workers.decide(l)
	turn := newDrillTurn(os.Stdout, func() bool { return drillRunning(l) })
	handle := func(cmd string) string {
		if cmd == daemon.CmdDropDrills {
			turn.drop()
			return daemon.ReplyOK
		}
		return workers.handle(cmd)
	}
	if ln, err := daemon.Serve(l.DaemonSocket(), handle); errors.Is(err, daemon.ErrRunning) {
		fmt.Fprintln(os.Stderr, "archiver daemon:", err)
		return 1
	} else if err != nil {
		fmt.Fprintln(os.Stderr, "archiver daemon: no control socket, so backups copy for themselves:", err)
	} else {
		defer func() { ln.Close(); os.Remove(l.DaemonSocket()) }()
		workers.start(ctx.Done())
		defer workers.shutdown()
	}
	// Past the check for a running daemon, whose record this is. One that died left the
	// drills it had waiting on it.
	turn.note = noteDrillsWaiting(l)
	turn.note(nil)
	startMetrics(ctx, l)
	run := func(j daemon.Job) int {
		// A fresh process per run, as under cron: each run starts clean.
		args := append([]string{j.Command}, j.Args...)
		if j.Command == "" {
			args = catchUpArgs(j.Name)
		}
		cmd := exec.Command(selfPath, args...)
		name, isRestore := restoreDrillName(j.Name)
		if isRestore && j.Spec != "" {
			cmd.Env = append(os.Environ(), "ARCHIVER_DRILL_RUN="+string(j.Trigger))
		}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			if exit, ok := err.(*exec.ExitError); ok {
				if exit.ExitCode() == -1 && j.NextRetry != nil {
					// A killed child cannot record the end of its run.
					interruptedDrill(l, name, time.Now(), retry)
				}
				return exit.ExitCode()
			}
			fmt.Fprintf(os.Stderr, "archiver daemon: cannot run %s: %v\n", j.Name, err)
			return 127
		}
		return 0
	}
	first := &firstKitDrill{log: os.Stdout, turn: turn, run: run, due: func() bool {
		r := &kit.Run{Layout: l, Source: config.FromEnvironment(), Environ: os.Environ(), Hostname: pipeline.Hostname(os.Getenv),
			Log: &logging.Log{Dir: os.TempDir(), Basename: "first-kit-drill", Stdout: io.Discard}}
		return firstKitDrillDue(l, jobs, r.FirstDrillDue)
	}}
	defer first.finished.Wait()
	interrupted := interruptedRuns(l, jobs)
	if !drillInterrupted(interrupted) {
		first.try(ctx)
	}
	inTurn := turn.inTurn(ctx, run)
	daemon.Run(ctx, daemon.RealClock, os.Stdout, jobs, interrupted, func(j daemon.Job) int {
		code := inTurn(j)
		// A backup is what brings the kit up to date.
		if j.Name == "backup" && code == 0 {
			first.try(ctx)
		}
		return code
	})
	return 0
}

// firstKitDrill runs the first kit drill as soon as it can pass, whatever its schedule says
// (ADR 54).
type firstKitDrill struct {
	log      io.Writer
	turn     *drillTurn
	due      func() bool
	run      func(daemon.Job) int
	running  atomic.Bool
	finished sync.WaitGroup
}

// try runs the drill if it is due, beside whatever else runs: a stalled or paused drill must
// never hold up the backup that asked.
func (f *firstKitDrill) try(ctx context.Context) {
	if !f.running.CompareAndSwap(false, true) {
		return
	}
	f.finished.Add(1)
	go func() {
		defer f.finished.Done()
		defer f.running.Store(false)
		// After the check, which can take a while: a shutdown must not start a drill.
		if !f.due() || ctx.Err() != nil {
			return
		}
		// Never waited for: by the end of a long drill the kit may have changed.
		if !f.turn.tryTake() {
			return
		}
		defer f.turn.done()
		fmt.Fprintln(f.log, "archiver daemon: starting kit-drill now: a storage holding the current kit has never had one")
		fmt.Fprintf(f.log, "archiver daemon: kit-drill exited %d\n", f.run(daemon.Job{Name: "kit-drill"}))
	}()
}

// drillInterrupted says whether one of the interrupted runs starting now is a drill: the
// first kit drill leaves the start to it, rather than have it wait or follow a kit drill
// with another.
func drillInterrupted(kinds []string) bool {
	return slices.ContainsFunc(kinds, isDrill)
}

// firstKitDrillDue is ready's answer for a deployment that schedules kit drills, while no
// drill holds the lock they share.
func firstKitDrillDue(l layout.Layout, jobs []daemon.Job, ready func() bool) bool {
	if !slices.ContainsFunc(jobs, func(j daemon.Job) bool { return j.Name == "kit-drill" }) {
		return false
	}
	if drillRunning(l) {
		return false
	}
	return ready()
}

// interruptedRuns are the kinds of run (backup, maintenance, drill, deep check) whose record
// the last container left: a crash, a kill or a shutdown ended them, and they run again now
// (ADR 46). A deep check resumes from the chunks it already verified.
func interruptedRuns(l layout.Layout, jobs []daemon.Job) []string {
	var kinds []string
	for _, k := range []string{"backup", "maintenance", "drill", "kit-drill"} {
		if rec, ok := resume.Read(l.RunRecord(k)); ok {
			if k == "drill" {
				if rec.Drill != "" {
					k = "drill:" + rec.Drill
				}
				if !slices.ContainsFunc(jobs, func(j daemon.Job) bool { return j.Name == k }) {
					s, _ := lockstate.ReadDrillState(l.DrillState())
					if rec.Drill != "" || s.Scheduled != 0 {
						continue // the schedule was removed
					}
				}
			}
			kinds = append(kinds, k)
		}
	}
	prefix := strings.TrimSuffix(l.RunRecord("deep-check-"), ".json")
	paths, _ := filepath.Glob(prefix + "*.json")
	sort.Strings(paths)
	for _, p := range paths {
		rec, ok := resume.Read(p)
		if !ok {
			continue
		}
		// The file carries the sanitized storage name; the record carries the configured one,
		// which is what the schedule and the deep-check command name it by.
		name := strings.TrimSuffix(strings.TrimPrefix(p, prefix), ".json")
		for configured := range rec.Services {
			name = configured
		}
		kinds = append(kinds, "deep-check:"+name)
	}
	return kinds
}

// catchUpArgs is the command line that runs again an interrupted run named as interruptedRuns
// names it.
func catchUpArgs(kind string) []string {
	if name, ok := strings.CutPrefix(kind, "drill:"); ok {
		return []string{"drill", "--named", name}
	}
	if name, ok := strings.CutPrefix(kind, "deep-check:"); ok {
		return []string{"deep-check", name}
	}
	return []string{kind}
}

// daemonCtl sends one command to a running daemon. With no daemon it exits 1 quietly.
func daemonCtl(cmd string) int {
	// Asked whether workers keep the storages, or told local changed, the daemon must know
	// which storages the caller means: with other settings, the caller keeps its own.
	if cmd == daemon.CmdWorkers || cmd == daemon.CmdLocalChanged || cmd == daemon.CmdExhaustive {
		if cfg, _, err := config.Load(config.FromEnvironment(), nil); err == nil {
			cmd += " " + cfg.StorageFingerprint()
		}
	}
	reply, err := daemon.Send(layout.Default().DaemonSocket(), cmd)
	if err != nil {
		return 1
	}
	fmt.Println(reply)
	if reply != daemon.ReplyOK && reply != daemon.ReplyNoWorkers {
		return 1
	}
	return 0
}

// mirrorCommand runs `archiver mirror --dry-run` (what each worker's next mirror pass
// would delete), `archiver mirror --allow-large` (let one pass delete the revisions the cap
// on deleting more than half of an ID refuses now, for an intended retention change; ADR 12)
// or `archiver mirror --cancel-allow-large` (take that back).
func mirrorCommand(args []string) int {
	var cmd string
	if len(args) == 1 {
		cmd = map[string]string{
			"--dry-run":            daemon.CmdMirrorPlan,
			"--allow-large":        daemon.CmdAllowLarge,
			"--cancel-allow-large": daemon.CmdCancelAllowLarge,
		}[args[0]]
	}
	if cmd == "" {
		fmt.Fprintln(os.Stderr, "usage: archiver mirror --dry-run | --allow-large | --cancel-allow-large")
		return 2
	}
	reply, err := daemon.SendWithin(layout.Default().DaemonSocket(), cmd, 15*time.Minute)
	if err != nil || reply == daemon.ReplyNoWorkers {
		fmt.Fprintln(os.Stderr, "Mirroring runs in the copy workers, which run under the daemon (a container with BACKUP_SCHEDULE set) when there are secondary storages.")
		return 1
	}
	rc := 0
	for _, line := range strings.Split(reply, " | ") {
		fmt.Println(line)
		if strings.Contains(line, ": cannot plan (") {
			rc = 1
		}
	}
	return rc
}

// forgetCommand runs `archiver forget NAME... [--yes]`: it deletes the snapshots of services
// this host no longer backs up from every storage.
func forgetCommand(args []string) int {
	yes := false
	var names []string
	bad := false
	for _, a := range args {
		switch {
		case a == "--yes":
			yes = true
		case strings.HasPrefix(a, "-"):
			bad = true
		default:
			names = append(names, a)
		}
	}
	if bad || len(names) == 0 {
		fmt.Fprintln(os.Stderr, "usage: archiver forget NAME... [--yes]")
		return 2
	}
	cfg, _, err := config.Load(config.FromEnvironment(), os.Environ())
	if err != nil {
		fmt.Fprintln(os.Stderr, "archiver:", err)
		return 1
	}
	l := layout.Default()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return forget.Run(forget.Env{
		Ctx:      ctx,
		Cfg:      cfg,
		Hostname: pipeline.Hostname(os.Getenv),
		InUseDir: l.InUseDir(),
		Out:      os.Stdout,
		In:       os.Stdin,
		Terminal: interactive(),
		List: func(t config.Target, path string) ([]string, error) {
			return kit.ListDir(ctx, l, "", t, path)
		},
		Remove: func(t config.Target, path string) error {
			return kit.RemoveDir(ctx, l, "", t, path)
		},
	}, names, yes)
}

// interactive says whether stdin is a terminal a person can answer at.
func interactive() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func restoreDrillName(job string) (string, bool) {
	if job == "drill" {
		return "", true
	}
	return strings.CutPrefix(job, "drill:")
}

// noteDrillSchedule records when drills were first scheduled, so the healthcheck can tell
// drills that never run (each failing before it records anything) from ones not yet due.
func noteDrillSchedule(l layout.Layout, jobs []daemon.Job, first time.Duration) {
	scheduled := false
	for i, j := range jobs {
		name, ok := restoreDrillName(j.Name)
		if !ok {
			continue
		}
		scheduled = true
		if first > 0 {
			jobs[i].NextRetry = func() time.Time {
				s, err := lockstate.ReadDrillState(l.DrillState())
				if err != nil {
					return time.Time{}
				}
				d := s.ForDrill(name)
				d.PrepareRetry(first)
				if d.NextRetry == 0 {
					return time.Time{}
				}
				return time.Unix(d.NextRetry, 0)
			}
		}
	}
	if !scheduled {
		return
	}
	updateDrillState(l, func(s *lockstate.DrillState) {
		for _, j := range jobs {
			if name, ok := restoreDrillName(j.Name); ok {
				target := s.ForDrill(name)
				if target.Scheduled == 0 {
					target.Scheduled = time.Now().Unix()
				}
				target.PrepareRetry(first)
			}
		}
	})
}

func interruptedDrill(l layout.Layout, name string, end time.Time, first time.Duration) {
	updateDrillState(l, func(s *lockstate.DrillState) {
		d := s.ForDrill(name)
		if d.HasPending() {
			d.FinishDrill(end.Unix(), true, true, first)
			d.LastKilled = true
		}
	})
}

func updateDrillState(l layout.Layout, update func(*lockstate.DrillState)) {
	// Scheduling metadata shares the result file, so it must not overwrite a live drill's updates.
	lock, _, err := runlock.Acquire(l.DrillLock(), "", "drill", "scheduling")
	if err != nil {
		return
	}
	defer lock.Release()
	s, err := lockstate.ReadDrillState(l.DrillState())
	if err != nil {
		return
	}
	update(&s)
	_ = lockstate.WriteDrillState(l.DrillState(), s)
}

// doctorCommand runs `archiver doctor` (ADR 30); notify also sends a test notification.
func doctorCommand(notify bool) int {
	re := restoreEnv()
	re.Stdout, re.Stderr = io.Discard, io.Discard
	return doctor.Run(doctor.Env{
		Layout:    re.Layout,
		Source:    re.Source,
		Environ:   re.Environ,
		Hostname:  re.Hostname,
		Duplicacy: re.Duplicacy,
		Out:       os.Stdout,
		CapEff:    re.CapEff,
		Notify:    notify,
		Probe:     re.Snapshots,
	})
}

// recoverCommand runs `archiver recover KIT [--yes] [--hook] [--out DIR]` (ADR 29). The kit
// password comes from the recovery_password secret when one is mounted, else a hidden prompt.
func recoverCommand(args []string) (int, bool) {
	o := restore.RecoverOptions{Out: "/opt/archiver/recovered", Migrate: migrateRestoredWith}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--yes":
			o.Yes = true
		case a == "--hook":
			o.Hook = true
		case a == "--out" && i+1 < len(args):
			i++
			o.Out = args[i]
		case !strings.HasPrefix(a, "-") && o.Kit == "":
			o.Kit = a
		default:
			return 0, false
		}
	}
	if o.Kit == "" {
		return 0, false
	}
	src := config.FromEnvironment()
	path := os.Getenv("RECOVERY_PASSWORD_FILE")
	if path == "" {
		path = filepath.Join(src.SecretsDir, "recovery_password")
	}
	if b, err := os.ReadFile(path); err == nil { //nolint:gosec // G703: a path from the layout or configuration, not from untrusted input
		o.Password = strings.TrimRight(string(b), "\r\n")
	} else {
		fmt.Print("Recovery kit password: ")
		var restore func()
		if hide := setup.HideTerminal(os.Stdin); hide != nil {
			restore = hide()
		}
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if restore != nil {
			restore()
		}
		fmt.Println()
		o.Password = strings.TrimRight(line, "\r\n")
	}
	return restoreEnv().Recover(o), true
}

// backupHealth runs `archiver health --backups`: backup health and why, exiting 0 OK, 1
// DEGRADED or 2 FAILING for monitors (ADR 32).
func backupHealth() int {
	h := backuphealth.Compute(layout.Default(), os.Getenv, time.Now())
	fmt.Printf("Backup health: %s\n", h.State)
	for _, r := range h.Reasons {
		fmt.Printf("  %s\n", r)
	}
	return h.ExitCode()
}

// startMetrics keeps the metrics textfile current and serves /metrics when METRICS_PORT asks
// (ADR 35), and the status page when WEB_PORT does (ADR 38), until ctx ends: under the
// daemon, or in manual mode under the entrypoint.
func startMetrics(ctx context.Context, l layout.Layout) {
	go metrics.Keep(ctx, l, os.Getenv, time.Minute, func(err error) {
		fmt.Fprintln(os.Stderr, "archiver: metrics textfile:", err)
	})
	if port := os.Getenv("METRICS_PORT"); port != "" {
		go func() {
			if err := metrics.Serve(ctx, port, l, os.Getenv); err != nil {
				fmt.Fprintf(os.Stderr, "archiver: cannot serve metrics on port %s: %v\n", port, err)
			}
		}()
		fmt.Printf("Serving Prometheus metrics on port %s at /metrics.\n", port)
	}
	// The status page (ADR 38): read-only, but without a login of its own.
	if port := os.Getenv("WEB_PORT"); port != "" {
		go func() {
			if err := web.Serve(ctx, port, l, os.Getenv); err != nil {
				fmt.Fprintf(os.Stderr, "archiver: cannot serve the status page on port %s: %v\n", port, err)
			}
		}()
		fmt.Printf("Serving the read-only status page on port %s.\n", port)
		fmt.Println("WARNING: the status page has no login of its own. Put it behind a reverse proxy with authentication, or publish the port only on a trusted network; it answers only to addresses, localhost, its hostname and WEB_ALLOWED_HOSTS.")
	}
}
