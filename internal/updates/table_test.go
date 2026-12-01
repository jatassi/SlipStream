package updates

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

func releaseSelf(v string) Self { return Self{Version: semver.MustParse(v), release: true} }

const (
	decideFrom, decideTo, decideRun = "2.5.0", "2.5.1", "run-1"
	decideLimit                     = 2
)

var decideSelves = map[string]Self{"from": releaseSelf(decideFrom), "to": releaseSelf(decideTo), "neither": releaseSelf("2.5.2"), "development": {}}

// when is one point of the cross product of an update record and the
// facts a start reads.
type when struct {
	stage    lifecycle.UpdateStage
	self     string
	attempts int
	passed   bool
}

// updateRows are the update rows of design.md's stage table, top row
// first.
var updateRows = []struct {
	row  string
	hits func(w when) bool
	want func(u lifecycle.Update) Step
}{
	{"quiescing", func(w when) bool { return w.stage == lifecycle.Quiescing }, func(u lifecycle.Update) Step { return EndRun{Run: u} }},
	{"swapping", func(w when) bool { return w.stage == lifecycle.Swapping }, func(u lifecycle.Update) Step { return Undo{Run: u} }},
	{"self is From", func(w when) bool { return w.self == "from" }, func(u lifecycle.Update) Step { return Forward{Run: u} }},
	{"self is To, lastRun is the run", func(w when) bool { return w.self == "to" && w.passed }, func(u lifecycle.Update) Step { return Passed{Run: u} }},
	{"self is To, attempts below the limit", func(w when) bool { return w.self == "to" && w.attempts < decideLimit }, func(u lifecycle.Update) Step { return TrialStart{Run: u} }},
	{"trial, self is To, attempts at the limit", func(w when) bool { return w.self == "to" && w.stage == lifecycle.Trial }, func(u lifecycle.Update) Step { return Rollback{Run: u, Why: lifecycle.TrialFailed} }},
	{"self is neither", func(when) bool { return true }, func(u lifecycle.Update) Step { return Abandon{Run: u} }},
}

// updatePoints is every stage, self, attempts and lastRun a record can
// hold: only a trial counts attempts.
func updatePoints() []when {
	var out []when
	for _, stage := range []lifecycle.UpdateStage{lifecycle.Quiescing, lifecycle.Swapping, lifecycle.UpdateSwapped, lifecycle.Trial} {
		attempts := 1
		if stage == lifecycle.Trial {
			attempts = decideLimit + 2
		}
		for self := range decideSelves {
			for a := range attempts {
				out = append(out, when{stage, self, a, false}, when{stage, self, a, true})
			}
		}
	}
	return out
}

// TestDecide walks the cross product of op, stage, self, attempts and
// lastRun. Each expected step is design.md's stage table, first match.
func TestDecide(t *testing.T) {
	for _, w := range updatePoints() {
		u := lifecycle.Update{ID: decideRun, From: decideFrom, To: decideTo, Cause: lifecycle.CauseWindow, Stage: w.stage, Attempts: w.attempts}
		lastRun := "run-0"
		if w.passed {
			lastRun = decideRun
		}
		i := 0
		for !updateRows[i].hits(w) {
			i++
		}
		t.Run(fmt.Sprintf("%s/%s/%d/%t", w.stage, w.self, w.attempts, w.passed), func(t *testing.T) {
			got := Decide(&u, true, decideSelves[w.self], Facts{Limit: decideLimit, State: State{LastRun: lastRun}})
			if want := updateRows[i].want(u); !reflect.DeepEqual(got, want) {
				t.Fatalf("Decide = %#v, want %#v (row %q)", got, want, updateRows[i].row)
			}
		})
	}
	undone, doneBackup, doneFiles := rolledBack(false, "b"), rolledBack(true, "b"), rolledBack(true, "")
	plain := &lifecycle.Restore{ID: decideRun, Stage: lifecycle.Staged, Cause: lifecycle.ByRestore}
	wipe := &lifecycle.Wipe{Stage: lifecycle.Deleting}
	for _, c := range []struct {
		name    string
		op      lifecycle.Op
		present bool
		self    string
		want    Step
	}{
		{"no record", nil, false, "to", Clean{}},
		{"put-backs left, on From", undone, true, "from", PutBackLeft{R: undone}},
		{"put-backs left, on To", undone, true, "to", PutBackLeft{R: undone}},
		{"done, on To", doneBackup, true, "to", PutBackLeft{R: doneBackup}},
		{"done, on neither", doneFiles, true, "neither", PutBackLeft{R: doneFiles}},
		{"done with a Backup, on RolledBack.To", doneBackup, true, "from", FinishRestore{R: doneBackup}},
		{"done with no Backup, on RolledBack.To", doneFiles, true, "from", FinishFiles{R: doneFiles}},
		{"a restore that isn't a rollback", plain, true, "to", Other{Op: plain}},
		{"a wipe", wipe, true, "neither", Other{Op: wipe}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Decide(c.op, c.present, decideSelves[c.self], Facts{Limit: decideLimit}); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Decide = %#v, want %#v", got, c.want)
			}
		})
	}
}

// rolledBack is a rollback of the run back to From whose last put-back is
// done or not, naming backup.
func rolledBack(done bool, backup string) *lifecycle.Restore {
	return &lifecycle.Restore{
		ID: decideRun, Stage: lifecycle.Staged, Cause: lifecycle.AutomaticRollback, Backup: lifecycle.Backup{Name: backup},
		RolledBack: &lifecycle.RolledBack{RunID: decideRun, From: decideTo, To: decideFrom, Reason: lifecycle.TrialFailed, Moves: []lifecycle.Move{
			{From: "slipstream.old", To: "slipstream", Done: true}, {From: "ffmpeg.old", To: "ffmpeg", Done: done},
		}},
	}
}
