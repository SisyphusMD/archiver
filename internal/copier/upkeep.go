package copier

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SisyphusMD/archiver/internal/inuse"
	"github.com/SisyphusMD/archiver/internal/notify"
)

// PruneBackoff is the wait before each in-pass retry of a mirror prune that hit a
// transient storage error (503/500/429). Its length bounds the retries.
var PruneBackoff = []time.Duration{15 * time.Second, 30 * time.Second, time.Minute}

// AllowLargeFor is how long an allowance stays armed. A worker may first have a long copy
// to finish.
const AllowLargeFor = 24 * time.Hour

// errAllowanceEnded means a deletion did not start because its allowance had ended.
var errAllowanceEnded = errors.New("the allowance has ended")

// AllowLarge lets one mirror pass delete more than half of an ID's revisions on the target:
// ADR 12's explicit override, for an intended change such as shorter retention. It covers
// only what a pass would be refused now, so a wrong listing later gains nothing from it. nil
// means no deletion is being refused, and nothing was armed. Nothing is armed either once
// ctx has ended: the caller is gone, or the command was cancelled.
func (w *Worker) AllowLarge(ctx context.Context) (*Allowance, error) {
	local, target, err := w.list(ctx)
	if err != nil {
		return nil, err
	}
	plan := PlanMirror(local, target, w.owns(), nil)
	if len(plan.Capped) == 0 {
		return nil, nil
	}
	w.mu.Lock()
	// Under the lock CancelAllowLarge takes, so a cancel either ends ctx before this or finds
	// what this arms.
	if err := ctx.Err(); err != nil {
		w.mu.Unlock()
		return nil, err
	}
	now := w.Clock.Now()
	a := &Allowance{Since: now.Unix(), Until: now.Add(AllowLargeFor).Unix(), Revisions: plan.Capped}
	w.state.AllowLarge = a
	w.save()
	w.mu.Unlock()
	w.log("WARNING", fmt.Sprintf("Large mirror deletion allowed on %s storage for one pass within %s: %s.", w.Target, AllowLargeFor, a.Describe()))
	w.nudge()
	return a, nil
}

// CancelAllowLarge takes the allowance back and reports whether there was one. No deletion
// starts under it any more; one already running is ended only by a stop.
func (w *Worker) CancelAllowLarge() bool {
	w.mu.Lock()
	there := w.armed() != nil
	if w.state.AllowLarge != nil {
		w.state.AllowLarge = nil
		w.save()
	}
	w.mu.Unlock()
	if there {
		w.log("INFO", fmt.Sprintf("The allowance for a large mirror deletion on %s storage was cancelled.", w.Target))
	}
	return there
}

// armed is the allowance in force, if any. One seen expired is gone for good, even if the
// clock is then set back. Called with w.mu held.
func (w *Worker) armed() *Allowance {
	if a := w.state.AllowLarge; a != nil && w.Clock.Now().Unix() >= a.Until {
		w.state.AllowLarge = nil
		w.save()
	}
	return w.state.AllowLarge
}

// expireAllowance returns the allowance in force, and logs when one has expired.
func (w *Worker) expireAllowance() *Allowance {
	w.mu.Lock()
	had := w.state.AllowLarge != nil
	a := w.armed()
	w.mu.Unlock()
	if had && a == nil {
		w.log("WARNING", fmt.Sprintf("The allowance for a large mirror deletion on %s storage expired.", w.Target))
	}
	return a
}

// retire ends the allowance a mirror pass began with, whether or not the pass finished: what
// a later pass finds is not what was allowed. One armed since is left for the next pass.
func (w *Worker) retire(a *Allowance, finished bool) {
	w.mu.Lock()
	ours := a != nil && w.state.AllowLarge == a
	if ours {
		w.state.AllowLarge = nil
		w.save()
	}
	w.mu.Unlock()
	switch {
	case ours && finished:
		w.log("INFO", fmt.Sprintf("The mirror pass on %s storage ended, and with it the allowance for a large deletion.", w.Target))
	case ours:
		w.log("WARNING", fmt.Sprintf("The mirror pass on %s storage did not finish, and the allowance for a large deletion ended with it. To allow it again, run 'archiver mirror --allow-large'.", w.Target))
	}
}

