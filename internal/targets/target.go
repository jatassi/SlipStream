package targets

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets/internal/db"
)

// Tier is qualities a Target ranks as equal, in the Admin's order. A
// Target's tiers are disjoint and none is empty.
type Tier []Accepted

// Accepted is one quality a Target accepts and its size range. A size can
// only name an accepted quality, because it lives on the quality's row.
type Accepted struct {
	Quality release.Quality
	Size    Size
}

// Size is a range in MiB per minute of covered runtime. A nil Max is no
// limit.
type Size struct {
	Min float64
	Max *float64
}

// Floor is q's size for a Target that names none: its floor, no maximum.
func Floor(q release.Quality) Size { return Size{Min: q.Info().Floor} }

type (
	Attribute = db.Attribute
	Mode      = db.Mode
)

const (
	HDR        = db.HDR
	VideoCodec = db.VideoCodec
	AudioCodec = db.AudioCodec
	Channels   = db.Channels
	Language   = db.Language
)

const (
	Any  = db.Any
	Only = db.Only
	Not  = db.Not
)

// Attributes is every attribute a filter rules on, in the order verdicts
// and the API list them.
func Attributes() []Attribute { return []Attribute{HDR, VideoCodec, AudioCodec, Channels, Language} }

// Filter is one attribute's hard rule. For a multi-valued fact, Only
// passes when a present value is in Values and Not when none is. Values
// is empty under Any and set otherwise.
type Filter[V ~string] struct {
	Mode   Mode
	Values []V
}

type Filters struct {
	HDR      Filter[release.HDR]
	Video    Filter[release.VideoCodec]
	Audio    Filter[release.AudioCodec]
	Channels Filter[release.Channels]
	Language Filter[release.Language]
}

var ErrBadFilter = errors.New("a filter set to Only or Not needs at least one value, Any takes none, and no value can repeat")

// ParseMode reads a mode by name: any, only or not.
func ParseMode(s string) (Mode, error) {
	switch s {
	case "any":
		return Any, nil
	case string(Only), string(Not):
		return Mode(s), nil
	}
	return "", fmt.Errorf("%w: %q isn't a mode", ErrBadFilter, s)
}

// Set sets a's rule from its values by name, as the API and scenarios
// write them.
func (f *Filters) Set(a Attribute, m Mode, values []string) error {
	if (m == Any) != (len(values) == 0) {
		return fmt.Errorf("%w: %s has %d values", ErrBadFilter, a, len(values))
	}
	switch a {
	case HDR:
		return set(&f.HDR, m, values, release.ParseHDR)
	case VideoCodec:
		return set(&f.Video, m, values, release.ParseVideoCodec)
	case AudioCodec:
		return set(&f.Audio, m, values, release.ParseAudioCodec)
	case Channels:
		return set(&f.Channels, m, values, release.ParseChannels)
	case Language:
		return set(&f.Language, m, values, release.ParseLanguage)
	}
	return fmt.Errorf("%w: %q isn't an attribute", ErrBadFilter, a)
}

func set[V ~string](f *Filter[V], m Mode, values []string, parse func(string) (V, error)) error {
	out := Filter[V]{Mode: m}
	for _, s := range values {
		v, err := parse(s)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrBadFilter, err)
		}
		if slices.Contains(out.Values, v) {
			return fmt.Errorf("%w: %s twice", ErrBadFilter, v)
		}
		out.Values = append(out.Values, v)
	}
	*f = out
	return nil
}

// Of is a's rule by name.
func (f *Filters) Of(a Attribute) (mode Mode, values []string) {
	switch a {
	case HDR:
		return named(f.HDR)
	case VideoCodec:
		return named(f.Video)
	case AudioCodec:
		return named(f.Audio)
	case Channels:
		return named(f.Channels)
	case Language:
		return named(f.Language)
	}
	panic("targets: no attribute " + string(a))
}

