package works

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

// Catalog is the facet through which works reaches a Content Type's
// library half: the shape of its tree and its own rows. It does no network
// IO; Source does.
//
// Any error from any method is a bug that answers 500 and logs the type's
// id.
type Catalog interface {
	// Describe is called once at start. Its level count is fixed once a
	// type is released, like its id.
	Describe() Description
	// Store writes the type's own rows inside the core's Write, after the
	// core rows exist, and does no IO. detail is Fetched.Detail, unread by
	// the core. changed is false when every row already held what detail
	// says.
	Store(ctx context.Context, tx *storage.Tx[storage.Library], at Placed, detail []byte) (changed bool, err error)
	// Fields reads the type's own rows for one Work: values keyed by node,
	// each of the kind its FieldSpec declares.
	Fields(ctx context.Context, r storage.Reader[storage.Library], w WorkID) (FieldSet, error)
	// ListFields reads, for each of ws in one call, the Work-tier fields
	// whose spec has a List flag, and only those. When ws is every Work
	// of the type, the type's own rows are all of theirs.
	ListFields(ctx context.Context, r storage.Reader[storage.Library], ws Among[WorkID]) (map[WorkID][]FieldValue, error)
	// Titles is every title w is known by beyond its label and sort label,
	// in any language, for search. The core calls it inside the Write that
	// stores w.
	Titles(ctx context.Context, r storage.Reader[storage.Library], w WorkID) ([]string, error)
	// Links is w's outbound links from its key and its stored Work-tier
	// fields, in the order the Work page shows them. It does no IO, so a
	// changed host needs no refresh.
	Links(key Key, fields []FieldValue) []WebLink
	Settings
	Options
}

// Options is a type's own per-Work options. A fetch option, such as an
// episode order, changes how the Work is fetched; a non-fetch option is
// stored as it is. A type with none answers no fields, nil options, and a
// *setting.UnknownKeyError for every key it is asked to patch or store.
type Options interface {
	// OptionFields are w's options with their values, in Edit's order. A
	// choice lists only the values w's source has.
	OptionFields(ctx context.Context, r storage.Reader[storage.Library], w WorkID) ([]setting.Field, error)
	// FetchOptions is how w is fetched now, handed to the source unread;
	// nil for the type's default.
	FetchOptions(ctx context.Context, r storage.Reader[storage.Library], w WorkID) ([]byte, error)
	// PatchOptions is the fetch options p makes of w's, writing nothing:
	// ErrOrderUnavailable for an order w's source doesn't list, a
	// *setting.RangeError for another value it refuses. It ignores the
	// keys StoreOptions writes. Store writes the fetch options from the
	// Detail a fetch with them made.
	PatchOptions(ctx context.Context, r storage.Reader[storage.Library], w WorkID, p setting.Patch) ([]byte, error)
	// StoreOptions writes p's non-fetch options of w in tx, answering
	// whether any changed. It ignores fetch keys and refuses a key that is
	// neither with *setting.UnknownKeyError.
	StoreOptions(ctx context.Context, tx *storage.Tx[storage.Library], w WorkID, p setting.Patch) (bool, error)
}

// Source is the network: a Content Type's metadata source, reached through
// a Node holding the Metadata Role. Its calls run outside any Write,
// bounded by timings.works.fetch. Errors wrap ErrNotFound, ErrRefused,
// ErrUnavailable or ErrInvalid, inside a *SourceError when the source said
// more.
type Source interface {
	// Search returns at most 25 candidates, best first, each with its
	// Work-tier fields.
	Search(ctx context.Context, t TypeID, query string) ([]Candidate, error)
	// Fetch returns the whole Work as the source has it now.
	Fetch(ctx context.Context, t TypeID, key Key, f Fetching) (Fetched, error)
}

// Purpose is why a Work is fetched, which decides the cache and the
// ratings providers.
type Purpose uint8

const (
	// ForPreview reads no ratings provider and may answer from the cache.
	ForPreview Purpose = iota + 1
	// ForAdd may answer from the cache, so it reuses a preview's answer.
	ForAdd
	// ForRefresh bypasses the cache and writes its answer back.
	ForRefresh
)

