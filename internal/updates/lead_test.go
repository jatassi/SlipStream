package updates_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
)

var (
	v250 = semver.MustParse("2.5.0")
	v251 = semver.MustParse("2.5.1")
	v252 = semver.MustParse("2.5.2")
	// now is Nov 29 at 10:00, and the window opens at 4:00.
	now     = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	tonight = time.Date(2026, 11, 30, 4, 0, 0, 0, time.UTC)
)

func on(v string, names ...string) []updates.NodeFacts {
	out := make([]updates.NodeFacts, len(names))
	for i, name := range names {
		out[i] = updates.NodeFacts{Name: name, Self: i == 0, Build: &updates.Build{Version: "v" + v}, Want: semver.MustParse(v)}
	}
	return out
}

// jackson is the Controller home and two Workers on 2.5.0, installing
// automatically with the 24 hour wait, nothing found yet.
func jackson() updates.LeadFacts {
	return updates.LeadFacts{
		Self:       updates.SelfOf(buildinfo.Stamp{Version: "v2.5.0"}, true),
		Install:    install.MSI,
		Settings:   updates.Settings{Install: updates.InstallAutomatic, Versions: updates.VersionsStable, Wait: 24 * time.Hour},
		Nodes:      on("2.5.0", "home", "vps-relay", "den"),
		Rows:       []updates.Row{updates.UpToDate{}, updates.UpToDate{}, updates.UpToDate{}},
		NextWindow: tonight,
		WindowDays: 1,
		Known:      []updates.Known{{Version: v250}, {Version: v251}, {Version: v252}},
		Now:        now,
	}
}

func found(v semver.Version, published time.Time) *updates.Candidate {
	return &updates.Candidate{Known: updates.Known{Version: v, Published: published}}
}