// revisions is what the allowance covers: nothing when there is none.
func (a *Allowance) revisions() map[string][]int {
	if a == nil {
		return nil
	}
	return a.Revisions
}

// Describe renders what the allowance covers, on one line.
func (a *Allowance) Describe() string {
	return MirrorPlan{Delete: a.Revisions}.Describe()
}

// ForceExhaustive has the next pass run an exhaustive prune whether or not one is due.
func (w *Worker) ForceExhaustive() {
	w.mu.Lock()
	w.forceExhaustive = true
	w.mu.Unlock()
	w.nudge()
}

// due reports whether something done last at last is due again every interval.
func (w *Worker) due(last int64, interval time.Duration) bool {
	return interval > 0 && w.Clock.Now().Sub(time.Unix(last, 0)) >= interval-slack(interval)
}

// slack keeps a fixed daily schedule from drifting one slot later each cycle, without
// swallowing a short interval: at most a tenth of it.
func slack(interval time.Duration) time.Duration {
	return min(grace, interval/10)
}

// exhaustiveInterval is how often this worker prunes unreferenced chunks: never when it
// does not maintain its target.
func (w *Worker) exhaustiveInterval() time.Duration {
	if !w.Upkeep.Mirror {
		return 0
	}
	return w.Upkeep.Exhaustive
}

// nextWake is how long an idle worker sleeps: until its next check or exhaustive prune,
// at most SafetyWake. Called with w.mu held.
func (w *Worker) nextWake() time.Duration {
	next := SafetyWake
	now := w.Clock.Now()
	for _, u := range []struct {
		last     int64
		interval time.Duration
	}{{max(w.state.LastCheck, w.state.CheckTried), w.Upkeep.Check}, {w.state.LastExhaustive, w.exhaustiveInterval()}} {
		if u.interval <= 0 {
			continue
		}
		d := time.Unix(u.last, 0).Add(u.interval - slack(u.interval)).Sub(now)
		if d < time.Second {
			d = time.Second
		}
		if d < next {
			next = d
		}
	}
	return next
}

