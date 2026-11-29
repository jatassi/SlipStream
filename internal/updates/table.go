package updates

import (
	"slices"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

type Facts struct {
	// Library is library.db existing: the Controller, which takes a
	// Backup.
	Library bool
	Limit   int
	State   State
}

type Step interface{ step() }

type (
	Clean  struct{}
	EndRun struct{ Run lifecycle.Update }
	// Undo is then followed by an exec of From when self isn't From.
	Undo struct{ Run lifecycle.Update }
	// Forward is then followed by an exec of To.
	Forward struct{ Run lifecycle.Update }
	Passed  struct{ Run lifecycle.Update }
	// TrialStart is attempts plus one, at stage trial.
	TrialStart struct{ Run lifecycle.Update }
	Rollback   struct {
		Run lifecycle.Update
		Why lifecycle.RollbackReason
	}
	// Abandon is a third binary at swapped or trial: Finish, delete the
	// .old files and staging, and start as itself.
	Abandon struct{ Run lifecycle.Update }
	// PutBackLeft is then followed by an exec of RolledBack.To when self
	// isn't it.
	PutBackLeft   struct{ R *lifecycle.Restore }
	FinishRestore struct{ R *lifecycle.Restore }
	FinishFiles   struct{ R *lifecycle.Restore }
	// Other is today's restore and wipe arms.
	Other struct{ Op lifecycle.Op }
)

func (Clean) step()         {}
func (EndRun) step()        {}
func (Undo) step()          {}
func (Forward) step()       {}
func (Passed) step()        {}
func (TrialStart) step()    {}
func (Rollback) step()      {}
func (Abandon) step()       {}
func (PutBackLeft) step()   {}
func (FinishRestore) step() {}
func (FinishFiles) step()   {}
func (Other) step()         {}

// Decide is the stage table, pure: what a start does with the record it
// finds, top row first.
func Decide(op lifecycle.Op, present bool, self Self, f Facts) Step {
	if !present {
		return Clean{}
	}
	switch op := op.(type) {
	case *lifecycle.Update:
		return decideUpdate(*op, self, f)
	case *lifecycle.Restore:
		if op.RolledBack == nil {
			return Other{Op: op}
		}
		rb := op.RolledBack
		switch {
		case slices.ContainsFunc(rb.Moves, func(m lifecycle.Move) bool { return !m.Done }), !self.Is(rb.To):
			return PutBackLeft{R: op}
		case op.Backup.Name != "":
			return FinishRestore{R: op}
		default:
			return FinishFiles{R: op}
		}
	}
	return Other{Op: op}
}

func decideUpdate(u lifecycle.Update, self Self, f Facts) Step {
	switch {
	case u.Stage == lifecycle.Quiescing:
		return EndRun{Run: u}
	case u.Stage == lifecycle.Swapping:
		return Undo{Run: u}
	case self.Is(u.From):
		return Forward{Run: u}
	case !self.Is(u.To):
		return Abandon{Run: u}
	case f.State.LastRun == u.ID:
		return Passed{Run: u}
	case u.Stage == lifecycle.Trial && u.Attempts >= f.Limit:
		return Rollback{Run: u, Why: lifecycle.TrialFailed}
	default:
		return TrialStart{Run: u}
	}
}

// Is reports whether this binary is the release v, a record's version
// without its v.
func (s Self) Is(v string) bool {
	w, err := semver.Parse(v)
	return err == nil && s.release && w.Compare(s.Version) == 0
}

// UpdateStep is what Test.BeforeUpdateStep sees: each record write and
// each file primitive, so a test stops before any of them like a crash.
type UpdateStep struct {
	Stage lifecycle.UpdateStage
	// Move is the index into Moves, -1 for a record write.
	Move int
	// Primitive is "link", "rename-aside", "rename-in", "exchange",
	// "rename-old" or "put-back".
	Primitive string
}
