package localprune

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A Calendar is retention anchored to calendar dates (PRUNE_CALENDAR): each tier keeps, for
// every period of its kind that its span still reaches, the earliest revision created in
// that period; the daily tier keeps every revision of the days it reaches. Periods are the
// configured zone's: days, weeks from Monday, months, half-years from Jan 1 and Jul 1, years.
//
// The earliest revision of a period is never deleted while any tier reaches the period, and
// once no tier does, no revision of it is kept by that tier again, so pruning every night
// and pruning once after years keep the same revisions.
type Calendar []Tier

// A Tier keeps anchors of one period kind for a span; N 0 is forever.
type Tier struct {
	Period string // daily, weekly, monthly, halfyearly, yearly
	N      int
	Unit   byte // d, w, m, y
}

// A Revision is one snapshot revision and when its backup started.
type Revision struct {
	Rev     int
	Created time.Time
}

var periods = map[string]bool{"daily": true, "weekly": true, "monthly": true, "halfyearly": true, "yearly": true}

var tierSpec = regexp.MustCompile(`^([a-z]+):(?:forever|([1-9][0-9]{0,4})([dwmy]))$`)

// ParseCalendar reads "daily:7d weekly:1m monthly:6m halfyearly:2y yearly:forever". At
// least one tier is required: a calendar never means "keep nothing".
func ParseCalendar(s string) (Calendar, error) {
	var c Calendar
	seen := map[string]bool{}
	for _, f := range strings.Fields(s) {
		m := tierSpec.FindStringSubmatch(f)
		if m == nil || !periods[m[1]] {
			return nil, fmt.Errorf("%q is not a tier: use daily, weekly, monthly, halfyearly or yearly, then :<n>d, :<n>w, :<n>m, :<n>y or :forever", f)
		}
		if seen[m[1]] {
			return nil, fmt.Errorf("%s appears twice", m[1])
		}
		seen[m[1]] = true
		t := Tier{Period: m[1]}
		if m[2] != "" {
			t.N, _ = strconv.Atoi(m[2])
			t.Unit = m[3][0]
			if years := map[byte]int{'d': 365, 'w': 52, 'm': 12, 'y': 1}[t.Unit]; t.N > 100*years {
				return nil, fmt.Errorf("%s: spans longer than 100 years are spelled forever", f)
			}
		}
		c = append(c, t)
	}
	if len(c) == 0 {
		return nil, fmt.Errorf("no tiers: give at least one, such as daily:7d")
	}
	return c, nil
}

func (c Calendar) String() string {
	s := make([]string, len(c))
	for i, t := range c {
		if t.N == 0 {
			s[i] = t.Period + ":forever"
		} else {
			s[i] = fmt.Sprintf("%s:%d%c", t.Period, t.N, t.Unit)
		}
	}
	return strings.Join(s, " ")
}

var listedLine = regexp.MustCompile(`^Snapshot (\S+) revision (\d+) created at (.*)$`)

// Listed reads `duplicacy list -a` run with TZ=UTC: duplicacy prints each revision's start
// time to the minute in its own zone, and each ID's revisions in ascending order. An ID whose
// listing breaks that (a time that cannot be read, a revision repeated or out of order) is
// returned in bad, and a plan deletes nothing of it.
func Listed(lines []string) (revs map[string][]Revision, bad map[string]bool) {
	revs, bad = map[string][]Revision{}, map[string]bool{}
	for _, line := range lines {
		m := listedLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		id := m[1]
		rev, err := strconv.Atoi(m[2])
		var created time.Time
		if err == nil && len(m[3]) >= 16 {
			created, err = time.ParseInLocation("2006-01-02 15:04", m[3][:16], time.UTC)
		} else if err == nil {
			err = fmt.Errorf("no time")
		}
		if rs := revs[id]; err == nil && len(rs) > 0 && rs[len(rs)-1].Rev >= rev {
			err = fmt.Errorf("out of order")
		}
		if err != nil {
			bad[id] = true
			continue
		}
		revs[id] = append(revs[id], Revision{Rev: rev, Created: created})
	}
	return revs, bad
}

// Plan returns the revisions the calendar deletes, by snapshot ID, ascending. Each ID is
// planned on its own; an ID's highest revision always stays; an ID in bad loses nothing.
func (c Calendar) Plan(revs map[string][]Revision, bad map[string]bool, now time.Time, loc *time.Location) map[string][]int {
	out := map[string][]int{}
	for id, rs := range revs {
		if bad[id] || len(rs) == 0 {
			continue
		}
		keep := map[int]bool{}
		newest := rs[0].Rev
		for _, r := range rs {
			if r.Rev > newest {
				newest = r.Rev
			}
		}
		keep[newest] = true
		for _, t := range c {
			cut := t.cutoff(civil(now, loc))
			first := map[time.Time]Revision{}
			for _, r := range rs {
				start := periodStart(t.Period, civil(r.Created, loc))
				if t.N != 0 && !periodEnd(t.Period, start).After(cut) {
					continue // the span no longer reaches this period
				}
				if t.Period == "daily" {
					keep[r.Rev] = true
					continue
				}
				if f, ok := first[start]; !ok || r.Created.Before(f.Created) || (r.Created.Equal(f.Created) && r.Rev < f.Rev) {
					first[start] = r
				}
			}
			for _, r := range first {
				keep[r.Rev] = true
			}
		}
		for _, r := range rs {
			if !keep[r.Rev] {
				out[id] = append(out[id], r.Rev)
			}
		}
		sort.Ints(out[id])
	}
	return out
}

// civil is t's date in loc as midnight UTC: dates are counted in loc, but arithmetic on them
// never meets a DST change (some zones skip or repeat midnight itself).
func civil(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// cutoff is the date the span reaches back to from today (a civil date), in calendar terms:
// a month back from Mar 31 is Feb 28, never Mar 3.
func (t Tier) cutoff(today time.Time) time.Time {
	y, m, d := today.Date()
	switch t.Unit {
	case 'd':
		d -= t.N
	case 'w':
		d -= 7 * t.N
	case 'm', 'y':
		months := t.N
		if t.Unit == 'y' {
			months *= 12
		}
		first := time.Date(y, m-time.Month(months), 1, 0, 0, 0, 0, time.UTC)
		if last := first.AddDate(0, 1, -1).Day(); d > last {
			d = last
		}
		y, m = first.Year(), first.Month()
	}
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// periodStart and periodEnd take and give civil dates.
func periodStart(period string, t time.Time) time.Time {
	y, m, d := t.Date()
	switch period {
	case "weekly":
		d -= (int(t.Weekday()) + 6) % 7
	case "monthly":
		d = 1
	case "halfyearly":
		d, m = 1, ((m-1)/6)*6+1
	case "yearly":
		d, m = 1, 1
	}
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func periodEnd(period string, start time.Time) time.Time {
	switch period {
	case "weekly":
		return start.AddDate(0, 0, 7)
	case "monthly":
		return start.AddDate(0, 1, 0)
	case "halfyearly":
		return start.AddDate(0, 6, 0)
	case "yearly":
		return start.AddDate(1, 0, 0)
	}
	return start.AddDate(0, 0, 1)
}
