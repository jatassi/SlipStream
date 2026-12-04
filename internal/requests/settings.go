package requests

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

const day = 24 * time.Hour

var (
	Open         = setting.Switch{Key: "requests.open", Label: "Take Requests", Default: true}
	DelayedAfter = setting.Duration{Key: "requests.delayedAfter", Label: "Mark a Request Delayed after", Default: 3 * day, Min: day, Max: 30 * day, Step: day}
	LongestGap   = setting.Duration{Key: "requests.longestGap", Label: "Search for a requested file at least every", Default: day, Min: time.Hour, Max: 7 * day, Step: time.Hour}
	Searches     = setting.Count{Key: "requests.searches", Label: "Member searches a minute", Default: 60, Min: 1, Max: 600, Unit: setting.Noun{One: "search", Many: "searches"}}
	ReadyWait    = setting.Duration{
		Key: "requests.readyWait", Label: "Wait before sending Ready to watch", Default: 15 * time.Minute, Min: 0, Max: day, Step: time.Minute,
		Description: "Ready to watch notices for one Request inside this time go out as one. Your bell and connections wait too.",
	}
)

// limitSetting is type t's default limit, labeled with its plural noun
// and "a week".
func limitSetting(t works.TypeID, d works.Description) setting.Limit {
	first, size := utf8.DecodeRuneInString(d.Work.Many)
	return setting.Limit{
		Key: "requests.limit." + string(t), Label: string(unicode.ToUpper(first)) + d.Work.Many[size:] + " a week",
		Default: setting.LimitValue{Count: DefaultWeekly}, Min: 0, Max: maxWeekly, Unit: setting.Noun{One: strings.ToLower(d.Work.One), Many: strings.ToLower(d.Work.Many)}, Zero: "Approve each one myself",
	}
}

// Panel is the Requests section of Settings, over requests_settings and
// requests_default_limit: Take Requests and each requestable type's
// default limit, then the settings under Details.
func (s *Requests) Panel() setting.Panel { return panel{s} }

type panel struct{ s *Requests }

func (p panel) limits() []setting.Limit {
	out := make([]setting.Limit, len(p.s.cfg.Requestable))
	for i, t := range p.s.cfg.Requestable {
		d, _ := p.s.cfg.Works.Describe(t)
		out[i] = limitSetting(t, d)
	}
	return out
}

func (p panel) Fields(ctx context.Context) ([]setting.Field, error) {
	var row db.RequestsSetting
	var stored []db.RequestsDefaultLimit
	err := p.s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		q := db.New(r)
		var err error
		if row, err = q.GetSettings(ctx); err != nil {
			return err
		}
		stored, err = q.ListDefaultLimits(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	var open *bool
	if row.Open != nil {
		open = new(*row.Open == 1)
	}
	fields := []setting.Field{Open.Field(open)}
	for i, l := range p.limits() {
		var v *setting.LimitValue
		if j := slices.IndexFunc(stored, func(d db.RequestsDefaultLimit) bool { return d.ContentType == p.s.cfg.Requestable[i] }); j >= 0 {
			v = &setting.LimitValue{NoLimit: stored[j].Weekly == nil}
			if stored[j].Weekly != nil {
				v.Count = *stored[j].Weekly
			}
		}
		fields = append(fields, l.Field(v))
	}
	return append(fields, DelayedAfter.Field(row.DelayedAfterSeconds), LongestGap.Field(row.LongestGapSeconds), Searches.Field(row.SearchesAMinute), ReadyWait.Field(row.ReadyWaitSeconds)), nil
}

// Apply stores the patch in one Write, all or none, then settles a pass
// so Members read the new values: every Request when the Delayed time
// moved. A longest gap at or above the Delayed time is *GapTooLongError
// on the key that moved.
func (p panel) Apply(ctx context.Context, patch setting.Patch) error {
	if len(patch) == 0 {
		return nil
	}
	err := p.s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return p.storeIn(ctx, tx, patch)
	})
	if err != nil {
		return err
	}
	_, delayedMoved := patch[DelayedAfter.Key]
	return p.s.settleNow(ctx, touch{all: delayedMoved})
}

