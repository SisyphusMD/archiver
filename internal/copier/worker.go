// Package copier keeps each secondary storage caught up with the primary (ADR 11): one
// worker per target, copying every snapshot the target lacks, one copy at a time, and
// retrying a failed copy on a fixed backoff until the target has caught up (ADR 16).
package copier

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/inuse"
	"github.com/SisyphusMD/archiver/internal/notify"
	"github.com/SisyphusMD/archiver/internal/runlock"
)

// Backoff is the wait before each retry of a failed copy; the last repeats.
var Backoff = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, 30 * time.Minute}

const (
	// DownAfter is how long a target must keep failing to count as down.
	DownAfter = 30 * time.Minute
	// SafetyWake re-checks a caught-up target even when nothing says local changed.
	SafetyWake = 6 * time.Hour
)

// Statuses a worker reports.
const (
	Idle     = "idle" // caught up
	Copying  = "copying"
	Retrying = "retrying" // the last copy failed; another is scheduled
	Down     = "down"     // failing for DownAfter or longer; still retrying
	Stopped  = "stopped"  // `archiver stop`: no retry until local next changes
	Held     = "held"     // outside its copy window; carries on when it opens (ADR 44)
	// Upkeep after a catch-up (ADRs 12, 17, 18).
	Mirroring = "mirroring" // deleting on the target what local has pruned
	Pruning   = "pruning"   // exhaustive prune of unreferenced chunks
	Checking  = "checking"
)

// State is what a worker reports and keeps across restarts.
type State struct {
	Target            string `json:"target"`
	Status            string `json:"status"`
	Paused            bool   `json:"paused,omitempty"`
	Since             int64  `json:"since"`
	Behind            int    `json:"behind"`
	BehindSince       int64  `json:"behind_since,omitempty"` // when it last fell behind, kept until it catches up
	LastSuccess       int64  `json:"last_success,omitempty"`
	LastCopy          int64  `json:"last_copy,omitempty"`
	FailingSince      int64  `json:"failing_since,omitempty"`
	DownSince         int64  `json:"down_since,omitempty"` // kept through retries, so down is reported once
	NextRetry         int64  `json:"next_retry,omitempty"`
	LastError         string `json:"last_error,omitempty"`
	PruneFailingSince int64  `json:"prune_failing_since,omitempty"`
	PruneDownSince    int64  `json:"prune_down_since,omitempty"` // kept through retries, so prune failure is reported once
	PruneError        string `json:"prune_error,omitempty"`
	LastMirror        int64  `json:"last_mirror,omitempty"`
	LastExhaustive    int64  `json:"last_exhaustive,omitempty"`
	LastCheck         int64  `json:"last_check,omitempty"`
	CheckEvery        int64  `json:"check_every,omitempty"` // the check interval in seconds, for status
	CheckTried        int64  `json:"check_tried,omitempty"` // the last check attempt; the schedule counts from it
	CheckFailed       string `json:"check_failed,omitempty"`
	MirrorRefused     string `json:"mirror_refused,omitempty"` // last refusal reported, so it is reported once
	Window            string `json:"window,omitempty"`         // STORAGE_TARGET_<N>_COPY_WINDOW, for status and health
	HeldUntil         int64  `json:"held_until,omitempty"`     // when the window next opens, while it is closed
	// AllowLarge is ADR 12's override while it is armed.
	AllowLarge *Allowance `json:"allow_large,omitempty"`
}

// Allowance lets one mirror pass delete more than half of an ID's revisions, but only the
// revisions it lists. It is never changed once made, so a copy of State may share it.
type Allowance struct {
	Since     int64            `json:"since"`
	Until     int64            `json:"until"` // no deletion starts under it after this
	Revisions map[string][]int `json:"revisions"`
}

// Copy is a running copy.
type Copy interface {
	Wait() error
	Terminate()
	Pause()
	Resume()
}

// Runner reaches the storages.
type Runner interface {
	// Prepare readies the runner before a pass; it is retried like a copy until it works.
	Prepare(ctx context.Context) error
	// Revisions lists every snapshot revision on a storage, as "id:revision", until ctx
	// ends.
	Revisions(ctx context.Context, storage string) (map[string]bool, error)
	// StartCopy starts copying every snapshot the target lacks from the primary.
	StartCopy(target string) (Copy, error)
	// Start starts another duplicacy command (prune, check) in the target's repository.
	Start(args ...string) (Copy, error)
}