type Fetching struct {
	Purpose Purpose
	// RatingsReadAt is when the Work's ratings providers last answered,
	// zero for a Work not yet stored. A refresh reads them again only once
	// the ratings setting's time has passed since.
	RatingsReadAt storage.Time
	// Via is the Node a scheduled refresh runs on, which the call must
	// leave from; zero lets the Controller pick one.
	Via role.NodeID
	// Options is the Work's fetch options as its type's FetchOptions
	// answered them, nil on an add for the type's default. The core never
	// reads them.
	Options []byte
}

type Description struct {
	Name string
	Icon Icon
	// Source names the type's metadata source in words, such as TMDB.
	Source string
	Work   Noun
	// Levels are outermost first, empty when Items hang off the Work.
	Levels []Noun
	// Aside names the outermost levels outside a Work's main run, such as
	// Specials, zero when the type marks none. Only a type with levels
	// names one.
	Aside Noun
	Item  Noun
	// Items is how many Items a Work of the type holds, which picks the
	// Work page's layout.
	Items  ItemsShape
	Fields []FieldSpec
	// Artwork is the kinds of image the type's Works and Items carry.
	Artwork []artwork.Kind
	// Art names the Work-tier artwork kinds the Library and the Work page
	// show.
	Art ArtRoles
	// Ratings is the order a Work's ratings show in. The first source a
	// Work holds is its hero rating and the Library's rating column. A
	// source missing here is never shown.
	Ratings []RatingSource
	// Availability labels the Library's availability column and sort, such
	// as Next airing; empty reads Available.
	Availability string
	// Releases is the verb a fold of unreleased Items uses for their coming
	// out, such as air; empty reads come out.
	Releases string
	// Dated is each kind of release date the type puts on the Calendar.
	Dated []DatedKind
}

// DatedKey names a kind of release date, unique across Content Types.
type DatedKey string

// DatedKind is one kind of release date a type puts on the Calendar.
type DatedKind struct {
	Key   DatedKey
	Label string
}

type ItemsShape uint8

const (
	ItemsOne ItemsShape = iota + 1
	ItemsMany
)

var itemsNames = map[ItemsShape]string{ItemsOne: "one", ItemsMany: "many"}

func (s ItemsShape) String() string { return itemsNames[s] }

// ArtRoles are the keys of Work-tier artwork kinds, each empty when the
// type has none: Poster of shape poster for the Library and the hero,
// Backdrop of shape backdrop behind the hero, and Title of shape logo, the
// title treatment.
type ArtRoles struct {
	Poster, Backdrop, Title string
}

// Icon names the glyph that stands for a Content Type in navigation.
type Icon uint8

const (
	IconFilm Icon = iota + 1
	IconTV
	IconNote
	IconOpenBook
	IconHeadphones
	IconPanels
	IconImage
	IconShapes
)

var iconNames = map[Icon]string{
	IconFilm: "film", IconTV: "tv", IconNote: "note", IconOpenBook: "open-book",
	IconHeadphones: "headphones", IconPanels: "panels", IconImage: "image", IconShapes: "shapes",
}

func (i Icon) String() string { return iconNames[i] }

type Noun struct {
	One  string
	Many string
}

// FieldSpec declares one display field. Key is unique within its tier.
type FieldSpec struct {
	Key   string
	Label string
	Tier  Tier
	Kind  FieldKind
	// In is every place the Work page shows the field, at least one.
	In []Place
	// List puts a Work-tier field in the Library projection.
	List Listing
	// With names a text field of the same tier shown in brackets after
	// this one, such as a certification's country.
	With string
	// Art names a Work-tier artwork kind shown beside the value, such as a
	// studio's logo.
	Art string
}

// Place is where the Work page shows a field.
type Place uint8

const (
	// PlaceFacts is the hero's facts line, in declared order. It takes no
	// people field.
	PlaceFacts Place = iota + 1
	// PlaceTagline and PlaceOverview each take at most one text field.
	PlaceTagline
	PlaceOverview
	// PlaceAbout is About's list of keys and values.
	PlaceAbout
	// PlaceCredits takes people fields only.
	PlaceCredits
	// PlaceDetails is under About's Details.
	PlaceDetails
	// PlaceCode is the short identifier the many-Items layout shows before
	// an Item's label, such as a track number. It takes one Item-tier field
	// of kind text or number; a type with none shows the Item's position.
	PlaceCode
)

