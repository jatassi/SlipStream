// The core stores and compares each node's key and never parses it. A
// refresh keeps every id: a node its source stops listing is withdrawn,
// with a time, never deleted.
package works

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works/internal/db"
)

type file = storage.Library

//go:embed schema/*.sql
var schemaFiles embed.FS

func Schema() storage.Schema[file] { return storage.NewSchema[file]("works", schemaFiles) }

type (
	WorkID  = db.WorkID
	LevelID = db.LevelID
	ItemID  = db.ItemID
	TypeID  = db.TypeID
	// Key is a node's identity at its source, 1 to 200 bytes, unique among
	// one Work's levels and among its Items. A Work's key never changes.
	Key = db.Key
)

const maxKey = 200

func ParseKey(s string) (Key, error) {
	if s == "" || len(s) > maxKey {
		return "", fmt.Errorf("a key is 1 to %d bytes, not %d", maxKey, len(s))
	}
	return Key(s), nil
}

type Timings struct {
	// Fetch bounds one Search or Fetch of a metadata source.
	Fetch time.Duration `yaml:"fetch"`
}

func DefaultTimings() Timings { return Timings{Fetch: 30 * time.Second} }

// Changed names the Works that read differently now, at least one.
type Changed struct {
	WorkIDs []string `json:"workIds" nullable:"false"`
}

// Removed names the Works deleted.
type Removed struct {
	WorkIDs []string `json:"workIds" nullable:"false"`
}

func ChangedOf(ids ...WorkID) Changed { return Changed{WorkIDs: idStrings(ids)} }

func RemovedOf(ids ...WorkID) Removed { return Removed{WorkIDs: idStrings(ids)} }