// Clock is the time source, replaced in tests.
type Clock interface {
	Now() time.Time
	After(time.Duration) <-chan time.Time
}

// Events are what a worker tells the rest of Archiver.
type Events struct {
	Log func(level, msg string)
	// Raise and Clear open and close an incident (ADRs 33, 36): notified once, repeated on
	// ALERT_REPEAT_INTERVAL while it lasts, and its recovery said.
	Raise func(key string, k notify.Kind, title, msg string)
	Clear func(key, title, msg string)
	// Checkin tells the target's check-in URL it is caught up, or that it is failing (ADR 37).
	Checkin func(ok bool, msg string)
	Save    func(State)
	// CaughtUp follows every pass that leaves the target caught up, so what waited on the
	// target being reachable (the recovery kit) can go there now.
	CaughtUp func()
}

// Upkeep is a worker's maintenance of its target (ADRs 12, 17, 18). Shared storages are
// maintained by one deployment only: the others leave Mirror and Exhaustive off (with
// PRUNE_BACKUPS=false) and Check off (with CHECK_BACKUPS=false).
type Upkeep struct {
	Own        func() map[string]bool // this deployment's snapshot IDs, exactly
	Mirror     bool                   // delete on the target what local has pruned
	Exhaustive time.Duration          // how often to prune unreferenced chunks; 0 is never
	Check      time.Duration          // how often to check the target; 0 is never
	Threads    string
}

// grace keeps a fixed daily schedule from drifting one slot later each cycle.
const grace = time.Hour

// Worker keeps one target caught up.
type Worker struct {
	Target  string // the target's storage name
	Primary string
	Runner  Runner
	Clock   Clock
	Events  Events
	// CopyLock names the lock held around each copy into the target (layout.CopyLock),
	// shared with a backup that copies inline.
	CopyLock func(target string) string
	// InUseDir is the registry of revisions in use (layout.InUseDir); empty registers none.
	InUseDir string
	// Upkeep is what the worker maintains on its target once it has caught up.
	Upkeep Upkeep

	wake chan struct{}

	mu      sync.Mutex
	state   State
	attempt int
	current Copy
	cancel  context.CancelFunc // ends the pass's listing
	paused  bool
	resumed chan struct{} // closed by Resume or Stop
	// stops counts Stop calls. A pass is handed the count when it is dispatched and does
	// nothing more once it changes, so a stop wins wherever it lands: during a listing, a
	// copy, a pause, the start of a copy, or between deciding on a pass and starting it.
	stops int
	// wakes counts Wake calls; wakesAtStop is the count when the last stop came. Only a wake
	// after it (a backup after the stop) ends the stop.
	wakes, wakesAtStop int
	checking           bool           // a check is current; a wake interrupts it (a check never delays a copy)
	passWakes          int            // wakes when the current pass began: a later one means local changed meanwhile
	forceExhaustive    bool           // the next pass prunes exhaustively whether or not one is due
	held               *inuse.Holding // local revisions this pass's copy still reads; only the Run goroutine touches it
	listedNewest       map[string]int // the newest revision of each ID at the last local listing, likewise
	allowLost          bool           // the saved state held an allowance, which a restart ends
	// The last pass listing, for recount: local's revisions, those the target lacked, how
	// many wakes had come before it, and a count of listings so a stale recount is dropped.
	lastLocal, lastMissing map[string]bool
	listWakes, listings    int
	recounting, recountDue bool
	// Probe checks the target can be reached before each pass, ended by ctx; nil skips it.
	Probe func(ctx context.Context) error
	// Window holds the worker outside the target's copy window (ADR 44); nil never holds.
	Window *config.Window
	// holdAt is the stop count a window's close left, so a copy it ended says so.
	holdAt int
}

