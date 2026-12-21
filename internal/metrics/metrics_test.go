package metrics

import (
	"strings"
	"testing"

	"github.com/SisyphusMD/archiver/internal/backuphealth"
	"github.com/SisyphusMD/archiver/internal/copier"
	"github.com/SisyphusMD/archiver/internal/lockstate"
	"github.com/SisyphusMD/archiver/internal/status"
)

func TestRender(t *testing.T) {
	s := status.Snapshot{
		BackupHealth: backuphealth.Health{State: backuphealth.Degraded},
		Services: map[string]lockstate.ServiceResult{
			"/srv/app": {LastAttempt: 200, LastSuccess: 200, Result: "success", Seconds: 12, Revision: 7, Uploaded: 4096},
			"/srv/db":  {LastAttempt: 300, Result: "failed"},
		},
		Copies:    map[string]copier.State{"offsite": {Target: "offsite", Status: copier.Pruning, Since: 120, Behind: 2, FailingSince: 100, LastSuccess: 50}},
		Drills:    map[string]map[string]lockstate.DrillResult{"local": {"app": {At: 400, OK: true}, "db": {Skipped: true}}},
		Incidents: map[string]string{"copy:offsite": `Storage "Down"`},
	}
	got := Render(s)
	for _, want := range []string{
		"# TYPE archiver_backup_health gauge\narchiver_backup_health 1\n",
		`archiver_service_last_success_timestamp_seconds{service="app",directory="/srv/app"} 200`,
		`archiver_service_last_revision{service="app",directory="/srv/app"} 7`,
		`archiver_service_last_uploaded_bytes{service="app",directory="/srv/app"} 4096`,
		`archiver_service_last_ok{service="db",directory="/srv/db"} 0`,
		`archiver_copy_behind_revisions{target="offsite"} 2`,
		`archiver_copy_failing{target="offsite"} 1`,
		`archiver_copy_busy_since_timestamp_seconds{target="offsite",activity="pruning"} 120`,
		`archiver_restore_drill_last_ok{storage="local",service="app",drill="default"} 1`,
		`archiver_incident_open{key="copy:offsite",title="Storage \"Down\""} 1`,
		"archiver_incidents_open 1\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// A time never reached is left out, a skipped drill too; HELP and TYPE once per name.
	for _, absent := range []string{`archiver_service_last_success_timestamp_seconds{service="db"`, `service="db"} 0` + "\narchiver_drill", `archiver_restore_drill_last_ok{storage="local",service="db"`} {
		if strings.Contains(got, absent) {
			t.Errorf("unexpected %q", absent)
		}
	}
	if strings.Count(got, "# TYPE archiver_service_last_ok gauge") != 1 {
		t.Error("TYPE repeated")
	}
}

func TestKitDrillMetrics(t *testing.T) {
	s := status.Snapshot{KitDrills: map[string]lockstate.KitDrillResult{"offsite": {At: 100, OK: false, Seconds: 2.5, LastSuccess: 90}}}
	got := Render(s)
	for _, want := range []string{
		`archiver_kit_drill_last_timestamp_seconds{storage="offsite"} 100`,
		`archiver_kit_drill_last_ok{storage="offsite"} 0`,
		`archiver_kit_drill_last_duration_seconds{storage="offsite"} 2.5`,
		`archiver_kit_drill_last_success_timestamp_seconds{storage="offsite"} 90`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestRestoreDrillMetrics(t *testing.T) {
	s := status.Snapshot{Drills: map[string]map[string]lockstate.DrillResult{"local": {"app": {At: 100, Seconds: 2.5, LastSuccess: 90}}}}
	got := Render(s)
	for _, sample := range []string{
		`archiver_restore_drill_last_timestamp_seconds{storage="local",service="app",drill="default"} 100`,
		`archiver_restore_drill_last_ok{storage="local",service="app",drill="default"} 0`,
		`archiver_restore_drill_last_duration_seconds{storage="local",service="app",drill="default"} 2.5`,
		`archiver_restore_drill_last_success_timestamp_seconds{storage="local",service="app",drill="default"} 90`,
	} {
		if !strings.Contains(got, sample) {
			t.Errorf("missing %s in %s", sample, got)
		}
	}
	if strings.Contains(got, "archiver_drill_last_") {
		t.Errorf("removed drill metric alias still emitted:\n%s", got)
	}
}

func TestNamedRestoreDrillMetrics(t *testing.T) {
	s := status.Snapshot{NamedDrills: map[string]*lockstate.DrillState{"GARAGE": {Results: map[string]map[string]lockstate.DrillResult{"local": {"garage": {At: 100, OK: true, Seconds: 2, LastSuccess: 100}}}}}}
	got := Render(s)
	for _, want := range []string{`archiver_restore_drill_last_ok{storage="local",service="garage",drill="GARAGE"} 1`, `archiver_restore_drill_last_duration_seconds{storage="local",service="garage",drill="GARAGE"} 2`, `archiver_restore_drill_last_success_timestamp_seconds{storage="local",service="garage",drill="GARAGE"} 100`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "archiver_drill_last_ok{") {
		t.Fatal("named drill emitted a default alias")
	}
}

func TestRecentUploadMetrics(t *testing.T) {
	render := func(recent []int64) string {
		return Render(status.Snapshot{
			Services: map[string]lockstate.ServiceResult{
				"/srv/app": {LastAttempt: 200, LastSuccess: 200, Result: "success", Recent: recent},
			},
		})
	}
	for _, tc := range []struct {
		name      string
		recent    []int64
		wantSum   string
		wantCount string
	}{
		{name: "empty", recent: nil, wantSum: "0", wantCount: "0"},
		{name: "partial", recent: []int64{100, 200, 300}, wantSum: "600", wantCount: "3"},
		{name: "full", recent: []int64{10, 20, 30, 40, 50, 60, 70}, wantSum: "280", wantCount: "7"},
		{name: "rollover", recent: []int64{20, 30, 40, 50, 60, 70, 80}, wantSum: "350", wantCount: "7"},
		{name: "identical", recent: []int64{1024, 1024, 1024, 1024}, wantSum: "4096", wantCount: "4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(tc.recent)
			wantSum := `archiver_service_recent_uploaded_bytes{service="app",directory="/srv/app"} ` + tc.wantSum + "\n"
			wantCount := `archiver_service_recent_uploads{service="app",directory="/srv/app"} ` + tc.wantCount + "\n"
			if !strings.Contains(got, wantSum) {
				t.Errorf("missing %q in:\n%s", wantSum, got)
			}
			if !strings.Contains(got, wantCount) {
				t.Errorf("missing %q in:\n%s", wantCount, got)
			}
		})
	}
}
