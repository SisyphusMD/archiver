package localprune

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"
	"time"
)

var la = mustZone("America/Los_Angeles")

func mustZone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// The issue's tiers: every revision for a week, Mondays for a month, the 1st for half a
// year, Jan 1 and Jul 1 for two years, Jan 1 forever.
const issuePolicy = "daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever"

func mustCalendar(t *testing.T, s string) Calendar {
	t.Helper()
	c, err := ParseCalendar(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// at is a local wall-clock time in loc.
func at(loc *time.Location, s string) time.Time {
	tm, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		panic(err)
	}
	return tm
}

func revs(id string, loc *time.Location, times ...string) map[string][]Revision {
	out := map[string][]Revision{}
	for i, s := range times {
		out[id] = append(out[id], Revision{Rev: i + 1, Created: at(loc, s)})
	}
	return out
}

// kept is what survives a plan, as local start times.
func kept(all map[string][]Revision, del map[string][]int, id string, loc *time.Location) []string {
	gone := map[int]bool{}
	for _, r := range del[id] {
		gone[r] = true
	}
	var out []string
	for _, r := range all[id] {
		if !gone[r.Rev] {
			out = append(out, r.Created.In(loc).Format("2006-01-02 15:04"))
		}
	}
	return out
}

func TestParseCalendar(t *testing.T) {
	c := mustCalendar(t, "  daily:7d   weekly:5w monthly:6m halfyearly:2y yearly:forever ")
	if got := c.String(); got != "daily:7d weekly:5w monthly:6m halfyearly:2y yearly:forever" {
		t.Fatalf("round trip: %s", got)
	}
	for _, bad := range []string{
		"", "   ", "daily", "daily:", "daily:7", "daily:0d", "daily:-1d", "daily:7x", "hourly:7d",
		"daily:7d daily:8d", "daily:7d,weekly:1m", "daily:forever:1", "daily:1.5d", "weekly:1m extra",
		"daily:99999999999999999999d", "daily:1000y",
	} {
		if _, err := ParseCalendar(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestListed(t *testing.T) {
	out := []string{
		"Storage set to /backup-store",
		"Snapshot nas-app revision 1 created at 2026-01-01 03:00 -hash",
		"Snapshot nas-app revision 2 created at 2026-01-02 03:00 ",
		"tag text: Snapshot nas-app revision 9 created at 2026-01-03 03:00",
		"Snapshot nas-rep revision 1 created at 2026-01-01 03:00",
		"Snapshot nas-rep revision 1 created at 2025-01-01 03:00",
		"Snapshot nas-ooo revision 5 created at 2026-01-01 03:00",
		"Snapshot nas-ooo revision 3 created at 2026-01-02 03:00",
		"Snapshot nas-db revision 4 created at 2026-01-01 23:59 nightly -hash",
		"Snapshot nas-bad revision 1 created at 2026-01-01 03:00",
		"Snapshot nas-bad revision 2 created at x",
		"Files: 3",
	}
	got, bad := Listed(out)
	if len(got["nas-app"]) != 2 || got["nas-app"][1].Rev != 2 || !got["nas-app"][1].Created.Equal(at(time.UTC, "2026-01-02 03:00")) {
		t.Fatalf("nas-app: %v", got["nas-app"])
	}
	if !got["nas-db"][0].Created.Equal(at(time.UTC, "2026-01-01 23:59")) {
		t.Fatalf("nas-db: %v", got["nas-db"])
	}
	if !bad["nas-bad"] || !bad["nas-rep"] || !bad["nas-ooo"] || bad["nas-app"] || bad["nas-db"] {
		t.Fatalf("bad: %v", bad)
	}
}

func TestCalendarKeepsAnchors(t *testing.T) {
	c := mustCalendar(t, issuePolicy)
	// Nightly 03:00 Los Angeles backups from 2023-12-25 to 2026-12-05.
	var times []string
	for d := at(la, "2023-12-25 03:00"); !d.After(at(la, "2026-12-05 03:00")); d = d.AddDate(0, 0, 1) {
		times = append(times, d.Format("2006-01-02 15:04"))
	}
	all := revs("h-app", la, times...)
	now := at(la, "2026-12-05 04:00")
	got := kept(all, c.Plan(all, nil, now, la), "h-app", la)
	want := []string{
		// yearly forever: 2023's earliest revision stands in for its Jan 1
		"2023-12-25 03:00", "2024-01-01 03:00", "2025-01-01 03:00",
		// halfyearly 2y: periods overlapping 2024-12-05 onward (H2 2024 included)
		"2024-07-01 03:00", "2025-07-01 03:00", "2026-01-01 03:00",
		// monthly 6m: months overlapping 2026-06-05 onward
		"2026-06-01 03:00", "2026-07-01 03:00", "2026-08-01 03:00", "2026-09-01 03:00",
		"2026-10-01 03:00", "2026-11-01 03:00", "2026-12-01 03:00",
		// weekly 1m: Mondays of weeks overlapping 2026-11-05 onward
		"2026-11-02 03:00", "2026-11-09 03:00", "2026-11-16 03:00", "2026-11-23 03:00", "2026-11-30 03:00",
		// daily 7d: 2026-11-28 onward
		"2026-11-28 03:00", "2026-11-29 03:00", "2026-11-30 03:00", "2026-12-01 03:00",
		"2026-12-02 03:00", "2026-12-03 03:00",
		"2026-12-04 03:00", "2026-12-05 03:00",
	}
	sort.Strings(want)
	want = dedupe(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("kept:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func dedupe(s []string) []string {
	var out []string
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

func TestCalendarMissedAndDoubleRuns(t *testing.T) {
	c := mustCalendar(t, "monthly:forever")
	all := revs("h-app", la,
		"2026-01-02 03:00", // Jan 1 failed: Jan 2 stands in
		"2026-01-09 03:00",
		"2026-02-01 03:00", "2026-02-01 14:00", // two on the 1st: the first stays
		"2026-03-05 03:00",
	)
	got := kept(all, c.Plan(all, nil, at(la, "2026-03-05 04:00"), la), "h-app", la)
	want := "2026-01-02 03:00 2026-02-01 03:00 2026-03-05 03:00"
	if strings.Join(got, " ") != want {
		t.Fatalf("kept %v, want %s", got, want)
	}
}

func TestCalendarDailyKeepsEveryRevision(t *testing.T) {
	c := mustCalendar(t, "daily:2d")
	all := revs("h-app", la, "2026-03-01 03:00", "2026-03-03 03:00", "2026-03-03 13:00", "2026-03-04 03:00")
	got := kept(all, c.Plan(all, nil, at(la, "2026-03-05 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2026-03-03 03:00 2026-03-03 13:00 2026-03-04 03:00" {
		t.Fatalf("kept %v", got)
	}
}

// Dates are the configured zone's: a 23:30 Los Angeles backup is that day's, though it is
// already the next day in UTC.
func TestCalendarUsesTheZonesDates(t *testing.T) {
	c := mustCalendar(t, "monthly:forever")
	all := revs("h-app", la, "2026-01-31 23:30", "2026-02-01 00:30", "2026-02-20 03:00")
	got := kept(all, c.Plan(all, nil, at(la, "2026-02-20 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2026-01-31 23:30 2026-02-01 00:30 2026-02-20 03:00" {
		t.Fatalf("kept %v", got)
	}
	// The same instants judged in UTC: 2026-02-01 07:30 UTC and 08:30 UTC share February.
	utc := map[string][]Revision{"h-app": all["h-app"]}
	got = kept(utc, c.Plan(utc, nil, at(la, "2026-02-20 04:00"), time.UTC), "h-app", time.UTC)
	if strings.Join(got, " ") != "2026-02-01 07:30 2026-02-20 11:00" {
		t.Fatalf("kept in UTC %v", got)
	}
}

// The spring-forward and fall-back days are still one date each: a window counted in
// 24-hour days would keep 2026-03-07 23:30 and drop 2026-11-01 00:30.
func TestCalendarAcrossDST(t *testing.T) {
	c := mustCalendar(t, "daily:1d")
	all := revs("h-app", la, "2026-03-07 23:30", "2026-03-08 03:30", "2026-03-09 03:00")
	got := kept(all, c.Plan(all, nil, at(la, "2026-03-09 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2026-03-08 03:30 2026-03-09 03:00" {
		t.Fatalf("spring: kept %v", got)
	}
	all = revs("h-app", la, "2026-10-31 23:30", "2026-11-01 00:30", "2026-11-02 01:30")
	got = kept(all, c.Plan(all, nil, at(la, "2026-11-02 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2026-11-01 00:30 2026-11-02 01:30" {
		t.Fatalf("fall: kept %v", got)
	}
}

// Where DST skips midnight itself (Asuncion, 2023-10-01), a period still ends on its last
// date: October's anchor stays while Oct 31 is inside the span.
func TestCalendarMidnightDST(t *testing.T) {
	asu := mustZone("America/Asuncion")
	c := mustCalendar(t, "monthly:1d")
	all := revs("h-app", asu, "2023-10-01 03:00", "2023-10-15 03:00", "2023-11-01 03:00")
	got := kept(all, c.Plan(all, nil, at(asu, "2023-11-01 04:00"), asu), "h-app", asu)
	if strings.Join(got, " ") != "2023-10-01 03:00 2023-11-01 03:00" {
		t.Fatalf("kept %v", got)
	}
}

// A month span from the 31st reaches back to the end of the shorter month, not past it.
func TestCalendarMonthSpanClamps(t *testing.T) {
	c := mustCalendar(t, "daily:1m")
	all := revs("h-app", la, "2026-02-27 03:00", "2026-02-28 03:00", "2026-03-31 03:00")
	got := kept(all, c.Plan(all, nil, at(la, "2026-03-31 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2026-02-28 03:00 2026-03-31 03:00" {
		t.Fatalf("kept %v", got)
	}
}

func TestCalendarRails(t *testing.T) {
	c := mustCalendar(t, "daily:1d")
	now := at(la, "2026-03-09 04:00")
	all := revs("h-app", la, "2026-01-01 03:00", "2026-01-02 03:00")
	// The newest revision stays even when no tier keeps it.
	if got := kept(all, c.Plan(all, nil, now, la), "h-app", la); strings.Join(got, " ") != "2026-01-02 03:00" {
		t.Fatalf("newest: kept %v", got)
	}
	// A revision numbered newest stays even when its start time is not the latest.
	skew := map[string][]Revision{"h-app": {
		{Rev: 1, Created: at(la, "2026-01-05 03:00")},
		{Rev: 2, Created: at(la, "2026-01-01 03:00")},
	}}
	if del := c.Plan(skew, nil, now, la); fmt.Sprint(del) != "map[h-app:[1]]" {
		t.Fatalf("skew: deleted %v", del)
	}
	// An ID with an unreadable revision time loses nothing.
	if del := c.Plan(all, map[string]bool{"h-app": true}, now, la); len(del) != 0 {
		t.Fatalf("unreadable: deleted %v", del)
	}
	// IDs are planned apart: one ID's anchors never stand in for another's.
	two := revs("h-a", la, "2026-03-02 03:00", "2026-03-03 03:00", "2026-03-04 03:00")
	two["h-b"] = revs("h-b", la, "2026-03-01 03:00", "2026-03-05 03:00")["h-b"]
	m := mustCalendar(t, "monthly:1y")
	if del := m.Plan(two, nil, now, la); fmt.Sprint(del) != "map[h-a:[2]]" {
		t.Fatalf("per ID: deleted %v", del)
	}
}

// Pruning every night and pruning once after years keep the same revisions, and a plan
// applied leaves nothing for the next one: the anchors never move.
func TestCalendarIsPathIndependent(t *testing.T) {
	c := mustCalendar(t, issuePolicy)
	rng := rand.New(rand.NewSource(405))
	var every []Revision
	nightly := map[string][]Revision{}
	rev := 0
	start, end := at(la, "2023-01-01 03:00"), at(la, "2026-12-05 03:00")
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		runs := 1
		switch rng.Intn(10) {
		case 0:
			runs = 0 // a failed night
		case 1:
			runs = 2 // a manual run too
		}
		for i := 0; i < runs; i++ {
			rev++
			r := Revision{Rev: rev, Created: d.Add(time.Duration(i*11) * time.Hour)}
			every = append(every, r)
			nightly["h-app"] = append(nightly["h-app"], r)
		}
		now := d.Add(time.Hour)
		nightly = apply(nightly, c.Plan(nightly, nil, now, la))
	}
	now := end.Add(time.Hour)
	once := map[string][]Revision{"h-app": every}
	once = apply(once, c.Plan(once, nil, now, la))
	if a, b := fmt.Sprint(nightly), fmt.Sprint(once); a != b {
		t.Fatalf("nightly prunes kept\n%s\none prune kept\n%s", a, b)
	}
	if del := c.Plan(once, nil, now, la); len(del) != 0 {
		t.Fatalf("a second plan deletes more: %v", del)
	}
}

// An age-thinned history keeps, in each period, the earliest revision it still has.
func TestCalendarFromAgeBasedHistory(t *testing.T) {
	c := mustCalendar(t, "monthly:forever halfyearly:forever")
	all := revs("h-app", la, "2025-01-20 03:00", "2025-02-19 03:00", "2025-03-21 03:00", "2025-07-19 03:00", "2025-08-18 03:00")
	got := kept(all, c.Plan(all, nil, at(la, "2026-12-05 04:00"), la), "h-app", la)
	if len(got) != 5 {
		t.Fatalf("one revision a month must all stay, kept %v", got)
	}
	y := mustCalendar(t, "halfyearly:forever")
	got = kept(all, y.Plan(all, nil, at(la, "2026-12-05 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2025-01-20 03:00 2025-07-19 03:00 2025-08-18 03:00" {
		t.Fatalf("halfyearly kept %v", got)
	}
}

func apply(all map[string][]Revision, del map[string][]int) map[string][]Revision {
	out := map[string][]Revision{}
	for id, rs := range all {
		gone := map[int]bool{}
		for _, r := range del[id] {
			gone[r] = true
		}
		for _, r := range rs {
			if !gone[r.Rev] {
				out[id] = append(out[id], r)
			}
		}
	}
	return out
}

func TestCalendarWeekAndYearSpans(t *testing.T) {
	c := mustCalendar(t, "weekly:2w yearly:1y")
	all := revs("h-app", la,
		"2023-06-05 03:00",                     // 2023's first: its year ends before the span's 2024-03-12
		"2025-01-06 03:00",                     // 2025's first
		"2025-02-17 03:00", "2025-02-18 03:00", // a week ending before the span's 2025-02-26
		"2025-02-24 03:00", "2025-02-25 03:00", // a week the span reaches
		"2025-03-09 03:00",
	)
	got := kept(all, c.Plan(all, nil, at(la, "2025-03-12 04:00"), la), "h-app", la)
	if strings.Join(got, " ") != "2025-01-06 03:00 2025-02-24 03:00 2025-03-09 03:00" {
		t.Fatalf("kept %v", got)
	}
}
