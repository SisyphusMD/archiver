package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/SisyphusMD/archiver/internal/checkin"
	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/copier"
	"github.com/SisyphusMD/archiver/internal/daemon"
	"github.com/SisyphusMD/archiver/internal/kit"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/logging"
	"github.com/SisyphusMD/archiver/internal/notify"
	"github.com/SisyphusMD/archiver/internal/pipeline"
	"github.com/SisyphusMD/archiver/internal/proc"
)

// copyWorkers runs one worker per secondary storage (ADR 11).
type copyWorkers struct {
	mu          sync.Mutex
	owns        bool // this daemon's workers copy; decided, workers built, before the socket opens
	names       []string
	fingerprint string // the storages the workers keep (config.StorageFingerprint)
	logDir      string
	repos       []string // the workers' repositories; any other in logDir is stale
	log         *logging.Log
	store       *copier.Store
	workers     []*copier.Worker
	running     sync.WaitGroup
	// The recovery kit is placed on a storage that comes back (kitWhenBack): kitLayout is
	// set when the kit is configured, and kitCancel ends the placement running.
	kitLayout *layout.Layout
	kitCancel context.CancelFunc
	closing   bool // shutdown began: no placement starts
	// allowCtx ends when an --allow-large still listing any worker's storages is cancelled.
	allowCtx    context.Context
	allowCancel context.CancelFunc
}

// allowing returns the context an --allow-large works under, shared by any that overlap.
func (cw *copyWorkers) allowing() context.Context {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	if cw.allowCtx == nil {
		cw.allowCtx, cw.allowCancel = context.WithCancel(context.Background())
	}
	return cw.allowCtx
}

// cancelAllowing ends every --allow-large that began before it, for workers it has not
// reached yet too.
func (cw *copyWorkers) cancelAllowing() {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	if cw.allowCancel != nil {
		cw.allowCancel()
		cw.allowCtx, cw.allowCancel = nil, nil
	}
}

// handle answers the daemon socket.
func (cw *copyWorkers) handle(cmd string) string {
	// Not held while acting: stopping slow copies must not delay other commands.
	cw.mu.Lock()
	owns, workers := cw.owns, append([]*copier.Worker(nil), cw.workers...)
	cw.mu.Unlock()
	cmd, arg, _ := strings.Cut(cmd, " ")
	if !owns {
		switch cmd {
		case daemon.CmdWorkers, daemon.CmdLocalChanged, daemon.CmdMirrorPlan, daemon.CmdAllowLarge, daemon.CmdCancelAllowLarge, daemon.CmdExhaustive:
			return daemon.ReplyNoWorkers
		}
		return daemon.ReplyOK
	}
	// A backup run with other storage settings than the daemon's copies for itself.
	if (cmd == daemon.CmdWorkers || cmd == daemon.CmdLocalChanged || cmd == daemon.CmdExhaustive) && arg != "" && arg != cw.fingerprint {
		return daemon.ReplyNoWorkers
	}
	each := func(f func(*copier.Worker)) {
		for _, x := range workers {
			f(x)
		}
	}
	switch cmd {
	case daemon.CmdWorkers:
	case daemon.CmdLocalChanged:
		each((*copier.Worker).Wake)
	case daemon.CmdStop:
		each((*copier.Worker).Stop)
		cw.stopKit()
	case daemon.CmdPause:
		each((*copier.Worker).Pause)
	case daemon.CmdResume:
		each((*copier.Worker).Resume)
	case daemon.CmdExhaustive:
		each((*copier.Worker).ForceExhaustive)
	case daemon.CmdMirrorPlan, daemon.CmdAllowLarge, daemon.CmdCancelAllowLarge:
		// Within the socket's 15 minutes for all workers together, so nothing is armed once
		// the caller has stopped listening.
		base := context.Background()
		switch cmd {
		case daemon.CmdAllowLarge:
			base = cw.allowing()
		case daemon.CmdCancelAllowLarge:
			cw.cancelAllowing() // before the workers' own, so nothing is armed after those
		}
		all, done := context.WithTimeout(base, 14*time.Minute)
		defer done()
		var parts []string
		for _, x := range workers {
			if !x.Upkeep.Mirror {
				parts = append(parts, x.Target+": not mirrored (PRUNE_BACKUPS is false)")
				continue
			}
			if cmd == daemon.CmdCancelAllowLarge {
				answer := "nothing was allowed"
				if x.CancelAllowLarge() {
					answer = "the allowance is cancelled; 'archiver stop' ends a deletion already running"
				}
				parts = append(parts, x.Target+": "+answer)
				continue
			}
			ctx, cancel := context.WithTimeout(all, 10*time.Minute)
			answer, err := mirrorAnswer(ctx, x, cmd)
			cancel()
			if err != nil {
				answer = fmt.Sprintf("cannot plan (%v)", err)
			}
			parts = append(parts, x.Target+": "+answer)
		}
		// One line on the wire; the CLI puts each target on its own.
		return strings.Join(parts, " | ")
	default:
		return "unknown command " + cmd
	}
	return daemon.ReplyOK
}

