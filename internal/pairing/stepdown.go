package pairing

import (
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
)

// StepDown is the pairing a Controller that steps down writes: Self is its
// own row in the library it shipped, Controller its successor.
type StepDown struct {
	Self        role.NodeID
	Controller  link.Target
	Name        string
	Generation  uint64
	Redirecting Redirecting
	PairedAt    time.Time
}

// WriteStepDown writes pairing.json in dataDir for a Controller that steps
// down, which then starts as a Worker of s.Controller.
func WriteStepDown(dataDir string, s StepDown) error {
	r := s.Redirecting
	return writeRecord(recordPath(dataDir), Record{
		NodeID:         s.Self,
		Controller:     s.Controller,
		ControllerName: s.Name,
		PairedAt:       s.PairedAt,
		Generation:     s.Generation,
		Redirecting:    &r,
	})
}
