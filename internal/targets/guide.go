package targets

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

// Guide is what TRaSH Guides' tracking changes in one Write, with one
// Impact: Custom Formats added, replaced and deleted, Targets created,
// updated and deleted, and Targets put into Profiles and taken out. Its
// caller mints every new id, so it can record them. It applies in a fixed
// order, so that a deletion frees a name for an addition and a Target has
// left every Profile when it goes: Leave, DeleteTargets, DeleteFormats,
// ReplaceFormats, AddFormats, CreateTargets, UpdateTargets, then Enter.
// One format's or Target's refusal is a *GuideError naming it.
type Guide struct {
	Leave         []Placement
	DeleteTargets []TargetID
	DeleteFormats []formats.ID
	// ReplaceFormats replace the name, renaming flag and conditions of the
	// format of each one's id, which keeps its dialect and pasted document.
	ReplaceFormats []formats.Format
	// AddFormats each carry the id NewFormatID minted, a dialect and the
	// document they came from.
	AddFormats []formats.Format
	// CreateTargets each carry the id NewTargetID minted.
	CreateTargets []GuideTarget
	// UpdateTargets replace the rules of the Target of each one's id. Its
	// name, Hold and Conversion settings stay: a Guide writes none of them.
	UpdateTargets []GuideTarget
	// Enter puts each Target at the top of its Profile as a downloaded
	// row, in Enter's order, unless the Profile holds it already. Leave
	// takes each Target out of its Profile, if the Profile holds it.
	Enter []Placement
}

// GuideTarget is a Target a Guide creates or updates.
type GuideTarget struct {
	ID   TargetID
	Spec Spec
}

// Placement is a Target in a Profile.
type Placement struct {
	Profile ProfileID
	Target  TargetID
}

// GuideError is a Guide that one of its formats or Targets refused, with
// that one's own refusal, such as ErrFormatNameTaken, a *SpecError, a
// *ConversionRefusedError or a *SourceInUseError. Exactly one of Format
// and Target is set. A Placement's refusal names its Target.
type GuideError struct {
	Format formats.ID
	Target TargetID
	Err    error
}

func (e *GuideError) Error() string {
	if e.Target.IsZero() {
		return fmt.Sprintf("custom format %s: %v", e.Format, e.Err)
	}
	return fmt.Sprintf("target %s: %v", e.Target, e.Err)
}

func (e *GuideError) Unwrap() error { return e.Err }

func formatRefused(id formats.ID, err error) error {
	if err == nil {
		return nil
	}
	return &GuideError{Format: id, Err: err}
}

func targetRefused(id TargetID, err error) error {
	if err == nil {
		return nil
	}
	return &GuideError{Target: id, Err: err}
}

// rules is u's Spec with stored's name, Hold and Conversion settings.
func (u GuideTarget) rules(stored Target) Spec {
	s := u.Spec
	s.Name, s.Hold, s.Conversion = stored.Name, stored.Hold, stored.Conversion
	return s
}

// touches narrows to the formats whose matches or scores move, as
// UpdateTarget and a format edit do, when g changes no Profile's rows and
// no Target's rules but its scores. Otherwise it touches every Work of
// each Profile whose rows change and of each Target whose rules do, and
// every Work scoring an edited format, unnarrowed.
func (g Guide) touches(ctx context.Context, q *db.Queries, tm formats.Timings) (Touched, error) {
	u, err := g.updates(ctx, q)
	if err != nil {
		return Touched{}, err
	}
	placing, err := worksPlaced(ctx, q, g.Leave, g.Enter)
	if err != nil {
		return Touched{}, err
	}
	ws, whole := slices.Concat(u.works, placing), u.whole || len(placing) > 0
	edits, err := g.edits(ctx, q, u.scoredBy)
	if err != nil {
		return Touched{}, err
	}
	scores, err := scoresOf(ctx, q, edits, u.rescored)
	if err != nil {
		return Touched{}, err
	}
	scored := slices.DeleteFunc(slices.Clone(edits), func(e versions) bool { return len(scores[e.id]) == 0 })
	out := Touched{Printed: printedOf(edits), Deleted: g.DeleteTargets}
	if len(scored) > 0 {
		ids := make([]formats.ID, len(scored))
		for i, e := range scored {
			ids[i] = e.id
		}
		scoring, err := q.ListWorksScoring(ctx, rowIDs(ids))
		if err != nil {
			return Touched{}, err
		}
		ws = append(ws, scoring...)
		if !whole {
			out.Narrow = narrowed(scored, tm, func(e versions) map[TargetID][2]int { return scores[e.id] })
		}
	}
	out.Works = compactWorks(ws)
	return out, nil
}

// updates is what a Guide's UpdateTargets change: the Works of each
// Target whose rules move, whether any moves more than scores, each such
// Target's scores after, and the Target moving each format's score.
type updates struct {
	works    []works.WorkID
	whole    bool
	rescored map[TargetID]map[formats.ID]int
	scoredBy map[formats.ID]TargetID
}