// New makes a worker that starts from a saved state, so a restart neither re-alerts nor
// forgets that the target is down.
func New(target, primary string, r Runner, c Clock, ev Events, saved State) *Worker {
	w := &Worker{Target: target, Primary: primary, Runner: r, Clock: c, Events: ev, wake: make(chan struct{}, 1)}
	w.state = saved
	w.state.Target = target
	w.state.Paused = false
	// A copy or a stop does not outlive the process; after a restart the worker compares
	// revisions and carries on. A target that was down stays down, so it is not re-alerted.
	if w.state.Status == "" || w.state.Status == Copying || w.state.Status == Stopped || w.state.Status == Held {
		w.state.Status = Idle
	}
	w.state.HeldUntil = 0
	w.allowLost, w.state.AllowLarge = w.state.AllowLarge != nil, nil
	return w
}

// Wake tells the worker local's revisions changed. Wakes arriving while it is busy
// coalesce into one more pass.
// nudge starts a pass for a queued upkeep request. Unlike Wake it is not a change to
// local, so a stopped worker stays stopped and runs the request after its next wake.
func (w *Worker) nudge() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Worker) Wake() {
	w.mu.Lock()
	w.wakes++
	var check Copy
	if w.checking {
		check = w.current
	}
	w.mu.Unlock()
	if check != nil {
		go check.Terminate() // in the background: duplicacy may take a while to save its state
	}
	select {
	case w.wake <- struct{}{}:
	default:
	}
	go w.recount()
}

// RecountTimeout bounds recount's listing of the primary.
var RecountTimeout = 10 * time.Minute

// recount refreshes how far behind the target is while the worker is too busy to list it:
// a mirror or exhaustive prune can run for hours, and a copy or a closed window as long,
// and until the next pass lists, Behind would stay what it was before the backup. Only the
// primary is listed. The target gains this deployment's snapshots only from this worker's
// copies, so it still lacks what the last listing found missing, and everything local has
// gained since.
func (w *Worker) recount() {
	w.mu.Lock()
	if w.recounting {
		w.recountDue = true
		w.mu.Unlock()
		return
	}
	w.recounting = true
	for {
		w.recountDue = false
		listings, last, missing := w.listings, w.lastLocal, w.lastMissing
		// An idle, retrying or stopped worker lists at once on this wake, and a check ends
		// for it; paused, nothing starts.
		busy := w.state.Status == Mirroring || w.state.Status == Pruning || w.state.Status == Copying || w.state.Status == Held
		if last == nil || !busy || w.paused {
			w.recounting = false
			w.mu.Unlock()
			return
		}
		w.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), RecountTimeout)
		local, err := w.Runner.Revisions(ctx, w.Primary)
		cancel()
		if err != nil {
			w.log("WARNING", fmt.Sprintf("Could not recount what %s storage lacks (%v); it is counted at its next pass.", w.Target, err))
			w.mu.Lock()
			w.recounting = false
			w.mu.Unlock()
			return
		}
		behind := 0
		for r := range local {
			if missing[r] || !last[r] {
				behind++
			}
		}
		w.mu.Lock()
		if w.listings == listings && behind != w.state.Behind {
			w.state.Behind = behind
			if behind == 0 {
				w.state.BehindSince = 0
			} else if w.state.BehindSince == 0 {
				w.state.BehindSince = w.Clock.Now().Unix()
			}
			w.save()
		}
		// Checked and cleared under one lock, so a wake arriving as this ends is not lost.
		if !w.recountDue {
			w.recounting = false
			w.mu.Unlock()
			return
		}
	}
}

// State is a copy of the worker's state.
func (w *Worker) State() State {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.state
}

// Run keeps the target caught up until done is closed. It makes a first pass at once,
// unless it starts stopped.
func (w *Worker) Run(done <-chan struct{}) {
	w.mu.Lock()
	if w.Window != nil {
		w.state.Window = w.Window.String()
		go w.watchWindow(done)
	} else {
		w.state.Window = ""
	}
	// Saved and said only now: New also runs in a second daemon, which is then refused.
	lost := w.allowLost
	if lost {
		w.allowLost = false
		w.save()
	}
	w.mu.Unlock()
	if lost {
		w.log("WARNING", fmt.Sprintf("The allowance for a large mirror deletion on %s storage ended with the restart. To allow it again, run 'archiver mirror --allow-large'.", w.Target))
	}
	first := true
	for {
		var timer <-chan time.Time
		w.mu.Lock()
		switch {
		case w.state.Status == Stopped:
		// Nothing is due while the window is closed: watchWindow wakes the worker when it
		// opens. A retry falling due meanwhile waits for it.
		case w.Window != nil && !w.Window.Open(w.Clock.Now()):
		case w.state.Status == Retrying || w.state.Status == Down:
			timer = w.Clock.After(time.Unix(w.state.NextRetry, 0).Sub(w.Clock.Now()))
		default:
			timer = w.Clock.After(w.nextWake())
		}
		w.mu.Unlock()
		if !first {
			select {
			case <-done:
				return
			case <-w.wake:
			case <-timer:
			}
		}
		first = false
		select {
		case <-done:
			return
		default:
		}
		w.mu.Lock()
		if w.state.Status == Stopped {
			if w.wakes == w.wakesAtStop {
				w.mu.Unlock()
				continue
			}
			w.state.Status = Idle
		}
		stops := w.stops
		w.passWakes = w.wakes
		w.mu.Unlock()
		w.pass(stops, done)
	}
}

