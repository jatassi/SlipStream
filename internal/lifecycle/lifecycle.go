// Package lifecycle owns lifecycle.json, the data dir's one lock on an
// operation that crosses a restart: a restore, an update, Wipe and join,
// and a Handover. An operation starts only while no record
// exists, and the Node resumes the named one at its next start, before
// library.db opens.
//
// It also owns the swap a restore finishes with, which is a plan derived
// from the files in the data dir and nothing else, so a crash between any
// two renames resumes with exactly the renames left.
//
// It imports no SlipStream package but atomicfile, so the updater and
// Handover can write records without the Node.
package lifecycle

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
)

const FileName = "lifecycle.json"

// Format is the newest record format this binary reads. A record with a
// higher one is refused, so a binary rolled back past a format change
// stops rather than guessing.
const Format = 1

// Op is one lifecycle operation, and a record holds exactly one: *Restore,
// *Update, *Wipe or *Handover. A new operation is a new variant here and one arm in the
// Node's resume.
type Op interface {
	name() string
	check() error
}

// Stage is how far a restore's finish at start has gone. The renames of
// the swap aren't stages: Plan reads them from the files.
type Stage string

const (
	// Staged is every .restore file synced, with nothing live changed.
	Staged Stage = "staged"
	// Swapped is the live files being the restored ones, so library.db
	// may open.
	Swapped Stage = "swapped"
	// Written is the restore's Write committed, so the .pre-restore files
	// may go.
	Written Stage = "written"
)

// Cause is why a restore runs, which decides what its Write keeps.
type Cause string

const (
	ByRestore      Cause = "restore"
	ManualRollback Cause = "manual_rollback"
	// AutomaticRollback only swaps and opens: only migrations wrote
	// between its Backup and the rollback.
	AutomaticRollback Cause = "automatic_rollback"
)

// Backup is the manifest fields a resume needs.
type Backup struct {
	Name          string    `json:"name"`
	TakenAt       time.Time `json:"takenAt"`
	Version       string    `json:"version"`
	ControllerKey []byte    `json:"controllerKey"`
}

type Restore struct {
	// ID is random, and the restore's Write stamps it, so a Write that
	// already ran is never run again.
	ID         string `json:"id"`
	Stage      Stage  `json:"stage"`
	Cause      Cause  `json:"cause"`
	Backup     Backup `json:"backup"`
	NewMachine bool   `json:"newMachine"`
	// Remove is the ids of the Nodes the Admin unticked.
	Remove []string `json:"remove"`
	// RemovedKeys is, in place, the keys of Nodes removed after the
	// Backup was taken.
	RemovedKeys [][]byte `json:"removedKeys"`
	// Typed is whether the Admin typed the passphrase.
	Typed bool `json:"typed"`
	// Superseded is the proof for the old Controller key, minted at
	// staging with the archive's fence secret. Empty in place.
	Superseded []Proof `json:"superseded"`
	// RolledBack is the update this restore rolls back, for either
	// rollback cause.
	RolledBack *RolledBack `json:"rolledBack,omitempty"`
}

type Proof struct {
	OldKey []byte `json:"oldKey"`
	Proof  []byte `json:"proof"`
}

func (*Restore) name() string { return "restore" }

func (r *Restore) check() error {
	switch r.Stage {
	case Staged, Swapped, Written:
	default:
		return fmt.Errorf("restore stage %q", r.Stage)
	}
	switch r.Cause {
	case ByRestore, ManualRollback, AutomaticRollback:
	default:
		return fmt.Errorf("restore cause %q", r.Cause)
	}
	rb := r.RolledBack
	switch {
	case rb == nil && r.Cause == AutomaticRollback:
		return errors.New("an automatic rollback names no update it rolls back")
	case rb == nil:
		return nil
	case r.Cause == ByRestore:
		return errors.New("a restore that isn't a rollback names an update it rolls back")
	}
	switch rb.Reason {
	case TrialFailed, BackupFailed, NotStarted, ByAdmin:
	default:
		return fmt.Errorf("rollback reason %q", rb.Reason)
	}
	switch rb.Cause {
	case CauseWindow, CauseNow, CauseRollback:
	default:
		return fmt.Errorf("rolled back update cause %q", rb.Cause)
	}
	switch {
	case (r.Cause == ManualRollback) != (rb.Reason == ByAdmin):
		return fmt.Errorf("a %s with reason %s", r.Cause, rb.Reason)
	case rb.Space != nil && rb.Reason != BackupFailed:
		return fmt.Errorf("a rollback with reason %s names a full Backups folder", rb.Reason)
	case (rb.Reason == NotStarted || rb.Reason == BackupFailed) && r.Backup.Name != "":
		return fmt.Errorf("a rollback with reason %s names a Backup", rb.Reason)
	}
	return nil
}