func idStrings(ids []WorkID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

type ContentTypesChanged struct {
	ContentType string `json:"contentType" pattern:"^[a-z][a-z0-9]{1,15}$"`
}

type TypeChanged struct {
	ContentType string `json:"contentType" pattern:"^[a-z][a-z0-9]{1,15}$"`
}

var (
	ChangedEvent             = live.AdminEvent[Changed]("works.changed")
	RemovedEvent             = live.AdminEvent[Removed]("works.removed")
	ContentTypesChangedEvent = live.EveryoneEvent[ContentTypesChanged]("works.content-types-changed")
	// TypeChangedEvent means every Work of the type may read differently,
	// so a page refetches the type's Works instead of hearing one
	// works.changed per Work.
	TypeChangedEvent = live.AdminEvent[TypeChanged]("works.type-changed")
)

type Publisher[T any] interface {
	Publish(ctx context.Context, v T)
}

var (
	// ErrNotFound and ErrUnavailable are what a Content Type wraps: its
	// source has no record with the key, or didn't answer.
	ErrNotFound    = errors.New("the metadata source has no record with that key")
	ErrUnavailable = errors.New("the metadata source didn't respond")
	ErrInvalid     = errors.New("the metadata source sent a record SlipStream can't use")
	ErrRefused     = errors.New("the metadata source refused the key")
	// ErrPinRefused is ErrRefused for the PIN beside a key the source takes.
	ErrPinRefused error = pinRefused{}

	ErrNoType       = errors.New("no Content Type has that id")
	ErrTypeOff      = errors.New("that Content Type is turned off")
	ErrTypeInUse    = errors.New("the Content Type still holds Works")
	ErrLastType     = errors.New("the Content Type is the only one turned on")
	ErrNoWork       = errors.New("no Work has that id")
	ErrGoneUpstream = errors.New("the metadata source no longer has this Work")
	// ErrNotOnSource is a record another provider found that the type's
	// source doesn't list, so it can't be added.
	ErrNotOnSource = errors.New("the metadata source doesn't list this record")
	// ErrOrderUnavailable is an order the Work's source doesn't list its
	// Items in.
	ErrOrderUnavailable = errors.New("the metadata source doesn't list this Work in that order")
	// ErrNotInWork is a level or Item id that names a node of another
	// Work, or none.
	ErrNotInWork = errors.New("the Work has no level or Item with that id")
)

type pinRefused struct{}

func (pinRefused) Error() string        { return "the metadata source refused the PIN" }
func (pinRefused) Is(target error) bool { return target == ErrRefused }

// SourceError is a metadata call that failed at its source. Err is
// ErrNotFound, ErrRefused, ErrUnavailable or ErrInvalid.
type SourceError struct {
	// Source names the provider in words, such as "TMDB".
	Source string
	// Until is when a rate-limited source accepts requests again.
	Until time.Time
	Words string
	Err   error
}

func (e *SourceError) Error() string {
	if e.Words == "" {
		return e.Source + ": " + e.Err.Error()
	}
	return e.Source + ": " + e.Words
}

func (e *SourceError) Unwrap() error { return e.Err }

type Config struct {
	Library  *storage.DB[file]
	Catalogs map[TypeID]Catalog
	Source   Source
	// Artwork fetches the images a new Work's kinds prefetch, after the add
	// commits.
	Artwork interface {
		Prefetch(wants []artwork.Want)
	}
	Timings      Timings
	ItemsAdded   ItemsAdded
	Changed      Publisher[Changed]
	Removed      Publisher[Removed]
	TypesChanged Publisher[ContentTypesChanged]
	TypeChanged  Publisher[TypeChanged]
	Log          *slog.Logger
}

// ItemsAdded hears of the monitored Items a refresh inserted into work,
// in the refresh's Write.
type ItemsAdded func(ctx context.Context, tx *storage.Tx[storage.Library], work WorkID, items []ItemID) error

// NoItemsAdded hears nothing.
func NoItemsAdded(context.Context, *storage.Tx[storage.Library], WorkID, []ItemID) error { return nil }

type Works struct {
	cfg   Config
	ids   []TypeID
	types map[TypeID]registered
}

type registered struct {
	catalog Catalog
	desc    Description
}

// Open describes every Content Type, panicking on a description that
// breaks a rule, and refuses a library holding Works of a type this binary
// does not register with a *storage.RefusedError.
func Open(ctx context.Context, cfg Config) (*Works, error) {
	w := &Works{cfg: cfg, ids: slices.Sorted(maps.Keys(cfg.Catalogs)), types: map[TypeID]registered{}}
	for _, id := range w.ids {
		c := cfg.Catalogs[id]
		d := c.Describe()
		if err := validate(d); err != nil {
			panic(fmt.Sprintf("works: content type %s: %v", id, err))
		}
		w.types[id] = registered{catalog: c, desc: d}
	}
	datedKeysUnique(w.ids, w.types)
	held, err := db.New(cfg.Library).HeldTypes(ctx)
	if err != nil {
		return nil, fmt.Errorf("open works: %w", err)
	}
	for _, id := range held {
		if _, ok := w.types[id]; !ok {
			return nil, &storage.RefusedError{Err: fmt.Errorf("library.db has Works of Content Type %s, which this version of SlipStream doesn't include", id)}
		}
	}
	if err := w.catchUpTitles(ctx); err != nil {
		return nil, fmt.Errorf("open works: index titles: %w", err)
	}
	return w, nil
}

var fieldKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

func validate(d Description) error {
	switch {
	case d.Name == "":
		return errors.New("its name is empty")
	case iconNames[d.Icon] == "":
		return errors.New("it has no icon")
	case d.Source == "":
		return errors.New("it names no source")
	case itemsNames[d.Items] == "":
		return errors.New("it has no Items shape")
	case d.Items == ItemsOne && len(d.Levels) > 0:
		return errors.New("it holds one Item and declares levels")
	case d.Aside != (Noun{}) && len(d.Levels) == 0:
		return errors.New("it names an aside and declares no levels")
	}
	nouns := append([]Noun{d.Work, d.Item}, d.Levels...)
	if d.Aside != (Noun{}) {
		nouns = append(nouns, d.Aside)
	}
	for _, n := range nouns {
		if n.One == "" || n.Many == "" {
			return fmt.Errorf("noun %+v needs both One and Many", n)
		}
	}
	declared, err := validateFields(d)
	if err != nil {
		return err
	}
	for _, err := range []error{validateArtwork(d), validatePlaces(d.Fields), validateFieldRefs(d, declared), validateArt(d), validateRatings(d.Ratings), validateDated(d.Dated)} {
		if err != nil {
			return err
		}
	}
	return nil
}

// validateFields answers each tier's fields by key.
func validateFields(d Description) (map[Tier]map[string]FieldSpec, error) {
	declared := map[Tier]map[string]FieldSpec{}
	for _, f := range d.Fields {
		switch {
		case !fieldKey.MatchString(f.Key):
			return nil, fmt.Errorf("field key %s isn't %s", f.Key, fieldKey)
		case f.Label == "":
			return nil, fmt.Errorf("field %s has no label", f.Key)
		case f.Tier != TierWork && f.Tier != TierItem && (f.Tier < 1 || int(f.Tier) > len(d.Levels)):
			return nil, fmt.Errorf("field %s sits at %s, which the type doesn't declare", f.Key, f.Tier)
		case kindNames[f.Kind] == "":
			return nil, fmt.Errorf("field %s has no kind", f.Key)
		}
		if _, twice := declared[f.Tier][f.Key]; twice {
			return nil, fmt.Errorf("field %s is declared twice on %s", f.Key, f.Tier)
		}
		if declared[f.Tier] == nil {
			declared[f.Tier] = map[string]FieldSpec{}
		}
		declared[f.Tier][f.Key] = f
	}
	return declared, nil
}

// validateFieldRefs holds each field's list flags, With and Art to what
// the type declares.
func validateFieldRefs(d Description, declared map[Tier]map[string]FieldSpec) error {
	for _, f := range d.Fields {
		if err := validateListing(f); err != nil {
			return err
		}
		if with, ok := declared[f.Tier][f.With]; f.With != "" && (!ok || with.Kind != KindText || f.With == f.Key) {
			return fmt.Errorf("field %s is shown with %s, which is no other text field of %s", f.Key, f.With, f.Tier)
		}
		if f.Art != "" && !hasWorkKind(d.Artwork, f.Art, "") {
			return fmt.Errorf("field %s shows art %s, which is no Work-tier artwork kind", f.Key, f.Art)
		}
	}
	return nil
}

func validateArt(d Description) error {
	for _, role := range []struct {
		name, key string
		shape     artwork.Shape
	}{{"poster", d.Art.Poster, artwork.ShapePoster}, {"backdrop", d.Art.Backdrop, artwork.ShapeBackdrop}, {"title", d.Art.Title, artwork.ShapeLogo}} {
		if role.key != "" && !hasWorkKind(d.Artwork, role.key, role.shape) {
			return fmt.Errorf("its %s art %s is no Work-tier artwork kind of shape %s", role.name, role.key, role.shape)
		}
	}
	return nil
}

func validateRatings(sources []RatingSource) error {
	for i, r := range sources {
		if _, ok := RatingSources[r]; !ok {
			return fmt.Errorf("it shows ratings from %s, which RatingSources doesn't list", r)
		}
		if slices.Contains(sources[:i], r) {
			return fmt.Errorf("it shows ratings from %s twice", r)
		}
	}
	return nil
}

func validateDated(kinds []DatedKind) error {
	for i, k := range kinds {
		switch {
		case k.Key == "":
			return errors.New("a dated kind has no key")
		case k.Label == "":
			return fmt.Errorf("dated kind %s has no label", k.Key)
		case slices.ContainsFunc(kinds[:i], func(o DatedKind) bool { return o.Key == k.Key }):
			return fmt.Errorf("it declares dated kind %s twice", k.Key)
		}
	}
	return nil
}

// datedKeysUnique panics when two types declare one dated key, since the
// Calendar's kind filter names a kind by its key alone.
func datedKeysUnique(ids []TypeID, types map[TypeID]registered) {
	owner := map[DatedKey]TypeID{}
	for _, id := range ids {
		for _, k := range types[id].desc.Dated {
			if other, ok := owner[k.Key]; ok {
				panic(fmt.Sprintf("works: content types %s and %s both declare dated kind %s", other, id, k.Key))
			}
			owner[k.Key] = id
		}
	}
}

// validatePlaces holds every field to a place that takes it: tagline and
// overview take one text field each per tier, code one Item-tier text or
// number field, credits take people only and facts take no people.
func validatePlaces(fields []FieldSpec) error {
	type slot struct {
		tier  Tier
		place Place
	}
	held := map[slot]string{}
	for _, f := range fields {
		if len(f.In) == 0 {
			return fmt.Errorf("field %s is in no place", f.Key)
		}
		for i, p := range f.In {
			single := p == PlaceTagline || p == PlaceOverview || p == PlaceCode
			switch {
			case placeNames[p] == "":
				return fmt.Errorf("field %s is in place %d, which doesn't exist", f.Key, p)
			case slices.Contains(f.In[:i], p):
				return fmt.Errorf("field %s is in %s twice", f.Key, p)
			case p == PlaceCode && f.Tier != TierItem:
				return fmt.Errorf("field %s sits at %s, and code takes an Item-tier field", f.Key, f.Tier)
			case p == PlaceCode && f.Kind != KindText && f.Kind != KindNumber:
				return fmt.Errorf("field %s is %s, and code takes text or a number", f.Key, f.Kind)
			case single && p != PlaceCode && f.Kind != KindText:
				return fmt.Errorf("field %s is %s, and %s takes text only", f.Key, f.Kind, p)
			case single && held[slot{f.Tier, p}] != "":
				return fmt.Errorf("fields %s and %s are both in %s at %s, which takes one", held[slot{f.Tier, p}], f.Key, p, f.Tier)
			case p == PlaceCredits && f.Kind != KindPeople:
				return fmt.Errorf("field %s is %s, and credits takes people only", f.Key, f.Kind)
			case p == PlaceFacts && f.Kind == KindPeople:
				return fmt.Errorf("field %s is people, which facts doesn't take", f.Key)
			}
			if single {
				held[slot{f.Tier, p}] = f.Key
			}
		}
	}
	return nil
}

func validateListing(f FieldSpec) error {
	switch {
	case f.List&^listAll != 0:
		return fmt.Errorf("field %s has list flags %b, which aren't all flags", f.Key, f.List)
	case f.List == 0:
		return nil
	case f.Tier != TierWork:
		return fmt.Errorf("field %s sits at %s and is listed, and only Work-tier fields are", f.Key, f.Tier)
	case f.Kind == KindPeople || f.Kind == KindLink:
		return fmt.Errorf("field %s is %s, which the Library can't list", f.Key, f.Kind)
	case f.List.Has(ListSort) && f.Kind == KindTexts:
		return fmt.Errorf("field %s is texts, which the Library can't sort by", f.Key)
	}
	return nil
}

// hasWorkKind is whether kinds holds a Work-tier kind key, of shape when
// shape is set.
func hasWorkKind(kinds []artwork.Kind, key string, shape artwork.Shape) bool {
	return slices.ContainsFunc(kinds, func(k artwork.Kind) bool {
		return k.Tier == TierWork && k.Key == key && (shape == "" || k.Shape == shape)
	})
}

func validateArtwork(d Description) error {
	seen := map[Tier]map[string]bool{}
	for _, k := range d.Artwork {
		_, shapeErr := artwork.ParseShape(string(k.Shape))
		switch {
		case k.Tier != TierWork && k.Tier != TierItem && (k.Tier < 1 || int(k.Tier) > len(d.Levels)):
			return fmt.Errorf("artwork kind %s sits at %s, which the type doesn't declare", k.Key, k.Tier)
		case !fieldKey.MatchString(k.Key):
			return fmt.Errorf("artwork kind %s isn't %s", k.Key, fieldKey)
		case k.Label == "":
			return fmt.Errorf("artwork kind %s has no label", k.Key)
		case shapeErr != nil:
			return fmt.Errorf("artwork kind %s: %w", k.Key, shapeErr)
		case seen[k.Tier][k.Key]:
			return fmt.Errorf("artwork kind %s is declared twice", k.Key)
		}
		if k.Prefetch != "" {
			if _, err := artwork.ParseSize(string(k.Prefetch)); err != nil {
				return fmt.Errorf("artwork kind %s: %w", k.Key, err)
			}
		}
		if seen[k.Tier] == nil {
			seen[k.Tier] = map[string]bool{}
		}
		seen[k.Tier][k.Key] = true
	}
	return nil
}

func Enabled(ctx context.Context, r storage.Reader[file], t TypeID) (bool, error) {
	off, err := db.New(r).IsDisabled(ctx, t)
	return !off, err
}
