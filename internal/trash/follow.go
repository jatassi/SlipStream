package trash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
)

// Followed is what one check's compare did.
type Followed struct {
	// Applied counts the Steps whose changes applied, and Waiting the
	// changes from TRaSH Guides waiting for the Admin after it.
	Applied, Waiting int
}

// Follow compares the library with s and saves the Plan as take says, in
// one Write that also records what it applied and, once, new Reviews.
// Apply automatically applies every change that deletes no file: it
// previews them all as one Guide, and when that would delete, make or
// remake a file, it previews each Step alone and applies the ones that do
// none of it, as one Guide. A Step its own checks refuse is held with the
// check's sentence. Let me review first holds every change. A held change waits
// as Reviews and is tried again at the next check. Don't check follows as
// Apply automatically, for a start's compare with a newer bundle.
func (t *Trash) Follow(ctx context.Context, s *Snapshot, take Take) (Followed, error) {
	p, w, err := t.compare(ctx, s)
	if err != nil {
		return Followed{}, err
	}
	apply := make([]bool, len(p.Steps))
	for i, st := range p.Steps {
		apply[i] = !st.Changes()
	}
	var impact files.Impact
	if take != TakeReview {
		if impact, err = t.taking(ctx, p, apply); err != nil {
			return Followed{}, err
		}
	}
	out, err := t.followSave(ctx, w, p, apply, impact)
	if _, refused := errors.AsType[*files.ImpactChangedError](err); refused {
		for i, st := range p.Steps {
			apply[i] = !st.Changes()
		}
		out, err = t.followSave(ctx, w, p, apply, files.Impact{})
	}
	return out, err
}

// followSave saves p with the Steps apply keeps, every confirm count at 0
// so a save that would delete a file it didn't preview is refused, and
// records what it applied, whose preview was impact.
func (t *Trash) followSave(ctx context.Context, w world, p Plan, apply []bool, impact files.Impact) (Followed, error) {
	var out Followed
	kept := func(i int) bool { return apply[i] }
	for i, st := range p.Steps {
		if apply[i] && st.Changes() {
			out.Applied++
		}
	}
	changes := changeWords(w, p.Snapshot, p, kept)
	zero := 0
	m := files.Mode{
		Unwanted: files.Delete, Confirmed: &zero, ConfirmedSubtitles: &zero, ConfirmedMade: &zero, ConfirmedRemake: &zero,
		Also: func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			if len(changes) > 0 {
				if err := AppliedRow.Record(ctx, tx, t.cfg.History, AppliedFacts{Changes: changes, Upgrades: impact.NewlyWanted}); err != nil {
					return err
				}
			}
			var err error
			out.Waiting, err = t.announce(ctx, tx)
			return err
		},
	}
	_, err := t.Save(ctx, identity.Admin{}, p, m, kept)
	return out, err
}

// taking marks in apply the Steps Apply automatically applies, holding
// each Step its own checks refuse with the check's sentence, and answers
// the preview of what it applies.
func (t *Trash) taking(ctx context.Context, p Plan, apply []bool) (files.Impact, error) {
	for i := range apply {
		apply[i] = true
	}
	alone := false
	for {
		impact, err := t.preview(ctx, p, apply)
		if refused, ok := t.refusing(p, apply, err); ok {
			apply[refused] = false
			continue
		}
		if err != nil || !needsAdmin(impact) {
			return impact, err
		}
		if alone {
			for i, st := range p.Steps {
				apply[i] = apply[i] && !st.Changes()
			}
			continue
		}
		alone = true
		if err := t.takingAlone(ctx, p, apply); err != nil {
			return files.Impact{}, err
		}
	}
}

// takingAlone keeps in apply each changing Step whose preview alone
// neither needs the Admin nor is refused by its own checks.
func (t *Trash) takingAlone(ctx context.Context, p Plan, apply []bool) error {
	for i, st := range p.Steps {
		if !apply[i] || !st.Changes() {
			continue
		}
		one := make([]bool, len(apply))
		one[i] = true
		impact, err := t.preview(ctx, p, one)
		if _, ok := t.refusing(p, one, err); ok {
			apply[i] = false
			continue
		}
		if err != nil {
			return err
		}
		apply[i] = !needsAdmin(impact)
	}
	return nil
}