// ready waits out a pause and reports whether the pass that started at stops may go on.
func (w *Worker) ready(stops int) bool {
	for {
		w.mu.Lock()
		if w.stops != stops {
			w.mu.Unlock()
			return false
		}
		if !w.paused {
			w.mu.Unlock()
			return true
		}
		ch := w.resumed
		w.mu.Unlock()
		<-ch
	}
}

// watchWindow ends the worker's work when the copy window closes and wakes it when the
// window opens.
func (w *Worker) watchWindow(done <-chan struct{}) {
	for {
		now := w.Clock.Now()
		open := w.Window.Open(now)
		select {
		case <-done:
			return
		case <-w.Clock.After(w.Window.Next(now).Sub(now)):
		}
		if open {
			w.hold()
		} else {
			w.nudge()
		}
	}
}

// hold ends whatever the worker is doing as its copy window closes. It works like a stop,
// except that the worker carries on by itself when the window opens and a failure's retry
// state is kept. Duplicacy skips the chunks an ended copy already sent, so it resumes
// rather than starting over.
func (w *Worker) hold() {
	w.mu.Lock()
	if w.state.Status == Stopped {
		w.mu.Unlock()
		return
	}
	w.stops++
	w.holdAt = w.stops
	c, paused, cancel := w.current, w.paused, w.cancel
	entered := w.markHeld(w.Clock.Now())
	if c != nil && paused {
		c.Resume()
	}
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if c != nil {
		go c.Terminate() // in the background, as Stop does: duplicacy may take a while to save
	}
	if entered && c == nil {
		w.logHeld()
	}
}

// outsideWindow reports whether the copy window is closed, marking the worker held if so.
func (w *Worker) outsideWindow() bool {
	if w.Window == nil {
		return false
	}
	w.mu.Lock()
	now := w.Clock.Now()
	if w.Window.Open(now) {
		w.state.HeldUntil = 0
		w.mu.Unlock()
		return false
	}
	entered := w.markHeld(now)
	w.mu.Unlock()
	if entered {
		w.logHeld()
	}
	return true
}

// markHeld records that the worker waits for its window, keeping a failure's status so
// health still sees it; true when it was not already waiting. Called under w.mu.
func (w *Worker) markHeld(now time.Time) bool {
	entered := w.state.HeldUntil == 0
	w.state.HeldUntil = w.Window.Next(now).Unix()
	if w.state.Status != Retrying && w.state.Status != Down {
		w.state.Status, w.state.Since = Held, now.Unix()
	}
	w.save()
	return entered
}

func (w *Worker) logHeld() {
	w.mu.Lock()
	at := time.Unix(w.state.HeldUntil, 0).In(w.Clock.Now().Location()).Format("15:04")
	w.mu.Unlock()
	w.log("INFO", fmt.Sprintf("Copies to %s storage wait for its copy window (%s), which opens at %s.", w.Target, w.Window, at))
}

func (w *Worker) stoppedSince(stops int) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.stops != stops
}

func (w *Worker) log(level, msg string) {
	if w.Events.Log != nil {
		w.Events.Log(level, msg)
	}
}

func (w *Worker) save() {
	if w.Events.Save != nil {
		w.Events.Save(w.state)
	}
}