var placeNames = map[Place]string{
	PlaceFacts: "facts", PlaceTagline: "tagline", PlaceOverview: "overview", PlaceAbout: "about", PlaceCredits: "credits", PlaceDetails: "details", PlaceCode: "code",
}

func (p Place) String() string { return placeNames[p] }

// Listing is a set of flags.
type Listing uint8

const (
	// ListColumn is a column of the Library's table.
	ListColumn Listing = 1 << iota
	// ListSort is a sort, with sections by its value.
	ListSort
	// ListFilter is a filter: picked values for text and texts, a range for
	// number, date and duration.
	ListFilter

	listAll = ListColumn | ListSort | ListFilter
)

func (l Listing) Has(f Listing) bool { return l&f != 0 }

type Tier = artwork.Tier

const (
	TierWork = artwork.TierWork
	TierItem = artwork.TierItem
)

// TierLevel is the levels at depth, 1 for the outermost.
func TierLevel(depth int) Tier { return artwork.TierLevel(depth) }

type FieldKind uint8

const (
	KindText FieldKind = iota + 1
	KindNumber
	KindDate
	KindDuration
	// KindTexts is an ordered list of strings, such as genres.
	KindTexts
	// KindPeople is an ordered list of credits.
	KindPeople
	// KindLink is a label and a URL.
	KindLink
)

var kindNames = map[FieldKind]string{
	KindText: "text", KindNumber: "number", KindDate: "date", KindDuration: "duration",
	KindTexts: "texts", KindPeople: "people", KindLink: "link",
}

func (k FieldKind) String() string { return kindNames[k] }

// FieldValue is one field of one node. Build it with the constructor of
// its kind, such as TextField; only the value of its Kind is read.
type FieldValue struct {
	Key      string
	Kind     FieldKind
	Text     string
	Number   float64
	Date     Date
	Duration time.Duration
	Texts    []string
	People   []Person
	Link     Link
}

// Person is one credit. Its photo is a reference, never a URL, so no type
// holds the key that signs artwork URLs.
type Person struct {
	Name       string
	Role       string
	Department string
	Photo      artwork.Ref
}

type Link struct {
	Label string
	URL   string
}

// WebLink is one outbound link a browser opens in a new tab. No Node ever
// calls its URL.
type WebLink struct {
	// Key is stable across releases, such as imdb.
	Key   string
	Label string
	URL   string
	Kind  LinkKind
}

type LinkKind uint8

const (
	// LinkPage is a button in About.
	LinkPage LinkKind = iota + 1
	// LinkTrailer is the Trailer link.
	LinkTrailer
)

var linkKindNames = map[LinkKind]string{LinkPage: "page", LinkTrailer: "trailer"}

func (k LinkKind) String() string { return linkKindNames[k] }

func TextField(key, v string) FieldValue { return FieldValue{Key: key, Kind: KindText, Text: v} }

func NumberField(key string, v float64) FieldValue {
	return FieldValue{Key: key, Kind: KindNumber, Number: v}
}

func DateField(key string, v Date) FieldValue { return FieldValue{Key: key, Kind: KindDate, Date: v} }

func DurationField(key string, v time.Duration) FieldValue {
	return FieldValue{Key: key, Kind: KindDuration, Duration: v}
}

func TextsField(key string, v []string) FieldValue {
	return FieldValue{Key: key, Kind: KindTexts, Texts: v}
}

func PeopleField(key string, v []Person) FieldValue {
	return FieldValue{Key: key, Kind: KindPeople, People: v}
}

func LinkField(key string, v Link) FieldValue { return FieldValue{Key: key, Kind: KindLink, Link: v} }

// Date is a calendar date known to the year, the month or the day: Month
// and Day are 0 when unknown.
type Date struct {
	Year, Month, Day int
}

func ParseDate(s string) (Date, error) {
	parts := strings.Split(s, "-")
	widths := []int{4, 2, 2}
	if len(parts) > len(widths) {
		return Date{}, fmt.Errorf("date %q isn't YYYY, YYYY-MM or YYYY-MM-DD", s)
	}
	n := make([]int, len(widths))
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if len(p) != widths[i] || err != nil || v < 0 {
			return Date{}, fmt.Errorf("date %q isn't YYYY, YYYY-MM or YYYY-MM-DD", s)
		}
		n[i] = v
	}
	d := Date{Year: n[0], Month: n[1], Day: n[2]}
	if !d.valid(len(parts)) {
		return Date{}, fmt.Errorf("date %q isn't a calendar date", s)
	}
	return d, nil
}

