package trash

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
)

// AppliedFacts is what one check applied: each change in plain words, such
// as "HDR: score 500 to 600", and the cells it made Wants.
type AppliedFacts struct {
	Changes  []string `json:"changes"`
	Upgrades int      `json:"upgrades"`
}

// AddedFacts is a Target an Admin added from a TRaSH Guides quality
// profile.
type AddedFacts struct {
	Target         string      `json:"target"`
	QualityProfile string      `json:"qualityProfile"`
	By             entry.Actor `json:"by"`
}

// ReviewFacts is the changes from TRaSH Guides waiting for the Admin once
// a check added one that wasn't waiting.
type ReviewFacts struct {
	Waiting int `json:"waiting"`
}

func (AppliedFacts) About() entry.About { return entry.About{} }
func (AddedFacts) About() entry.About   { return entry.About{} }
func (ReviewFacts) About() entry.About  { return entry.About{} }

var sectionLink = entry.Link{Path: "/settings/trash-guides"}

var (
	AppliedRow = entry.Row[AppliedFacts]{
		Spec:   entry.Spec{Kind: "trash_changes_applied", Label: "TRaSH Guides changes applied", Group: entry.Trash},
		Render: renderApplied,
	}
	AddedRow = entry.Row[AddedFacts]{
		Spec:   entry.Spec{Kind: "trash_target_added", Label: "Target added from TRaSH Guides", Group: entry.Trash},
		Render: renderAdded,
	}
	ReviewRow = entry.Row[ReviewFacts]{
		Spec:   entry.Spec{Kind: "trash_review_needed", Label: "TRaSH Guides changes need review", Group: entry.Trash, OnByDefault: true, BellByDefault: true},
		Render: renderReview,
	}
)

// Entries is the kinds trash records.
func Entries() []entry.Entry { return []entry.Entry{AppliedRow, AddedRow, ReviewRow} }

// shownChanges is how many changes an entry's lines name before it counts
// the rest, so a message keeps to four lines.
const shownChanges = 2

func renderApplied(f AppliedFacts, _ entry.Context) entry.Message {
	m := entry.Message{Title: "Applied changes from TRaSH Guides", Link: sectionLink, Tone: entry.Good}
	shown := f.Changes
	if len(shown) > shownChanges+1 {
		shown = shown[:shownChanges]
	}
	for _, c := range shown {
		m.Lines = append(m.Lines, c+".")
	}
	if rest := len(f.Changes) - len(shown); rest > 0 {
		m.Lines = append(m.Lines, fmt.Sprintf("And %d more changes.", rest))
	}
	switch {
	case f.Upgrades == 1:
		m.Lines = append(m.Lines, "SlipStream will look for 1 upgrade.")
	case f.Upgrades > 1:
		m.Lines = append(m.Lines, fmt.Sprintf("SlipStream will look for %d upgrades.", f.Upgrades))
	}
	return m
}

func renderAdded(f AddedFacts, _ entry.Context) entry.Message {
	return entry.Message{
		Title: "Added " + f.Target + " from TRaSH Guides",
		Lines: []string{fmt.Sprintf("%s added the Target %s from TRaSH Guides' %s.", f.By.Subject(), f.Target, f.QualityProfile)},
		Link:  sectionLink, Tone: entry.Good,
	}
}

func renderReview(f ReviewFacts, _ entry.Context) entry.Message {
	return entry.Message{Title: "TRaSH Guides changes need review", Lines: []string{WaitingWords(f.Waiting)}, Link: sectionLink, Tone: entry.Warn}
}

// WaitingIn counts the changes from TRaSH Guides waiting for the Admin.
func WaitingIn(ctx context.Context, r storage.Reader[storage.Library]) (int, error) {
	reviews, err := db.New(r).ListReviews(ctx)
	return len(reviews), err
}

// WaitingWords is the sentence Home's Needs you and a notification say
// while n changes from TRaSH Guides wait for the Admin.
func WaitingWords(n int) string {
	if n == 1 {
		return "1 change from TRaSH Guides needs your review."
	}
	return fmt.Sprintf("%d changes from TRaSH Guides need your review.", n)
}

