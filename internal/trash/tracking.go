package trash

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Schema is the tracking of what came from TRaSH Guides, in library.db.
// It references targets' and naming's tables, so it is listed after both.
func Schema() storage.Schema[storage.Library] {
	return storage.NewSchema[storage.Library]("trash", schemaFiles)
}

type TrackingID = db.TrackingID

// NewTrackingID mints a Tracking's id.
func NewTrackingID() TrackingID { return TrackingID{UUID: storage.NewUUID()} }

// NamingKey is one naming template: a Content Type's template field, such
// as file.standard.
type NamingKey struct {
	ContentType works.TypeID
	Field       string
}

// Local is the thing a Tracking tracks. Its Key's Kind says which one is
// set.
type Local struct {
	Format formats.ID
	Target targets.TargetID
	Naming NamingKey
}

// Tracking is one Custom Format, Target or naming key that came from
// TRaSH Guides.
type Tracking struct {
	ID    TrackingID
	Key   Key
	Local Local
	// Base is TRaSH Guides' values as last applied here.
	Base Fields
	// Commit is the TRaSH Guides commit Base came from.
	Commit string
	// Removed is gone from TRaSH Guides at the current snapshot.
	Removed bool
	// Pick is a Target's, nil for any other.
	Pick *Pick
}

// Review is one field waiting for the Admin. Field "" is a whole thing
// removed upstream. A held change is one Review per field.
type Review struct {
	Tracking TrackingID
	Field    Field
	// Theirs is nil when TRaSH Guides removed the field.
	Theirs json.RawMessage
	Commit string
	// Conflict is false when it waits only for its Impact, naming or
	// "Ask me first".
	Conflict bool
	// Reason is the sentence a check refused it with, if any.
	Reason string
}

func (r Review) same(o Review) bool {
	return r.Field == o.Field && jsonEqual(r.Theirs, o.Theirs) && r.Conflict == o.Conflict && r.Reason == o.Reason
}

// tracked is every Tracking in r with its waiting Reviews.
type tracked struct {
	all     []Tracking
	reviews map[TrackingID][]Review
}

func readTracked(ctx context.Context, r storage.Reader[storage.Library]) (tracked, error) {
	q := db.New(r)
	rows, err := q.ListTrackings(ctx)
	if err != nil {
		return tracked{}, err
	}
	out := tracked{reviews: map[TrackingID][]Review{}}
	for _, row := range rows {
		tr, err := trackingOf(row)
		if err != nil {
			return tracked{}, err
		}
		out.all = append(out.all, tr)
	}
	reviews, err := q.ListReviews(ctx)
	if err != nil {
		return tracked{}, err
	}
	for _, row := range reviews {
		r := Review{Tracking: row.TrackingID, Field: Field(row.Field), Commit: row.Commit, Conflict: row.Conflict, Reason: row.Reason}
		if row.Theirs != nil {
			r.Theirs = json.RawMessage(*row.Theirs)
		}
		out.reviews[row.TrackingID] = append(out.reviews[row.TrackingID], r)
	}
	return out, nil
}

func trackingOf(row db.TrashTracking) (Tracking, error) {
	tr := Tracking{
		ID: row.ID, Key: Key{App: App(row.App), Kind: Kind(row.Kind), Upstream: row.Upstream},
		Commit: row.Commit, Removed: row.Removed,
	}
	if err := json.Unmarshal([]byte(row.Base), &tr.Base); err != nil {
		return Tracking{}, fmt.Errorf("read the Base of %s: %w", tr.Key, err)
	}
	switch tr.Key.Kind {
	case FormatKind:
		tr.Local.Format = formats.ID(row.FormatID.Bytes())
	case TargetKind:
		tr.Local.Target = targets.TargetID{UUID: row.TargetID}
		tr.Pick = &Pick{}
		if err := json.Unmarshal([]byte(*row.Pick), tr.Pick); err != nil {
			return Tracking{}, fmt.Errorf("read the pick of %s: %w", tr.Key, err)
		}
	case NamingKind:
		tr.Local.Naming = NamingKey{ContentType: *row.NamingType, Field: *row.NamingField}
	}
	return tr, nil
}

func (k Key) String() string { return fmt.Sprintf("%s %s %s", k.App, k.Kind, k.Upstream) }

// row is a Tracking as a save leaves it, with its Reviews, or a Tracking a
// save stops.
type row struct {
	tracking Tracking
	reviews  []Review
	drop     bool
}

// write puts each row's Tracking and replaces its Reviews, or deletes it.
func write(ctx context.Context, tx *storage.Tx[storage.Library], rows []row) error {
	q := db.New(tx)
	for _, r := range rows {
		if r.drop {
			if _, err := q.DeleteTracking(ctx, r.tracking.ID); err != nil {
				return err
			}
			continue
		}
		if err := put(ctx, q, r.tracking); err != nil {
			return err
		}
		if err := q.ClearReviews(ctx, r.tracking.ID); err != nil {
			return err
		}
		for _, rv := range r.reviews {
			p := db.PutReviewParams{TrackingID: r.tracking.ID, Field: string(rv.Field), Commit: rv.Commit, Conflict: rv.Conflict, Reason: rv.Reason}
			if rv.Theirs != nil {
				p.Theirs = new(string(rv.Theirs))
			}
			if err := q.PutReview(ctx, p); err != nil {
				return err
			}
		}
	}
	return nil
}

// put writes tr, its Base canonical so each field reads back byte for
// byte.
func put(ctx context.Context, q *db.Queries, tr Tracking) error {
	p := db.PutTrackingParams{
		ID: tr.ID, App: string(tr.Key.App), Kind: string(tr.Key.Kind), Upstream: tr.Key.Upstream,
		Base: string(canonical(tr.Base)), Commit: tr.Commit, Removed: tr.Removed,
	}
	switch tr.Key.Kind {
	case FormatKind:
		var err error
		if p.FormatID, err = storage.UUIDFromBytes(tr.Local.Format[:]); err != nil {
			return err
		}
	case TargetKind:
		p.TargetID = tr.Local.Target.UUID
		p.Pick = new(string(canonical(tr.Pick)))
	case NamingKind:
		p.NamingType, p.NamingField = &tr.Local.Naming.ContentType, &tr.Local.Naming.Field
	}
	return q.PutTracking(ctx, p)
}

// putCommit records commit as the snapshot the library follows, once a
// save applies it.
func putCommit(ctx context.Context, tx *storage.Tx[storage.Library], s *Snapshot) error {
	return db.New(tx).PutCommit(ctx, db.PutCommitParams{Commit: s.Commit, CommittedAt: storage.FromTime(s.Date)})
}

// sortedReviews orders rs by field.
func sortedReviews(rs []Review) []Review {
	slices.SortFunc(rs, func(a, b Review) int {
		switch {
		case a.Field < b.Field:
			return -1
		case a.Field > b.Field:
			return 1
		}
		return 0
	})
	return rs
}