// upkeep maintains a caught-up target: mirror local's retention, then an exhaustive prune
// when due, then a check when due. A failed mirror or prune backs off like a failed copy;
// a failed check is reported but does not, since it changes nothing.
func (w *Worker) upkeep(ctx context.Context, stops int) (ok bool) {
	defer func() {
		w.mu.Lock()
		if w.stops == stops && w.state.Status != Retrying && w.state.Status != Down {
			w.state.Status, w.state.Since = Idle, w.Clock.Now().Unix()
			w.save()
		}
		w.mu.Unlock()
	}()
	// Probed again (ADR 34): the copy before may have taken hours.
	if !w.reachable(ctx, stops) {
		return false
	}
	if w.Upkeep.Mirror && !w.mirror(ctx, stops) {
		return false
	}
	w.mu.Lock()
	w.state.CheckEvery = int64(w.Upkeep.Check / time.Second)
	force := w.forceExhaustive
	exhaustive := w.Upkeep.Mirror && (force || w.due(w.state.LastExhaustive, w.exhaustiveInterval()))
	// A failed check is tried again an interval later, like a successful one, not at once.
	check := w.due(max(w.state.LastCheck, w.state.CheckTried), w.Upkeep.Check)
	w.mu.Unlock()
	if exhaustive && !w.reachable(ctx, stops) {
		return false
	}
	if exhaustive {
		w.log("INFO", fmt.Sprintf("Exhaustive prune of %s storage (unreferenced chunks).", w.Target))
		err, stopped := w.run(ctx, stops, Pruning, 0, false, func() (Copy, error) {
			return w.Runner.Start("prune", "-all", "-exhaustive", "-storage", w.Target, "-threads", w.Upkeep.Threads)
		})
		if stopped {
			return false
		}
		if err != nil {
			w.pruneFailed(stops, fmt.Errorf("exhaustive prune: %w", err))
			return false
		}
		w.record(stops, func(s *State) { s.LastExhaustive = w.Clock.Now().Unix() })
		if force {
			w.mu.Lock()
			w.forceExhaustive = false
			w.mu.Unlock()
		}
		w.log("INFO", fmt.Sprintf("Exhaustive prune of %s storage completed.", w.Target))
	}
	w.mu.Lock()
	changed := w.wakes != w.passWakes
	w.mu.Unlock()
	// A backup since this pass began needs copying first; the check waits for the next
	// idle moment.
	if check && !changed && !w.reachable(ctx, stops) {
		return false
	}
	if check && !changed {
		w.log("INFO", fmt.Sprintf("Checking %s storage.", w.Target))
		err, stopped := w.run(ctx, stops, Checking, 0, true, func() (Copy, error) {
			return w.Runner.Start("check", "-all", "-storage", w.Target, "-fossils", "-resurrect", "-stats", "-persist", "-threads", w.Upkeep.Threads)
		})
		if stopped {
			w.log("INFO", fmt.Sprintf("Check of %s storage interrupted; it runs again when the worker is next idle.", w.Target))
			return !w.stoppedSince(stops)
		}
		if err != nil {
			msg := fmt.Sprintf("Check of %s storage failed (%v). Review copies.log.", w.Target, err)
			w.record(stops, func(s *State) { s.CheckFailed, s.CheckTried = msg, w.Clock.Now().Unix() })
			w.log("ERROR", msg)
			w.raise("check:"+w.Target, notify.Failure, "Storage Check Failed", msg)
			w.checkin(false, msg)
			return true
		}
		w.checkin(true, "check passed")
		w.clear("check:"+w.Target, "Storage Check Passing", fmt.Sprintf("The check of %s storage passes again.", w.Target))
		w.record(stops, func(s *State) {
			s.LastCheck, s.CheckTried, s.CheckFailed = w.Clock.Now().Unix(), w.Clock.Now().Unix(), ""
		})
		w.log("INFO", fmt.Sprintf("Check of %s storage completed.", w.Target))
	} else {
		// A failed check stays an incident until a check passes, however far off the next
		// check is: raised each pass, it repeats on its own interval and reaches any
		// destination it missed.
		w.mu.Lock()
		failed := w.state.CheckFailed
		w.mu.Unlock()
		if failed != "" {
			w.raise("check:"+w.Target, notify.Failure, "Storage Check Failed", failed)
		}
	}
	return true
}

// record changes the state unless a stop came after the pass started.
func (w *Worker) record(stops int, f func(*State)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stops == stops {
		f(&w.state)
		w.save()
	}
}

// mirror deletes on the target the revisions local has pruned. false means the pass is
// over (failed or stopped).
func (w *Worker) mirror(ctx context.Context, stops int) bool {
	// Settled before anything can fail or is listed: an allowance armed later rests on a
	// later listing than this pass's, and waits for the next.
	allow := w.expireAllowance()
	finished := w.mirrorPass(ctx, stops, allow)
	w.retire(allow, finished)
	return finished
}

func (w *Worker) mirrorPass(ctx context.Context, stops int, allow *Allowance) bool {
	// A restore reading from the target registers its revision under this gate; held
	// from listing to the last deletion, no revision a restore reads is deleted (ADR 19).
	if w.InUseDir != "" {
		release, err := inuse.Gate(ctx, w.InUseDir, w.Target, true)
		if err != nil {
			if !w.stoppedSince(stops) {
				w.failed(stops, fmt.Errorf("mirror: %w", err))
			}
			return false
		}
		defer release()
	}
	local, err := w.Runner.Revisions(ctx, w.Primary)
	if err == nil {
		var target map[string]bool
		target, err = w.Runner.Revisions(ctx, w.Target)
		if err == nil {
			return w.applyMirror(ctx, stops, allow, local, target)
		}
	}
	if w.stoppedSince(stops) {
		return false
	}
	// Nothing is deleted without both lists.
	w.failed(stops, fmt.Errorf("mirror listing: %w", err))
	return false
}

