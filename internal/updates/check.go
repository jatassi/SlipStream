package updates

import (
	"context"
	"encoding/hex"
	"errors"
	"slices"

	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

const CheckTaskID tasks.TaskID = "update-check"

// CheckTask is the Update check: one unit that lists GitHub's releases
// and records each new version whose manifest verifies.
func (u *Updates) CheckTask() tasks.Task {
	return tasks.Task{
		ID:               CheckTaskID,
		Name:             "Update check",
		About:            "Checks GitHub for new versions of SlipStream and checks the signature of each one it finds.",
		Group:            tasks.ControllerGroup,
		Cadence:          tasks.Every{Interval: CheckCadence, AtStart: true},
		WhileReconciling: tasks.Runs,
		Noun:             setting.Noun{One: "check", Many: "checks"},
		Units: func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: "releases", Label: "SlipStream's versions on GitHub", Place: tasks.OnController()}}, nil
		},
		Run: u.runCheck,
		Off: func(context.Context, storage.Reader[storage.Library]) (bool, error) {
			return u.cfg.Self.Development(), nil
		},
	}
}

// Check is Check now: a run-now run of the Update check for the Admin
// by. A check already running is the one asked for.
func (u *Updates) Check(ctx context.Context, by storage.UUID) error {
	if u.cfg.Self.Development() {
		return ErrDevelopment
	}
	_, err := u.cfg.Tasks.Start(ctx, tasks.Start{Task: CheckTaskID, Trigger: tasks.ByRunNow, By: by})
	if _, running := errors.AsType[*tasks.ErrRunning](err); running {
		return nil
	}
	return err
}

func (u *Updates) runCheck(ctx context.Context, _ tasks.Unit, _ *tasks.Progress) error {
	state, err := u.checkState(ctx)
	if err != nil {
		return err
	}
	if state.LimitedUntil.Time().After(u.cfg.Clock()) {
		return tasks.SkipOwned("Skipped because GitHub is limiting requests from this network.")
	}
	listed, err := u.cfg.Feed.List(ctx, state.Etag)
	if err != nil {
		return u.checkFailed(ctx, err)
	}
	known, err := u.knownVersions(ctx)
	if err != nil {
		return err
	}
	for _, rel := range fresh(listed.Releases, u.cfg.Self, known) {
		set, err := u.cfg.Feed.Manifest(ctx, rel)
		if err != nil {
			return u.checkFailed(ctx, err)
		}
		m, by, err := u.cfg.Trust.Admit(set, Want{Tag: rel.Tag})
		if err != nil {
			if err := u.refuse(ctx, rel.Version, err); err != nil {
				return err
			}
			continue
		}
		if err := u.cfg.Cache.KeepManifest(rel.Version, set); err != nil {
			return err
		}
		if err := u.found(ctx, rel.Version, m, by); err != nil {
			return err
		}
	}
	return u.checkOK(ctx, listed)
}

// fresh is each listed release above self that no version row holds.
func fresh(listed []Release, self Self, known []semver.Version) []Release {
	var out []Release
	for _, r := range listed {
		if self.Version.Less(r.Version) && !slices.ContainsFunc(known, func(v semver.Version) bool { return v.Compare(r.Version) == 0 }) {
			out = append(out, r)
		}
	}
	return out
}

func (u *Updates) checkState(ctx context.Context) (db.UpdatesState, error) {
	var s db.UpdatesState
	err := u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		s, err = db.New(r).State(ctx)
		if errors.Is(err, storage.ErrNoRows) {
			return nil
		}
		return err
	})
	return s, err
}

func (u *Updates) knownVersions(ctx context.Context) ([]semver.Version, error) {
	var out []semver.Version
	err := u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		rows, err := db.New(r).Versions(ctx)
		for _, row := range rows {
			out = append(out, semver.MustParse(row.Version))
		}
		return err
	})
	return out, err
}

func (u *Updates) write(ctx context.Context, fn func(ctx context.Context, tx *storage.Tx[storage.Library]) error) error {
	if err := u.cfg.Library.Write(ctx, fn); err != nil {
		return err
	}
	ChangedEvent.Bind(u.cfg.Hub).Publish(ctx, Changed{})
	return nil
}

func (u *Updates) now() storage.Time { return storage.FromTime(u.cfg.Clock()) }

