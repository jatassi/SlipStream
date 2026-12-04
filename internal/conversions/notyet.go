package conversions

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

func (s Seam) Replaced(_ context.Context, _ *storage.Tx[storage.Library], _ works.WorkID, _, _ files.ID) error {
	return nil
}

func (s Seam) Adjusts(_ context.Context, _ *storage.Tx[storage.Library], _ targets.TargetID, _ int,
	_ []works.WorkID, _ bool,
) (files.AdjustImpact, error) {
	return files.AdjustImpact{}, nil
}

var ErrNotAdjustable = errors.New("the file isn't adjustable")

// AdjustNow queues an Admin's pick of a file.
func (c *Conversions) AdjustNow(_ context.Context, _ files.ID) (ID, error) { panic("not built: AP") }

// StepsView is what a Target's choices do to the files filling it. Older counts
// files adjusted before the current version, and NoNode is no online Node
// with the Converting Role.
type StepsView struct {
	Works                int
	SurroundOnlyLossless int
	StaysMKV             int
	Older                int
	NotAdjusted          int
	Adjusted             int
	NoNode               bool
}

func (c *Conversions) StepsView(_ context.Context, _ storage.Reader[storage.Library], _ targets.Target) (StepsView, error) {
	return StepsView{}, nil
}

type GrabConversion struct {
	ID      ID
	Stage   Stage
	Failure *Failure
}

// ForGrabs is the adjustment of each Grab.
func (c *Conversions) ForGrabs(_ context.Context, _ storage.Reader[storage.Library], _ []storage.UUID) (map[storage.UUID]GrabConversion, error) {
	return map[storage.UUID]GrabConversion{}, nil
}

// FileState is a downloaded file's adjustment. ID is zero for
// not_adjusted and older.
type FileState struct {
	ID      ID
	State   FileStateKind
	Place   int
	Node    *role.NodeID
	Start   *time.Time
	Percent *float64
	Failure *Failure
}

type FileStateKind string

const (
	FileWaiting     FileStateKind = "waiting"
	FileAdjusting   FileStateKind = "adjusting"
	FileFailed      FileStateKind = "failed"
	FileCanceled    FileStateKind = "canceled"
	FileNotAdjusted FileStateKind = "not_adjusted"
	FileOlder       FileStateKind = "older"
)

// FileStates is the adjustment of each downloaded file of a Work.
func (c *Conversions) FileStates(_ context.Context, _ storage.Reader[storage.Library], _ works.WorkID) (map[files.ID]FileState, error) {
	return map[files.ID]FileState{}, nil
}
