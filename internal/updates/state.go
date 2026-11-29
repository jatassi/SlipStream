package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/semver"
)

// State is state.json, outside library.db, so a start reads it before
// library.db opens.
type State struct {
	Accepted semver.Version `json:"accepted"`
	// LastRun is the last run that passed on this Node.
	LastRun string `json:"lastRun"`
	// Previous is the Controller's way back.
	Previous *Previous `json:"previous,omitempty"`
	// Failed is a Worker's failure, reported on its next GetManifest.
	Failed *FailedUpdate `json:"failed,omitempty"`
}

type Previous struct {
	Version  semver.Version `json:"version"`
	RunID    string         `json:"runId"`
	BackupID string         `json:"backupId"`
}

type FailedUpdate struct {
	Version semver.Version `json:"version"`
	Failure Failure        `json:"failure"`
	At      time.Time      `json:"at"`
}

type StateFile struct {
	path  string
	retry time.Duration
}

func NewStateFile(path string, retry time.Duration) StateFile {
	return StateFile{path: path, retry: retry}
}

// Read answers a missing file as State{Accepted: self}, written on first
// read.
func (f StateFile) Read() (State, error) { return State{}, errNotBuilt }

func (f StateFile) Passed(*lifecycle.Update, bool) error { return errNotBuilt }

func (f StateFile) RolledBack(bool) error { return errNotBuilt }

func (f StateFile) Fail(semver.Version, Failure) error { return errNotBuilt }

func (f StateFile) Reported() error { return errNotBuilt }

type Failure uint8

const (
	NoSpace Failure = iota + 1
	DownloadFailed
	VerifyFailed
	SwapFailed
	TrialFailed
)

func (f Failure) Proto() linkv1.UpdateFailure { return linkv1.UpdateFailure_UPDATE_FAILURE_UNSPECIFIED }

func FailureOf(linkv1.UpdateFailure) Failure { return 0 }

// Retries is a failure the next window tries again: NoSpace,
// DownloadFailed and SwapFailed. The others wait for Retry.
func (f Failure) Retries() bool { return false }
