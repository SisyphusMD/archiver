package copier

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SisyphusMD/archiver/internal/inuse"
)

func upkeepWorker(r *fakeRunner, u Upkeep) (*Worker, *fakeClock, *recorder) {
	rec := &recorder{}
	w, c := newWorker(r, rec, State{})
	w.Upkeep = u
	return w, c, rec
}

func commandsNamed(r *fakeRunner, name string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, c := range r.commands {
		if c[0] == name {
			out = append(out, strings.Join(c, " "))
		}
	}
	return out
}

func TestMirrorAfterCatchUp(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 3, 4, 5), target: revisions("nas-app", 1, 2, 3, 4)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 3, 4, 5)) {
		t.Fatalf("target now %v, want local's revisions", r.target)
	}
	if got := commandsNamed(r, "prune"); len(got) != 1 || got[0] != "prune -storage offsite -id nas-app -r 1 -r 2" {
		t.Fatalf("prunes %q", got)
	}
	if s := w.State(); s.Status != Idle || s.LastMirror == 0 {
		t.Fatalf("state %+v", s)
	}
	if strings.Contains(fmt.Sprint(r.commands), "-exclusive") || strings.Contains(fmt.Sprint(r.commands), "-keep") {
		t.Fatal("a mirror prune must never be exclusive or apply retention of its own")
	}
}

func TestMirrorRefusalReportedOnceThenOverridden(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 9, 10), target: revisions("nas-app", 1, 2, 3, 9, 10)}
	w, _, rec := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.pass(w.stops, nil)
	w.pass(w.stops, nil)
	if got := rec.titles(); len(got) != 1 || got[0] != "Mirror Refused" {
		t.Fatalf("notes %q: one alert for an unchanged refusal", got)
	}
	for _, p := range commandsNamed(r, "prune") {
		if strings.Contains(p, " -r ") {
			t.Fatalf("a refused plan deleted something: %s", p)
		}
	}
	allowLarge(t, w, 1, 2, 3)
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 9, 10)) {
		t.Fatalf("override did not apply: target %v", r.target)
	}
	if w.State().AllowLarge != nil {
		t.Fatal("the override must apply to one pass only")
	}
}

// allowLarge arms the override and checks it covers exactly revs of nas-app.
func allowLarge(t *testing.T, w *Worker, revs ...int) {
	t.Helper()
	a, err := w.AllowLarge(context.Background())
	if err != nil || a == nil || fmt.Sprint(a.Revisions) != fmt.Sprint(map[string][]int{"nas-app": revs}) {
		t.Fatalf("allowance %+v %v, want revisions %v", a, err, revs)
	}
	if s := w.State().AllowLarge; s == nil || s.Until-s.Since != int64(AllowLargeFor.Seconds()) {
		t.Fatalf("the state must show the allowance: %+v", s)
	}
}

func TestAllowLargeCoversOnlyWhatWasRefusedThen(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 7, 8, 9), target: revisions("nas-app", 1, 2, 3, 4, 7, 8, 9)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	allowLarge(t, w, 1, 2, 3, 4)
	r.mu.Lock()
	r.local = revisions("nas-app", 9) // the primary loses more, or lists wrongly
	r.mu.Unlock()
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 7, 8, 9)) {
		t.Fatalf("target %v: 7 and 8 were not on the list", r.target)
	}
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 7, 8, 9)) || w.State().MirrorRefused == "" {
		t.Fatalf("the next pass must refuse the rest: target %v, refused %q", r.target, w.State().MirrorRefused)
	}
}

func TestAllowLargeNeedsARefusal(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 2, 3, 4), target: revisions("nas-app", 1, 2, 3, 4)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	if a, err := w.AllowLarge(context.Background()); a != nil || err != nil || w.State().AllowLarge != nil {
		t.Fatalf("armed %+v %v although nothing is refused", a, err)
	}
}

// hookedRunner calls a hook before each listing outside the copy's own.
type hookedRunner struct {
	*fakeRunner
	onList func(storage string) error
}

func (r *hookedRunner) Revisions(ctx context.Context, storage string) (map[string]bool, error) {
	if r.onList != nil {
		if err := r.onList(storage); err != nil {
			return nil, err
		}
	}
	return r.fakeRunner.Revisions(ctx, storage)
}

func largeDeletion(t *testing.T) (*hookedRunner, *Worker, *fakeClock) {
	r := &hookedRunner{fakeRunner: &fakeRunner{local: revisions("nas-app", 9, 10), target: revisions("nas-app", 1, 2, 3, 9, 10)}}
	w, c, _ := upkeepWorker(r.fakeRunner, Upkeep{Own: ownApp, Mirror: true})
	w.Runner = r
	return r, w, c
}

