// Package intake is what each Content Type answers about another media
// manager's data: its part of each source, and why a row stays behind.
// It stays light, since contenttype embeds its Facet; the engine that
// reads and brings in a source is intake/engine.
package intake

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Facet is a Content Type's parts of an Intake, one per source it reads.
type Facet interface {
	// IntakeV1 is the type's part of SlipStream v1. A type v1 never had
	// answers NoParts's.
	IntakeV1() V1Part
}

// V1Part reads the v1 tables of one Content Type and maps what is keyed
// by it. Every noun that names the type comes from the type's
// Description.
type V1Part interface {
	// ModuleType is the module_type value v1 stores for the type, "" for
	// a part that claims nothing.
	ModuleType() string
	// Works is every Work v1 tracks of the type, one per v1 row.
	Works(ctx context.Context, db *v1db.DB) ([]Work, error)
	// Settings is every v1 setting and limit keyed by the type, one per
	// v1 value, each with the SourceID the core leaves to the part.
	Settings(ctx context.Context, db *v1db.DB) ([]Setting, error)
	// Monitor sets the new Work w's monitoring from own, the Work's Own,
	// over its record's tree and detail, through works.SetMonitoredIn, in
	// the add's Write.
	Monitor(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary, tree works.KeyTree, detail, own []byte) error
	// RequestKey is the Work key of a v1 Request of the type by its
	// tmdb_id and tvdb_id, 0 for NULL; "" when the key's id is NULL.
	RequestKey(tmdb, tvdb int64) works.Key
	// Picks is what a v1 Request's entity picks in the record, false when
	// the record has none of it.
	Picks(e Entity, tree works.KeyTree, detail []byte) (library.Picks, bool)
}

// NoParts is the Facet of a type no source has.
type NoParts struct{}

func (NoParts) IntakeV1() V1Part { return noPart{} }

type noPart struct{}

func (noPart) ModuleType() string                                    { return "" }
func (noPart) Works(context.Context, *v1db.DB) ([]Work, error)       { return nil, nil }
func (noPart) Settings(context.Context, *v1db.DB) ([]Setting, error) { return nil, nil }

func (noPart) Monitor(context.Context, *storage.Tx[storage.Library], works.Summary, works.KeyTree, []byte, []byte) error {
	return nil
}

func (noPart) RequestKey(int64, int64) works.Key { return "" }

func (noPart) Picks(Entity, works.KeyTree, []byte) (library.Picks, bool) {
	return library.Picks{}, false
}

// FolderID, ProfileID and PersonID are v1's root_folders, quality_profiles
// and portal_users ids.
type (
	FolderID  int64
	ProfileID int64
	PersonID  int64
)

// Work is one Work v1 tracks, as its part reads it.
type Work struct {
	// SourceID is the v1 row's id, unique within the type.
	SourceID string
	// Key is the Work's key in its type's source, "" when v1 holds none.
	Key   works.Key
	Label string
	// Path is the Work's folder as v1 stored it, "" for none.
	Path    string
	Folder  FolderID
	Profile ProfileID
	AddedAt time.Time
	// LevelFolders is v1's season_folder, false for a type with no levels.
	LevelFolders bool
	// Own is the part's own reading of the Work's monitoring, which only
	// its Monitor reads.
	Own []byte
	// Note is what of the Work stays behind while the Work comes over,
	// such as v1's anime format, nil for nothing.
	Note *Reason
}

// Section is the owner whose settings a Setting patches.
type Section string

const (
	SectionGrabs       Section = "grabs"
	SectionImports     Section = "imports"
	SectionHistory     Section = "history"
	SectionRequests    Section = "requests"
	SectionNaming      Section = "naming"
	SectionAddDefaults Section = "add-defaults"
)

// Setting is one v1 setting: brought in by applying Patch to Section's
// settings, of Type for a section kept per type.
type Setting struct {
	// SourceID is v1's key, with ".field" for one field of a JSON value.
	SourceID string
	Label    string
	// Value is what comes over in words, such as "50 MB", "" for a
	// setting too long to say in a row.
	Value   string
	Section Section
	Type     works.TypeID
	Patch    setting.Patch
	// Stays is why it stays behind, nil when Section takes it.
	Stays *Reason
	// Note is how Patch changed v1's value, such as a limit lowered to
	// MaxLimit, nil when it carries the value as v1 had it.
	Note *Reason
}

// MaxLimit is the largest weekly Request limit SlipStream keeps.
const MaxLimit = 100

// Entity is what a v1 Request asks for: Kind is v1's entity_type (movie,
// series, season or episode), with its Aired numbers.
type Entity struct {
	Kind    string
	Season  *int
	Episode *int
	Seasons []int
}