func (g Guide) updates(ctx context.Context, q *db.Queries) (updates, error) {
	all, err := listTargets(ctx, q)
	if err != nil {
		return updates{}, err
	}
	out := updates{rescored: map[TargetID]map[formats.ID]int{}, scoredBy: map[formats.ID]TargetID{}}
	for _, u := range g.UpdateTargets {
		i := slices.IndexFunc(all, func(t Target) bool { return t.ID == u.ID })
		if i < 0 {
			return updates{}, targetRefused(u.ID, ErrNoTarget)
		}
		was, err := NewTarget(all[i].Spec())
		if err != nil {
			return updates{}, err
		}
		next, err := NewTarget(u.rules(all[i]))
		if err != nil {
			return updates{}, targetRefused(u.ID, err)
		}
		moved, only := scoreMoves(was, next)
		if only && len(moved) == 0 {
			continue
		}
		of, err := q.ListWorksOfTarget(ctx, u.ID)
		if err != nil {
			return updates{}, err
		}
		out.works, out.whole = append(out.works, of...), out.whole || !only
		out.rescored[u.ID] = next.Scores.Formats
		for _, id := range moved {
			out.scoredBy[id] = u.ID
		}
	}
	return out, nil
}

// worksPlaced is the Works of each Profile whose rows leave and enter
// change.
func worksPlaced(ctx context.Context, q *db.Queries, leave, enter []Placement) ([]works.WorkID, error) {
	rows, err := placed(ctx, q, leave, enter)
	if err != nil {
		return nil, err
	}
	var out []works.WorkID
	for _, id := range slices.SortedFunc(maps.Keys(rows), func(a, b ProfileID) int { return a.Compare(b.UUID) }) {
		of, err := q.ListWorksOfProfile(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, of...)
	}
	return out, nil
}

// edits is each format g replaces, deletes or adds before and after, and
// each other format whose score at an updated Target moves, unchanged.
// scoredBy names that Target, which refuses a format no one holds.
func (g Guide) edits(ctx context.Context, q *db.Queries, scoredBy map[formats.ID]TargetID) ([]versions, error) {
	var out []versions
	for _, r := range g.ReplaceFormats {
		stored, err := formatIn(ctx, q, r.ID)
		if err != nil {
			return nil, formatRefused(r.ID, err)
		}
		after := UpdateFormat{ID: r.ID, Format: r}.saved(stored)
		out = append(out, versions{id: r.ID, Versions: formats.Versions{Before: &stored.Format, After: &after}})
	}
	for _, id := range g.DeleteFormats {
		stored, err := formatIn(ctx, q, id)
		if err != nil {
			return nil, formatRefused(id, err)
		}
		out = append(out, versions{id: id, Versions: formats.Versions{Before: &stored.Format}})
	}
	for _, f := range g.AddFormats {
		out = append(out, versions{id: f.ID, Versions: formats.Versions{After: &f}})
	}
	for _, id := range slices.SortedFunc(maps.Keys(scoredBy), byFormatID) {
		if slices.ContainsFunc(out, func(e versions) bool { return e.id == id }) {
			continue
		}
		stored, err := formatIn(ctx, q, id)
		if err != nil {
			return nil, targetRefused(scoredBy[id], err)
		}
		out = append(out, versions{id: id, Versions: formats.Versions{Before: &stored.Format, After: &stored.Format}})
	}
	return out, nil
}

// scoresOf is each edit's score at each Target that scores it before or
// after, before and after: rescored's scores for the Targets g updates,
// and none once its format is deleted.
func scoresOf(ctx context.Context, q *db.Queries, edits []versions, rescored map[TargetID]map[formats.ID]int) (map[formats.ID]map[TargetID][2]int, error) {
	rows, err := q.ListFormatScores(ctx)
	if err != nil {
		return nil, err
	}
	stored := map[formats.ID]map[TargetID]int{}
	for _, row := range rows {
		id := formatID(row.FormatID)
		if stored[id] == nil {
			stored[id] = map[TargetID]int{}
		}
		stored[id][row.TargetID] = int(row.Score)
	}
	out := map[formats.ID]map[TargetID][2]int{}
	for _, e := range edits {
		s := map[TargetID][2]int{}
		for t, n := range stored[e.id] {
			s[t] = [2]int{n, n}
		}
		for t, scores := range rescored {
			s[t] = [2]int{s[t][0], scores[e.id]}
		}
		for t, n := range s {
			if e.After == nil {
				s[t] = [2]int{n[0], 0}
			}
		}
		maps.DeleteFunc(s, func(_ TargetID, n [2]int) bool { return n == [2]int{} })
		out[e.id] = s
	}
	return out, nil
}

func compactWorks(ws []works.WorkID) []works.WorkID {
	slices.SortFunc(ws, func(a, b works.WorkID) int { return a.Compare(b.UUID) })
	return slices.Compact(ws)
}