func wantUntouched(t *testing.T, r *hookedRunner) {
	t.Helper()
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 1, 2, 3, 9, 10)) {
		t.Fatalf("deleted without an allowance in force: %v", r.target)
	}
}

// The allowance must still be in force when the deletion starts, after any pause.
func TestAllowLargeEndsDuringAPause(t *testing.T) {
	for name, end := range map[string]func(*Worker, *fakeClock){
		"expired": func(_ *Worker, c *fakeClock) { c.Advance(AllowLargeFor) },
		"cancelled": func(w *Worker, _ *fakeClock) {
			if !w.CancelAllowLarge() {
				t.Error("cancel must still find it")
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			r, w, c := largeDeletion(t)
			allowLarge(t, w, 1, 2, 3)
			listings := 0
			r.onList = func(string) error {
				if listings++; listings == 4 { // the mirror's own second listing, after the copy's two
					w.Pause()
				}
				return nil
			}
			done := make(chan struct{})
			go func() { w.pass(w.stops, nil); close(done) }()
			time.Sleep(100 * time.Millisecond)
			if !w.State().Paused {
				t.Fatal("the pass did not reach the mirror's listing")
			}
			end(w, c)
			w.Resume()
			<-done
			wantUntouched(t, r)
		})
	}
}

func TestAllowLargeUsedUpByAFailedListing(t *testing.T) {
	r, w, _ := largeDeletion(t)
	allowLarge(t, w, 1, 2, 3)
	listings := 0
	r.onList = func(string) error {
		if listings++; listings == 4 {
			return errors.New("unreachable")
		}
		return nil
	}
	w.pass(w.stops, nil)
	if w.State().AllowLarge != nil {
		t.Fatal("still armed after a mirror pass that failed to list")
	}
	r.onList = nil
	w.pass(w.stops, nil)
	wantUntouched(t, r)
}

// An allowance armed while a pass lists is for the next pass, which it must reach.
func TestAllowLargeDuringAPassWaitsForTheNext(t *testing.T) {
	r, w, _ := largeDeletion(t)
	listings := 0
	r.onList = func(string) error {
		if listings++; listings == 4 {
			allowLarge(t, w, 1, 2, 3)
		}
		return nil
	}
	w.pass(w.stops, nil)
	wantUntouched(t, r)
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 9, 10)) {
		t.Fatalf("the next pass did not use it: %v", r.target)
	}
}

func TestAllowLargeNotArmedOnceUnwanted(t *testing.T) {
	r, w, _ := largeDeletion(t)
	ctx, cancel := context.WithCancel(context.Background())
	// The last thing before arming: working out which IDs are ours.
	w.Upkeep.Own = func() map[string]bool { cancel(); return ownApp() }
	if a, err := w.AllowLarge(ctx); a != nil || err == nil || w.State().AllowLarge != nil {
		t.Errorf("armed after its command ended: %+v %v", a, err)
	}
	w.pass(w.stops, nil)
	wantUntouched(t, r)
}

