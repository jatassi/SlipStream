package updates

import (
	"reflect"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/semver"
)

// TestRowOf is design.md walkthroughs 7 and 8: a Worker downloads,
// finishes its jobs, restarts, runs its check and is up to date; a failure
// for the Controller's version offers Retry; a Docker Worker shows its
// pull; a fetch for an older Controller version counts for nothing.
func TestRowOf(t *testing.T) {
	want := semver.MustParse("2.5.1")
	tarball := &Build{Version: "v2.5.0", Platform: Platform{OS: "linux", Arch: "amd64", Kind: install.Tarball}}
	docker := &Build{Version: "v2.5.0", Platform: Platform{OS: "linux", Arch: "amd64", Kind: install.Docker}}
	dev := &Build{Version: "v2.5.0", Platform: Platform{OS: "linux", Arch: "amd64", Kind: install.Dev}}
	done := time.Date(2026, 11, 29, 3, 0, 0, 0, time.UTC)
	encode := []jobs.Job{{Kind: "conversion", Label: "Dune (2021)", Node: "den"}}
	newer := semver.MustParse("2.5.2")
	cases := []struct {
		name string
		f    NodeFacts
		want Row
	}{
		{"offline", NodeFacts{Build: tarball}, Offline{}},
		{"restarting after its download", NodeFacts{Build: tarball, Fetch: &fetch{Version: want, Sent: 10, Total: 10, Done: done}}, Restarting{}},
		{"offline during its download", NodeFacts{Build: tarball, Fetch: &fetch{Version: want, Sent: 4, Total: 10}}, Offline{}},
		{"no build yet", NodeFacts{Live: true}, UpToDate{}},
		{"a development build", NodeFacts{Live: true, Build: dev}, DevelopmentRow{}},
		{"in step", NodeFacts{Live: true, Matched: true, InStep: true, Build: tarball}, UpToDate{}},
		{"in step with a newer version out", NodeFacts{Live: true, Matched: true, InStep: true, Build: tarball, Candidate: &newer}, Available{Version: newer}},
		{"its start-up check", NodeFacts{Live: true, Matched: true, Build: tarball}, StartupCheck{}},
		{"Docker", NodeFacts{Live: true, Build: docker}, Manual{Pull: "ghcr.io/jatassi/slipstream:2.5.1"}},
		{"failed this version", NodeFacts{Live: true, Build: tarball, Failure: &NodeFailure{Version: want, Failure: TrialFailed}}, Failed{Failure: TrialFailed, Version: want}},
		{"failed an older version", NodeFacts{Live: true, Build: tarball, Failure: &NodeFailure{Version: semver.MustParse("2.4.9"), Failure: NoSpace}, Fetch: &fetch{Version: want, Sent: 5, Total: 10}}, Downloading{Version: want, Percent: 50}},
		{"downloading", NodeFacts{Live: true, Build: tarball, Fetch: &fetch{Version: want, Sent: 1, Total: 3}}, Downloading{Version: want, Percent: 33}},
		{"every byte sent, the main binary not yet", NodeFacts{Live: true, Build: tarball, Fetch: &fetch{Version: want, Sent: 10, Total: 10}}, Downloading{Version: want, Percent: 99}},
		{"the Controller downloading its files", NodeFacts{Live: true, Build: tarball, Fetch: &fetch{Version: want, ForNode: true}}, Downloading{Version: want, ForNode: true}},
		{"finishing jobs", NodeFacts{Live: true, Build: tarball, Placed: encode, Fetch: &fetch{Version: want, Sent: 10, Total: 10, Done: done}}, FinishingJobs{Jobs: encode}},
		{"a download of an older version", NodeFacts{Live: true, Build: tarball, Fetch: &fetch{Version: semver.MustParse("2.5.0"), Done: done}}, Downloading{Version: want}},
		{"not asked yet", NodeFacts{Live: true, Build: tarball}, Downloading{Version: want}},
		{"the Controller", NodeFacts{Self: true, Live: true, Build: &Build{Version: "v2.5.1", Platform: Platform{Kind: install.MSI}}}, UpToDate{}},
		{"the Controller with a newer version out", NodeFacts{Self: true, Live: true, Build: &Build{Version: "v2.5.1", Platform: Platform{Kind: install.MSI}}, Candidate: &newer}, Available{Version: newer}},
		{"a development Controller", NodeFacts{Self: true, Live: true, Build: dev}, DevelopmentRow{}},
		{"the Controller's preflight", controllerRun(StepPreflight), Downloading{Version: want}},
		{"the Controller downloading", controllerRun(StepPreflight, StepDownload), Downloading{Version: want}},
		{"the Controller finishing jobs", controllerRun(StepPreflight, StepDownload, StepFinishingJobs), FinishingJobs{Jobs: encode}},
		{"the Controller restarting", controllerRun(StepFinishingJobs, StepRestart), Restarting{}},
		{"the Controller's start-up check", controllerRun(StepFinishingJobs, StepRestart, StepStartupCheck), StartupCheck{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.f.Want = want
			if got := RowOf(c.f); !reflect.DeepEqual(got, c.want) {
				t.Errorf("RowOf = %#v, want %#v", got, c.want)
			}
		})
	}
}

func controllerRun(steps ...RunStep) NodeFacts {
	r := &RunView{From: semver.MustParse("2.5.0"), To: semver.MustParse("2.5.1"), Jobs: []jobs.Job{{Kind: "conversion", Label: "Dune (2021)", Node: "den"}}}
	for _, s := range steps {
		r.Steps = append(r.Steps, Stepped{Step: s})
	}
	return NodeFacts{Self: true, Live: true, Build: &Build{Version: "v2.5.0", Platform: Platform{Kind: install.MSI}}, Run: r}
}