func (p panel) storeIn(ctx context.Context, tx *storage.Tx[storage.Library], patch setting.Patch) error {
	q := db.New(tx)
	row, err := q.GetSettings(ctx)
	if err != nil {
		return err
	}
	next := db.SetSettingsParams{Open: row.Open, DelayedAfterSeconds: row.DelayedAfterSeconds, LongestGapSeconds: row.LongestGapSeconds, SearchesAMinute: row.SearchesAMinute, ReadyWaitSeconds: row.ReadyWaitSeconds}
	limits := map[works.TypeID]setting.Stored[setting.LimitValue]{}
	parse := map[string]func(json.RawMessage) error{
		Open.Key: func(raw json.RawMessage) error {
			v, err := Open.ParseJSON(raw)
			next.Open = nil
			if on := v.Override(); on != nil {
				var n int64
				if *on {
					n = 1
				}
				next.Open = &n
			}
			return err
		},
		DelayedAfter.Key: into(DelayedAfter.ParseJSON, &next.DelayedAfterSeconds),
		LongestGap.Key:   into(LongestGap.ParseJSON, &next.LongestGapSeconds),
		Searches.Key:     into(Searches.ParseJSON, &next.SearchesAMinute),
		ReadyWait.Key:    into(ReadyWait.ParseJSON, &next.ReadyWaitSeconds),
	}
	for i, l := range p.limits() {
		parse[l.Key] = func(raw json.RawMessage) error {
			v, err := l.ParseJSON(raw)
			limits[p.s.cfg.Requestable[i]] = v
			return err
		}
	}
	for _, key := range slices.Sorted(maps.Keys(patch)) {
		one, ok := parse[key]
		if !ok {
			return &setting.UnknownKeyError{Key: key}
		}
		if err := one(patch[key]); err != nil {
			return err
		}
	}
	if err := gapRefusal(patch, LongestGap.Value(next.LongestGapSeconds), DelayedAfter.Value(next.DelayedAfterSeconds)); err != nil {
		return err
	}
	if err := q.SetSettings(ctx, next); err != nil {
		return err
	}
	for _, t := range slices.Sorted(maps.Keys(limits)) {
		if err := setLimitIn(ctx, q, t, limits[t].Override()); err != nil {
			return err
		}
	}
	return nil
}

// setLimitIn stores type t's default limit v, resetting it when v is nil.
func setLimitIn(ctx context.Context, q *db.Queries, t works.TypeID, v *setting.LimitValue) error {
	switch {
	case v == nil:
		return q.ResetDefaultLimit(ctx, t)
	case v.NoLimit:
		return q.SetDefaultLimit(ctx, db.SetDefaultLimitParams{ContentType: t})
	}
	return q.SetDefaultLimit(ctx, db.SetDefaultLimitParams{ContentType: t, Weekly: &v.Count})
}

// GapTooLongError refuses a patch that leaves longestGap at or above
// delayedAfter, naming the key the patch moved.
type GapTooLongError struct {
	Key          string
	Gap, Delayed time.Duration
}

func (e *GapTooLongError) Error() string {
	return "the longest gap between searches is " + e.Gap.String() + ", which isn't shorter than the Delayed time of " + e.Delayed.String()
}

// gapRefusal refuses a gap at or above the Delayed time on the key the
// patch moved: the longest gap, else the Delayed time.
func gapRefusal(patch setting.Patch, gap, delayed time.Duration) error {
	if gap < delayed {
		return nil
	}
	for _, key := range []string{LongestGap.Key, DelayedAfter.Key} {
		if _, moved := patch[key]; moved {
			return &GapTooLongError{Key: key, Gap: gap, Delayed: delayed}
		}
	}
	return nil
}

// into parses a value with parse and keeps its override in to.
func into[T any](parse func(json.RawMessage) (setting.Stored[T], error), to **T) func(json.RawMessage) error {
	return func(raw json.RawMessage) error {
		v, err := parse(raw)
		*to = v.Override()
		return err
	}
}