// missing lists what the target lacks, and registers those revisions as in use on local so
// no local prune deletes them under the copy (ADR 19). The target is listed first: with its
// list at hand, local's own shows at once which revisions the copy needs, so a prune never
// finds all of local reserved while a slow target is still listing.
func (w *Worker) missing(ctx context.Context) ([]string, error) {
	w.mu.Lock()
	wakes := w.wakes
	w.mu.Unlock()
	target, err := w.Runner.Revisions(ctx, w.Target)
	if err != nil {
		return nil, fmt.Errorf("listing %s: %w", w.Target, err)
	}
	local, out, err := w.reserveMissing(ctx, target)
	if err != nil {
		return nil, err
	}
	lacking := make(map[string]bool, len(out))
	for _, r := range out {
		lacking[r] = true
	}
	w.mu.Lock()
	w.lastLocal, w.lastMissing, w.listWakes = local, lacking, wakes
	w.listings++
	// Upkeep after a catch-up must not carry the count from before its copy.
	if len(out) == 0 && w.state.Behind != 0 {
		w.state.Behind, w.state.BehindSince = 0, 0
		w.save()
	}
	w.mu.Unlock()
	return out, nil
}

// reserveMissing lists local and registers what target lacks of it, both under the gate a
// local prune holds exclusively. It returns local's revisions and the lacking ones, sorted.
func (w *Worker) reserveMissing(ctx context.Context, target map[string]bool) (map[string]bool, []string, error) {
	if w.InUseDir != "" {
		release, err := inuse.Gate(ctx, w.InUseDir, w.Primary, false)
		if err != nil {
			return nil, nil, fmt.Errorf("listing %s: %w", w.Primary, err)
		}
		defer release()
	}
	local, err := w.Runner.Revisions(ctx, w.Primary)
	if err != nil {
		return nil, nil, fmt.Errorf("listing %s: %w", w.Primary, err)
	}
	var out []string
	w.listedNewest = map[string]int{}
	for r := range local {
		if !target[r] {
			out = append(out, r)
		}
		id, rev, _ := strings.Cut(r, ":")
		if n, err := strconv.Atoi(rev); err == nil && n > w.listedNewest[id] {
			w.listedNewest[id] = n
		}
	}
	sort.Strings(out)
	if w.InUseDir == "" {
		return local, out, nil
	}
	revs := w.revisions(w.Primary, out)
	if w.held == nil {
		w.held, err = inuse.Hold(w.InUseDir, "copy-"+w.Target, revs)
	} else {
		err = w.held.Narrow(revs)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("registering revisions in use: %w", err)
	}
	return local, out, nil
}

// revisions turns "id:revision" keys into in-use entries on storage. The all-snapshot copy
// also takes whatever local gained after the listing, so every revision past the newest
// listed of each ID, and every revision of an ID the listing did not have, is in use too.
func (w *Worker) revisions(storage string, keys []string) []inuse.Revision {
	out := make([]inuse.Revision, 0, len(keys)+len(w.listedNewest)+1)
	for _, k := range keys {
		id, rev, ok := strings.Cut(k, ":")
		if n, err := strconv.Atoi(rev); ok && err == nil {
			out = append(out, inuse.Revision{Storage: storage, ID: id, Rev: n})
		}
	}
	for id, newest := range w.listedNewest {
		out = append(out, inuse.Revision{Storage: storage, ID: id, Rev: newest + 1, AndNewer: true})
	}
	return append(out, inuse.Revision{Storage: storage, ID: "*", Rev: 1, AndNewer: true})
}