// WipeStage is how far Wipe and join has gone.
type WipeStage string

// Deleting is the superseded Backup listed, with the library's files
// left to delete, library.db first.
const Deleting WipeStage = "deleting"

// Wipe is Wipe and join on a Superseded Controller. The resume deletes
// library.db, its keys and the Backups index, then joins with JoinCode.
type Wipe struct {
	Stage    WipeStage `json:"stage"`
	JoinCode string    `json:"joinCode"`
}

func (*Wipe) name() string { return "wipe" }

func (w *Wipe) check() error {
	if w.Stage != Deleting {
		return fmt.Errorf("wipe stage %q", w.Stage)
	}
	return nil
}

// UpdateStage is how far an update has gone. Only Begin writes Quiescing,
// and UpdateStep answers every stage after it.
type UpdateStage string

const (
	// Quiescing is the Node stopping its work to swap, with nothing
	// beside the program changed.
	Quiescing UpdateStage = "quiescing"
	// Swapping is Moves being applied in order, each Done once its file
	// is in place.
	Swapping UpdateStage = "swapping"
	// UpdateSwapped is every move Done, before To starts its first
	// attempt. It isn't Swapped, which is a restore's stage.
	UpdateSwapped UpdateStage = "swapped"
	// Trial is To starting and running its start-up check, counted by
	// Attempts.
	Trial UpdateStage = "trial"
)

// UpdateCause is why an update runs.
type UpdateCause string

const (
	CauseWindow UpdateCause = "window"
	CauseNow    UpdateCause = "now"
	// CauseRollback is a manual rollback quiescing before it becomes a
	// restore.
	CauseRollback UpdateCause = "rollback"
)

// Update is one update of the program from one version to another. The
// record is the run: a start reads its stage and nothing else to decide
// what to do next.
type Update struct {
	ID string `json:"id"`
	// From and To are versions without the v.
	From     string      `json:"from"`
	To       string      `json:"to"`
	Cause    UpdateCause `json:"cause"`
	Stage    UpdateStage `json:"stage"`
	Attempts int         `json:"attempts"`
	// TimedOut is an attempt running out of time.
	TimedOut bool `json:"timedOut"`
	// Backup is the name of the run's update Backup, written before any
	// migration.
	Backup string `json:"backup"`
	Moves  []Move `json:"moves"`
	// At is when each stage started.
	At map[UpdateStage]time.Time `json:"at"`
}

// Move puts the file at From at To, keeping what was there at To.old.
type Move struct {
	From string `json:"from"`
	To   string `json:"to"`
	Done bool   `json:"done"`
}

func (*Update) name() string { return "update" }

func (u *Update) check() error {
	switch u.Stage {
	case Quiescing, Swapping, UpdateSwapped, Trial:
	default:
		return fmt.Errorf("update stage %q", u.Stage)
	}
	switch u.Cause {
	case CauseWindow, CauseNow, CauseRollback:
	default:
		return fmt.Errorf("update cause %q", u.Cause)
	}
	return nil
}

// RollbackReason is why an update became a restore.
type RollbackReason string

const (
	// TrialFailed is the attempts running out, which skips the version.
	TrialFailed RollbackReason = "trial_failed"
	// BackupFailed is the trial's update Backup failing, before anything
	// migrated.
	BackupFailed RollbackReason = "backup_failed"
	// NotStarted is To exiting before its first attempt.
	NotStarted RollbackReason = "not_started"
	ByAdmin    RollbackReason = "admin"
)

// RolledBack is the update a restore rolls back, written by the binary
// that rolls back and read by the one it restores.
type RolledBack struct {
	RunID string `json:"runId"`
	From  string `json:"from"`
	// To is the version being restored.
	To string `json:"to"`
	// Cause and StartedAt are the update's, which the restored binary
	// records the run with.
	Cause     UpdateCause    `json:"cause"`
	StartedAt time.Time      `json:"startedAt"`
	Reason    RollbackReason `json:"reason"`
	TimedOut  bool           `json:"timedOut"`
	// By is the Admin's name for a manual rollback, as it was then.
	By string `json:"by"`
	// Space is a backup_failed whose Backups folder was full.
	Space *Shortfall `json:"space,omitempty"`
	// Moves are the put-backs: each From is its To with .old.
	Moves []Move `json:"moves"`
}

// Shortfall is what the From binary needs to word Update failed and raise
// the space item, since only the trial's process saw the error.
type Shortfall struct {
	Folder string `json:"folder"`
	// Short is the bytes to free.
	Short int64 `json:"short"`
}

// ErrBusy is Begin while a record exists.
var ErrBusy = errors.New("SlipStream is already restoring a Backup, updating or changing the Controller")

