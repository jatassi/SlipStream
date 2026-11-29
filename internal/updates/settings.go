package updates

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

type Install string

const (
	InstallAutomatic Install = "automatic"
	InstallTell      Install = "tell"
)

type Versions string

const (
	VersionsStable Versions = "stable"
	VersionsBeta   Versions = "beta"
)

var (
	InstallSetting = setting.Choice[Install]{Key: "updates.install", Label: "Install updates", Default: InstallAutomatic, Options: []setting.Option[Install]{
		{Value: InstallAutomatic, Label: "Automatically in the Maintenance window"}, {Value: InstallTell, Label: "Only tell me"},
	}}
	VersionsSetting = setting.Choice[Versions]{Key: "updates.versions", Label: "Versions to install", Default: VersionsStable, Options: []setting.Option[Versions]{
		{Value: VersionsStable, Label: "Stable versions only"}, {Value: VersionsBeta, Label: "Stable and beta versions"},
	}}
	WaitSetting = setting.Duration{
		Key: "updates.wait", Label: "Wait before installing a new version", Default: 24 * time.Hour, Min: 0, Max: 30 * 24 * time.Hour, Step: time.Hour,
		Description: "Counted from when the version was published. Update now ignores it.",
	}
	CheckCadence = setting.Duration{
		Key: "tasks.update-check.cadence", Label: "Check for updates every", Default: 24 * time.Hour, Min: time.Hour, Max: 7 * 24 * time.Hour, Step: time.Hour,
		Floor: "GitHub allows 60 checks an hour from one network.",
	}
	InstallDays = setting.Duration{Key: "tasks.update-install.cadence", Label: "Install updates every", Default: 24 * time.Hour, Min: 24 * time.Hour, Max: 7 * 24 * time.Hour, Step: 24 * time.Hour}
)

type Settings struct {
	Install  Install
	Versions Versions
	Wait     time.Duration
}

// Settings is the Updates section: updates_settings, and the two tasks'
// cadences, which tasks stores.
func (u *Updates) Settings() setting.Panel { return panel{u} }

type panel struct{ u *Updates }

func (p panel) Fields(ctx context.Context) ([]setting.Field, error) {
	var row db.SettingsRow
	err := p.u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		row, err = storedSettings(ctx, r)
		return err
	})
	if err != nil {
		return nil, err
	}
	check, err := p.u.cfg.Tasks.Every(ctx, CheckTaskID)
	if err != nil {
		return nil, err
	}
	install, err := p.u.cfg.Tasks.Every(ctx, InstallTaskID)
	if err != nil {
		return nil, err
	}
	return []setting.Field{
		InstallSetting.Field((*Install)(row.Install)),
		VersionsSetting.Field((*Versions)(row.Versions)),
		WaitSetting.Field(row.WaitS),
		CheckCadence.Field(check),
		InstallDays.Field(install),
	}, nil
}

// Apply stores the patch, all or none: updates_settings in one Write,
// which tells each beta version found while Stable versions only stood
// once Stable and beta versions is chosen, then the cadences through
// tasks.
func (p panel) Apply(ctx context.Context, patch setting.Patch) error {
	cadences := map[tasks.TaskID]setting.Stored[int64]{}
	for id, d := range map[tasks.TaskID]setting.Duration{CheckTaskID: CheckCadence, InstallTaskID: InstallDays} {
		if raw, ok := patch[d.Key]; ok {
			v, err := d.ParseJSON(raw)
			if err != nil {
				return err
			}
			cadences[id] = v
		}
	}
	if err := p.u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := store(ctx, tx, patch); err != nil {
			return err
		}
		return p.u.tellIn(ctx, tx)
	}); err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(cadences)) {
		if err := p.u.cfg.Tasks.SetCadence(ctx, id, cadences[id]); err != nil {
			return err
		}
	}
	return nil
}

func store(ctx context.Context, tx *storage.Tx[storage.Library], patch setting.Patch) error {
	row, err := storedSettings(ctx, tx)
	if err != nil {
		return err
	}
	next := db.SetSettingsParams(row)
	stored := map[string]func(json.RawMessage) error{
		CheckCadence.Key: func(json.RawMessage) error { return nil },
		InstallDays.Key:  func(json.RawMessage) error { return nil },
		InstallSetting.Key: func(raw json.RawMessage) error {
			v, err := InstallSetting.ParseJSON(raw)
			next.Install = (*string)(v.Override())
			return err
		},
		VersionsSetting.Key: func(raw json.RawMessage) error {
			v, err := VersionsSetting.ParseJSON(raw)
			next.Versions = (*string)(v.Override())
			return err
		},
		WaitSetting.Key: func(raw json.RawMessage) error {
			v, err := WaitSetting.ParseJSON(raw)
			next.WaitS = v.Override()
			return err
		},
	}
	for _, key := range slices.Sorted(maps.Keys(patch)) {
		parse, ok := stored[key]
		if !ok {
			return &setting.UnknownKeyError{Key: key}
		}
		if err := parse(patch[key]); err != nil {
			return err
		}
	}
	return db.New(tx).SetSettings(ctx, next)
}

// storedSettings is updates_settings' row, all null before the first
// change.
func storedSettings(ctx context.Context, r storage.Reader[storage.Library]) (db.SettingsRow, error) {
	row, err := db.New(r).Settings(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return db.SettingsRow{}, nil
	}
	return row, err
}

func settingsOf(row db.SettingsRow) Settings {
	return Settings{
		Install:  InstallSetting.Value((*Install)(row.Install)),
		Versions: VersionsSetting.Value((*Versions)(row.Versions)),
		Wait:     WaitSetting.Value(row.WaitS),
	}
}
