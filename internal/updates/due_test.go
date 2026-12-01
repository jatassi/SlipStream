package updates

import (
	"reflect"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/tasks"
)

// TestDue walks design.md's rows of the automatic install's decision, each
// row's facts set and every earlier row's cleared.
func TestDue(t *testing.T) {
	published := time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC)
	held := published.Add(time.Hour)
	release := SelfOf(buildinfo.Stamp{Version: "v2.5.0"}, true)
	due := func(edit func(f *DueFacts)) DueFacts {
		f := DueFacts{
			Self: release, Install: install.MSI, Trigger: tasks.BySchedule,
			Settings:  Settings{Install: InstallAutomatic, Versions: VersionsStable, Wait: 24 * time.Hour},
			Candidate: &Candidate{Known: Known{Version: semver.MustParse("2.5.1"), Published: published}},
			Now:       published.Add(25 * time.Hour),
		}
		edit(&f)
		return f
	}
	cases := []struct {
		name string
		f    DueFacts
		want Decision
	}{
		{"a development build", due(func(f *DueFacts) { f.Self = Self{}; f.Trigger = tasks.ByRunNow }), Skip{Why: SkipDevelopment}},
		{"a Docker Controller", due(func(f *DueFacts) { f.Install = install.Docker; f.Trigger = tasks.ByRunNow }), Skip{Why: SkipDocker}},
		{"no candidate", due(func(f *DueFacts) { f.Candidate = nil }), Skip{Why: SkipNoCandidate}},
		{"Run now with no candidate", due(func(f *DueFacts) { f.Candidate = nil; f.Trigger = tasks.ByRunNow }), Skip{Why: SkipNoCandidate}},
		{"Run now ignores the setting, the skip, the wait and Reconciling", due(func(f *DueFacts) {
			f.Trigger = tasks.ByRunNow
			f.Settings.Install = InstallTell
			f.Candidate.Skipped = true
			f.Now = published
			f.Reconciling = true
		}), Start{Cause: lifecycle.CauseNow}},
		{"Only tell me", due(func(f *DueFacts) { f.Settings.Install = InstallTell; f.Candidate.Skipped = true }), Skip{Why: SkipOnlyTellMe}},
		{"a skipped version", due(func(f *DueFacts) { f.Candidate.Skipped = true; f.Now = published }), Skip{Why: SkipSkipped}},
		{"inside the wait", due(func(f *DueFacts) { f.Now = published.Add(23 * time.Hour); f.Reconciling = true }), Wait{Until: published.Add(24 * time.Hour)}},
		{"the wait ends", due(func(f *DueFacts) { f.Now = published.Add(24 * time.Hour) }), Start{Cause: lifecycle.CauseWindow}},
		{"no wait", due(func(f *DueFacts) { f.Settings.Wait = 0; f.Now = published }), Start{Cause: lifecycle.CauseWindow}},
		{"Reconciling", due(func(f *DueFacts) { f.Reconciling = true; f.Busy = true }), Skip{Why: SkipReconciling}},
		{"a lifecycle record", due(func(f *DueFacts) { f.Busy = true; f.Converting = []NodeName{"den"} }), Skip{Why: SkipBusy}},
		{"a Conversion, first window", due(func(f *DueFacts) { f.Converting = []NodeName{"den"} }), Hold{Nodes: []NodeName{"den"}}},
		{"a Conversion, held a window already", due(func(f *DueFacts) { f.Converting = []NodeName{"den"}; f.Candidate.HeldAt = &held }), Start{Cause: lifecycle.CauseWindow}},
		{"in the window", due(func(*DueFacts) {}), Start{Cause: lifecycle.CauseWindow}},
	}
	for _, c := range cases {
		if got := Due(c.f); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: Due = %#v, want %#v", c.name, got, c.want)
		}
	}
}
