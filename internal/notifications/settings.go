package notifications

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

const day = 24 * time.Hour

// The Notifications section: one stored value each. Every other bound is
// in Timings or a constant.
var (
	HealthWait = setting.Duration{
		Key: "notifications.healthWait", Label: "Wait before sending a new Health item",
		Default: 5 * time.Minute, Min: 0, Max: time.Hour, Step: time.Minute,
	}
	GiveUp = setting.Duration{
		Key: "notifications.giveUpAfter", Label: "Give up on a message after",
		Default: day, Min: time.Hour, Max: 7 * day, Step: time.Hour,
	}
	WarnAfter = setting.Duration{
		Key: "notifications.warnAfter", Label: "Warn when a connection has failed for",
		Default: 15 * time.Minute, Min: time.Minute, Max: day, Step: time.Minute,
	}
	MemberLocal = setting.Switch{
		Key:         "notifications.memberLocal",
		Label:       "Let Member connections send to your local network",
		Description: "Off, a Member's connection sends only to public addresses, so it can't send to your router or NAS.",
	}
)

// Settings is the Notifications section's panel. Apply stores the patch
// all or none in one Write, then wakes the dispatcher and tells screens,
// so Health asks again with the new warn time, and wakes the Member
// connections paused for what the patch allows now.
func (s *Service) Settings() setting.Panel { return panel{s} }

type panel struct{ s *Service }

// column is one setting stored in notifications_settings: its field over
// the row, and the write a patch value parses to.
type column struct {
	key   string
	field func(db.NotificationsSetting) setting.Field
	parse func(json.RawMessage) (func(context.Context, *db.Queries) error, error)
}

func columnOf[T any, F setting.Field](key string, field func(*T) F, parse func(json.RawMessage) (setting.Stored[T], error), get func(db.NotificationsSetting) *T, set func(*db.Queries, context.Context, *T) error) column {
	return column{
		key:   key,
		field: func(r db.NotificationsSetting) setting.Field { return field(get(r)) },
		parse: func(raw json.RawMessage) (func(context.Context, *db.Queries) error, error) {
			v, err := parse(raw)
			if err != nil {
				return nil, err
			}
			return func(ctx context.Context, q *db.Queries) error { return set(q, ctx, v.Override()) }, nil
		},
	}
}

var rowSettings = []column{
	columnOf(HealthWait.Key, HealthWait.Field, HealthWait.ParseJSON, func(r db.NotificationsSetting) *int64 { return r.HealthWaitSeconds }, (*db.Queries).SetHealthWait),
	columnOf(GiveUp.Key, GiveUp.Field, GiveUp.ParseJSON, func(r db.NotificationsSetting) *int64 { return r.GiveUpSeconds }, (*db.Queries).SetGiveUp),
	columnOf(WarnAfter.Key, WarnAfter.Field, WarnAfter.ParseJSON, func(r db.NotificationsSetting) *int64 { return r.WarnSeconds }, (*db.Queries).SetWarn),
	columnOf(MemberLocal.Key, MemberLocal.Field, MemberLocal.ParseJSON, func(r db.NotificationsSetting) *bool { return r.MemberLocal }, (*db.Queries).SetMemberLocal),
}

func (p panel) Fields(ctx context.Context) ([]setting.Field, error) {
	var row db.NotificationsSetting
	err := p.s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		var err error
		row, err = db.New(r).GetSettings(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]setting.Field, len(rowSettings))
	for i, c := range rowSettings {
		out[i] = c.field(row)
	}
	return out, nil
}

func (p panel) Apply(ctx context.Context, patch setting.Patch) error {
	var sets []func(context.Context, *db.Queries) error
	for key, raw := range patch {
		i := slices.IndexFunc(rowSettings, func(c column) bool { return c.key == key })
		if i < 0 {
			return &setting.UnknownKeyError{Key: key}
		}
		set, err := rowSettings[i].parse(raw)
		if err != nil {
			return err
		}
		sets = append(sets, set)
	}
	if len(sets) == 0 {
		return nil
	}
	err := p.s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		q := db.New(tx)
		for _, set := range sets {
			if err := set(ctx, q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	p.s.ring()
	p.s.cfg.Changed.Publish(ctx, Changed{Connections: true})
	if err := p.s.Freshened(ctx); err != nil {
		p.s.cfg.Log.Error("resume the Member connections the settings allow now", "err", err.Error())
	}
	return nil
}

func (s *Service) memberLocal(ctx context.Context) (bool, error) {
	var on *bool
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		row, err := db.New(r).GetSettings(ctx)
		on = row.MemberLocal
		return err
	})
	return MemberLocal.Value(on), err
}