// The pass ends the allowance even when it fails before listing anything.
func TestAllowLargeUsedUpByAFailedGate(t *testing.T) {
	r, w, _ := largeDeletion(t)
	allowLarge(t, w, 1, 2, 3)
	w.InUseDir = filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(w.InUseDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if w.mirror(context.Background(), w.stops) {
		t.Fatal("the gate must fail")
	}
	w.InUseDir = ""
	if w.State().AllowLarge != nil {
		t.Fatal("still armed")
	}
	w.pass(w.stops, nil)
	wantUntouched(t, r)
}

// Once a deletion was refused because the allowance had expired, a clock set back does not
// bring it to life for the next ID.
func TestAllowLargeStaysExpired(t *testing.T) {
	r, w, c := largeDeletion(t)
	a := &Allowance{Until: c.Now().Unix(), Revisions: map[string][]int{"nas-app": {1, 2, 3}}}
	w.state.AllowLarge = a
	if err, _ := w.runPrune(context.Background(), w.stops, a, "x", "prune"); !errors.Is(err, errAllowanceEnded) {
		t.Fatalf("started: %v", err)
	}
	allowLarge(t, w, 1, 2, 3)
	c.Advance(AllowLargeFor)
	if p, err := w.PlanNow(context.Background()); err != nil || len(p.Delete) != 0 {
		t.Fatalf("the dry run still counts on it: %+v %v", p, err)
	}
	c.Advance(-time.Hour)
	if w.State().AllowLarge != nil {
		t.Fatal("still there after the dry run saw it expired")
	}
	if err, _ := w.runPrune(context.Background(), w.stops, a, "x", "prune"); !errors.Is(err, errAllowanceEnded) {
		t.Fatalf("started after the clock was set back: %v", err)
	}
	wantUntouched(t, r)
}

// Status reads the saved state, so a restart must save that the allowance is gone.
func TestRestartSavesThatTheAllowanceEnded(t *testing.T) {
	_, w, c := largeDeletion(t)
	allowLarge(t, w, 1, 2, 3)
	var saved []State
	ev := w.Events
	ev.Save = func(s State) { saved = append(saved, s) }
	n := New(w.Target, w.Primary, w.Runner, c, ev, w.State())
	if len(saved) != 0 {
		t.Fatal("New must not save: the daemon may yet be refused")
	}
	done := make(chan struct{})
	close(done)
	n.Run(done)
	if len(saved) == 0 || saved[0].AllowLarge != nil {
		t.Fatalf("saved %+v", saved)
	}
}

// A failed attempt uses the override up: what a later pass finds was not what was allowed.
func TestAllowLargeUsedUpByAFailedPass(t *testing.T) {
	old := PruneBackoff
	PruneBackoff = nil
	defer func() { PruneBackoff = old }()
	r := &fakeRunner{local: revisions("nas-app", 9, 10), target: revisions("nas-app", 1, 2, 3, 9, 10), failCmd: map[string]error{"prune": errors.New("exit status 100")}}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	allowLarge(t, w, 1, 2, 3)
	w.pass(w.stops, nil)
	if w.State().AllowLarge != nil {
		t.Fatal("still armed after an attempt that failed")
	}
	r.mu.Lock()
	r.failCmd = nil
	r.mu.Unlock()
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 1, 2, 3, 9, 10)) {
		t.Fatalf("a later pass deleted without a new allowance: %v", r.target)
	}
}

func TestAllowLargeEndsUnused(t *testing.T) {
	for name, end := range map[string]func(*Worker, *fakeClock) *Worker{
		"expired": func(w *Worker, c *fakeClock) *Worker { c.Advance(AllowLargeFor); return w },
		"cancelled": func(w *Worker, _ *fakeClock) *Worker {
			if !w.CancelAllowLarge() || w.CancelAllowLarge() {
				t.Error("cancel must report the allowance once")
			}
			return w
		},
		"restarted": func(w *Worker, c *fakeClock) *Worker {
			n := New(w.Target, w.Primary, w.Runner, c, w.Events, w.State())
			n.Upkeep = w.Upkeep
			return n
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := &fakeRunner{local: revisions("nas-app", 9, 10), target: revisions("nas-app", 1, 2, 3, 9, 10)}
			w, c, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
			allowLarge(t, w, 1, 2, 3)
			w = end(w, c)
			w.pass(w.stops, nil)
			if w.State().AllowLarge != nil || fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 1, 2, 3, 9, 10)) {
				t.Fatalf("allowance %+v, target %v", w.State().AllowLarge, r.target)
			}
		})
	}
}

func TestExhaustiveOncePerInterval(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w, c, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true, Exhaustive: 30 * 24 * time.Hour})
	w.pass(w.stops, nil)
	w.pass(w.stops, nil)
	if got := exhaustives(r); got != 1 {
		t.Fatalf("%d exhaustive prunes, want one", got)
	}
	c.Advance(30*24*time.Hour - grace)
	w.pass(w.stops, nil)
	if got := exhaustives(r); got != 2 {
		t.Fatalf("%d exhaustive prunes, want a second a month later", got)
	}
	// A deployment that does not maintain the storage never prunes it.
	r2 := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w2, _, _ := upkeepWorker(r2, Upkeep{Own: ownApp, Mirror: false, Exhaustive: time.Hour, Check: time.Hour})
	w2.pass(w2.stops, nil)
	if len(commandsNamed(r2, "prune")) != 0 || len(commandsNamed(r2, "check")) != 1 {
		t.Fatalf("commands %v", r2.commands)
	}
}