func named[V ~string](f Filter[V]) (mode Mode, values []string) {
	out := make([]string, len(f.Values))
	for i, v := range f.Values {
		out[i] = string(v)
	}
	return f.Mode, out
}

// Scores are a Target's Custom Format scores. A format Formats leaves out
// scores 0, and Formats holds no 0.
type Scores struct {
	Formats map[formats.ID]int
	// Minimum is the lowest score a Release may have.
	Minimum int
	// UpgradeUntil is the score at which a file at or past the cutoff
	// stops upgrading.
	UpgradeUntil int
	// Increment is how far a Release's score must pass a held file's of
	// the same tier to replace it, at least 1.
	Increment int
}

// Propers is how a Target takes propers and repacks. The zero value,
// PreferAndUpgrade, is a new Target's.
type Propers uint8

const (
	PreferAndUpgrade Propers = iota
	PreferNoUpgrade
	DontPrefer
)

var propersNames = [...]string{"prefer_and_upgrade", "prefer_no_upgrade", "dont_prefer"}

func (p Propers) String() string { return propersNames[p] }

// ParsePropers reads a propers setting by name.
func ParsePropers(s string) (Propers, error) {
	for p := range Propers(len(propersNames)) {
		if p.String() == s {
			return p, nil
		}
	}
	return 0, fmt.Errorf("%q isn't a propers setting", s)
}

// Target is a named encoding goal.
type Target struct {
	ID      TargetID
	Name    string
	Tiers   []Tier // best first
	Cutoff  int    // index into Tiers; a file at or above it is final
	Filters Filters
	Scores  Scores
	Propers Propers
	// Hold is how long an automatic grab waits after a Release's publish
	// time for a better one.
	Hold time.Duration
	// Conversion is its Conversion settings, nil when it has none.
	Conversion *Conversion
	// Steps is its choices for its downloaded files, nil when it has none.
	Steps *Steps
	// Profiles is every Profile holding the Target, by name, and Contains
	// every other Target it contains. Both are read only.
	Profiles  []ProfileRef
	Contains  []TargetID
	CreatedAt storage.Time
}

type ProfileRef struct {
	ID   ProfileID
	Name string
}

// Spec is a Target as an Admin writes it: tiers of qualities, a cutoff
// naming a quality of the cutoff tier, sizes by quality, scores, the
// propers setting, the Hold and the Conversion settings, whose Version
// the save sets. An accepted quality Sizes leaves out takes its Floor.
type Spec struct {
	Name       string
	Tiers      [][]release.Quality
	Cutoff     release.Quality
	Filters    Filters
	Sizes      map[release.Quality]Size
	Scores     Scores
	Propers    Propers
	Hold       time.Duration
	Conversion *Conversion
	// Steps is its choices for its downloaded files, nil for none, and
	// StepsRunOn the Node they run on, nil for any.
	Steps      *encode.Steps
	StepsRunOn *role.NodeID
}

// MaxHold is the longest Hold.
const MaxHold = 7 * 24 * time.Hour

// ErrQualityNotInTarget is a cutoff or a size naming a quality the Target
// doesn't accept. ErrBadTiers is no tier, an empty tier or a quality in
// two places. ErrBadSize is a negative minimum or a maximum below it.
// ErrBadIncrement is a score increment below 1. ErrBadHold is a Hold
// below 0, over MaxHold or not in whole minutes.
var (
	ErrQualityNotInTarget = errors.New("the Target doesn't accept that quality")
	ErrBadTiers           = errors.New("tiers are missing, empty or repeat a quality")
	ErrBadSize            = errors.New("a size is negative or its maximum is below its minimum")
	ErrBadIncrement       = errors.New("the score increment is below 1")
	ErrBadHold            = errors.New("the Hold isn't whole minutes from 0 to 7 days")
)

func checkHold(h time.Duration) error {
	if h < 0 || h > MaxHold || h%time.Minute != 0 {
		return ErrBadHold
	}
	return nil
}

