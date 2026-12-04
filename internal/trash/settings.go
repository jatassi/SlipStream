package trash

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
)

// Take is what a check does with TRaSH Guides' changes.
type Take string

const (
	// TakeApply applies every change that deletes no file, and holds the
	// rest and every naming change for the Admin.
	TakeApply Take = "apply"
	// TakeReview holds every change for the Admin.
	TakeReview Take = "review"
	// TakeOff hides the check task. A Controller start still compares the
	// library with a bundle newer than what it follows.
	TakeOff Take = "off"
)

// TaskID is the TRaSH Guides check.
const TaskID tasks.TaskID = "trash-check"

const day = 24 * time.Hour

// The TRaSH Guides section's settings: TakeSetting stored in
// trash_settings, Cadence the check task's, which tasks stores.
var (
	TakeSetting = setting.Choice[Take]{
		Key: "trash.take", Label: "Changes from TRaSH Guides", Default: TakeApply,
		Options: []setting.Option[Take]{
			{Value: TakeApply, Label: "Apply automatically"},
			{Value: TakeReview, Label: "Let me review first"},
			{Value: TakeOff, Label: "Don't check"},
		},
	}
	Cadence = setting.Duration{
		Key: "tasks." + string(TaskID) + ".cadence", Label: "TRaSH Guides check runs every",
		Default: day, Min: time.Hour, Max: 7 * day, Step: time.Hour,
		Floor: "GitHub limits how many requests a server that isn't signed in may send, and every SlipStream install reads TRaSH Guides from it.",
	}
)

func takeIn(ctx context.Context, r storage.Reader[storage.Library]) (Take, error) {
	row, err := db.New(r).GetSettings(ctx)
	if err != nil {
		return "", err
	}
	return TakeSetting.Value((*Take)(row.Take)), nil
}

// Settings is the TRaSH Guides section's settings.
func (t *Trash) Settings() setting.Panel { return panel{t} }

type panel struct{ t *Trash }

func (p panel) Fields(ctx context.Context) ([]setting.Field, error) {
	var row db.TrashSetting
	var every *int64
	err := p.t.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		if row, err = db.New(r).GetSettings(ctx); err != nil {
			return err
		}
		every, err = p.t.cfg.Tasks.EveryIn(ctx, r, TaskID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return []setting.Field{TakeSetting.Field((*Take)(row.Take)), Cadence.Field(every)}, nil
}

// Apply checks the whole patch, then stores "Changes from TRaSH Guides"
// in one Write and the check's cadence through tasks. A move to Apply
// automatically runs a check, which applies the held changes that pass.
func (p panel) Apply(ctx context.Context, patch setting.Patch) error {
	for _, key := range slices.Sorted(maps.Keys(patch)) {
		if key != TakeSetting.Key && key != Cadence.Key {
			return &setting.UnknownKeyError{Key: key}
		}
	}
	var cadence *setting.Stored[int64]
	if raw, ok := patch[Cadence.Key]; ok {
		v, err := Cadence.ParseJSON(raw)
		if err != nil {
			return err
		}
		cadence = &v
	}
	applying := false
	if raw, ok := patch[TakeSetting.Key]; ok {
		v, err := TakeSetting.ParseJSON(raw)
		if err != nil {
			return err
		}
		err = p.t.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			was, err := takeIn(ctx, tx)
			if err != nil {
				return err
			}
			applying = was != TakeApply && TakeSetting.Value(v.Override()) == TakeApply
			return db.New(tx).SetTake(ctx, (*string)(v.Override()))
		})
		if err != nil {
			return err
		}
	}
	if cadence != nil {
		if err := p.t.cfg.Tasks.SetCadence(ctx, TaskID, *cadence); err != nil {
			return err
		}
	}
	p.t.cfg.Changed.Publish(ctx, Changed{})
	if applying {
		p.t.cfg.Tasks.Soon(TaskID)
	}
	return nil
}
