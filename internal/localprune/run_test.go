package localprune

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The calendar path fails closed: a listing that fails deletes nothing, and an ID with a
// revision whose time cannot be read keeps every revision while the others are pruned.
func TestRunCalendarFailsClosed(t *testing.T) {
	for _, tc := range []struct {
		name, list, want, calls string
		fails                   bool
	}{
		{"listing fails", "echo 'ERROR storage unreachable'; exit 1", "ERROR storage unreachable", "list -a -storage local\n", true},
		{"unreadable time", `echo 'Snapshot h-bad revision 1 created at 2026-01-01 03:00'
echo 'Snapshot h-bad revision 2 created at soon'
echo 'Snapshot h-bad revision 3 created at 2026-01-03 03:00'
echo 'Snapshot h-ok revision 1 created at 2026-01-01 03:00'
echo 'Snapshot h-ok revision 2 created at 2026-01-02 03:00'`,
			"Keeping every revision of h-bad",
			"list -a -storage local\nprune -id h-ok -storage local -threads 1 -r 1\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			bin := filepath.Join(dir, "duplicacy")
			script := "#!/bin/sh\nshift\nprintf '%s\\n' \"$*\" >> \"$CALLS\"\ncase \" $* \" in *\" list \"*)\n" + tc.list + "\n;; esac\n"
			if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			err := Run(context.Background(), Options{
				Bin: bin, Storage: "local", Calendar: Calendar{{Period: "daily", N: 1, Unit: 'd'}}, Threads: "1",
				InUseDir: filepath.Join(dir, "inuse"), Out: &out, Dir: dir, Env: append(os.Environ(), "CALLS="+calls),
				Now: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC), Zone: time.UTC,
			})
			if (err != nil) != tc.fails || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("err %v, out:\n%s", err, out.String())
			}
			b, _ := os.ReadFile(calls)
			if string(b) != tc.calls {
				t.Fatalf("calls:\n%s\nwant:\n%s", b, tc.calls)
			}
		})
	}
}

// A preview runs duplicacy's dry run only with plain -keep pairs: anything else could switch
// the dry run off.
func TestRunDryRunRefusesOtherKeepArguments(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	bin := filepath.Join(dir, "duplicacy")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$CALLS\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, keep := range []string{"-keep 0:180 -dry-run=false", "-keep", "-keep 7", "-exclusive 1:1", "-keep 1:1 -keep x:1"} {
		var out strings.Builder
		err := Run(context.Background(), Options{Bin: bin, Storage: "local", Keep: strings.Fields(keep), Threads: "1", DryRun: true,
			InUseDir: filepath.Join(dir, "inuse"), Out: &out, Dir: dir, Env: append(os.Environ(), "CALLS="+calls)})
		if err == nil || !strings.Contains(err.Error(), "only -keep n:m pairs") {
			t.Errorf("%q: %v", keep, err)
		}
	}
	if _, err := os.Stat(calls); !os.IsNotExist(err) {
		t.Fatal("duplicacy ran")
	}
	var out strings.Builder
	if err := Run(context.Background(), Options{Bin: bin, Storage: "local", Keep: strings.Fields("-keep 0:180 -keep 7:7"), Threads: "1", DryRun: true,
		InUseDir: filepath.Join(dir, "inuse"), Out: &out, Dir: dir, Env: append(os.Environ(), "CALLS="+calls)}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(calls); string(b) != "-no-script prune -all -dry-run -storage local -keep 0:180 -keep 7:7 -threads 1\n" {
		t.Fatalf("calls: %s", b)
	}
}
