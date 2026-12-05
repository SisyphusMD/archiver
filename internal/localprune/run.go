package localprune

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SisyphusMD/archiver/internal/inuse"
	"github.com/SisyphusMD/archiver/internal/proc"
)

// Options is one local prune. Duplicacy runs in the working directory, a repository that
// knows Storage, with its secrets in the environment.
type Options struct {
	Bin        string         // duplicacy
	Storage    string         // the primary's duplicacy storage name
	Keep       []string       // the retention policy, as -keep arguments
	Calendar   Calendar       // PRUNE_CALENDAR, in place of Keep when set
	Zone       *time.Location // the calendar's dates; nil is the local zone (TZ)
	Now        time.Time      // the calendar's today; zero is now
	DryRun     bool           // say what the policy would delete, and delete nothing
	Threads    string
	Exhaustive bool
	InUseDir   string
	Out        io.Writer // duplicacy's output and this prune's own lines, for the maintenance log
	Dir        string    // the repository to run in; empty is the working directory
	Env        []string  // duplicacy's environment; nil is this process's
}

// Run prunes. It runs alongside any backup (ADR 21): duplicacy's non-exclusive prune never
// deletes an ID's newest revision, and fossils go only once every ID has backed up since.
func Run(ctx context.Context, o Options) error {
	deleted, err := o.prune(ctx)
	if err != nil || o.DryRun {
		return err
	}
	// Each prune that deletes also reclaims earlier fossils once duplicacy allows; with
	// nothing deleted, a prune selecting nothing does that, and an exhaustive one also
	// collects unreferenced chunks. Outside the gate: neither deletes a revision.
	args := []string{"prune", "-all", "-storage", o.Storage, "-threads", o.Threads}
	switch {
	case o.Exhaustive:
		args = append(args, "-exhaustive")
	case deleted:
		return nil
	}
	return o.duplicacy(ctx, o.Out, args...)
}

// prune deletes what the policy selects and nothing in use, reporting whether it deleted.
// A dry run holds the gate shared, as a reader would: it deletes nothing.
func (o Options) prune(ctx context.Context) (bool, error) {
	release, err := inuse.Gate(ctx, o.InUseDir, o.Storage, !o.DryRun)
	if err != nil {
		return false, err
	}
	defer release()
	busy, err := inuse.Read(o.InUseDir, o.Storage)
	if err != nil {
		return false, fmt.Errorf("reading revisions in use: %w", err)
	}
	planned, err := o.plan(ctx)
	if err != nil {
		return false, err
	}
	now, held := Split(planned, busy.Has)
	for _, id := range sorted(held) {
		fmt.Fprintf(o.Out, "Leaving revisions %s of %s for the next prune: a copy or restore is still reading them.\n", join(held[id]), id)
	}
	if len(now) == 0 {
		fmt.Fprintln(o.Out, "No revisions to delete under the retention policy.")
		return false, nil
	}
	if o.DryRun {
		for _, id := range sorted(now) {
			fmt.Fprintf(o.Out, "Would delete revisions %s of %s.\n", join(now[id]), id)
		}
		return false, nil
	}
	for _, id := range sorted(now) {
		args := []string{"prune", "-id", id, "-storage", o.Storage, "-threads", o.Threads}
		for _, r := range now[id] {
			args = append(args, "-r", strconv.Itoa(r))
		}
		if err := o.duplicacy(ctx, o.Out, args...); err != nil {
			return false, fmt.Errorf("pruning %s: %w", id, err)
		}
	}
	return true, nil
}

// plan is what the policy deletes: duplicacy's own -keep dry run, or the calendar's choice
// from the revisions' start times. duplicacy prints those in its own zone, so it lists in
// UTC and the calendar converts.
func (o Options) plan(ctx context.Context) (map[string][]int, error) {
	if o.Calendar == nil {
		// A preview promises to delete nothing, and PRUNE_KEEP lands on duplicacy's command
		// line after -dry-run, where -dry-run=false would win.
		if o.DryRun && !keepPairs(o.Keep) {
			return nil, fmt.Errorf("a dry run takes only -keep n:m pairs in PRUNE_KEEP (got %q)", strings.Join(o.Keep, " "))
		}
		var dry strings.Builder
		if err := o.duplicacy(ctx, &dry, append(append([]string{"prune", "-all", "-dry-run", "-storage", o.Storage}, o.Keep...), "-threads", o.Threads)...); err != nil {
			fmt.Fprint(o.Out, dry.String())
			return nil, fmt.Errorf("dry run: %w", err)
		}
		return Planned(strings.Split(dry.String(), "\n")), nil
	}
	env := o.Env
	if env == nil {
		env = os.Environ()
	}
	o.Env = append(env[:len(env):len(env)], "TZ=UTC")
	var list strings.Builder
	if err := o.duplicacy(ctx, &list, "list", "-a", "-storage", o.Storage); err != nil {
		fmt.Fprint(o.Out, list.String())
		return nil, fmt.Errorf("listing revisions: %w", err)
	}
	revs, bad := Listed(strings.Split(list.String(), "\n"))
	for _, id := range sortedSet(bad) {
		fmt.Fprintf(o.Out, "Keeping every revision of %s: the start time of one of them could not be read.\n", id)
	}
	zone, now := o.Zone, o.Now
	if zone == nil {
		zone = time.Local
	}
	if now.IsZero() {
		now = time.Now()
	}
	return o.Calendar.Plan(revs, bad, now, zone), nil
}

var keepValue = regexp.MustCompile(`^[0-9]+:[0-9]+$`)

func keepPairs(args []string) bool {
	if len(args)%2 != 0 {
		return false
	}
	for i := 0; i < len(args); i += 2 {
		if args[i] != "-keep" || !keepValue.MatchString(args[i+1]) {
			return false
		}
	}
	return true
}

func sortedSet(m map[string]bool) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (o Options) duplicacy(ctx context.Context, out io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, o.Bin, proc.NoScript(args...)...)
	cmd.Stdout, cmd.Stderr = out, out
	cmd.Dir = o.Dir
	cmd.Env = o.Env
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("duplicacy %s: %w", args[0], err)
	}
	return nil
}

func sorted(m map[string][]int) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func join(revs []int) string {
	s := make([]string, len(revs))
	for i, r := range revs {
		s[i] = strconv.Itoa(r)
	}
	return strings.Join(s, ",")
}