// mirrorAnswer is one worker's answer to a command that lists its storages.
func mirrorAnswer(ctx context.Context, x *copier.Worker, cmd string) (string, error) {
	if cmd == daemon.CmdMirrorPlan {
		plan, err := x.PlanNow(ctx)
		if err != nil {
			return "", err
		}
		return plan.Describe(), nil
	}
	a, err := x.AllowLarge(ctx)
	switch {
	case err != nil:
		return "", err
	case a == nil:
		return "nothing to allow: no deletion is refused", nil
	}
	return fmt.Sprintf("one pass within %d hours may %s", int(copier.AllowLargeFor.Hours()), a.Describe()), nil
}

// shutdown ends every worker's copy or listing and waits for them.
func (cw *copyWorkers) shutdown() {
	cw.mu.Lock()
	for _, x := range cw.workers {
		x.Stop()
	}
	cw.closing = true
	if cw.kitCancel != nil {
		cw.kitCancel()
	}
	cw.mu.Unlock()
	cw.running.Wait()
}

// decide settles, before the control socket opens, whether this daemon's workers own the
// copies, so no backup is ever told otherwise while they start.
func (cw *copyWorkers) decide(l layout.Layout) {
	src := config.FromEnvironment()
	cfg, _, err := config.Load(src, os.Environ())
	if err != nil || cfg.Validate(src.SecretsDir) != nil || len(cfg.Targets) < 2 {
		return
	}
	host := pipeline.Hostname(os.Getenv)
	log := &logging.Log{Dir: l.LogDir(), Basename: "copies", Stdout: os.Stdout}
	// One notifier per worker, so one worker's slow send never holds up another's.
	notifier := func() *notify.Notifier {
		n := notify.FromConfig(cfg, host, func(failed bool, msg string) {
			level := logging.Info
			if failed {
				level = logging.Warning
			}
			log.Unnotified(level, "", msg)
		})
		n.Incidents = l.Incidents()
		return n
	}
	notifier().WatchLog(log)
	env := cfg.DuplicacyEnviron(os.Environ(), l.SSHPrivateKey())
	store := &copier.Store{Path: l.CopyWorkersState()}
	saved := store.Load()
	cw.mu.Lock()
	defer cw.mu.Unlock()
	// The workers exist before the socket opens, so a stop or pause it acknowledges always
	// reaches them, even one arriving before they run.
	for _, t := range cfg.Targets[1:] {
		name := t.StorageName()
		cw.names = append(cw.names, name)
		d := &copier.Duplicacy{
			Bin: "duplicacy", Repo: copier.RepoDir(l.LogDir(), cfg.Targets[0], t), Env: env, Log: log, Threads: cfg.Threads,
			PrivKey: l.RSAPrivateKey(), PubKey: filepath.Join(l.Root, "keys", "public.pem"), HostKeys: l.HostKeys(),
			SnapshotID: host + "-archiver-copies", Primary: cfg.Targets[0], Target: t, InitLock: l.StorageInit,
			Diagnose: func(t config.Target) string { return kit.Diagnose(l, "", t) },
		}
		n := notifier()
		pings := &checkin.Latest{}
		w := copier.New(name, cfg.Targets[0].StorageName(), d, realClock{}, copier.Events{
			Log:   func(level, msg string) { log.Message(level, name, msg) },
			Raise: n.Raise,
			Clear: n.Clear,
			// In the background: a monitor that stalls must not hold up the worker, or its stop.
			Checkin: func(ok bool, msg string) {
				if t.CheckinURL == "" {
					return
				}
				pings.Send(func() {
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
					defer cancel()
					if err := checkin.Ping(ctx, t.CheckinURL, ok, msg); err != nil {
						log.Message(logging.Warning, name, fmt.Sprintf("The check-in to STORAGE_TARGET_%d_CHECKIN_URL failed: %v", t.N, err))
					}
				})
			},
			Save:     func(s copier.State) { _ = store.Save(s) },
			CaughtUp: func() { cw.kitWhenBack(name) },
		}, saved[name])
		w.CopyLock = l.CopyLock
		// The primary too: every copy reads it.
		primary := cfg.Targets[0]
		w.Probe = func(ctx context.Context) error {
			if _, err := kit.Probe(ctx, l, primary, false); err != nil {
				return fmt.Errorf("the primary %s: %w", primary.Name, err)
			}
			_, err := kit.Probe(ctx, l, t, false)
			return err
		}
		w.InUseDir = l.InUseDir()
		if t.CopyWindow != "" {
			win, _ := config.ParseWindow(t.CopyWindow) // Validate refused a bad one
			w.Window = &win
		}
		w.Upkeep = copier.Upkeep{
			Own:        ownIDs(cfg, host),
			Mirror:     cfg.PruneBackups,
			Exhaustive: cfg.ExhaustiveInterval(),
			Check:      cfg.TargetCheckInterval(t),
			Threads:    cfg.Threads,
		}
		cw.workers = append(cw.workers, w)
	}
	cw.owns, cw.log, cw.store, cw.fingerprint = true, log, store, cfg.StorageFingerprint()
	if cfg.RecoveryPassword != "" {
		cw.kitLayout = &l
	}
	cw.logDir = l.LogDir()
	for _, t := range cfg.Targets[1:] {
		cw.repos = append(cw.repos, copier.RepoDir(l.LogDir(), cfg.Targets[0], t))
	}
}

