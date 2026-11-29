package updates

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/lifecycle"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/semver"
)

// State is state.json, outside library.db, so a start reads it before
// library.db opens.
type State struct {
	Accepted semver.Version `json:"accepted,omitzero"`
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

// Read answers a missing file as the zero State.
func (f StateFile) Read() (State, error) {
	b, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read the update state: %w", err)
	}
	var s State
	if err := json.Unmarshal(b, &s); err != nil {
		return State{}, fmt.Errorf("decode the update state %s: %w", f.path, err)
	}
	return s, nil
}

// Passed is u's pass on this Node: accepted rises to u.To and lastRun is
// u's id. A Controller keeps u.From as its way back.
func (f StateFile) Passed(u *lifecycle.Update, controller bool) error {
	to, err := semver.Parse(u.To)
	if err != nil {
		return err
	}
	return f.update(func(s *State) error {
		if s.Accepted.Less(to) {
			s.Accepted = to
		}
		s.LastRun = u.ID
		if !controller {
			return nil
		}
		from, err := semver.Parse(u.From)
		if err != nil {
			return err
		}
		s.Previous = &Previous{Version: from, RunID: u.ID, BackupID: u.Backup}
		return nil
	})
}

func (f StateFile) update(change func(*State) error) error {
	s, err := f.Read()
	if err != nil {
		return err
	}
	if err := change(&s); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("encode the update state: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return fmt.Errorf("make the updates folder: %w", err)
	}
	return atomicfile.Replace(f.path, b, f.retry)
}

// RolledBack clears previous: the way back is spent, or an Admin's
// rollback took it.
func (f StateFile) RolledBack(bool) error {
	return f.update(func(s *State) error {
		s.Previous = nil
		return nil
	})
}

func (f StateFile) Fail(v semver.Version, why Failure) error {
	return f.update(func(s *State) error {
		s.Failed = &FailedUpdate{Version: v, Failure: why, At: time.Now()}
		return nil
	})
}

// Reported clears failed once the Controller has it.
func (f StateFile) Reported() error {
	return f.update(func(s *State) error {
		s.Failed = nil
		return nil
	})
}

// accept raises accepted to v, for a version that started without a run.
func (f StateFile) accept(v semver.Version) error {
	return f.update(func(s *State) error {
		if s.Accepted.Less(v) {
			s.Accepted = v
		}
		return nil
	})
}

type Failure uint8

const (
	NoSpace Failure = iota + 1
	DownloadFailed
	VerifyFailed
	SwapFailed
	TrialFailed
)

var failureProtos = map[Failure]linkv1.UpdateFailure{
	NoSpace:        linkv1.UpdateFailure_UPDATE_FAILURE_NO_SPACE,
	DownloadFailed: linkv1.UpdateFailure_UPDATE_FAILURE_DOWNLOAD_FAILED,
	VerifyFailed:   linkv1.UpdateFailure_UPDATE_FAILURE_VERIFY_FAILED,
	SwapFailed:     linkv1.UpdateFailure_UPDATE_FAILURE_SWAP_FAILED,
	TrialFailed:    linkv1.UpdateFailure_UPDATE_FAILURE_TRIAL_FAILED,
}

func (f Failure) Proto() linkv1.UpdateFailure { return failureProtos[f] }

// FailureOf is 0 for UNSPECIFIED and for a value this version doesn't
// know.
func FailureOf(p linkv1.UpdateFailure) Failure {
	for f, q := range failureProtos {
		if q == p {
			return f
		}
	}
	return 0
}

// Retries is a failure the next window tries again: NoSpace,
// DownloadFailed and SwapFailed. The others wait for Retry.
func (f Failure) Retries() bool { return f == NoSpace || f == DownloadFailed || f == SwapFailed }