func TestCheckFailureReportsWithoutBackoff(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1), failCmd: map[string]error{"check": errors.New("missing chunks")}}
	w, c, rec := upkeepWorker(r, Upkeep{Own: ownApp, Check: 24 * time.Hour})
	w.pass(w.stops, nil)
	s := w.State()
	if s.Status != Idle || s.NextRetry != 0 || s.CheckFailed == "" || s.LastCheck != 0 {
		t.Fatalf("state %+v: a failed check is reported, not retried", s)
	}
	if got := rec.titles(); len(got) != 1 || got[0] != "Storage Check Failed" {
		t.Fatalf("notes %q", got)
	}
	w.pass(w.stops, nil)
	if got := commandsNamed(r, "check"); len(got) != 1 {
		t.Fatalf("a failed check ran again at once (%d checks)", len(got))
	}
	r.mu.Lock()
	r.failCmd = nil
	r.mu.Unlock()
	c.Advance(24 * time.Hour)
	w.pass(w.stops, nil)
	if s := w.State(); s.LastCheck == 0 || s.CheckFailed != "" {
		t.Fatalf("state %+v: the failed check runs again and clears", s)
	}
	w.pass(w.stops, nil)
	if got := commandsNamed(r, "check"); len(got) != 2 {
		t.Fatalf("checks %d, want no third within the interval", len(got))
	}
}

// A mirror prune that keeps failing escalates under its own prune incident rather than
// Storage Down, and clears once prunes succeed again.
func TestFailingMirrorEscalatesPruneAlert(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 3, 4, 5), target: revisions("nas-app", 1, 2, 3, 4, 5), failCmd: map[string]error{"prune": errors.New("permission denied")}}
	w, c, rec := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	for i := 0; i < 8 && w.State().PruneDownSince == 0; i++ {
		w.pass(w.stops, nil)
		c.Advance(time.Unix(w.State().NextRetry, 0).Sub(c.Now()))
	}
	s := w.State()
	if s.PruneDownSince == 0 || s.DownSince != 0 || len(rec.titles()) == 0 || rec.titles()[0] != "Storage Prune Failing" {
		t.Fatalf("state %+v, notes %q", s, rec.titles())
	}
	r.mu.Lock()
	r.failCmd = nil
	r.mu.Unlock()
	w.pass(w.stops, nil)
	s = w.State()
	if s.PruneDownSince != 0 || s.PruneFailingSince != 0 || s.PruneError != "" {
		t.Fatalf("prune failure state not cleared: %+v", s)
	}
	if got := rec.titles(); len(got) < 2 || got[len(got)-1] != "Storage Prune Recovered" {
		t.Fatalf("notes %q, want Storage Prune Recovered", got)
	}
}

// A backup that arrives while upkeep runs puts off the check, so copying it comes first.
func TestWakeDuringUpkeepPutsOffCheck(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Check: time.Hour})
	w.mu.Lock()
	w.passWakes = w.wakes
	w.mu.Unlock()
	w.Wake()
	w.pass(w.stops, nil)
	if got := commandsNamed(r, "check"); len(got) != 0 {
		t.Fatalf("checks %q started despite a pending backup", got)
	}
}

func TestShortCheckIntervalAndNoSpin(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w, c, _ := upkeepWorker(r, Upkeep{Own: ownApp, Check: 30 * time.Minute, Exhaustive: 30 * 24 * time.Hour})
	w.pass(w.stops, nil)
	c.Advance(10 * time.Minute)
	w.pass(w.stops, nil)
	if got := commandsNamed(r, "check"); len(got) != 1 {
		t.Fatalf("checks %d: a 30m interval must not check again after 10 minutes", len(got))
	}
	w.mu.Lock()
	next := w.nextWake()
	w.mu.Unlock()
	// Not mirroring, so the exhaustive deadline is not this worker's; the next wake is the
	// check's, about 17 minutes out (30m less a tenth, less the 10m that passed).
	if next < 15*time.Minute || next > 20*time.Minute {
		t.Fatalf("next wake in %v", next)
	}
}

func ownApp() map[string]bool { return map[string]bool{"nas-app": true} }

func exhaustives(r *fakeRunner) int {
	n := 0
	for _, p := range commandsNamed(r, "prune") {
		if strings.Contains(p, "-exhaustive") {
			n++
		}
	}
	return n
}

// A pass with nothing to delete still runs a prune that selects no revisions, which
// reclaims earlier passes' fossils.
func TestEmptyMirrorPassProcessesFossils(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.pass(w.stops, nil)
	if got := commandsNamed(r, "prune"); len(got) != 1 || got[0] != "prune -storage offsite -threads " {
		t.Fatalf("prunes %q", got)
	}
}

func TestForcedExhaustive(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.pass(w.stops, nil)
	if exhaustives(r) != 0 {
		t.Fatal("exhaustive with PRUNE_EXHAUSTIVE_FREQUENCY off")
	}
	w.ForceExhaustive()
	w.pass(w.stops, nil)
	w.pass(w.stops, nil)
	if got := exhaustives(r); got != 1 {
		t.Fatalf("%d exhaustive prunes after one forced", got)
	}
}