func (d Date) valid(parts int) bool {
	if parts == 1 {
		return true
	}
	day := d.Day
	if parts == 2 {
		day = 1
	}
	t := time.Date(d.Year, time.Month(d.Month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == d.Year && int(t.Month()) == d.Month && t.Day() == day
}

func (d Date) String() string {
	switch {
	case d.Month == 0:
		return fmt.Sprintf("%04d", d.Year)
	case d.Day == 0:
		return fmt.Sprintf("%04d-%02d", d.Year, d.Month)
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// SortLabelOf moves an English title's leading article to its end, so
// "The Salt Road" sorts as "Salt Road, The". It is empty when the title
// sorts as it reads.
func SortLabelOf(title, language string) string {
	if !strings.HasPrefix(language, "en") {
		return ""
	}
	for _, article := range []string{"The", "An", "A"} {
		if rest, ok := strings.CutPrefix(title, article+" "); ok && rest != "" {
			return rest + ", " + article
		}
	}
	return ""
}

type Fetched struct {
	Label string
	// SortLabel is empty when it is Label.
	SortLabel string
	// Children are the outermost levels, or the Items when the type declares
	// no levels, in source order.
	Children []Entry
	// Detail is the type's own encoding of the record, handed to Store
	// unread, so fetching and storing can run on different Nodes.
	Detail []byte
	// Ratings are the source's ratings now. A source absent here keeps its
	// stored row, so an outage never wipes a rating.
	Ratings []Rating
	// RatingsRead is true when the ratings providers answered, with values
	// or with none.
	RatingsRead bool
	// Artwork is one reference per kind the source has now. A kind absent
	// here keeps its stored row.
	Artwork []Art
}

// Rating is one source's rating of the Work, or of one of its Items.
type Rating struct {
	// Item is empty for the Work's own rating.
	Item   Key
	Source RatingSource
	Value  float64
	// Votes is nil when the source counts none.
	Votes *int64
}

// RatingSource is a ratings source the core knows. Its scale and label
// come from RatingSources, so no Rating carries a scale that disagrees.
type RatingSource string

type RatingScale struct {
	Label string
	Scale float64
}

var RatingSources = map[RatingSource]RatingScale{
	"tmdb":           {Label: "TMDB", Scale: 10},
	"imdb":           {Label: "IMDb", Scale: 10},
	"rottentomatoes": {Label: "Rotten Tomatoes critics", Scale: 100},
	"metacritic":     {Label: "Metacritic", Scale: 100},
}

// Art is the source's image of one kind for the Work, one of its levels or
// one of its Items.
type Art struct {
	// Level is set for a level's image and Item for an Item's, never both;
	// both are empty for the Work's own image.
	Level Key
	Item  Key
	// Kind is the key of an artwork.Kind the Description declares at its
	// owner's tier.
	Kind string
	Ref  artwork.Ref
}

// Entry is a level or an Item.
type Entry struct {
	Key   Key
	Label string
	// Aside marks an outermost level outside the Work's main run. Only a
	// type whose Description names an Aside sets it.
	Aside    bool
	Children []Entry
}

// Candidate is one search result. WorkID is the core's: set when the Work
// is already in the library.
type Candidate struct {
	Key   Key
	Label string
	// Original is the label in its original language, empty when it is
	// Label.
	Original string
	// Overview is one line.
	Overview string
	Poster   artwork.Ref
	Fields   []FieldValue
	// Released is the catalog's first release day (a movie's cinema date,
	// a series' first air date), zero when the catalog has none.
	Released Date
	// Unlisted is a result another provider found that the type's source
	// doesn't list, so it can't be added: Fetch refuses its key with
	// ErrNotOnSource.
	Unlisted bool
	WorkID   WorkID `json:"-"`
}

type Placed struct {
	Work   WorkID
	Levels map[Key]LevelID
	Items  map[Key]ItemID
}

type FieldSet struct {
	Work   []FieldValue
	Levels map[LevelID][]FieldValue
	Items  map[ItemID][]FieldValue
}
