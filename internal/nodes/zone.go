package nodes

import (
	"context"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/nodes/internal/db"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

// TimeZoneKey is the Time zone setting: an IANA name, or "" for the
// Controller's clock.
const TimeZoneKey = "nodes.timeZone"

// ParseTimeZone is name as the Time zone stores it: nil resets it to the
// Controller's clock, and a name time.LoadLocation can't load is refused.
func ParseTimeZone(name *string) (string, error) {
	if name == nil || *name == "" {
		return "", nil
	}
	if _, err := time.LoadLocation(*name); err != nil {
		return "", &setting.RangeError{Key: TimeZoneKey, Sentence: "There's no time zone named " + *name + ". Choose one from the list."}
	}
	return *name, nil
}

// Zone is the stored Time zone, nil while it is the Controller's clock.
func (s *Service) Zone() *time.Location { return s.zone.Load() }

func (s *Service) loadZone(ctx context.Context, r storage.Reader[file]) error {
	name, err := db.New(r).GetTimeZone(ctx)
	if err != nil {
		return fmt.Errorf("read the Time zone: %w", err)
	}
	return s.cacheZone(name)
}

func (s *Service) cacheZone(name string) error {
	if name == "" {
		s.zone.Store(nil)
		return nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("load the Time zone %s: %w", name, err)
	}
	s.zone.Store(loc)
	return nil
}

func (s *Service) TimeZoneField(ctx context.Context) (setting.ZoneField, error) {
	name, err := db.New(s.cfg.Library).GetTimeZone(ctx)
	if err != nil {
		return setting.ZoneField{}, fmt.Errorf("read the Time zone: %w", err)
	}
	clock, _ := time.Now().In(s.cfg.Clock).Zone()
	return setting.ZoneField{
		About:   setting.About{Key: TimeZoneKey, Label: "Time zone", Source: "database", Applies: "live", IsDefault: name == ""},
		Kind:    "zone",
		Value:   name,
		Running: name,
		Clock:   clock,
	}, nil
}

// SetTimeZone stores name, which ParseTimeZone answered.
func (s *Service) SetTimeZone(ctx context.Context, name string) error {
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return db.New(tx).SetTimeZone(ctx, name)
	})
	if err != nil {
		return fmt.Errorf("set the Time zone: %w", err)
	}
	return s.cacheZone(name)
}