// SpecError is a Spec that NewTarget refused, Err, with the part it
// names: Tier, from 1, for an empty tier, or Quality, a size's when Size
// is set.
type SpecError struct {
	Err     error
	Quality release.Quality
	Tier    int
	Size    bool
}

func (e *SpecError) Error() string {
	switch {
	case e.Tier > 0:
		return fmt.Sprintf("%s: tier %d is empty", e.Err, e.Tier)
	case e.Size:
		return fmt.Sprintf("%s: the size for %s", e.Err, e.Quality)
	case errors.Is(e.Err, ErrBadTiers):
		return fmt.Sprintf("%s: %s twice", e.Err, e.Quality)
	}
	return fmt.Sprintf("%s: the cutoff %s", e.Err, e.Quality)
}

func (e *SpecError) Unwrap() error { return e.Err }

// NewTarget checks s and lays it out as a Target with no id yet.
func NewTarget(s Spec) (Target, error) {
	tiers, cutoff, err := layTiers(s.Tiers, s.Cutoff)
	if err != nil {
		return Target{}, err
	}
	for q, size := range s.Sizes {
		if _, _, ok := (Target{Tiers: tiers}).accepted(q); !ok {
			return Target{}, &SpecError{Err: ErrQualityNotInTarget, Quality: q, Size: true}
		}
		if size.Min < 0 || math.IsNaN(size.Min) || size.Max != nil && (math.IsNaN(*size.Max) || *size.Max < size.Min) {
			return Target{}, &SpecError{Err: ErrBadSize, Quality: q, Size: true}
		}
	}
	for _, tier := range tiers {
		for i, a := range tier {
			if size, ok := s.Sizes[a.Quality]; ok {
				tier[i].Size = size
			}
		}
	}
	if s.Scores.Increment < 1 {
		return Target{}, ErrBadIncrement
	}
	steps, err := checkSettings(s)
	if err != nil {
		return Target{}, err
	}
	scores := s.Scores
	scores.Formats = map[formats.ID]int{}
	for id, n := range s.Scores.Formats {
		if n != 0 {
			scores.Formats[id] = n
		}
	}
	return Target{Name: s.Name, Tiers: tiers, Cutoff: cutoff, Filters: s.Filters, Scores: scores, Propers: s.Propers, Hold: s.Hold, Conversion: s.Conversion, Steps: steps}, nil
}

// layTiers lays qualities out as tiers at their floors, with the index of
// the tier holding cutoff.
func layTiers(qualities [][]release.Quality, cutoff release.Quality) ([]Tier, int, error) {
	if len(qualities) == 0 {
		return nil, 0, ErrBadTiers
	}
	var tiers []Tier
	var seen []release.Quality
	at := -1
	for i, qs := range qualities {
		if len(qs) == 0 {
			return nil, 0, &SpecError{Err: ErrBadTiers, Tier: i + 1}
		}
		if slices.Contains(qs, cutoff) {
			at = i
		}
		tier := make(Tier, len(qs))
		for j, q := range qs {
			if slices.Contains(seen, q) {
				return nil, 0, &SpecError{Err: ErrBadTiers, Quality: q}
			}
			seen = append(seen, q)
			tier[j] = Accepted{Quality: q, Size: Floor(q)}
		}
		tiers = append(tiers, tier)
	}
	if at < 0 {
		return nil, 0, &SpecError{Err: ErrQualityNotInTarget, Quality: cutoff}
	}
	return tiers, at, nil
}