// An upkeep request is not a change to local: a stopped worker stays stopped.
func TestUpkeepRequestKeepsStop(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 9, 10), target: revisions("nas-app", 1, 2, 3, 9)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.Stop()
	done := make(chan struct{})
	go w.Run(done)
	w.ForceExhaustive()
	allowLarge(t, w, 1, 2, 3)
	time.Sleep(200 * time.Millisecond)
	close(done)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.copies != 0 || len(r.commands) != 0 {
		t.Fatalf("a stopped worker acted on an upkeep request: %d copies, %v", r.copies, r.commands)
	}
}

// A restore reading a revision on the target keeps mirroring off it until it ends.
func TestMirrorLeavesRevisionsInUse(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 3, 4, 5), target: revisions("nas-app", 1, 2, 3, 4, 5)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.InUseDir = t.TempDir()
	h, err := inuse.Hold(w.InUseDir, "restore", []inuse.Revision{{Storage: "offsite", ID: "nas-app", Rev: 1}, {Storage: "local", ID: "nas-app", Rev: 2}})
	if err != nil {
		t.Fatal(err)
	}
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 1, 3, 4, 5)) {
		t.Fatalf("target %v: only the revision read on offsite is kept", r.target)
	}
	h.Release()
	w.pass(w.stops, nil)
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 3, 4, 5)) {
		t.Fatalf("target %v after the restore ended", r.target)
	}
}

// A copy registers the local revisions it still needs for as long as its pass runs.
func TestCopyRegistersRevisionsInUse(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1, 2, 3), target: revisions("nas-app", 1), block: true, started: make(chan *fakeCopy, 1)}
	w, _, _ := upkeepWorker(r, Upkeep{})
	w.InUseDir = t.TempDir()
	go w.pass(w.stops, nil)
	c := <-r.started
	busy, err := inuse.Read(w.InUseDir, "local")
	if err != nil || busy.Has("nas-app", 1) || !busy.Has("nas-app", 2) || !busy.Has("nas-app", 3) {
		t.Fatalf("in use during the copy: %+v %v", busy, err)
	}
	// The copy also takes revisions made after its listing, of any snapshot ID.
	if !busy.Has("nas-app", 4) || !busy.Has("nas-new", 1) {
		t.Fatalf("revisions newer than the listing not covered: %+v", busy)
	}
	close(c.release)
	for i := 0; i < 100; i++ {
		if busy, _ := inuse.Read(w.InUseDir, "local"); busy.Empty() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("still registered after the pass")
}

// listingRunner calls back while a storage is being listed.
type listingRunner struct {
	*fakeRunner
	during func(storage string)
}

func (r *listingRunner) Revisions(ctx context.Context, storage string) (map[string]bool, error) {
	revs, err := r.fakeRunner.Revisions(ctx, storage)
	r.during(storage)
	return revs, err
}

// A target can take minutes to list. A local prune that runs meanwhile still deletes the
// revisions the target already has: only what the copy has to send is ever reserved.
func TestListingTargetReservesNothingItAlreadyHas(t *testing.T) {
	r := &listingRunner{fakeRunner: &fakeRunner{local: revisions("nas-app", 1, 2, 3, 4), target: revisions("nas-app", 1, 2)}}
	w, _, _ := upkeepWorker(r.fakeRunner, Upkeep{})
	w.Runner, w.InUseDir = r, t.TempDir()
	lists := 0
	r.during = func(storage string) {
		if storage != "offsite" {
			return
		}
		lists++
		busy, err := inuse.Read(w.InUseDir, "local")
		if err != nil || busy.Has("nas-app", 1) || busy.Has("nas-app", 2) {
			t.Errorf("listing %d reserves revisions the target has: %+v %v", lists, busy, err)
		}
	}
	w.pass(w.stops, nil)
	if lists < 2 {
		t.Fatalf("target listed %d times, want before and after the copy", lists)
	}
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 1, 2, 3, 4)) {
		t.Fatalf("target %v", r.target)
	}
}

