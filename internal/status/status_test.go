package status

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SisyphusMD/archiver/internal/copier"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/lockstate"
)

func testLayout(t *testing.T) layout.Layout {
	t.Helper()
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	if err := os.MkdirAll(l.LogDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	return l
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func report(t *testing.T, l layout.Layout, now time.Time) string {
	t.Helper()
	var b strings.Builder
	if err := Write(&b, l, func(string) string { return "" }, now); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestIdle(t *testing.T) {
	got := report(t, testLayout(t), time.Unix(0, 0))
	want := "Backup health: FAILING\n  SERVICE_DIRECTORIES is not set, so nothing is backed up\nBackup: not running.\nMaintenance: not running.\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunningPausedAndStale(t *testing.T) {
	l := testLayout(t)
	me := os.Getpid()

	put(t, l.BackupLock(), fmt.Sprintf("%d service:/srv/app backup\n100 running\n", me))
	put(t, l.MaintenanceLock(), fmt.Sprintf("%d storage:local prune\n100 running\n", me))
	got := report(t, l, time.Unix(200, 0))
	for _, want := range []string{
		fmt.Sprintf("Backup: running (PID: %d, stage: backup).", me),
		fmt.Sprintf("Maintenance: running (PID: %d, stage: prune, storage:local).", me),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	put(t, l.BackupLock(), fmt.Sprintf("%d service:/srv/app backup\n100 running\n150 paused\n", me))
	if got := report(t, l, time.Unix(200, 0)); !strings.Contains(got, fmt.Sprintf("Backup: paused (PID: %d).", me)) {
		t.Errorf("paused run not reported:\n%s", got)
	}

	// A lock whose holder died is stale, not a running backup.
	put(t, l.BackupLock(), "1073741824 service:/srv/app backup\n100 running\n")
	if got := report(t, l, time.Unix(200, 0)); !strings.Contains(got, "Backup: not running.") {
		t.Errorf("stale lock reported as running:\n%s", got)
	}
}

func TestMaintenanceRecency(t *testing.T) {
	l := testLayout(t)
	now := time.Unix(1_000_000, 0)
	put(t, l.MaintenanceState(), "local 999880 996400 0\n")
	got := report(t, l, now)
	want := "Storage maintenance (last success):\n  local: check 2m ago, prune 1h ago, exhaustive never\n"
	if !strings.HasSuffix(got, want) {
		t.Errorf("got:\n%s\nwant suffix:\n%s", got, want)
	}
}

func TestAge(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	for _, c := range []struct {
		ago  int64
		want string
	}{{0, "0m ago"}, {3599, "59m ago"}, {3600, "1h ago"}, {172799, "47h ago"}, {172800, "2d ago"}} {
		if got := Age(now.Unix()-c.ago, now); got != c.want {
			t.Errorf("Age(%ds ago) = %q, want %q", c.ago, got, c.want)
		}
	}
	if got := Age(0, now); got != "never" {
		t.Errorf("Age(0) = %q", got)
	}
}

func TestKitDrillStatus(t *testing.T) {
	l := testLayout(t)
	if err := lockstate.WriteKitDrills(l.KitDrillState(), map[string]lockstate.KitDrillResult{"offsite": {At: 1700000000, OK: true, SignInRequired: true, Message: "Provider sign-in is left to a person."}}); err != nil {
		t.Fatal(err)
	}
	got := report(t, l, time.Now())
	if !strings.Contains(got, "Kit drills (last per storage)") || !strings.Contains(got, "offsite: passed") || !strings.Contains(got, "sign-in is left to a person") {
		t.Fatal(got)
	}
	snapshot := Take(l, func(string) string { return "" }, time.Now())
	if !snapshot.KitDrills["offsite"].SignInRequired {
		t.Fatal("JSON lost human sign-in note")
	}
}

// A failure's message can name any file, one called sign-in.txt too.
func TestFailedKitDrillKeepsTheSignInReminder(t *testing.T) {
	l := testLayout(t)
	if err := lockstate.WriteKitDrills(l.KitDrillState(), map[string]lockstate.KitDrillResult{"offsite": {At: 1700000000, SignInRequired: true, Message: "changed: extra/sign-in.txt"}}); err != nil {
		t.Fatal(err)
	}
	if got := report(t, l, time.Now()); !strings.Contains(got, "Provider sign-in is left to a person.") {
		t.Fatal(got)
	}
}

func TestNamedRestoreDrillStatus(t *testing.T) {
	l := testLayout(t)
	s := lockstate.DrillState{Named: map[string]*lockstate.DrillState{"GARAGE": {Results: map[string]map[string]lockstate.DrillResult{"local": {"garage": {At: 100, OK: true, Revision: 1}}}}}}
	if err := lockstate.WriteDrillState(l.DrillState(), s); err != nil {
		t.Fatal(err)
	}
	got := report(t, l, time.Unix(200, 0))
	if !strings.Contains(got, "Restore drills GARAGE") || !strings.Contains(got, "garage on local: revision 1 passed") {
		t.Fatal(got)
	}
	snapshot := Take(l, func(string) string { return "" }, time.Unix(200, 0))
	if !snapshot.NamedDrills["GARAGE"].Results["local"]["garage"].OK {
		t.Fatal("named JSON status missing")
	}
}

func TestAllowedLargeDeletionShows(t *testing.T) {
	now := time.Unix(10*86400, 0)
	s := copier.State{Status: copier.Idle, AllowLarge: &copier.Allowance{Since: now.Unix() - 300, Until: now.Unix() + 7200, Revisions: map[string][]int{"nas-app": {1, 2}}}}
	if got := describe(s, now); !strings.Contains(got, "LARGE MIRROR DELETION ALLOWED 5m ago, ends in 2h: delete nas-app revisions 1,2") {
		t.Errorf("armed: %s", got)
	}
	if got := describe(s, now.Add(2*time.Hour)); strings.Contains(got, "ALLOWED") {
		t.Errorf("expired: %s", got)
	}
}

func TestExpiredAllowanceLeavesJSON(t *testing.T) {
	l := layout.Layout{Root: t.TempDir(), Lock: t.TempDir()}
	if err := os.MkdirAll(l.LogDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (&copier.Store{Path: l.CopyWorkersState()}).Save(copier.State{Target: "offsite", AllowLarge: &copier.Allowance{Since: 100, Until: 200}}); err != nil {
		t.Fatal(err)
	}
	none := func(string) string { return "" }
	if c := Take(l, none, time.Unix(199, 0)).Copies["offsite"]; c.AllowLarge == nil {
		t.Error("an allowance in force is missing")
	}
	if c := Take(l, none, time.Unix(200, 0)).Copies["offsite"]; c.Target == "" || c.AllowLarge != nil {
		t.Errorf("expired: %+v", c)
	}
}

func TestCheckWaitsForCatchUp(t *testing.T) {
	now := time.Unix(10*86400, 0)
	old := now.Unix() - 3*86400
	copying := copier.State{Status: copier.Copying, Behind: 18, Since: old, CheckEvery: 86400, LastCheck: old}
	if got := describe(copying, now); !strings.Contains(got, "check waits for the catch-up, last 3d ago") || strings.Contains(got, "OVERDUE") {
		t.Errorf("copying: %s", got)
	}
	idle := copying
	idle.Status, idle.LastSuccess = copier.Idle, now.Unix()
	if got := describe(idle, now); !strings.Contains(got, "check OVERDUE") {
		t.Errorf("idle: %s", got)
	}
}

// A secondary maintained by its copy worker reports the worker's last check, mirror and
// exhaustive prune, not the maintenance record from before the workers took over.
func TestSecondaryMaintenanceFromWorker(t *testing.T) {
	got := withWorkerUpkeep(
		[]lockstate.Storage{{Name: "local", Check: 900, Prune: 900, Exhaustive: 800}, {Name: "offsite", Check: 100, Prune: 100, Exhaustive: 50}},
		map[string]copier.State{
			"offsite": {LastCheck: 700, LastMirror: 950, LastExhaustive: 40},
			"cold":    {LastMirror: 600},
			"new":     {},
		})
	want := fmt.Sprint([]lockstate.Storage{
		{Name: "local", Check: 900, Prune: 900, Exhaustive: 800},
		{Name: "offsite", Check: 700, Prune: 950, Exhaustive: 50},
		{Name: "cold", Prune: 600},
	})
	if fmt.Sprint(got) != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDrillsWaitingTheirTurn(t *testing.T) {
	l := testLayout(t)
	put(t, l.DrillsWaiting(), "drill:GARAGE\nkit-drill\n")
	if got := report(t, l, time.Unix(0, 0)); !strings.Contains(got, "Drills waiting their turn: drill:GARAGE, kit-drill.\n") {
		t.Errorf("got %q", got)
	}
	if got := Take(l, func(string) string { return "" }, time.Unix(0, 0)).DrillsWaiting; len(got) != 2 || got[0] != "drill:GARAGE" {
		t.Errorf("snapshot: %v", got)
	}
}

func TestDrillRetryStatus(t *testing.T) {
	l := testLayout(t)
	put(t, l.DrillState(), `{"last_run":100,"last_failed":true,"pending":{"local":["app"]},
		"named":{"DB":{"next_retry":7200,"pending":{"remote":["db"]}},
		"REMOVED":{"next_retry":9000,"pending":{"remote":["old"]}}}}`)
	vars := map[string]string{"RESTORE_DRILL_SCHEDULE": "0 0 1 * *", "RESTORE_DRILL_DB_SCHEDULE": "0 0 2 * *", "RESTORE_DRILL_RETRY": "1h"}
	get := func(k string) string { return vars[k] }
	now := time.Unix(200, 0).UTC()
	var b strings.Builder
	if err := Write(&b, l, get, now); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "default next retry: 1970-01-01T01:01:40Z") || !strings.Contains(b.String(), "DB next retry: 1970-01-01T02:00:00Z") || strings.Contains(b.String(), "REMOVED next retry") {
		t.Fatal(b.String())
	}
	b.Reset()
	if err := WriteJSON(&b, l, get, now); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `"drill_next_retry": 3700`) || !strings.Contains(b.String(), `"next_retry": 7200`) || strings.Contains(b.String(), "9000") {
		t.Fatal(b.String())
	}
	vars["RESTORE_DRILL_RETRY"] = "off"
	s := Take(l, get, now)
	if s.DrillNextRetry != 0 || s.NamedDrills["DB"].NextRetry != 0 {
		t.Fatalf("disabled retries shown: %+v", s)
	}
}