// Spec is t as an Admin writes it, every size named.
func (t Target) Spec() Spec {
	s := Spec{Name: t.Name, Filters: t.Filters, Cutoff: t.Tiers[t.Cutoff][0].Quality, Sizes: map[release.Quality]Size{}, Scores: t.Scores, Propers: t.Propers, Hold: t.Hold, Conversion: t.Conversion}
	s.Scores.Formats = maps.Clone(t.Scores.Formats)
	if t.Steps != nil {
		steps := t.Steps.Steps
		s.Steps, s.StepsRunOn = &steps, t.Steps.RunOn
	}
	for _, tier := range t.Tiers {
		var qs []release.Quality
		for _, a := range tier {
			qs = append(qs, a.Quality)
			s.Sizes[a.Quality] = a.Size
		}
		s.Tiers = append(s.Tiers, qs)
	}
	return s
}

// Rank is a tier index. Lower is better.
type Rank int

// accepted is q's place in t, false when t doesn't accept it.
func (t Target) accepted(q release.Quality) (Accepted, Rank, bool) {
	for i, tier := range t.Tiers {
		for _, a := range tier {
			if a.Quality == q {
				return a, Rank(i), true
			}
		}
	}
	return Accepted{}, 0, false
}

// RankOf is q's tier in t, false when t doesn't accept it.
func (t Target) RankOf(q release.Quality) (Rank, bool) {
	_, r, ok := t.accepted(q)
	return r, ok
}

// Final reports whether a file at r scoring score is at or past the
// cutoff and at or above upgrade-until, so only a proper or repack of its
// Quality upgrades it.
func (t Target) Final(r Rank, score int) bool {
	return int(r) <= t.Cutoff && score >= t.Scores.UpgradeUntil
}

// Score is s's score at t: the sum of t's scores for the formats s
// matches.
func (t Target) Score(s *Scored) int {
	sum := 0
	for _, id := range s.Formats {
		sum += t.Scores.Formats[id]
	}
	return sum
}

// Contains reports whether every file that meets inner also meets outer:
// inner's qualities are outer's, each of inner's filters passes only what
// outer's passes, and inner's sizes sit inside outer's. The Profile editor
// flags it; it is never an error.
func Contains(outer, inner Target) bool {
	for _, tier := range inner.Tiers {
		for _, a := range tier {
			o, _, ok := outer.accepted(a.Quality)
			if !ok || !within(a.Size, o.Size) {
				return false
			}
		}
	}
	return stricter(outer.Filters.HDR, inner.Filters.HDR, release.HDRs(), true) &&
		stricter(outer.Filters.Video, inner.Filters.Video, release.VideoCodecs(), false) &&
		stricter(outer.Filters.Audio, inner.Filters.Audio, release.AudioCodecs(), true) &&
		stricter(outer.Filters.Channels, inner.Filters.Channels, release.ChannelLayouts(), true) &&
		stricter(outer.Filters.Language, inner.Filters.Language, nil, true)
}

func within(inner, outer Size) bool {
	return inner.Min >= outer.Min && (outer.Max == nil || inner.Max != nil && *inner.Max <= *outer.Max)
}

// stricter reports whether every fact passing inner passes outer. A
// multi-valued fact can hold values from both an Only and a Not set, so
// across modes only a single-valued fact over a known vocabulary can be
// contained.
func stricter[V ~string](outer, inner Filter[V], all []V, multi bool) bool {
	subset := func(a, b []V) bool {
		for _, v := range a {
			if !slices.Contains(b, v) {
				return false
			}
		}
		return true
	}
	switch {
	case outer.Mode == Any:
		return true
	case inner.Mode == Any:
		return false
	case inner.Mode == Only && outer.Mode == Only:
		return subset(inner.Values, outer.Values)
	case inner.Mode == Not && outer.Mode == Not:
		return subset(outer.Values, inner.Values)
	case multi:
		return false
	case inner.Mode == Only:
		return !slices.ContainsFunc(inner.Values, func(v V) bool { return slices.Contains(outer.Values, v) })
	}
	passing := slices.DeleteFunc(slices.Clone(all), func(v V) bool { return slices.Contains(inner.Values, v) })
	return subset(passing, outer.Values)
}