// A revision pruned between the two listings is gone from local's, so the copy neither
// waits for it nor fails over it.
func TestRevisionPrunedWhileTargetListsIsNotMissing(t *testing.T) {
	r := &listingRunner{fakeRunner: &fakeRunner{local: revisions("nas-app", 1, 2, 3), target: revisions("nas-app", 2)}}
	w, _, _ := upkeepWorker(r.fakeRunner, Upkeep{})
	w.Runner, w.InUseDir = r, t.TempDir()
	r.during = func(storage string) {
		if storage == "offsite" {
			r.mu.Lock()
			delete(r.local, "nas-app:1")
			r.mu.Unlock()
		}
	}
	w.pass(w.stops, nil)
	if s := w.State(); s.Status != Idle || s.LastError != "" {
		t.Fatalf("state %+v", s)
	}
	if r.target["nas-app:1"] || !r.target["nas-app:3"] {
		t.Fatalf("target %v", r.target)
	}
}

// A backup that lands while the target is mirroring counts at once, not when the prune
// ends: a copy-lag alert must not stay quiet for the hours a prune can take.
func TestBackupDuringPruneRaisesBehind(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1), holdCmd: "prune", held: make(chan *fakeCopy, 1)}
	w, c, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	var zeroed atomic.Bool
	w.Events.Save = func(s State) {
		if s.Behind == 0 && r.lacks("nas-app:3") && s.Since > t0.Unix() {
			zeroed.Store(true)
		}
	}
	done := make(chan struct{})
	defer close(done)
	go w.Run(done)
	prune := <-r.held
	waitFor(t, func() bool { return w.State().Status == Mirroring })
	r.mu.Lock()
	r.local["nas-app:2"], r.local["nas-app:3"] = true, true
	r.mu.Unlock()
	c.Advance(time.Minute)
	w.Wake()
	waitFor(t, func() bool { s := w.State(); return s.Behind == 2 && s.BehindSince == c.Now().Unix() })
	if s := w.State(); s.Status != Mirroring {
		t.Fatalf("status %q, want still mirroring", s.Status)
	}
	close(prune.release)
	waitFor(t, func() bool {
		s := w.State()
		return s.Status == Idle && s.Behind == 0 && s.BehindSince == 0 && !r.lacks("nas-app:3")
	})
	if zeroed.Load() {
		t.Fatal("the count dropped to 0 before the new revisions were copied")
	}
}

// Behind is not recounted for an idle worker: the wake's own pass lists at once.
func TestIdleWakeLeavesCountToPass(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1), target: revisions("nas-app", 1)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp})
	w.pass(w.stops, nil)
	r.mu.Lock()
	r.local["nas-app:2"] = true
	r.mu.Unlock()
	w.recount()
	if s := w.State(); s.Behind != 0 {
		t.Fatalf("idle worker recounted to %d", s.Behind)
	}
}

// The listing after a copy clears the count, so the upkeep that follows does not report
// the copied revisions as still behind.
func TestCopyThenUpkeepNotBehind(t *testing.T) {
	r := &fakeRunner{local: revisions("nas-app", 1, 2), target: revisions("nas-app", 1), holdCmd: "prune", held: make(chan *fakeCopy, 1)}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	go w.pass(w.stops, nil)
	prune := <-r.held
	if s := w.State(); s.Status != Mirroring || s.Behind != 0 || s.BehindSince != 0 {
		t.Fatalf("mirroring after the copy with %+v", s)
	}
	close(prune.release)
	waitFor(t, func() bool { return w.State().Status == Idle })
}

// A mirror prune that hits transient storage errors (503/500/429) retries in-place with
// bounded backoff and finishes the pass without failing or alerting.
func TestMirrorPruneRetriesTransientThenSucceeds(t *testing.T) {
	attempts := 0
	r := &fakeRunner{
		local:  revisions("nas-app", 3, 4, 5),
		target: revisions("nas-app", 1, 2, 3, 4),
		cmdHook: func(args []string) error {
			if args[0] == "prune" {
				attempts++
				if attempts <= 2 {
					return fmt.Errorf("duplicacy exited 100: %w", errTransientPrune)
				}
			}
			return nil
		},
	}
	w, c, rec := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	done := make(chan struct{})
	go func() { w.pass(w.stops, nil); close(done) }()

	for i := 0; i < 2; i++ {
		waitFor(t, func() bool { return c.hasTimerAt(PruneBackoff[i]) })
		c.Advance(PruneBackoff[i])
	}
	<-done

	if attempts != 3 {
		t.Fatalf("%d prune attempts, want 3", attempts)
	}
	if fmt.Sprint(r.target) != fmt.Sprint(revisions("nas-app", 3, 4, 5)) {
		t.Fatalf("target now %v, want local's revisions", r.target)
	}
	if s := w.State(); s.Status != Idle || s.LastMirror == 0 || s.FailingSince != 0 {
		t.Fatalf("state %+v, want idle with LastMirror set and no failure", s)
	}
	if len(rec.titles()) != 0 {
		t.Fatalf("unexpected alerts %q", rec.titles())
	}

	// Empty mirror pass (fossil collection prune) also retries transient errors.
	fossilAttempts := 0
	r.mu.Lock()
	r.cmdHook = func(args []string) error {
		if args[0] == "prune" {
			fossilAttempts++
			if fossilAttempts == 1 {
				return fmt.Errorf("duplicacy exited 100: %w", errTransientPrune)
			}
		}
		return nil
	}
	r.mu.Unlock()
	done = make(chan struct{})
	go func() { w.pass(w.stops, nil); close(done) }()
	waitFor(t, func() bool { return c.hasTimerAt(PruneBackoff[0]) })
	c.Advance(PruneBackoff[0])
	<-done
	if fossilAttempts != 2 || w.State().Status != Idle {
		t.Fatalf("fossilAttempts=%d state=%+v, want 2 attempts and Idle", fossilAttempts, w.State())
	}
}