func (t *Trash) preview(ctx context.Context, p Plan, apply []bool) (files.Impact, error) {
	return t.Save(ctx, identity.Admin{}, p, files.Mode{Unwanted: files.Delete, Preview: true}, func(i int) bool { return apply[i] })
}

// refusing is the index of the applied Step whose format or Target its
// own checks refused with err, which it holds with the check's sentence
// as each held change's reason.
func (t *Trash) refusing(p Plan, apply []bool, err error) (int, bool) {
	refused, ok := errors.AsType[*targets.GuideError](err)
	if !ok {
		return 0, false
	}
	i := slices.IndexFunc(p.Steps, func(s Step) bool { return s.changes(refused) })
	if i < 0 || !apply[i] {
		return 0, false
	}
	p.Steps[i] = p.Steps[i].refusedFor(refusalWords(refused.Err))
	return i, true
}

// needsAdmin reports whether a save of impact needs the Admin: it deletes
// a file or a subtitle, or makes or remakes a file.
func needsAdmin(i files.Impact) bool {
	return i.Unwanted > 0 || i.Subtitles.Deleted() > 0 || i.Made.Files > 0 || i.Remake.Files() > 0
}

// changes reports whether s changes the format or Target e names.
func (s Step) changes(e *targets.GuideError) bool {
	g := s.Guide
	if e.Target.IsZero() {
		byID := func(f formats.Format) bool { return f.ID == e.Format }
		return slices.ContainsFunc(g.ReplaceFormats, byID) || slices.ContainsFunc(g.AddFormats, byID) || slices.Contains(g.DeleteFormats, e.Format)
	}
	byID := func(u targets.GuideTarget) bool { return u.ID == e.Target }
	return slices.ContainsFunc(g.UpdateTargets, byID) || slices.ContainsFunc(g.CreateTargets, byID) || slices.Contains(g.DeleteTargets, e.Target)
}

// refusedFor is s with reason on each held change that isn't a conflict.
func (s Step) refusedFor(reason string) Step {
	held := make([]row, len(s.held))
	for i, r := range s.held {
		r.reviews = slices.Clone(r.reviews)
		for j := range r.reviews {
			if !r.reviews[j].Conflict && r.reviews[j].Reason == "" {
				r.reviews[j].Reason = reason
			}
		}
		held[i] = r
	}
	s.held = held
	return s
}

// refusalWords is the reason a change its Target's own checks refused
// waits with.
func refusalWords(err error) string {
	if inUse, ok := errors.AsType[*targets.SourceInUseError](err); ok {
		return fmt.Sprintf("A made-from row of %s depends on this Target, and TRaSH Guides' new values would leave it nothing to make its file from.", strings.Join(inUse.Profiles, ", "))
	}
	if _, ok := errors.AsType[*targets.ConversionRefusedError](err); ok {
		return "This Target's Conversion settings make files that TRaSH Guides' new values refuse. Change its Conversion settings, then apply the change."
	}
	return "TRaSH Guides' new values don't pass this Target's own checks."
}

// announce sets what the library's waiting Reviews are, and records that
// they need review when one wasn't waiting at the last announcement. It
// answers how many wait.
func (t *Trash) announce(ctx context.Context, tx *storage.Tx[storage.Library]) (int, error) {
	q := db.New(tx)
	reviews, err := q.ListReviews(ctx)
	if err != nil {
		return 0, err
	}
	st, err := q.GetState(ctx)
	if err != nil {
		return 0, err
	}
	var was []string
	if err := json.Unmarshal([]byte(st.Announced), &was); err != nil {
		return 0, fmt.Errorf("read the Reviews last announced: %w", err)
	}
	now := make([]string, len(reviews))
	for i, r := range reviews {
		now[i] = r.TrackingID.String() + " " + r.Commit + " " + r.Field
	}
	if slices.ContainsFunc(now, func(k string) bool { return !slices.Contains(was, k) }) {
		if err := ReviewRow.Record(ctx, tx, t.cfg.History, ReviewFacts{Waiting: len(reviews)}); err != nil {
			return 0, err
		}
	}
	return len(reviews), q.PutAnnounced(ctx, string(canonical(now)))
}