func (w *Worker) applyMirror(ctx context.Context, stops int, allow *Allowance, local, target map[string]bool) bool {
	plan := PlanMirror(local, target, w.owns(), allow.revisions())
	if w.InUseDir != "" {
		busy, err := inuse.Read(w.InUseDir, w.Target)
		if err != nil {
			w.failed(stops, fmt.Errorf("mirror: reading revisions in use: %w", err))
			return false
		}
		w.leaveInUse(plan, busy)
	}

	var refused []string
	for id, why := range plan.Refused {
		refused = append(refused, id+" ("+why+")")
	}
	sort.Strings(refused)
	note := strings.Join(refused, ", ")
	w.mu.Lock()
	w.state.MirrorRefused = note
	w.save()
	w.mu.Unlock()
	if note != "" {
		msg := fmt.Sprintf("Mirror deletions on %s storage refused: %s. If local's retention was shortened on purpose, run 'archiver mirror --allow-large'.", w.Target, note)
		w.log("WARNING", msg)
		w.raise("mirror:"+w.Target, notify.Problem, "Mirror Refused", msg)
	} else {
		w.clear("mirror:"+w.Target, "Mirror Resumed", fmt.Sprintf("Mirroring local's retention onto %s storage proceeds again.", w.Target))
	}

	ids := make([]string, 0, len(plan.Delete))
	for id := range plan.Delete {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	ended := false
	for _, id := range ids {
		var under *Allowance
		if plan.Allowed[id] {
			under = allow
		}
		args := []string{"prune", "-storage", w.Target, "-id", id}
		var revs []string
		for _, r := range plan.Delete[id] {
			args = append(args, "-r", strconv.Itoa(r))
			revs = append(revs, strconv.Itoa(r))
		}
		w.log("INFO", fmt.Sprintf("Mirror: deleting revisions %s of %s from %s storage, as local has pruned them.", strings.Join(revs, ","), id, w.Target))
		err, stopped := w.runPrune(ctx, stops, under, "Mirror prune of "+id, args...)
		if stopped {
			return false
		}
		if errors.Is(err, errAllowanceEnded) {
			w.log("WARNING", fmt.Sprintf("Mirror: not deleting those revisions of %s from %s storage: the allowance for a large deletion ended first.", id, w.Target))
			ended = true
			continue
		}
		if err != nil {
			w.pruneFailed(stops, fmt.Errorf("mirror prune of %s: %w", id, err))
			return false
		}
	}
	// A prune also deletes the fossils of earlier ones once duplicacy's criteria are met. A
	// pass with nothing to delete runs one with no revisions selected, so they are reclaimed
	// even when retention deletes nothing for a while.
	if len(ids) == 0 {
		err, stopped := w.runPrune(ctx, stops, nil, "Fossil collection prune", "prune", "-storage", w.Target, "-threads", w.Upkeep.Threads)
		if stopped {
			return false
		}
		if err != nil {
			w.pruneFailed(stops, fmt.Errorf("fossil collection prune: %w", err))
			return false
		}
	}
	if ended {
		// The next pass refuses what is left, and says so.
		w.nudge()
		return true
	}
	w.record(stops, func(s *State) { s.LastMirror = w.Clock.Now().Unix() })
	return true
}

// PlanNow lists both storages and returns the plan a mirror pass would carry out now,
// without deleting anything.
func (w *Worker) PlanNow(ctx context.Context) (MirrorPlan, error) {
	local, target, err := w.list(ctx)
	if err != nil {
		return MirrorPlan{}, err
	}
	return PlanMirror(local, target, w.owns(), w.expireAllowance().revisions()), nil
}

// list lists both storages, for a plan made outside a pass.
func (w *Worker) list(ctx context.Context) (local, target map[string]bool, err error) {
	if err = w.Runner.Prepare(ctx); err != nil {
		return nil, nil, err
	}
	if local, err = w.Runner.Revisions(ctx, w.Primary); err != nil {
		return nil, nil, err
	}
	target, err = w.Runner.Revisions(ctx, w.Target)
	return local, target, err
}

// Describe renders a plan on one line, for `archiver mirror --dry-run`.
func (p MirrorPlan) Describe() string {
	var parts []string
	ids := make([]string, 0, len(p.Delete))
	for id := range p.Delete {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		var revs []string
		for _, r := range p.Delete[id] {
			revs = append(revs, strconv.Itoa(r))
		}
		parts = append(parts, fmt.Sprintf("delete %s revisions %s", id, strings.Join(revs, ",")))
	}
	refused := make([]string, 0, len(p.Refused))
	for id, why := range p.Refused {
		refused = append(refused, fmt.Sprintf("refuse %s (%s)", id, why))
	}
	sort.Strings(refused)
	parts = append(parts, refused...)
	if len(parts) == 0 {
		return "nothing to delete"
	}
	return strings.Join(parts, "; ")
}

// owns reports whether a snapshot ID is this deployment's; with no Own set, none is.
func (w *Worker) owns() func(string) bool {
	if w.Upkeep.Own == nil {
		return func(string) bool { return false }
	}
	ids := w.Upkeep.Own()
	return func(id string) bool { return ids[id] }
}

// leaveInUse drops from a plan the revisions a restore is reading; the next pass deletes them.
func (w *Worker) leaveInUse(plan MirrorPlan, busy *inuse.Set) {
	for id, revs := range plan.Delete {
		var keep, held []int
		for _, r := range revs {
			if busy.Has(id, r) {
				held = append(held, r)
			} else {
				keep = append(keep, r)
			}
		}
		if len(held) > 0 {
			w.log("INFO", fmt.Sprintf("Mirror: leaving revisions %s of %s on %s storage for the next pass: a restore is reading them.", joinInts(held), id, w.Target))
		}
		if len(keep) == 0 {
			delete(plan.Delete, id)
		} else {
			plan.Delete[id] = keep
		}
	}
}

func joinInts(revs []int) string {
	s := make([]string, len(revs))
	for i, r := range revs {
		s[i] = strconv.Itoa(r)
	}
	return strings.Join(s, ",")
}

// runPrune runs one mirror prune command, retrying with bounded backoff when the storage
// returns a transient error (503/500/429) so a brief storage blip does not fail the pass.
func (w *Worker) runPrune(ctx context.Context, stops int, under *Allowance, what string, args ...string) (err error, stopped bool) {
	for i := 0; ; i++ {
		err, stopped = w.run(ctx, stops, Mirroring, 0, false, func() (Copy, error) {
			// run holds w.mu here, with every wait (the copy lock, a pause) behind it.
			if under != nil && w.armed() != under {
				return nil, errAllowanceEnded
			}
			return w.Runner.Start(args...)
		})
		if stopped || err == nil || !errors.Is(err, errTransientPrune) || i >= len(PruneBackoff) {
			return err, stopped
		}
		delay := PruneBackoff[i]
		w.log("WARNING", fmt.Sprintf("%s on %s storage hit a transient error (%v); retrying in %s (%d/%d).", what, w.Target, err, delay, i+1, len(PruneBackoff)))
		select {
		case <-ctx.Done():
			return nil, true
		case <-w.Clock.After(delay):
		}
		if w.stoppedSince(stops) {
			return nil, true
		}
	}
}

// reachable probes the target before an operation on it; one that cannot be reached fails
// the pass at once, as a copy to it would after its retries.
func (w *Worker) reachable(ctx context.Context, stops int) bool {
	if w.Probe == nil {
		return true
	}
	if err := w.Probe(ctx); err != nil {
		if !w.stoppedSince(stops) {
			w.failed(stops, fmt.Errorf("cannot be reached: %w", err))
		}
		return false
	}
	return true
}