func (g Guide) apply(ctx context.Context, q *db.Queries, known Cuts) error {
	if err := place(ctx, q, g.Leave, nil); err != nil {
		return err
	}
	for _, id := range g.DeleteTargets {
		if err := deleteTarget(ctx, q, id); err != nil {
			return targetRefused(id, err)
		}
	}
	if err := g.saveFormats(ctx, q, known); err != nil {
		return err
	}
	if err := g.saveTargets(ctx, q, known); err != nil {
		return err
	}
	return place(ctx, q, nil, g.Enter)
}

func (g Guide) saveFormats(ctx context.Context, q *db.Queries, known Cuts) error {
	for _, id := range g.DeleteFormats {
		if err := (DeleteFormat{ID: id}).apply(ctx, q, known); err != nil {
			return formatRefused(id, err)
		}
	}
	for _, f := range g.ReplaceFormats {
		if err := (UpdateFormat{ID: f.ID, Format: f}).apply(ctx, q, known); err != nil {
			return formatRefused(f.ID, err)
		}
	}
	for _, f := range g.AddFormats {
		if err := saveFormat(ctx, q, f, false); err != nil {
			return formatRefused(f.ID, err)
		}
	}
	return nil
}

func (g Guide) saveTargets(ctx context.Context, q *db.Queries, known Cuts) error {
	for _, c := range g.CreateTargets {
		t, err := NewTarget(c.Spec)
		if err == nil {
			t.ID, t.CreatedAt = c.ID, storage.Now()
			err = insertTarget(ctx, q, t)
		}
		if err != nil {
			return targetRefused(c.ID, err)
		}
	}
	all, err := listTargets(ctx, q)
	if err != nil {
		return err
	}
	for _, u := range g.UpdateTargets {
		i := slices.IndexFunc(all, func(t Target) bool { return t.ID == u.ID })
		if i < 0 {
			return targetRefused(u.ID, ErrNoTarget)
		}
		if err := (UpdateTarget{ID: u.ID, Spec: u.rules(all[i])}).apply(ctx, q, known); err != nil {
			return targetRefused(u.ID, err)
		}
	}
	return nil
}

// placed is the rows each Profile that leave and enter change ends with.
// A Target leaving a Profile where a made-from row is made from it is a
// *SourceInUseError.
func placed(ctx context.Context, q *db.Queries, leave, enter []Placement) (map[ProfileID][]Entry, error) {
	was, now, names := map[ProfileID][]Entry{}, map[ProfileID][]Entry{}, map[ProfileID]string{}
	rowsOf := func(p Placement) ([]Entry, error) {
		if es, ok := now[p.Profile]; ok {
			return es, nil
		}
		profile, err := profileIn(ctx, q, p.Profile)
		if err != nil {
			return nil, targetRefused(p.Target, err)
		}
		rows, err := q.ListEntriesOfProfile(ctx, p.Profile)
		if err != nil {
			return nil, err
		}
		es := make([]Entry, len(rows))
		for i, row := range rows {
			es[i] = entryOf(row)
		}
		was[p.Profile], names[p.Profile] = es, profile.Name
		return slices.Clone(es), nil
	}
	for _, p := range leave {
		es, err := rowsOf(p)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(es, func(e Entry) bool { return e.From != nil && *e.From == p.Target }) {
			return nil, targetRefused(p.Target, &SourceInUseError{Profiles: []string{names[p.Profile]}})
		}
		now[p.Profile] = slices.DeleteFunc(es, func(e Entry) bool { return e.Target == p.Target })
	}
	top := map[ProfileID]int{}
	for _, p := range enter {
		es, err := rowsOf(p)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(es, func(e Entry) bool { return e.Target == p.Target }) {
			es = slices.Insert(es, top[p.Profile], Entry{Target: p.Target, Sourcing: Download})
			top[p.Profile]++
		}
		now[p.Profile] = es
	}
	maps.DeleteFunc(now, func(id ProfileID, es []Entry) bool { return slices.EqualFunc(was[id], es, Entry.equal) })
	return now, nil
}

// place writes the rows each Profile ends with once leave and enter
// apply. Every Target entering must exist.
func place(ctx context.Context, q *db.Queries, leave, enter []Placement) error {
	for _, p := range enter {
		switch has, err := q.HasTarget(ctx, p.Target); {
		case err != nil:
			return err
		case !has:
			return targetRefused(p.Target, ErrNoTarget)
		}
	}
	rows, err := placed(ctx, q, leave, enter)
	if err != nil {
		return err
	}
	for _, id := range slices.SortedFunc(maps.Keys(rows), func(a, b ProfileID) int { return a.Compare(b.UUID) }) {
		if err := q.DeleteProfileTargets(ctx, id); err != nil {
			return err
		}
		if err := insertEntries(ctx, q, id, rows[id]); err != nil {
			return err
		}
	}
	return nil
}
