package trash

import (
	"context"
	"encoding/json"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Plan is what a compare with a snapshot, an addition or a review save
// changes, as Steps that each apply or are held whole.
type Plan struct {
	Snapshot *Snapshot
	Steps    []Step
}

// Step is one format's, Target's or naming key's part of a Plan, with the
// formats a Target newly needs. Applied, it changes Guide's live values
// and writes its rows. Held, it changes no live value and each change it
// would apply waits as a Review with Conflict false.
type Step struct {
	Keys  []Key
	Guide targets.Guide
	// names are naming templates the Step saves through naming's save.
	names   []namingSave
	applied []row
	held    []row
	// moves are the live values applying it moves to TRaSH Guides'.
	moves []move
}

// move is one field of a tracked thing whose live value an applied Step
// moves from From, which was its Base, to To, TRaSH Guides' new value.
type move struct {
	tracking Tracking
	field    Field
	from, to json.RawMessage
}

type namingSave struct {
	contentType works.TypeID
	patch       setting.Patch
}

// Changes reports that s changes a live value, so applying it has an
// Impact.
func (s Step) Changes() bool {
	g := s.Guide
	return len(s.names) > 0 || len(g.Leave)+len(g.DeleteTargets)+len(g.DeleteFormats)+len(g.ReplaceFormats)+
		len(g.AddFormats)+len(g.CreateTargets)+len(g.UpdateTargets)+len(g.Enter) > 0
}

// Waiting are the Reviews s leaves, applied or held.
func (s Step) Waiting(held bool) []Review {
	rows := s.applied
	if held {
		rows = s.held
	}
	var out []Review
	for _, r := range rows {
		out = append(out, r.reviews...)
	}
	return out
}

// Save saves p through files.Change in one Write with m's Impact checks:
// the Guide of each Step apply keeps, every Step's rows and naming
// templates, each other Step held, and the snapshot as the one the
// library follows, then m.Also's own rows. A nil apply keeps every Step.
func (t *Trash) Save(ctx context.Context, by identity.Admin, p Plan, m files.Mode, apply func(i int) bool) (files.Impact, error) {
	if apply == nil {
		apply = func(int) bool { return true }
	}
	var (
		guide targets.Guide
		names []namingSave
		rows  []row
	)
	for i, s := range p.Steps {
		if !apply(i) {
			rows = append(rows, s.held...)
			continue
		}
		guide = joined(guide, s.Guide)
		names, rows = append(names, s.names...), append(rows, s.applied...)
	}
	also := m.Also
	m.Also = func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, n := range names {
			if err := t.cfg.Naming.SaveIn(ctx, tx, n.contentType, n.patch); err != nil {
				return err
			}
		}
		if err := write(ctx, tx, rows); err != nil {
			return err
		}
		if err := putCommit(ctx, tx, p.Snapshot); err != nil || also == nil {
			return err
		}
		return also(ctx, tx)
	}
	impact, err := t.cfg.Files.Change(ctx, by, guide, m)
	if err != nil || m.Preview {
		return impact, err
	}
	t.cfg.Changed.Publish(ctx, Changed{})
	saved := map[works.TypeID]bool{}
	for _, n := range names {
		if !saved[n.contentType] {
			saved[n.contentType] = true
			t.cfg.Naming.Saved(ctx, n.contentType)
		}
	}
	return impact, nil
}

func joined(a, b targets.Guide) targets.Guide {
	return targets.Guide{
		Leave:          append(a.Leave, b.Leave...),
		DeleteTargets:  append(a.DeleteTargets, b.DeleteTargets...),
		DeleteFormats:  append(a.DeleteFormats, b.DeleteFormats...),
		ReplaceFormats: append(a.ReplaceFormats, b.ReplaceFormats...),
		AddFormats:     append(a.AddFormats, b.AddFormats...),
		CreateTargets:  append(a.CreateTargets, b.CreateTargets...),
		UpdateTargets:  append(a.UpdateTargets, b.UpdateTargets...),
		Enter:          append(a.Enter, b.Enter...),
	}
}

// with is s with o folded in, so they apply or hold together.
func (s Step) with(o Step) Step {
	s.Keys = append(s.Keys, o.Keys...)
	s.Guide = joined(s.Guide, o.Guide)
	s.names = append(s.names, o.names...)
	s.applied, s.held = append(s.applied, o.applied...), append(s.held, o.held...)
	s.moves = append(s.moves, o.moves...)
	return s
}

// stepOf is the Step of a tracked thing whose compare gives m: applied,
// its Base, its Reviews and next, the Tracking it leaves, with its Key,
// Removed and Pick; held, its Base and Pick as they were and every change
// it applies waiting. changed is whether its live value moves. It is false
// when nothing would change.
func stepOf(was Tracking, waiting []Review, next Tracking, m merged, commit string, changed bool) (Step, bool) {
	next.Base, next.Commit = m.base, commit
	applied := row{tracking: next, reviews: reviewsOf(next.ID, m.waiting, waiting, commit)}
	heldTracking := next
	heldTracking.Base, heldTracking.Commit, heldTracking.Pick = was.Base, was.Commit, was.Pick
	held := row{tracking: heldTracking, reviews: reviewsOf(next.ID, sortedReviews(append(slices.Clone(m.waiting), m.applied...)), waiting, commit)}
	same := next.Key == was.Key && next.Removed == was.Removed && fieldsEqual(next.Base, was.Base) &&
		pickEqual(next.Pick, was.Pick) && slices.EqualFunc(applied.reviews, waiting, Review.same)
	if same && !changed {
		return Step{}, false
	}
	moves := make([]move, len(m.applied))
	for i, r := range m.applied {
		moves[i] = move{tracking: next, field: r.Field, from: was.Base[r.Field], to: r.Theirs}
	}
	return Step{Keys: []Key{next.Key}, applied: []row{applied}, held: []row{held}, moves: moves}, true
}

// reviewsOf is rs for tracking id, each keeping the commit of the same
// Review already waiting, else taking commit.
func reviewsOf(id TrackingID, rs, waiting []Review, commit string) []Review {
	out := make([]Review, len(rs))
	for i, r := range rs {
		r.Tracking, r.Commit = id, commit
		if j := slices.IndexFunc(waiting, r.same); j >= 0 {
			r.Commit = waiting[j].Commit
		}
		out[i] = r
	}
	return out
}

func fieldsEqual(a, b Fields) bool { return maps.EqualFunc(a, b, jsonEqual) }

func pickEqual(a, b *Pick) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.Equal(a.Groups, b.Groups) && slices.Equal(a.Optional, b.Optional) && slices.Equal(a.Seen, b.Seen)
}