// pass copies until the target has caught up, the copy fails, or a stop ends it. A copy
// that reports success but leaves a revision it was meant to send still missing fails the
// pass, rather than looping.
func (w *Worker) pass(stops int, done <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		select {
		case <-done:
			cancel()
		case <-ctx.Done():
		}
	}()
	w.mu.Lock()
	if w.stops != stops {
		w.mu.Unlock()
		cancel()
		return
	}
	w.cancel = cancel
	w.mu.Unlock()
	w.expireAllowance()
	if w.outsideWindow() {
		w.mu.Lock()
		w.cancel = nil
		w.mu.Unlock()
		cancel()
		return
	}
	defer func() {
		w.mu.Lock()
		w.cancel = nil
		w.mu.Unlock()
		cancel()
		w.held.Release()
		w.held = nil
	}()
	// A listing or preparation already running when a pause comes finishes (both are
	// short reads); none starts while paused, and a copy, the long part, is frozen.
	if !w.ready(stops) {
		return
	}
	// Probed first (ADR 34): a target still down costs seconds, not duplicacy's retries.
	if !w.reachable(ctx, stops) {
		return
	}
	if err := w.Runner.Prepare(ctx); err != nil {
		if !w.stoppedSince(stops) {
			w.failed(stops, err)
		}
		return
	}
	var before map[string]bool
	for {
		if !w.ready(stops) {
			return
		}
		missing, err := w.missing(ctx)
		if w.stoppedSince(stops) {
			return
		}
		if err != nil {
			w.failed(stops, err)
			return
		}
		for _, r := range missing {
			if before[r] {
				w.failed(stops, fmt.Errorf("the copy completed but %s is still missing on %s", r, w.Target))
				return
			}
		}
		if len(before) > 0 {
			// Every revision the copy set out to send is now on the target: record the
			// copy's success so transient upkeep errors between succeeding copies do not
			// accumulate into Storage Down.
			w.copied(stops)
		}
		if len(missing) == 0 {
			// Prune failure history clears only once upkeep has worked too, so a mirror or
			// exhaustive prune that keeps failing still escalates.
			if w.upkeep(ctx, stops) {
				w.caughtUp(stops)
			}
			return
		}
		before = map[string]bool{}
		for _, r := range missing {
			before[r] = true
		}
		if !w.copyOnce(ctx, stops, len(missing)) {
			return
		}
	}
}

// copyOnce runs one copy; false means the pass is over (failed or stopped).
func (w *Worker) copyOnce(ctx context.Context, stops, behind int) bool {
	began := w.Clock.Now()
	w.log("INFO", fmt.Sprintf("Copying %d revisions to %s storage.", behind, w.Target))
	err, stopped := w.run(ctx, stops, Copying, behind, false, func() (Copy, error) { return w.Runner.StartCopy(w.Target) })
	if stopped {
		w.mu.Lock()
		windowClosed := w.stops == w.holdAt && w.holdAt != 0
		w.mu.Unlock()
		if windowClosed {
			w.log("INFO", fmt.Sprintf("Copy to %s storage ended as its copy window (%s) closed; it carries on when the window opens.", w.Target, w.Window))
		} else {
			w.log("INFO", fmt.Sprintf("Copy to %s storage stopped; it copies again after the next backup.", w.Target))
		}
		return false
	}
	if err != nil {
		w.failed(stops, err)
		return false
	}
	w.log("INFO", fmt.Sprintf("Copy to %s storage completed in %s.", w.Target, w.Clock.Now().Sub(began).Round(time.Second)))
	return true
}

// run runs one duplicacy command against the target under the target's copy lock. It is
// started and registered under the worker's lock, so a pause or stop sees it or prevents
// it. stopped means a stop ended it (or it never started); a check also reports stopped
// when a wake interrupted it.
func (w *Worker) run(ctx context.Context, stops int, status string, behind int, check bool, start func() (Copy, error)) (err error, stopped bool) {
	if w.CopyLock != nil {
		release, err := runlock.Exclusive(ctx, w.CopyLock(w.Target))
		if err != nil {
			if w.stoppedSince(stops) || ctx.Err() != nil {
				return nil, true
			}
			return err, false
		}
		defer release()
	}
	var c Copy
	wakes := 0
	for {
		if !w.ready(stops) || ctx.Err() != nil {
			return nil, true
		}
		w.mu.Lock()
		// A check never starts once a backup has woken the worker: copying comes first.
		if w.stops != stops || (check && w.wakes != w.passWakes) {
			w.mu.Unlock()
			return nil, true
		}
		if w.paused {
			w.mu.Unlock()
			continue
		}
		c, err = start()
		if err != nil {
			w.mu.Unlock()
			return err, false
		}
		w.current, w.checking, wakes = c, check, w.passWakes
		w.state.Status, w.state.Since = status, w.Clock.Now().Unix()
		// Upkeep leaves the count alone: recount may have raised it meanwhile.
		if status == Copying {
			w.state.Behind = behind
			if behind > 0 && w.state.BehindSince == 0 {
				w.state.BehindSince = w.state.Since
			}
		}
		w.save()
		w.mu.Unlock()
		break
	}
	err = c.Wait()
	w.mu.Lock()
	w.current, w.checking = nil, false
	stopped = w.stops != stops || (check && w.wakes != wakes)
	w.mu.Unlock()
	if stopped {
		return nil, true
	}
	return err, false
}