// kitRetryLimit bounds a placement started on recovery well inside the backup's own kit
// deadline (pipeline.KitDeadline), so a backup waiting on the kit lock behind a stalled one
// still places its kit in time.
const kitRetryLimit = 10 * time.Minute

// kitWhenBack places the recovery kit on target, caught up again, when the last placement
// left it without one: a kit upload that failed or was skipped while the storage was down
// would otherwise wait for the next backup. The kit step runs as it does in a backup, but
// leaves out the storages whose workers are failing, and gives way to a placement already
// running (a backup's, which covers this storage too).
func (cw *copyWorkers) kitWhenBack(target string) {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	if cw.kitLayout == nil || cw.closing || cw.kitCancel != nil || slices.Contains(kit.Placed(*cw.kitLayout), target) {
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	var skip []string
	for _, x := range cw.workers {
		switch x.State().Status {
		case copier.Retrying, copier.Down:
			skip = append(skip, x.Target)
		case copier.Stopped:
			// A stop that came as this worker caught up: nothing starts after it.
			if x.Target == target {
				return
			}
		}
	}
	sort.Strings(skip)
	env := append(os.Environ(), "ARCHIVER_KIT_TRY_LOCK=1")
	if len(skip) > 0 {
		env = append(env, "ARCHIVER_KIT_SKIP_TARGETS="+strings.Join(skip, " "))
	}
	cw.log.Message(logging.Info, target, fmt.Sprintf("%s is caught up and lacks the current recovery kit; placing it now.", target))
	// Its own process group, so ending it ends the uploads it runs too.
	p, err := proc.Start(proc.Spec{Path: self, Args: []string{"recovery-kit-step"}, Env: env, Output: os.Stdout, Group: true})
	if err != nil {
		cw.log.Message(logging.Warning, target, fmt.Sprintf("Could not start the recovery kit placement: %v", err))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), kitRetryLimit)
	cw.kitCancel = cancel
	cw.running.Add(1)
	go func() {
		defer cw.running.Done()
		select {
		case <-p.Done():
		case <-ctx.Done():
			p.TerminateGroupGrace(10 * time.Second)
		}
		_, _ = p.Wait()
		cw.mu.Lock()
		cw.kitCancel = nil
		cw.mu.Unlock()
		cancel()
	}()
}

// stopKit ends a kit placement kitWhenBack started.
func (cw *copyWorkers) stopKit() {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	if cw.kitCancel != nil {
		cw.kitCancel()
	}
}

// start runs the workers decide made. Each prepares its own repository in its first pass,
// so an unreachable target retries like a failed copy without holding up the others. Call
// it only once the control socket serves: without it backups cannot find the workers and
// would copy alongside them.
func (cw *copyWorkers) start(done <-chan struct{}) {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	if !cw.owns {
		return
	}
	cw.log.Rotate()
	for _, w := range cw.workers {
		cw.running.Add(1)
		go func() { defer cw.running.Done(); w.Run(done) }()
	}
	_ = cw.store.Prune(cw.names)
	// Only here, once this daemon owns the socket: a second daemon that is refused must not
	// remove the running one's repositories.
	copier.PruneRepos(cw.logDir, cw.repos)
	cw.log.Message(logging.Info, "", fmt.Sprintf("Copy workers started for %v.", cw.names))
	// One file per day, as each backup run gets one.
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(24 * time.Hour):
				cw.log.Rotate()
			}
		}
	}()
}

// ownIDs lists this deployment's snapshot IDs as the backup names them, afresh each time,
// so a service added since the daemon started is included.
func ownIDs(cfg *config.Config, host string) func() map[string]bool {
	return func() map[string]bool {
		ids := map[string]bool{}
		dirs, _ := config.ExpandServiceDirectories(cfg.ServiceDirectories)
		for _, d := range dirs {
			ids[host+"-"+filepath.Base(d)] = true
		}
		return ids
	}
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
