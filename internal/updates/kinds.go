package updates

import "github.com/jatassi/slipstream/internal/install"

// Replaces is what an install kind's update replaces.
type Replaces uint8

const (
	Nothing Replaces = iota
	Files
	Bundle
	AppImageFile
)

// Mode is how the process runs the Node.
type Mode uint8

const (
	ModeRun Mode = iota
	ModeApp
)

type KindRow struct {
	Replaces Replaces
	Root     func(l install.Layout, dataDir string) (string, error)
	Restart  func(l install.Layout, mode Mode, sup Supervisor) Successor
}
