package copier

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SisyphusMD/archiver/internal/config"
	"github.com/SisyphusMD/archiver/internal/logging"
)

func TestPruneOutputTransient(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want bool
	}{
		{
			name: "B2 S3 fossilize ServiceUnavailable 503",
			out: "2026-12-09 12:00:00.000 INFO STORAGE_SET Storage set to s3://b2\n" +
				"2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE Failed to fossilize the chunk 1234abcd: ServiceUnavailable: \n" +
				"\tstatus code: 503, request id: req-1, host id: host-1\n",
			want: true,
		},
		{
			name: "B2 native 503 service_unavailable",
			out:  "2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE Failed to fossilize the chunk abcdef: 503 service_unavailable: please try again\n",
			want: true,
		},
		{
			name: "B2 native URL request returned 503 with empty message",
			out:  "2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE Failed to fossilize the chunk abcdef: URL request 'https://api002.backblazeb2.com/b2api/v1/b2_hide_file' returned 503 \n",
			want: true,
		},
		{
			name: "B2 native URL request returned 503 Service temporarily unavailable",
			out:  "2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE Failed to fossilize the chunk abcdef: URL request 'https://api002.backblazeb2.com/b2api/v1/b2_hide_file' returned 503 Service temporarily unavailable\n",
			want: true,
		},
		{
			name: "HTTP 500 Internal Server Error",
			out:  "2026-12-09 12:00:01.123 ERROR CHUNK_DELETE Failed to delete chunk: HTTP 500 Internal Server Error\n",
			want: true,
		},
		{
			name: "HTTP 429 Too Many Requests",
			out:  "2026-12-09 12:00:01.123 FATAL CHUNK_FOSSILIZE 429 Too Many Requests\n",
			want: true,
		},
		{
			name: "S3 SlowDown",
			out:  "2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE SlowDown: Please reduce your request rate.\n",
			want: true,
		},
		{
			name: "non-transient 403 with 503 in chunk hash",
			out:  "2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE Failed to fossilize the chunk 503abcdef0123: AccessDenied: Access Denied\n\tstatus code: 403\n",
			want: false,
		},
		{
			name: "non-transient 403 with InternalError in snapshot ID",
			out:  "2026-12-09 12:00:01.123 ERROR SNAPSHOT_DELETE Failed to delete the snapshot InternalError at revision 1: AccessDenied: Access Denied\n\tstatus code: 403\n",
			want: false,
		},
		{
			name: "non-transient permission error with ServiceUnavailable in snapshot ID",
			out:  "2026-12-09 12:00:01.123 ERROR SNAPSHOT_DELETE Failed to delete the snapshot app-ServiceUnavailable at revision 1: permission denied\n",
			want: false,
		},
		{
			name: "earlier transient WARN followed by non-transient ERROR",
			out: "2026-12-09 12:00:00.000 WARN STORAGE_RETRY ServiceUnavailable: status code: 503\n" +
				"2026-12-09 12:00:01.000 ERROR SNAPSHOT_DELETE permission denied\n",
			want: false,
		},
		{
			name: "no log headers",
			out:  "ServiceUnavailable: status code: 503\n",
			want: false,
		},
		{
			name: "large output with transient ERROR in tail",
			out: strings.Repeat("2026-12-09 12:00:00.000 INFO FOSSIL_COLLECT Fossilized chunk aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n", 150) +
				"2026-12-09 12:00:05.000 ERROR CHUNK_FOSSILIZE ServiceUnavailable: status code: 503\n",
			want: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var o pruneOutput
			if _, err := o.Write([]byte(tc.out)); err != nil {
				t.Fatal(err)
			}
			if got := o.transient(); got != tc.want {
				t.Fatalf("transient() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDuplicacyStartPruneClassification(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	bin := filepath.Join(dir, "fake-duplicacy")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$@\" > " + argsFile + "\n" +
		"printf '%s' \"$FAKE_OUT\"\n" +
		"exit \"$FAKE_EXIT\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	run := func(out string, exit string, args ...string) (string, error) {
		t.Helper()
		d := &Duplicacy{
			Bin:    bin,
			Repo:   dir,
			Env:    []string{"PATH=" + os.Getenv("PATH"), "FAKE_OUT=" + out, "FAKE_EXIT=" + exit},
			Log:    &logging.Log{Dir: dir, Basename: "copies", Stdout: io.Discard},
			Target: config.Target{Name: "b2"},
		}
		c, err := d.Start(args...)
		if err != nil {
			t.Fatal(err)
		}
		waitErr := c.Wait()
		gotArgs, _ := os.ReadFile(argsFile)
		return string(gotArgs), waitErr
	}

	transientOut := "2026-12-09 12:00:01.000 ERROR CHUNK_FOSSILIZE Failed to fossilize: ServiceUnavailable:\n\tstatus code: 503\n"
	gotArgs, err := run(transientOut, "100", "prune", "-storage", "b2", "-id", "nas-app", "-r", "1")
	if !errors.Is(err, errTransientPrune) {
		t.Fatalf("err = %v, want errTransientPrune", err)
	}
	if !strings.Contains(gotArgs, "-no-script\n-log\nprune\n") {
		t.Fatalf("args = %q, want -no-script -log prune", gotArgs)
	}

	// Non-100 exit is not classified as transient even with 503 output.
	_, err = run(transientOut, "1", "prune", "-storage", "b2", "-id", "nas-app", "-r", "1")
	if err == nil || errors.Is(err, errTransientPrune) {
		t.Fatalf("exit 1 err = %v, must not be errTransientPrune", err)
	}

	// Non-transient exit 100 is not classified as transient.
	_, err = run("2026-12-09 12:00:01.000 ERROR SNAPSHOT_DELETE AccessDenied: status code: 403\n", "100", "prune", "-storage", "b2", "-id", "nas-app", "-r", "1")
	if err == nil || errors.Is(err, errTransientPrune) {
		t.Fatalf("403 err = %v, must not be errTransientPrune", err)
	}

	// Exhaustive prune is excluded from mirror-prune retry classification.
	gotArgs, err = run(transientOut, "100", "prune", "-all", "-exhaustive", "-storage", "b2", "-threads", "4")
	if err == nil || errors.Is(err, errTransientPrune) {
		t.Fatalf("exhaustive err = %v, must not be errTransientPrune", err)
	}
	if strings.Contains(gotArgs, "-log\n") {
		t.Fatalf("exhaustive args = %q, must not pass -log", gotArgs)
	}
}

// Disposable-storage regression: a mirror prune hits a transient 503 after it has already
// deleted revision 1 and fossilized its exclusive chunk. After the in-pass retry, only the
// retained revisions and their chunks (including chunks shared with deleted revisions)
// remain restorable on the target storage.
func TestMirrorPruneRetryAfterPartialMutation(t *testing.T) {
	dir := t.TempDir()
	primaryDir := filepath.Join(dir, "primary")
	targetDir := filepath.Join(dir, "target")
	repoDir := filepath.Join(dir, "repo")
	counterFile := filepath.Join(dir, "prune-attempts")

	seed := func(store string, revs map[string]string, chunks []string) {
		t.Helper()
		snapDir := filepath.Join(store, "snapshots", "nas-app")
		chunkDir := filepath.Join(store, "chunks")
		if err := os.MkdirAll(snapDir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(chunkDir, 0o700); err != nil {
			t.Fatal(err)
		}
		for rev, refs := range revs {
			if err := os.WriteFile(filepath.Join(snapDir, rev), []byte(refs), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, ch := range chunks {
			if err := os.WriteFile(filepath.Join(chunkDir, ch), []byte("data-"+ch), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	seed(primaryDir, map[string]string{
		"3": "shared\nc3\n",
		"4": "c4\n",
		"5": "c5\n",
	}, []string{"shared", "c3", "c4", "c5"})
	seed(targetDir, map[string]string{
		"1": "shared\nc1\n",
		"2": "shared\nc2\n",
		"3": "shared\nc3\n",
		"4": "c4\n",
		"5": "c5\n",
	}, []string{"shared", "c1", "c2", "c3", "c4", "c5"})

	bin := filepath.Join(dir, "storage-duplicacy")
	script := `#!/bin/sh
set -eu
while [ $# -gt 0 ]; do
	case "$1" in
		-no-script|-log) shift ;;
		*) break ;;
	esac
done
cmd="${1:-}"
shift || true
case "$cmd" in
	init|add)
		exit 0
		;;
	list)
		storage=""
		while [ $# -gt 0 ]; do
			if [ "$1" = "-storage" ]; then
				storage="$2"
				shift 2
			else
				shift
			fi
		done
		base="$PRIMARY_DIR"
		if [ "$storage" = "offsite" ]; then
			base="$TARGET_DIR"
		fi
		for f in "$base"/snapshots/nas-app/*; do
			[ -f "$f" ] || continue
			rev="$(basename "$f")"
			printf 'Snapshot nas-app revision %s created at 2026-12-09 12:00\n' "$rev"
		done
		;;
	prune)
		n=0
		if [ -f "$COUNTER_FILE" ]; then
			n="$(cat "$COUNTER_FILE")"
		fi
		n=$((n + 1))
		printf '%d' "$n" > "$COUNTER_FILE"
		if [ "$n" -eq 1 ]; then
			# Mutate storage before failing: remove rev 1 and fossilize its exclusive chunk.
			rm -f "$TARGET_DIR/snapshots/nas-app/1"
			mv "$TARGET_DIR/chunks/c1" "$TARGET_DIR/chunks/c1.fsl"
			printf "2026-12-09 12:00:01.123 ERROR CHUNK_FOSSILIZE Failed to fossilize the chunk c2: URL request 'https://api002.backblazeb2.com/b2api/v1/b2_hide_file' returned 503 Service temporarily unavailable\n"
			exit 100
		fi
		# Retry completes the remaining deletions and fossilizes unreferenced chunks.
		while [ $# -gt 0 ]; do
			if [ "$1" = "-r" ]; then
				rm -f "$TARGET_DIR/snapshots/nas-app/$2"
				shift 2
			else
				shift
			fi
		done
		for ch in "$TARGET_DIR"/chunks/*; do
			[ -f "$ch" ] || continue
			name="$(basename "$ch")"
			case "$name" in *.fsl) continue ;; esac
			if ! grep -qx "$name" "$TARGET_DIR"/snapshots/nas-app/* 2>/dev/null; then
				mv "$ch" "$ch.fsl"
			fi
		done
		exit 0
		;;
	*)
		exit 1
		;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	d := &Duplicacy{
		Bin:        bin,
		Repo:       repoDir,
		Env:        []string{"PATH=" + os.Getenv("PATH"), "PRIMARY_DIR=" + primaryDir, "TARGET_DIR=" + targetDir, "COUNTER_FILE=" + counterFile},
		Log:        &logging.Log{Dir: dir, Basename: "copies", Stdout: io.Discard},
		Threads:    "1",
		SnapshotID: "init",
		Primary:    config.Target{Name: "local", Type: "local", Values: config.Values{"LOCAL_PATH": primaryDir}},
		Target:     config.Target{Name: "offsite", Type: "local", Values: config.Values{"LOCAL_PATH": targetDir}},
	}
	c := &fakeClock{now: t0}
	rec := &recorder{now: c.Now}
	w := New("offsite", "local", d, c, rec.events(), State{})
	w.Upkeep = Upkeep{Own: ownApp, Mirror: true, Threads: "1"}

	done := make(chan struct{})
	go func() { w.pass(w.stops, nil); close(done) }()
	waitFor(t, func() bool { return c.hasTimerAt(PruneBackoff[0]) })
	c.Advance(PruneBackoff[0])
	<-done

	gotRevs, err := d.Revisions(context.Background(), "offsite")
	if err != nil {
		t.Fatalf("Revisions(offsite): %v", err)
	}
	if fmt.Sprint(gotRevs) != fmt.Sprint(revisions("nas-app", 3, 4, 5)) {
		t.Fatalf("target revisions = %v, want 3, 4, 5", gotRevs)
	}
	for _, kept := range []string{"shared", "c3", "c4", "c5"} {
		if _, err := os.Stat(filepath.Join(targetDir, "chunks", kept)); err != nil {
			t.Fatalf("retained chunk %s missing: %v", kept, err)
		}
	}
	for _, fossil := range []string{"c1", "c2"} {
		if _, err := os.Stat(filepath.Join(targetDir, "chunks", fossil+".fsl")); err != nil {
			t.Fatalf("expected fossil %s.fsl missing: %v", fossil, err)
		}
		if _, err := os.Stat(filepath.Join(targetDir, "chunks", fossil)); !os.IsNotExist(err) {
			t.Fatalf("deleted revision chunk %s still active", fossil)
		}
	}
	s := w.State()
	if s.Status != Idle || s.LastMirror == 0 || s.FailingSince != 0 || s.PruneFailingSince != 0 {
		t.Fatalf("state %+v, want Idle with clean mirror and no failure", s)
	}
	if len(rec.titles()) != 0 {
		t.Fatalf("unexpected alerts %q", rec.titles())
	}
}