// Once the in-pass retry budget is exhausted on transient prune errors, the pass fails
// and hands off to the worker's normal retry backoff.
func TestMirrorPruneTransientRetriesExhausted(t *testing.T) {
	attempts := 0
	r := &fakeRunner{
		local:  revisions("nas-app", 3, 4, 5),
		target: revisions("nas-app", 1, 2, 3, 4, 5),
		cmdHook: func(args []string) error {
			if args[0] == "prune" {
				attempts++
				return fmt.Errorf("duplicacy exited 100: %w", errTransientPrune)
			}
			return nil
		},
	}
	w, c, rec := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	done := make(chan struct{})
	go func() { w.pass(w.stops, nil); close(done) }()

	for _, d := range PruneBackoff {
		waitFor(t, func() bool { return c.hasTimerAt(d) })
		c.Advance(d)
	}
	<-done

	if want := 1 + len(PruneBackoff); attempts != want {
		t.Fatalf("%d prune attempts, want %d", attempts, want)
	}
	s := w.State()
	if s.Status != Retrying || s.FailingSince == 0 || s.DownSince != 0 || s.PruneFailingSince == 0 || s.PruneDownSince != 0 || !strings.Contains(s.LastError, errTransientPrune.Error()) {
		t.Fatalf("state %+v, want Retrying with transient prune error and not Down", s)
	}
	if len(rec.titles()) != 0 {
		t.Fatalf("unexpected alerts %q", rec.titles())
	}
}

// Non-transient prune errors do not burn in-pass retries.
func TestMirrorPruneNonTransientNotRetried(t *testing.T) {
	attempts := 0
	r := &fakeRunner{
		local:  revisions("nas-app", 3, 4, 5),
		target: revisions("nas-app", 1, 2, 3, 4, 5),
		cmdHook: func(args []string) error {
			if args[0] == "prune" {
				attempts++
				return errors.New("duplicacy exited 100")
			}
			return nil
		},
	}
	w, _, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	w.pass(w.stops, nil)
	if attempts != 1 || w.State().Status != Retrying {
		t.Fatalf("attempts=%d state=%+v, want 1 attempt and Retrying", attempts, w.State())
	}
}

// Stopping a worker while it waits to retry a transient mirror prune ends the pass cleanly.
func TestMirrorPruneStopDuringRetryBackoff(t *testing.T) {
	attempts := 0
	r := &fakeRunner{
		local:  revisions("nas-app", 3, 4, 5),
		target: revisions("nas-app", 1, 2, 3, 4, 5),
		cmdHook: func(args []string) error {
			if args[0] == "prune" {
				attempts++
				return fmt.Errorf("duplicacy exited 100: %w", errTransientPrune)
			}
			return nil
		},
	}
	w, c, _ := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})
	done := make(chan struct{})
	go func() { w.pass(w.stops, nil); close(done) }()
	waitFor(t, func() bool { return c.hasTimerAt(PruneBackoff[0]) })
	w.Stop()
	<-done
	if attempts != 1 || w.State().Status != Stopped || w.State().FailingSince != 0 {
		t.Fatalf("attempts=%d state=%+v, want 1 attempt and Stopped without failure", attempts, w.State())
	}
}

