package lockstate

import (
	"encoding/json"
	"os"
	"time"

	"github.com/SisyphusMD/archiver/internal/atomicfile"
)

// DrillResult is the last drill of one service on one storage.
type DrillResult struct {
	Seconds     float64 `json:"seconds,omitempty"`
	LastSuccess int64   `json:"last_success,omitempty"`
	At          int64   `json:"at"`
	Revision    int     `json:"revision,omitempty"`
	Files       int     `json:"files,omitempty"`
	OK          bool    `json:"ok"`
	Skipped     bool    `json:"skipped,omitempty"`
	Interrupted bool    `json:"interrupted,omitempty"`
	Message     string  `json:"message,omitempty"`
}

// DrillState is what drills remember between runs (logs/.drill-state.json).
type DrillState struct {
	Named map[string]*DrillState `json:"named,omitempty"`
	// NextStorage advances only after every pending selection passes or genuinely skips.
	NextStorage  int      `json:"next_storage,omitempty"`
	Storage      string   `json:"storage,omitempty"`
	StorageOrder []string `json:"storage_order,omitempty"`

	// Pending is saved before restoring so a killed run cannot advance past its selection.
	Pending map[string][]string `json:"pending,omitempty"`
	// Rotation is, per storage, where the next drill's services start in the sorted list.
	Rotation map[string]int `json:"rotation,omitempty"`
	// Results are the last drill of each service, by storage then service.
	Results map[string]map[string]DrillResult `json:"results,omitempty"`
	// LastRun is when the last drill ended and whether it failed; LastPass is when one last
	// ended with every service it tried restored. The healthcheck reads both (ADR 28).
	LastRun       int64 `json:"last_run,omitempty"`
	LastFailed    bool  `json:"last_failed,omitempty"`
	LastPass      int64 `json:"last_pass,omitempty"`
	LastManual    bool  `json:"last_manual,omitempty"`
	LastKilled    bool  `json:"last_killed,omitempty"`
	RetryAttempts int   `json:"retry_attempts,omitempty"`
	NextRetry     int64 `json:"next_retry,omitempty"`
	// Scheduled is when the daemon first ran with drills scheduled: the healthcheck's start
	// for "none has passed in twice the interval" until a drill has run at all.
	Scheduled int64 `json:"scheduled,omitempty"`
}

// ForDrill returns the part of the shared state owned by one schedule.
func (s *DrillState) ForDrill(name string) *DrillState {
	if name == "" {
		return s
	}
	if s.Named == nil {
		s.Named = map[string]*DrillState{}
	}
	if s.Named[name] == nil {
		s.Named[name] = &DrillState{}
	}
	return s.Named[name]
}

func (s *DrillState) HasPending() bool {
	for _, services := range s.Pending {
		if len(services) > 0 {
			return true
		}
	}
	return false
}

// PrepareRetry also covers failures written before ADR 56. A new manual failure
// must not look like one of those after a restart.
func (s *DrillState) PrepareRetry(first time.Duration) {
	if first == 0 || !s.HasPending() {
		s.RetryAttempts, s.NextRetry = 0, 0
	} else if s.NextRetry == 0 && s.LastFailed && !s.LastManual && s.LastRun > 0 {
		s.RetryAttempts, s.NextRetry = 1, s.LastRun+retrySeconds(first)
	}
}

// FinishDrill records the outcome and retry together, under the drill lock. A
// successful manual run on just one storage can leave other selections pending.
func (s *DrillState) FinishDrill(end int64, failed, scheduled bool, first time.Duration) {
	s.LastRun, s.LastFailed, s.LastManual = end, failed, !scheduled
	switch {
	case !s.HasPending() || first == 0:
		s.RetryAttempts, s.NextRetry = 0, 0
	case scheduled:
		factor := [...]int64{1, 3, 7}[min(max(s.RetryAttempts, 0), 2)]
		s.RetryAttempts++
		s.NextRetry = end + factor*retrySeconds(first)
	case failed && s.NextRetry != 0:
		s.NextRetry = max(s.NextRetry, end+retrySeconds(first))
	}
}

// State timestamps use whole seconds. Round up before multiplying so even a
// sub-second interval cannot spin, and large durations cannot wrap.
func retrySeconds(d time.Duration) int64 {
	return 1 + int64((d-1)/time.Second)
}

// ReadDrillState reads the drill state; a missing file is an empty state.
func ReadDrillState(path string) (DrillState, error) {
	var s DrillState
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

// WriteDrillState replaces the drill state atomically.
func WriteDrillState(path string, s DrillState) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(b, '\n'), 0o644)
}