// copied records that a copy verified its revisions on the target. LastSuccess stays in
// caughtUp so last-caught-up metrics do not advance while revisions remain missing. While
// not already down, it clears copy failure history so transient upkeep errors between
// succeeding copies do not escalate to Storage Down; prune failures stay tracked separately
// until upkeep succeeds.
func (w *Worker) copied(stops int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stops != stops {
		return
	}
	w.state.LastCopy = w.Clock.Now().Unix()
	if w.state.DownSince == 0 {
		w.state.FailingSince, w.state.NextRetry, w.state.LastError = 0, 0, ""
		w.attempt = 0
	}
	w.save()
}

func (w *Worker) caughtUp(stops int) {
	w.mu.Lock()
	if w.stops != stops {
		w.mu.Unlock()
		return
	}
	now := w.Clock.Now()
	w.state.Status, w.state.Since = Idle, now.Unix()
	// A backup since the listing is not on the target yet: its count stands until the pass
	// its wake queued lists again.
	if w.wakes == w.listWakes {
		w.state.Behind, w.state.BehindSince = 0, 0
	}
	w.state.LastSuccess, w.state.FailingSince, w.state.NextRetry, w.state.LastError = now.Unix(), 0, 0, ""
	w.state.DownSince = 0
	w.state.PruneFailingSince, w.state.PruneDownSince, w.state.PruneError = 0, 0, ""
	w.attempt = 0
	w.save()
	w.mu.Unlock()
	// Every caught-up pass, not only the first: a recovery notice an outage kept from a
	// destination is retried here (Clear says nothing when no incident is open).
	w.clear("copy:"+w.Target, "Storage Recovered", fmt.Sprintf("%s storage is caught up again.", w.Target))
	w.clear("prune:"+w.Target, "Storage Prune Recovered", fmt.Sprintf("Prunes on %s storage succeed again.", w.Target))
	// Caught up is not good while its last check failed: the monitor hears that until a
	// check passes.
	w.mu.Lock()
	checkFailed := w.state.CheckFailed
	w.mu.Unlock()
	if checkFailed != "" {
		w.checkin(false, checkFailed)
	} else {
		w.checkin(true, "caught up")
	}
	if w.Events.CaughtUp != nil {
		w.Events.CaughtUp()
	}
}

// failed schedules the next try and reports the target down once it has kept failing. A
// stop that came after the pass started wins: nothing is recorded.
func (w *Worker) failed(stops int, err error) {
	w.mu.Lock()
	if w.stops != stops {
		w.mu.Unlock()
		return
	}
	now := w.Clock.Now()
	if w.state.FailingSince == 0 {
		w.state.FailingSince = now.Unix()
	}
	delay := Backoff[min(w.attempt, len(Backoff)-1)]
	w.attempt++
	// One retry lands on the DownAfter mark, so a target that keeps failing is reported
	// down then, not at whichever retry happens to follow it.
	if w.state.DownSince == 0 {
		if toDown := time.Unix(w.state.FailingSince, 0).Add(DownAfter).Sub(now); toDown > 0 && toDown < delay {
			delay = toDown
		}
	}
	w.state.NextRetry, w.state.LastError = now.Add(delay).Unix(), err.Error()
	failing := now.Sub(time.Unix(w.state.FailingSince, 0))
	var note string
	if failing >= DownAfter {
		if w.state.DownSince == 0 {
			w.state.DownSince = now.Unix()
		}
		// Raised at every failure once down; the incident repeats only on its interval.
		note = fmt.Sprintf("Copies to %s storage have failed for %s (%v). Archiver keeps retrying every %s.", w.Target, failing.Round(time.Minute), err, Backoff[len(Backoff)-1])
	}
	w.state.Status, w.state.Since = Retrying, now.Unix()
	if w.state.DownSince != 0 {
		w.state.Status = Down
	}
	w.save()
	w.mu.Unlock()
	w.log("WARNING", fmt.Sprintf("Copy to %s storage failed (%v); retrying in %s.", w.Target, err, delay))
	w.checkin(false, err.Error())
	if note != "" {
		w.raise("copy:"+w.Target, notify.Failure, "Storage Down", note)
	}
}