// RefusedError is a record this binary can't resume: a newer format, an
// operation it doesn't know, or bytes that aren't a record.
type RefusedError struct {
	Path string
	Err  error
}

func (e *RefusedError) Error() string { return fmt.Sprintf("lifecycle record %s: %v", e.Path, e.Err) }

func (e *RefusedError) Unwrap() error { return e.Err }

// Dir is a data dir as this package reaches it. Retry is how long each
// rename and delete retries on Windows, as atomicfile.Rename does.
type Dir struct {
	Path  string
	Retry time.Duration
}

func (d Dir) record() string { return filepath.Join(d.Path, FileName) }

type record struct {
	Format   int       `json:"format"`
	Op       string    `json:"op"`
	Restore  *Restore  `json:"restore,omitempty"`
	Update   *Update   `json:"update,omitempty"`
	Wipe     *Wipe     `json:"wipe,omitempty"`
	Handover *Handover `json:"handover,omitempty"`
}

func encode(op Op) ([]byte, error) {
	r := record{Format: Format, Op: op.name()}
	switch op := op.(type) {
	case *Restore:
		r.Restore = op
	case *Update:
		r.Update = op
	case *Wipe:
		r.Wipe = op
	case *Handover:
		r.Handover = op
	}
	b, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("encode the lifecycle record: %w", err)
	}
	return b, nil
}

// Begin writes the record for op only when none exists, so two operations
// never both start, even across a restart. A record already there is
// ErrBusy.
func (d Dir) Begin(op Op) error {
	b, err := encode(op)
	if err != nil {
		return err
	}
	err = atomicfile.Create(d.record(), b, d.Retry)
	if errors.Is(err, fs.ErrExist) {
		return ErrBusy
	}
	return err
}

// Advance writes op over the record, as its next stage.
func (d Dir) Advance(op Op) error {
	b, err := encode(op)
	if err != nil {
		return err
	}
	return atomicfile.Replace(d.record(), b, d.Retry)
}

// Finish deletes the record, which ends the operation.
func (d Dir) Finish() error {
	if err := atomicfile.Remove(d.record(), d.Retry); err != nil {
		return err
	}
	return atomicfile.SyncDir(d.Path)
}

// Read is the record's operation, ok false when no record exists. A
// record this binary can't resume is a *RefusedError. A read that meets
// another process replacing or deleting the record on Windows is retried
// for Retry, as the writes are.
func (d Dir) Read() (op Op, ok bool, err error) {
	path := d.record()
	var b []byte
	missing := false
	err = atomicfile.Retried(d.Retry, func() (err error) {
		b, err = os.ReadFile(path) //nolint:gosec // the data dir's own record
		missing = errors.Is(err, fs.ErrNotExist)
		if missing {
			return nil
		}
		return err //nolint:wrapcheck // Read wraps it below
	})
	if missing {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read the lifecycle record: %w", err)
	}
	op, err = decode(b)
	if err != nil {
		return nil, false, &RefusedError{Path: path, Err: err}
	}
	return op, true, nil
}

// ops is each operation this binary resumes, by the name its record's op
// and body key carry.
var ops = map[string]func() Op{
	"restore":  func() Op { return new(Restore) },
	"update":   func() Op { return new(Update) },
	"wipe":     func() Op { return new(Wipe) },
	"handover": func() Op { return new(Handover) },
}

// decode reads a record in two passes. The first refuses what this
// binary can't resume: a key it doesn't know, a format outside 1 to
// Format, an op it doesn't know, or bodies other than the op's one. The
// second decodes the body without refusing unknown fields, so a later
// binary of the same format may add one.
func decode(b []byte) (Op, error) {
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	var head struct {
		Format int    `json:"format"`
		Op     string `json:"op"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if head.Format > Format {
		return nil, fmt.Errorf("format %d, but this binary reads only up to %d", head.Format, Format)
	}
	if head.Format < 1 {
		return nil, fmt.Errorf("format %d", head.Format)
	}
	newOp, known := ops[head.Op]
	if !known {
		return nil, fmt.Errorf("operation %q, which this binary doesn't know", head.Op)
	}
	for key := range keys {
		if _, body := ops[key]; key != "format" && key != "op" && !body {
			return nil, fmt.Errorf("field %q, which this binary doesn't know", key)
		}
	}
	body, ok := keys[head.Op]
	if !ok || len(keys) != 3 {
		return nil, fmt.Errorf("operation %s with its fields missing or beside another operation's", head.Op)
	}
	op := newOp()
	if err := json.Unmarshal(body, op); err != nil {
		return nil, fmt.Errorf("decode the %s: %w", head.Op, err)
	}
	if err := op.check(); err != nil {
		return nil, err
	}
	return op, nil
}