// changeWords are what the Steps apply chooses change, one line per
// field in plain words, such as "HDR: score 500 to 600" or "WEB Tier 01:
// release group list updated", and one per format added. A score names
// its Target only when the changes move scores on several.
func changeWords(w world, s *Snapshot, p Plan, apply func(int) bool) []string {
	var moves []move
	var added []formats.Format
	for i, st := range p.Steps {
		if apply(i) {
			moves = append(moves, st.moves...)
			added = append(added, st.Guide.AddFormats...)
		}
	}
	scored := map[TrackingID]bool{}
	for _, mv := range moves {
		if _, ok := fieldFormat(mv.field); ok && mv.tracking.Key.Kind == TargetKind {
			scored[mv.tracking.ID] = true
		}
	}
	var out []string
	for _, f := range added {
		out = append(out, f.Name+": added")
	}
	for _, mv := range moves {
		if line := w.moveWords(s, mv, len(scored) > 1); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// moveWords is mv in plain words, "" for a field another line covers: a
// Target's format: field, which its format's added line or score tells.
func (w world) moveWords(s *Snapshot, mv move, inTarget bool) string {
	tr, field := mv.tracking, string(mv.field)
	if tr.Key.Kind == FormatKind {
		f, _ := w.format(tr.Local.Format)
		return f.Name + ": " + formatMoveWords(field, mv.from, mv.to)
	}
	target, _ := w.target(tr.Local.Target)
	if id, ok := strings.CutPrefix(field, "score:"); ok {
		line := s.Guide(tr.Key.App).Formats[id].Format.Name + ": score " + number(mv.from) + " to " + number(mv.to)
		if inTarget {
			line += " in " + target.Name
		}
		return line
	}
	if strings.HasPrefix(field, "format:") {
		return ""
	}
	return target.Name + ": " + targetMoveWords(field, mv.from, mv.to)
}

func formatMoveWords(field string, from, to json.RawMessage) string {
	switch field {
	case "name":
		return "renamed to " + text(to)
	case "includeWhenRenaming":
		if string(to) == "true" {
			return "printed in file names"
		}
		return "no longer printed in file names"
	}
	name := strings.TrimPrefix(field, "condition:")
	var c conditionValue
	switch {
	case to == nil:
		return "condition " + name + " removed"
	case from == nil:
		return "condition " + name + " added"
	case json.Unmarshal(to, &c) == nil && c.Kind == formats.ReleaseGroup:
		return "release group list updated"
	}
	return "condition " + name + " updated"
}

func targetMoveWords(field string, from, to json.RawMessage) string {
	if size, ok := strings.CutPrefix(field, "size:"); ok {
		key, bound, _ := strings.Cut(size, ".")
		word := map[string]string{"min": "minimum", "max": "maximum"}[bound]
		q := qualityName(key)
		switch {
		case from == nil:
			return fmt.Sprintf("%s %s size set to %s MiB per minute", q, word, number(to))
		case to == nil:
			return fmt.Sprintf("%s %s size removed", q, word)
		}
		return fmt.Sprintf("%s %s size %s to %s MiB per minute", q, word, number(from), number(to))
	}
	switch field {
	case "cutoff":
		return "cutoff " + qualityName(text(from)) + " to " + qualityName(text(to))
	case "minimum":
		return "minimum score " + number(from) + " to " + number(to)
	case "upgradeUntil":
		return "upgrade-until score " + number(from) + " to " + number(to)
	case "increment":
		return "score increment " + number(from) + " to " + number(to)
	case "language":
		return "audio language filter updated"
	}
	return "qualities updated"
}

// number is a field's number as written, 0 for a field with no value.
func number(v json.RawMessage) string {
	if v == nil {
		return "0"
	}
	return string(v)
}

func text(v json.RawMessage) string {
	var s string
	_ = json.Unmarshal(v, &s)
	return s
}

func qualityName(key string) string {
	q, err := release.ParseQuality(key)
	if err != nil {
		return key
	}
	return q.Info().Name
}