func TestTheLeadFollowsTheFacts(t *testing.T) {
	longAgo := now.Add(-72 * time.Hour)
	installs := []updates.LeadAction{updates.UpdateNow, updates.CheckNow}
	rows := []struct {
		name     string
		facts    func(f *updates.LeadFacts)
		want     updates.LeadState
		actions  []updates.LeadAction
		whatsNew []semver.Version
	}{
		{
			name: "a development build, whatever else stands",
			facts: func(f *updates.LeadFacts) {
				f.Self = updates.SelfOf(buildinfo.Stamp{Version: "dev"}, true)
				f.Candidate = found(v251, longAgo)
				f.Run = &updates.RunView{From: v250, To: v251, Cause: lifecycle.CauseNow}
			},
			want: updates.Development{},
		},
		{
			name: "the Controller finishing jobs, cancelable",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.Run = &updates.RunView{From: v250, To: v251, Cause: lifecycle.CauseNow, Steps: []updates.Stepped{
					{Step: updates.StepPreflight, At: now}, {Step: updates.StepDownload, At: now}, {Step: updates.StepFinishingJobs, At: now},
				}}
			},
			want:    updates.Updating{Node: "home", To: v251, Others: 0},
			actions: []updates.LeadAction{updates.CancelUpdate},
		},
		{
			name: "the Controller past its swap",
			facts: func(f *updates.LeadFacts) {
				f.Run = &updates.RunView{From: v250, To: v251, Cause: lifecycle.CauseWindow, Steps: []updates.Stepped{
					{Step: updates.StepFinishingJobs, At: now}, {Step: updates.StepRestart, At: now},
				}}
			},
			want: updates.Updating{Node: "home", To: v251, Others: 0},
		},
		{
			name: "a manual rollback finishing jobs",
			facts: func(f *updates.LeadFacts) {
				f.Run = &updates.RunView{From: v250, To: semver.MustParse("2.4.0"), Cause: lifecycle.CauseRollback, Steps: []updates.Stepped{{Step: updates.StepFinishingJobs, At: now}}}
			},
			want:    updates.RollingBack{To: semver.MustParse("2.4.0")},
			actions: []updates.LeadAction{updates.CancelUpdate},
		},
		{
			name: "the Controller passed and vps-relay is fetching",
			facts: func(f *updates.LeadFacts) {
				f.Self = updates.SelfOf(buildinfo.Stamp{Version: "v2.5.1"}, true)
				f.Nodes = on("2.5.1", "home", "vps-relay", "den")
				f.Nodes[1].Build.Version = "v2.5.0"
				f.Rows[1] = updates.Downloading{Version: v251, Percent: 42}
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseWindow, Ended: now}
			},
			want:     updates.Updating{Node: "vps-relay", To: v251, Others: 2},
			whatsNew: []semver.Version{v251},
		},
		{
			name: "Workers following a manual rollback down",
			facts: func(f *updates.LeadFacts) {
				f.Rows[2] = updates.Restarting{}
				f.Latest = &updates.RunRow{From: v251, To: v250, Cause: lifecycle.CauseRollback, Reason: lifecycle.ByAdmin, Ended: now}
			},
			want: updates.RollingBack{To: v250},
		},
		{
			name: "the start-up check of the newest version failed",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.Candidate.Skipped = true
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseWindow, Reason: lifecycle.TrialFailed, Ended: now}
			},
			want:    updates.RolledBackAuto{Failed: v251, Back: v250},
			actions: installs,
		},
		{
			name: "a newer version since the failed check",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v252, longAgo)
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseWindow, Reason: lifecycle.TrialFailed, Ended: now}
			},
			want:    updates.DueTonight{Version: v252, At: tonight},
			actions: installs,
		},
		{
			name: "a version whose new binary never started isn't skipped",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseWindow, Reason: lifecycle.NotStarted, Ended: now}
			},
			want:    updates.DueTonight{Version: v251, At: tonight},
			actions: installs,
		},
		{
			name: "a Docker Worker to pull by hand, Roll back offered",
			facts: func(f *updates.LeadFacts) {
				f.Nodes[2].Want = v251
				f.Rows[2] = updates.Manual{Pull: "ghcr.io/jatassi/slipstream:2.5.1"}
				f.Candidate = found(v252, longAgo)
				f.Back = &v250
			},
			want:    updates.NeedsAdmin{Node: "den", Version: v251, Pull: "ghcr.io/jatassi/slipstream:2.5.1"},
			actions: []updates.LeadAction{updates.RollBackNow, updates.CheckNow},
		},
		{
			name: "a Docker Worker to pull by hand after an install lists what it installed",
			facts: func(f *updates.LeadFacts) {
				f.Self = updates.SelfOf(buildinfo.Stamp{Version: "v2.5.1"}, true)
				f.Nodes = on("2.5.1", "home", "vps-relay", "den")
				f.Nodes[2].Build.Version = "v2.5.0"
				f.Rows[2] = updates.Manual{Pull: "ghcr.io/jatassi/slipstream:2.5.1"}
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseNow, Ended: now.Add(-3 * time.Hour)}
				f.Back = &v250
			},
			want:     updates.NeedsAdmin{Node: "den", Version: v251, Pull: "ghcr.io/jatassi/slipstream:2.5.1"},
			actions:  []updates.LeadAction{updates.RollBackNow, updates.CheckNow},
			whatsNew: []semver.Version{v251},
		},
		{
			name: "a Docker Controller never reads the window",
			facts: func(f *updates.LeadFacts) {
				f.Install = install.Docker
				f.Candidate = found(v251, now)
				f.Reconciling = true
			},
			want:    updates.DockerController{Version: v251, Pull: "ghcr.io/jatassi/slipstream:2.5.1"},
			actions: []updates.LeadAction{updates.CheckNow},
		},
		{
			name: "the candidate's preflight is short of space",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.Space = &updates.Shortfall{Version: v251, Bytes: 1_200_000_000, Folder: "C:\\Users\\jacks\\AppData\\Local\\SlipStream2", At: now}
				f.Reconciling = true
			},
			want:    updates.SpaceShort{Version: v251, Bytes: 1_200_000_000, Next: tonight},
			actions: installs,
		},
		{
			name: "a shortfall for an older version",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v252, longAgo)
				f.Space = &updates.Shortfall{Version: v251, Bytes: 1, Folder: "/srv", At: now}
			},
			want:    updates.DueTonight{Version: v252, At: tonight},
			actions: installs,
		},
		{
			name: "Reconciling holds it",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, now)
				f.Reconciling = true
				f.Converting = []updates.NodeName{"den"}
			},
			want:    updates.HeldByReconciling{Version: v251},
			actions: installs,
		},
		{
			name: "a Conversion on den holds its one window",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, now)
				f.Converting = []updates.NodeName{"den"}
			},
			want:    updates.HeldByConversion{Version: v251, Node: "den", Next: tonight},
			actions: installs,
		},
		{
			name: "a version that already held a window installs past a Conversion",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				held := now.Add(-24 * time.Hour)
				f.Candidate.HeldAt = &held
				f.Converting = []updates.NodeName{"den"}
			},
			want:    updates.DueTonight{Version: v251, At: tonight},
			actions: installs,
		},
		{
			name:    "published 6 hours ago, with the 24 hour wait",
			facts:   func(f *updates.LeadFacts) { f.Candidate = found(v251, now.Add(-6*time.Hour)) },
			want:    updates.HeldByWait{Version: v251, InstallsAt: tonight, Wait: 24 * time.Hour},
			actions: installs,
		},
		{
			name: "a 3 day wait installs in the first window after it",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, now.Add(-6*time.Hour))
				f.Settings.Wait = 72 * time.Hour
			},
			want:    updates.HeldByWait{Version: v251, InstallsAt: time.Date(2026, 12, 2, 4, 0, 0, 0, time.UTC), Wait: 72 * time.Hour},
			actions: installs,
		},
		{
			name: "a weekly window after a 3 day wait",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, now.Add(-6*time.Hour))
				f.Settings.Wait = 72 * time.Hour
				f.WindowDays = 7
			},
			want:    updates.HeldByWait{Version: v251, InstallsAt: time.Date(2026, 12, 7, 4, 0, 0, 0, time.UTC), Wait: 72 * time.Hour},
			actions: installs,
		},
		{
			name:    "the wait is over",
			facts:   func(f *updates.LeadFacts) { f.Candidate = found(v251, longAgo) },
			want:    updates.DueTonight{Version: v251, At: tonight},
			actions: installs,
		},
		{
			name: "the window is open now",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.NextWindow = time.Time{}
			},
			want:    updates.DueTonight{Version: v251, At: now},
			actions: installs,
		},
		{
			name: "only tell me",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, now)
				f.Settings.Install = updates.InstallTell
				f.Reconciling = true
			},
			want:    updates.OnlyTellMe{Version: v251},
			actions: installs,
		},
		{
			name: "a version rolled back from installs only by Update now",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.Candidate.Skipped = true
				f.Reconciling = true
			},
			want:    updates.Skipped{Version: v251},
			actions: installs,
		},
		{
			name: "a skipped version with only tell me",
			facts: func(f *updates.LeadFacts) {
				f.Candidate = found(v251, longAgo)
				f.Candidate.Skipped = true
				f.Settings.Install = updates.InstallTell
			},
			want:    updates.OnlyTellMe{Version: v251},
			actions: installs,
		},
		{
			name: "updated 3 hours ago, Roll back offered",
			facts: func(f *updates.LeadFacts) {
				f.Self = updates.SelfOf(buildinfo.Stamp{Version: "v2.5.1"}, true)
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseWindow, Ended: now.Add(-3 * time.Hour)}
				f.Back = &v250
			},
			want:     updates.UpdatedToday{To: v251, At: now.Add(-3 * time.Hour), Back: &v250},
			actions:  []updates.LeadAction{updates.RollBackNow, updates.CheckNow},
			whatsNew: []semver.Version{v251},
		},
		{
			name: "updated 3 hours ago, Roll back not offered",
			facts: func(f *updates.LeadFacts) {
				f.Self = updates.SelfOf(buildinfo.Stamp{Version: "v2.5.1"}, true)
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseNow, Ended: now.Add(-3 * time.Hour)}
			},
			want:     updates.UpdatedToday{To: v251, At: now.Add(-3 * time.Hour)},
			actions:  []updates.LeadAction{updates.CheckNow},
			whatsNew: []semver.Version{v251},
		},
		{
			name: "updated over a day ago",
			facts: func(f *updates.LeadFacts) {
				f.Self = updates.SelfOf(buildinfo.Stamp{Version: "v2.5.1"}, true)
				f.Nodes = on("2.5.1", "home", "vps-relay", "den")
				f.Latest = &updates.RunRow{From: v250, To: v251, Cause: lifecycle.CauseWindow, Ended: now.Add(-25 * time.Hour)}
				f.Back = &v250
			},
			want:    updates.AllUpToDate{Version: v251, Nodes: 3},
			actions: []updates.LeadAction{updates.RollBackNow, updates.CheckNow},
		},
		{
			name: "the check failing since its last success",
			facts: func(f *updates.LeadFacts) {
				f.Check = updates.FeedState{LastOK: now.Add(-72 * time.Hour), FailingSince: now.Add(-48 * time.Hour), Failing: true}
			},
			want:    updates.CheckFailing{Since: now.Add(-72 * time.Hour), Version: v250, Nodes: 3},
			actions: []updates.LeadAction{updates.CheckNow},
		},
		{
			name: "the check failing since its first try",
			facts: func(f *updates.LeadFacts) {
				f.Check = updates.FeedState{FailingSince: now.Add(-48 * time.Hour), Failing: true}
			},
			want:    updates.CheckFailing{Since: now.Add(-48 * time.Hour), Version: v250, Nodes: 3},
			actions: []updates.LeadAction{updates.CheckNow},
		},
		{
			name:    "one failed check isn't failing",
			facts:   func(f *updates.LeadFacts) { f.Check = updates.FeedState{LastOK: longAgo, FailingSince: now} },
			want:    updates.AllUpToDate{Version: v250, Nodes: 3},
			actions: []updates.LeadAction{updates.CheckNow},
		},
		{
			name:    "up to date",
			facts:   func(*updates.LeadFacts) {},
			want:    updates.AllUpToDate{Version: v250, Nodes: 3},
			actions: []updates.LeadAction{updates.CheckNow},
		},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			f := jackson()
			row.facts(&f)
			got, actions := updates.Lead(f)
			if !reflect.DeepEqual(got, row.want) {
				t.Errorf("Lead = %#v, want %#v", got, row.want)
			}
			if !reflect.DeepEqual(actions, row.actions) {
				t.Errorf("actions = %v, want %v", actions, row.actions)
			}
			var listed []semver.Version
			for _, k := range f.WhatsNew() {
				listed = append(listed, k.Version)
			}
			if !slices.EqualFunc(listed, row.whatsNew, func(a, b semver.Version) bool { return a.Compare(b) == 0 }) {
				t.Errorf("What's new = %v, want %v", listed, row.whatsNew)
			}
		})
	}
}