// Storage Down must not fire while copies keep succeeding between transient mirror prune
// errors, while persistent prune failures still escalate under their own alert until a
// prune succeeds.
func TestCopiesBetweenTransientPruneErrorsDoNotFireStorageDown(t *testing.T) {
	failPrune := true
	r := &fakeRunner{
		local:  revisions("nas-app", 3, 4, 5),
		target: revisions("nas-app", 1, 2, 3, 4),
		cmdHook: func(args []string) error {
			if args[0] == "prune" && failPrune {
				return fmt.Errorf("duplicacy exited 100: %w", errTransientPrune)
			}
			return nil
		},
	}
	w, c, rec := upkeepWorker(r, Upkeep{Own: ownApp, Mirror: true})

	runExhaustedPass := func() {
		t.Helper()
		done := make(chan struct{})
		go func() { w.pass(w.stops, nil); close(done) }()
		for _, d := range PruneBackoff {
			waitFor(t, func() bool { return c.hasTimerAt(d) })
			c.Advance(d)
		}
		<-done
	}

	// Pass 1 at t0: rev 5 copies cleanly, then mirror prune exhausts transient retries.
	runExhaustedPass()
	firstCopy := w.State().LastCopy
	if firstCopy == 0 || w.State().LastSuccess != 0 || w.State().DownSince != 0 || w.State().PruneFailingSince == 0 {
		t.Fatalf("after pass 1: state %+v", w.State())
	}

	// 20m later: new backup rev 6 copies cleanly, mirror prune exhausts retries again.
	c.Advance(20 * time.Minute)
	r.mu.Lock()
	r.local["nas-app:6"] = true
	r.mu.Unlock()
	runExhaustedPass()

	// Another 20m later (40m > DownAfter 30m): rev 7 copies cleanly, mirror prune fails again.
	c.Advance(20 * time.Minute)
	r.mu.Lock()
	r.local["nas-app:7"] = true
	r.mu.Unlock()
	runExhaustedPass()

	s := w.State()
	if s.DownSince != 0 || s.Status == Down {
		t.Fatalf("storage declared down despite succeeding copies: %+v", s)
	}
	if s.LastCopy <= firstCopy {
		t.Fatalf("LastCopy did not advance: first=%d now=%d", firstCopy, s.LastCopy)
	}
	if s.LastSuccess != 0 {
		t.Fatalf("LastSuccess advanced before catching up: %+v", s)
	}
	if s.PruneDownSince == 0 {
		t.Fatalf("persistent prune failure did not escalate: %+v", s)
	}
	if got := rec.titles(); len(got) != 1 || got[0] != "Storage Prune Failing" {
		t.Fatalf("alerts = %q, want [Storage Prune Failing]", got)
	}

	// Once prunes succeed, prune failure state and alert clear and LastSuccess advances.
	r.mu.Lock()
	failPrune = false
	r.mu.Unlock()
	w.pass(w.stops, nil)
	s = w.State()
	if s.Status != Idle || s.LastSuccess == 0 || s.PruneFailingSince != 0 || s.PruneDownSince != 0 || s.PruneError != "" {
		t.Fatalf("after recovery: state %+v", s)
	}
	if got := rec.titles(); len(got) != 2 || got[1] != "Storage Prune Recovered" {
		t.Fatalf("alerts = %q, want Storage Prune Recovered", got)
	}
}

// LastSuccess only advances in caughtUp, not when a verified copy batch still leaves newer
// revisions missing on the target.
func TestLastSuccessStaysPutUntilCaughtUp(t *testing.T) {
	r := &fakeRunner{
		local:    revisions("nas-app", 1, 2),
		target:   revisions("nas-app", 1),
		block:    true,
		noEffect: true,
		started:  make(chan *fakeCopy, 2),
	}
	w, c, _ := upkeepWorker(r, Upkeep{Own: ownApp})

	done := make(chan struct{})
	go func() { w.pass(w.stops, nil); close(done) }()

	// First copy sends rev 2; while it runs, a new backup adds rev 3.
	first := <-r.started
	c.Advance(time.Minute)
	r.mu.Lock()
	r.target["nas-app:2"] = true
	r.local["nas-app:3"] = true
	r.mu.Unlock()
	close(first.release)

	// Next listing verifies rev 2 (calling copied) while rev 3 starts copying.
	second := <-r.started
	mid := w.State()
	if mid.LastCopy == 0 {
		t.Fatalf("LastCopy not set after first verified batch: %+v", mid)
	}
	if mid.LastSuccess != 0 {
		t.Fatalf("LastSuccess advanced while rev 3 still missing: %+v", mid)
	}

	c.Advance(time.Minute)
	r.mu.Lock()
	r.target["nas-app:3"] = true
	r.mu.Unlock()
	close(second.release)
	<-done
	final := w.State()
	if final.Status != Idle || final.LastSuccess == 0 || final.LastSuccess <= mid.LastCopy {
		t.Fatalf("final state %+v, want Idle with LastSuccess after catch-up", final)
	}
}
