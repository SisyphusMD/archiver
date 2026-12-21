// Package metrics renders what status knows as Prometheus metrics (ADR 35): a textfile in
// the logs volume for node-exporter's textfile collector, and the same on /metrics when
// METRICS_PORT asks for it.
package metrics

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/SisyphusMD/archiver/internal/backuphealth"
	"github.com/SisyphusMD/archiver/internal/copier"
	"github.com/SisyphusMD/archiver/internal/hostguard"
	"github.com/SisyphusMD/archiver/internal/layout"
	"github.com/SisyphusMD/archiver/internal/lockstate"
	"github.com/SisyphusMD/archiver/internal/status"
)

type writer struct {
	b    strings.Builder
	seen map[string]bool
}

// gauge writes one sample, with its HELP and TYPE the first time the name appears.
func (w *writer) gauge(name, help string, value float64, labels ...string) {
	if !w.seen[name] {
		w.seen[name] = true
		fmt.Fprintf(&w.b, "# HELP %s %s\n# TYPE %s gauge\n", name, help, name)
	}
	w.b.WriteString(name)
	if len(labels) > 0 {
		w.b.WriteByte('{')
		for i := 0; i+1 < len(labels); i += 2 {
			if i > 0 {
				w.b.WriteByte(',')
			}
			fmt.Fprintf(&w.b, `%s="%s"`, labels[i], escape(labels[i+1]))
		}
		w.b.WriteByte('}')
	}
	fmt.Fprintf(&w.b, " %g\n", value)
}

func escape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s)
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Render is the snapshot in Prometheus text format. Timestamps are Unix seconds; a time
// never reached is left out rather than written as 0.
func Render(s status.Snapshot) string {
	w := &writer{seen: map[string]bool{}}
	w.gauge("archiver_backup_health", "Backup health (ADR 32): 0 OK, 1 DEGRADED, 2 FAILING.", float64(backuphealth.Health{State: s.BackupHealth.State}.ExitCode()))
	for _, run := range []struct {
		name string
		r    status.Run
	}{{"backup", s.Backup}, {"maintenance", s.Maintenance}, {"drill", s.Drill}} {
		w.gauge("archiver_running", "Whether a run of this kind is in progress.", b2f(run.r.Running), "run", run.name)
	}
	for _, dir := range sortedKeys(s.Services) {
		r := s.Services[dir]
		l := []string{"service", filepath.Base(dir), "directory", dir}
		if r.LastSuccess != 0 {
			w.gauge("archiver_service_last_success_timestamp_seconds", "When the service last backed up to the primary.", float64(r.LastSuccess), l...)
		}
		w.gauge("archiver_service_last_attempt_timestamp_seconds", "When the service's last backup ended.", float64(r.LastAttempt), l...)
		w.gauge("archiver_service_last_duration_seconds", "How long the service's last backup took.", float64(r.Seconds), l...)
		w.gauge("archiver_service_last_ok", "Whether the service's last backup succeeded.", b2f(r.Result == "success"), l...)
		if r.Revision != 0 {
			w.gauge("archiver_service_last_revision", "The revision the service's last successful backup made.", float64(r.Revision), l...)
		}
		w.gauge("archiver_service_last_uploaded_bytes", "Bytes the service's last successful backup uploaded.", float64(r.Uploaded), l...)
		var recentSum int64
		for _, n := range r.Recent {
			recentSum += n
		}
		w.gauge("archiver_service_recent_uploaded_bytes", "Bytes the service's recent successful backups uploaded.", float64(recentSum), l...)
		w.gauge("archiver_service_recent_uploads", "How many recent successful backups are in the service's upload history.", float64(len(r.Recent)), l...)
	}
	for _, name := range sortedKeys(s.Copies) {
		c := s.Copies[name]
		l := []string{"target", name}
		w.gauge("archiver_copy_behind_revisions", "Revisions the secondary is behind the primary.", float64(c.Behind), l...)
		w.gauge("archiver_copy_failing", "Whether copies to the secondary are failing (retrying or down).", b2f(c.FailingSince != 0 || c.Status == copier.Retrying || c.Status == copier.Down), l...)
		w.gauge("archiver_copy_held", "Whether the secondary's copy worker waits for its copy window.", b2f(c.HeldUntil != 0), l...)
		switch c.Status {
		case copier.Copying, copier.Mirroring, copier.Pruning, copier.Checking:
			w.gauge("archiver_copy_busy_since_timestamp_seconds", "When the secondary's current copy, mirror, prune or check started.", float64(c.Since), append(l, "activity", c.Status)...)
		}
		if c.LastSuccess != 0 {
			w.gauge("archiver_copy_last_success_timestamp_seconds", "When the secondary last caught up.", float64(c.LastSuccess), l...)
		}
		if c.LastCheck != 0 {
			w.gauge("archiver_copy_last_check_timestamp_seconds", "When the secondary's check last passed.", float64(c.LastCheck), l...)
		}
	}
	for _, st := range s.Storages {
		l := []string{"storage", st.Name}
		if st.Check != 0 {
			w.gauge("archiver_storage_last_check_timestamp_seconds", "When maintenance last checked the storage successfully.", float64(st.Check), l...)
		}
		if st.Prune != 0 {
			w.gauge("archiver_storage_last_prune_timestamp_seconds", "When maintenance last pruned the storage successfully.", float64(st.Prune), l...)
		}
	}
	writeRestoreDrills(w, "default", s.Drills)
	for _, name := range sortedKeys(s.NamedDrills) {
		if s.NamedDrills[name] != nil {
			writeRestoreDrills(w, name, s.NamedDrills[name].Results)
		}
	}

	for _, storage := range sortedKeys(s.DeepChecks) {
		r := s.DeepChecks[storage]
		l := []string{"storage", storage}
		w.gauge("archiver_deep_check_last_timestamp_seconds", "When the last deep check started.", float64(r.At), l...)
		w.gauge("archiver_deep_check_last_ok", "Whether the last deep check passed.", b2f(r.OK), l...)
		w.gauge("archiver_deep_check_last_duration_seconds", "How long the last deep check took.", r.Seconds, l...)
		if r.LastSuccess != 0 {
			w.gauge("archiver_deep_check_last_success_timestamp_seconds", "When the last deep check passed.", float64(r.LastSuccess), l...)
		}
	}

	for _, storage := range sortedKeys(s.KitDrills) {
		r := s.KitDrills[storage]
		labels := []string{"storage", storage}
		w.gauge("archiver_kit_drill_last_timestamp_seconds", "When the last kit drill started.", float64(r.At), labels...)
		w.gauge("archiver_kit_drill_last_ok", "Whether the last kit drill passed.", b2f(r.OK), labels...)
		w.gauge("archiver_kit_drill_last_duration_seconds", "How long the last kit drill took.", r.Seconds, labels...)
		if r.LastSuccess != 0 {
			w.gauge("archiver_kit_drill_last_success_timestamp_seconds", "When the last kit drill passed.", float64(r.LastSuccess), labels...)
		}
	}
	w.gauge("archiver_incidents_open", "Open incidents (ADR 36): failures and problems not yet cleared.", float64(len(s.Incidents)))
	for _, k := range sortedKeys(s.Incidents) {
		w.gauge("archiver_incident_open", "An open incident, by key.", 1, "key", k, "title", s.Incidents[k])
	}
	return w.b.String()
}