// checkFailed counts a failed check, and a 403 or 429's limit, in one
// Write. The skip is the Updates category's to raise.
func (u *Updates) checkFailed(ctx context.Context, cause error) error {
	u.cfg.Log.Warn("update check failed", "err", cause)
	params := db.CheckFailedParams{At: u.now()}
	limited, isLimited := errors.AsType[*LimitedError](cause)
	if isLimited {
		params.LimitedUntil = storage.FromTime(limited.Until)
	}
	if err := u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).CheckFailed(ctx, params)
	}); err != nil {
		return err
	}
	if isLimited {
		return tasks.SkipOwned("Skipped because GitHub is limiting requests from this network.")
	}
	return tasks.SkipOwned("Skipped because GitHub isn't responding.")
}

// checkOK ends the streak and keeps the list's ETag. A list that no
// longer holds a refused version above self clears its row.
func (u *Updates) checkOK(ctx context.Context, listed Listed) error {
	return u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		if err := q.CheckPassed(ctx, db.CheckPassedParams{Etag: listed.ETag, At: u.now()}); err != nil || listed.Releases == nil {
			return err
		}
		refused, err := q.Refused(ctx)
		if err != nil {
			return err
		}
		for _, row := range refused {
			v := semver.MustParse(row.Version)
			if u.cfg.Self.Version.Less(v) && slices.ContainsFunc(listed.Releases, func(r Release) bool { return r.Version.Compare(v) == 0 }) {
				continue
			}
			if err := q.Admitted(ctx, row.Version); err != nil {
				return err
			}
		}
		return nil
	})
}

// faults are the refused rows' tokens, one per error manifest.Verify
// answers.
type fault struct {
	err   error
	token string
}

var faults = []fault{
	{manifest.ErrUnsigned, "unsigned"},
	{manifest.ErrBadVersion, "bad_version"},
	{manifest.ErrNoPlatform, "no_platform"},
	{manifest.ErrFormat, "format"},
	{manifest.ErrMalformed, "malformed"},
}

// refuse keeps a release whose manifest didn't verify, so its Health item
// stands across restarts and 304s.
func (u *Updates) refuse(ctx context.Context, v semver.Version, cause error) error {
	i := slices.IndexFunc(faults, func(f fault) bool { return errors.Is(cause, f.err) })
	if i < 0 {
		return cause
	}
	u.cfg.Log.Warn("refused the manifest of a release", "version", v.String(), "err", cause)
	return u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).Refuse(ctx, db.RefuseParams{Version: v.String(), Fault: faults[i].token, At: u.now()})
	})
}

// found records a verified version and, in the same Write, Update
// available for each version the settings make eligible. A version
// already recorded records nothing.
func (u *Updates) found(ctx context.Context, v semver.Version, m manifest.Manifest, by Verified) error {
	return u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		if err := q.Admitted(ctx, v.String()); err != nil {
			return err
		}
		n, err := q.InsertVersion(ctx, db.InsertVersionParams{
			Version: v.String(), Channel: string(m.Channel), PublishedAt: storage.FromTime(m.Published),
			Notes: m.Notes, KeyID: db.KeyID(hex.EncodeToString(by.By[:])), FoundAt: u.now(),
		})
		if err != nil || n == 0 {
			return err
		}
		return u.tellIn(ctx, tx)
	})
}

// tellIn is the only writer of told_at. It records Update available for
// each untold version above self on the versions the settings choose, and
// leaves the others untold until a change of the setting tells them.
func (u *Updates) tellIn(ctx context.Context, tx *storage.Tx[storage.Library]) error {
	q := db.New(tx)
	chosen, err := q.VersionsChosen(ctx)
	if err != nil && !errors.Is(err, storage.ErrNoRows) {
		return err
	}
	versions := VersionsSetting.Default
	if chosen != nil {
		versions = Versions(*chosen)
	}
	untold, err := q.Untold(ctx)
	if err != nil {
		return err
	}
	for _, row := range untold {
		v := semver.MustParse(row.Version)
		beta := manifest.Channel(row.Channel) == manifest.Beta
		if !u.cfg.Self.Version.Less(v) || (beta && versions != VersionsBeta) {
			continue
		}
		if err := AvailableRow.Record(ctx, tx, u.cfg.History, AvailableFacts{Version: row.Version, Beta: beta, Published: row.PublishedAt.Time()}); err != nil {
			return err
		}
		if err := q.SetTold(ctx, db.SetToldParams{Version: row.Version, At: u.now()}); err != nil {
			return err
		}
	}
	return nil
}