// pruneFailed records a mirror or exhaustive prune failure separately from copy failures.
// It schedules the worker's retry backoff so upkeep is retried, but escalates under its own
// incident rather than Storage Down so healthy copies suppress false outage alerts without
// hiding persistent prune failures.
func (w *Worker) pruneFailed(stops int, err error) {
	w.mu.Lock()
	if w.stops != stops {
		w.mu.Unlock()
		return
	}
	now := w.Clock.Now()
	if w.state.FailingSince == 0 {
		w.state.FailingSince = now.Unix()
	}
	if w.state.PruneFailingSince == 0 {
		w.state.PruneFailingSince = now.Unix()
	}
	delay := Backoff[min(w.attempt, len(Backoff)-1)]
	w.attempt++
	if w.state.PruneDownSince == 0 {
		if toDown := time.Unix(w.state.PruneFailingSince, 0).Add(DownAfter).Sub(now); toDown > 0 && toDown < delay {
			delay = toDown
		}
	}
	w.state.NextRetry, w.state.LastError, w.state.PruneError = now.Add(delay).Unix(), err.Error(), err.Error()
	failing := now.Sub(time.Unix(w.state.PruneFailingSince, 0))
	var note string
	if failing >= DownAfter {
		if w.state.PruneDownSince == 0 {
			w.state.PruneDownSince = now.Unix()
		}
		note = fmt.Sprintf("Prunes on %s storage have failed for %s (%v). Archiver keeps retrying every %s.", w.Target, failing.Round(time.Minute), err, Backoff[len(Backoff)-1])
	}
	w.state.Status, w.state.Since = Retrying, now.Unix()
	if w.state.DownSince != 0 {
		w.state.Status = Down
	}
	w.save()
	w.mu.Unlock()
	w.log("WARNING", fmt.Sprintf("Prune on %s storage failed (%v); retrying in %s.", w.Target, err, delay))
	w.checkin(false, err.Error())
	if note != "" {
		w.raise("prune:"+w.Target, notify.Failure, "Storage Prune Failing", note)
	}
}

func (w *Worker) checkin(ok bool, msg string) {
	if w.Events.Checkin != nil {
		w.Events.Checkin(ok, msg)
	}
}

func (w *Worker) raise(key string, k notify.Kind, title, msg string) {
	if w.Events.Raise != nil {
		w.Events.Raise(key, k, title, msg)
	}
}

func (w *Worker) clear(key, title, msg string) {
	if w.Events.Clear != nil {
		w.Events.Clear(key, title, msg)
	}
}

// Stop ends whatever the worker is doing and cancels any scheduled retry; it copies again
// only when local next changes (ADR 15).
func (w *Worker) Stop() {
	w.mu.Lock()
	w.stops++
	w.wakesAtStop = w.wakes
	// A wake queued before the stop is a change the stop already covers.
	select {
	case <-w.wake:
	default:
	}
	c, paused, cancel := w.current, w.paused, w.cancel
	w.paused, w.state.Paused = false, false
	if w.resumed != nil {
		close(w.resumed)
		w.resumed = nil
	}
	w.state.Status, w.state.Since, w.state.NextRetry, w.state.HeldUntil = Stopped, w.Clock.Now().Unix(), 0, 0
	w.attempt = 0
	w.save()
	// Signals go out under the lock, so a pause or resume racing this cannot reorder them.
	if c != nil && paused {
		c.Resume()
	}
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	// In the background, so stopping every worker never waits on one duplicacy saving its
	// state: the worker's own loop waits for it to end.
	if c != nil {
		go c.Terminate()
	}
}

// Pause freezes a running copy and starts nothing new until Resume.
func (w *Worker) Pause() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.paused {
		return
	}
	w.paused, w.resumed = true, make(chan struct{})
	w.state.Paused = true
	w.save()
	if w.current != nil {
		w.current.Pause()
	}
}

// Resume continues what Pause froze.
func (w *Worker) Resume() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.paused {
		return
	}
	w.paused = false
	w.state.Paused = false
	close(w.resumed)
	w.resumed = nil
	w.save()
	if w.current != nil {
		w.current.Resume()
	}
}