// WriteFile writes the metrics to the textfile atomically, as node-exporter requires.
func WriteFile(l layout.Layout, getenv func(string) string, now time.Time) error {
	path := l.MetricsFile()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".archiver.prom-")
	if err != nil {
		return err
	}
	_, werr := tmp.WriteString(Render(status.Take(l, getenv, now)))
	if cerr := tmp.Close(); werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		return fmt.Errorf("writing %s: %v %v", path, werr, cerr)
	}
	_ = os.Chmod(tmp.Name(), 0o644) //nolint:gosec // G302: deliberate mode: owner-only, or a log or lock that is not secret
	return os.Rename(tmp.Name(), path)
}

// Keep rewrites the textfile every interval until ctx ends: the copy workers' state
// changes between runs.
func Keep(ctx context.Context, l layout.Layout, getenv func(string) string, every time.Duration, logf func(error)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if err := WriteFile(l, getenv, time.Now()); err != nil && logf != nil {
			logf(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Serve serves /metrics on port until ctx ends, rendered fresh for each request.
func Serve(ctx context.Context, port string, l layout.Layout, getenv func(string) string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		fmt.Fprint(w, Render(status.Take(l, getenv, time.Now())))
	})
	srv := &http.Server{Handler: hostguard.Guard(mux, hostguard.Allowed(getenv("WEB_ALLOWED_HOSTS"))), ReadHeaderTimeout: 10 * time.Second}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	return nil
}

func writeRestoreDrills(w *writer, name string, results map[string]map[string]lockstate.DrillResult) {
	for _, storage := range sortedKeys(results) {
		for _, svc := range sortedKeys(results[storage]) {
			d := results[storage][svc]
			if d.Skipped {
				continue
			}
			l := []string{"storage", storage, "service", svc, "drill", name}
			w.gauge("archiver_restore_drill_last_timestamp_seconds", "When the last restore drill started.", float64(d.At), l...)
			w.gauge("archiver_restore_drill_last_ok", "Whether the last restore drill passed.", b2f(d.OK), l...)
			w.gauge("archiver_restore_drill_last_duration_seconds", "How long the last restore drill took.", d.Seconds, l...)
			if d.LastSuccess != 0 {
				w.gauge("archiver_restore_drill_last_success_timestamp_seconds", "When the last restore drill passed.", float64(d.LastSuccess), l...)
			}
		}
	}

}
