package trash

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
)

// The check's units: the download from GitHub, then the compare with the
// newest snapshot held. A failed download leaves the compare to run
// against what is held, so the run is partial and Scheduled tasks warns
// only once downloads keep failing.
const (
	downloadUnit tasks.UnitKey = "download"
	compareUnit  tasks.UnitKey = "compare"
)

// Task is the TRaSH Guides check. It is listed while anything follows
// TRaSH Guides and Changes from TRaSH Guides isn't Don't check, or while
// the bundle is newer than what the library follows, which a start
// compares under Don't check too, without a download.
func (t *Trash) Task() tasks.Task {
	return tasks.Task{
		ID:               TaskID,
		Name:             "TRaSH Guides check",
		About:            "Downloads what changed in TRaSH Guides from GitHub, then compares the Custom Formats, Targets and file names that follow it. Changes from TRaSH Guides says which changes apply and which wait for your review.",
		Group:            tasks.ControllerGroup,
		Cadence:          tasks.Every{Interval: Cadence, AtStart: true},
		WhileReconciling: tasks.Pauses,
		Noun:             setting.Noun{One: "step", Many: "steps"},
		Shown: func(ctx context.Context, r storage.Reader[storage.Library]) (bool, error) {
			units, err := t.units(ctx, r)
			return len(units) > 0, err
		},
		Units:   t.units,
		Run:     t.run,
		Follows: []live.Event{ChangedEvent},
	}
}

func (t *Trash) units(ctx context.Context, r storage.Reader[storage.Library]) ([]tasks.Unit, error) {
	all, err := db.New(r).ListTrackings(ctx)
	if err != nil || len(all) == 0 {
		return nil, err
	}
	take, err := takeIn(ctx, r)
	if err != nil {
		return nil, err
	}
	compare := tasks.Unit{Key: compareUnit, Label: "the compare with TRaSH Guides", Place: tasks.OnController()}
	if take != TakeOff {
		return []tasks.Unit{{Key: downloadUnit, Label: "the download from GitHub", Place: tasks.OnController()}, compare}, nil
	}
	c, err := comparedIn(ctx, r)
	if err != nil {
		return nil, err
	}
	newest, err := t.cfg.Store.Newest(c)
	if errors.Is(err, ErrBehindLibrary) || err == nil && newest == c.Commit {
		return nil, nil
	}
	return []tasks.Unit{compare}, err
}

func (t *Trash) run(ctx context.Context, u tasks.Unit, p *tasks.Progress) error {
	if u.Key == downloadUnit {
		return t.download(ctx)
	}
	return t.compareHeld(ctx, p)
}

// download fetches TRaSH Guides into the store, sending the last ETag
// only while the store holds the library's commit, and records the
// outcome. A failure is the unit's error in words.
func (t *Trash) download(ctx context.Context) error {
	var etag string
	err := t.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		st, err := db.New(r).GetState(ctx)
		if errors.Is(err, storage.ErrNoRows) {
			return nil
		}
		if err == nil && st.Etag != nil && t.cfg.Store.Has(st.Commit) {
			etag = *st.Etag
		}
		return err
	})
	if err != nil {
		return err
	}
	fetched, failed := t.cfg.Fetcher.Fetch(ctx, t.cfg.Store, etag)
	var cause string
	if failed != nil {
		cause = t.failureWords(failed)
	}
	err = t.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		if failed != nil {
			return q.PutFailure(ctx, &cause)
		}
		return q.PutChecked(ctx, db.PutCheckedParams{CheckedAt: storage.FromTime(time.Now()), Etag: &fetched.ETag})
	})
	if err != nil {
		return err
	}
	t.cfg.Changed.Publish(ctx, Changed{})
	if failed != nil {
		return errors.New(cause)
	}
	return nil
}

// failureWords is why a download failed, as the TRaSH Guides section and
// the Scheduled tasks warning say it.
func (t *Trash) failureWords(err error) string {
	if limited, ok := errors.AsType[*RateLimitedError](err); ok {
		at := entry.Context{Now: time.Now(), Zone: t.cfg.Zone()}.At(limited.Until)
		return "GitHub is limiting requests from this server until " + strings.TrimPrefix(strings.TrimPrefix(at, "at "), "on ") + "."
	}
	if _, ok := errors.AsType[*NotRespondingError](err); ok {
		return "GitHub isn't responding."
	}
	if _, ok := errors.AsType[*ChecksumError](err); ok {
		return "The files from GitHub didn't match their checksums."
	}
	if _, ok := errors.AsType[*TruncatedError](err); ok {
		return "GitHub sent only part of TRaSH Guides' file list."
	}
	return err.Error()
}

// compareHeld compares the library with the newest snapshot held and
// follows it as Changes from TRaSH Guides says. With no snapshot as new
// as the library's, as after a restore onto a new machine before a
// download, it compares nothing.
func (t *Trash) compareHeld(ctx context.Context, p *tasks.Progress) error {
	snap, err := t.Current(ctx)
	if errors.Is(err, ErrBehindLibrary) {
		p.Note("Compared nothing: SlipStream needs to reach GitHub once to read the TRaSH Guides the library follows.")
		return nil
	}
	if err != nil {
		return err
	}
	var take Take
	err = t.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		take, err = takeIn(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	f, err := t.Follow(ctx, snap, take)
	if err != nil {
		return err
	}
	p.Note(f.words())
	return nil
}

func (f Followed) words() string {
	var out []string
	switch {
	case f.Applied == 1:
		out = append(out, "Applied TRaSH Guides' changes to 1 Custom Format or Target.")
	case f.Applied > 1:
		out = append(out, fmt.Sprintf("Applied TRaSH Guides' changes to %d Custom Formats and Targets.", f.Applied))
	}
	if f.Waiting > 0 {
		out = append(out, WaitingWords(f.Waiting))
	}
	if len(out) == 0 {
		return "Everything follows TRaSH Guides."
	}
	return strings.Join(out, " ")
}

// ErrCheckOff is Check now while the check isn't listed: nothing follows
// TRaSH Guides, or Changes from TRaSH Guides is Don't check.
var ErrCheckOff = errors.New("the TRaSH Guides check isn't listed")

// CheckNow runs the check now for the Admin by.
func (t *Trash) CheckNow(ctx context.Context, by storage.UUID) (tasks.RunID, error) {
	st, err := t.cfg.Tasks.Start(ctx, tasks.Start{Task: TaskID, Trigger: tasks.ByRunNow, By: by})
	if errors.Is(err, tasks.ErrUnknownTask) {
		return 0, ErrCheckOff
	}
	return st.Run, err
}
