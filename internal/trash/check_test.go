package trash_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trash"
)

// scored are two formats the recommended quality profile scores, by
// trash_id.
func scored(t *testing.T, l *lib) (a, b trash.Format) {
	t.Helper()
	g := l.snap.Guide(trash.Radarr)
	id := trash.Recommended(trash.Radarr)
	target := must(g.Target(id, g.DefaultPick(id)))(t)
	ids := slices.Sorted(maps.Keys(target.Scores))
	if len(ids) < 2 {
		t.Fatalf("the recommended quality profile scores %d formats, want two", len(ids))
	}
	return g.Formats[ids[0]], g.Formats[ids[1]]
}

// setScore gives the format with trash_id id score n in every score set.
func setScore(t *testing.T, fs map[string][]byte, id string, n int) {
	t.Helper()
	editJSON(t, fs, formatFile(t, fs, id), func(m map[string]any) {
		scores, _ := m["trash_scores"].(map[string]any)
		for set := range scores {
			scores[set] = n
		}
		scores["default"] = n
	})
}

func (l *lib) score(t *testing.T, target targets.TargetID, f formats.ID, n int) {
	t.Helper()
	s := l.target(t, target).Spec()
	s.Scores.Formats[f] = n
	l.change(t, targets.UpdateTarget{ID: target, Spec: s})
}

func (l *lib) templates(t *testing.T) map[string]string {
	t.Helper()
	var out map[string]string
	err := l.db.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		out, err = naming.TemplatesIn(ctx, r, contenttypetest.ID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (l *lib) steps(t *testing.T) int {
	t.Helper()
	return len(must(l.trash.Compare(t.Context(), l.snap))(t).Steps)
}

// TestACheckAppliesUpstreamAndKeepsEdits: a score TRaSH Guides changes
// applies, one changed on both sides waits as a conflict and keeps the
// Admin's value until Use, and a second check changes nothing.
func TestACheckAppliesUpstreamAndKeepsEdits(t *testing.T) {
	l := newLib(t)
	added := l.add(t, trash.Recommended(trash.Radarr))
	a, b := scored(t, l)
	aID, bID := l.format(t, a.Format.Name).ID, l.format(t, b.Format.Name).ID
	l.score(t, added.ID, bID, 1234)
	l.snap = edited(t, func(fs map[string][]byte) {
		setScore(t, fs, a.TrashID, 4321)
		setScore(t, fs, b.TrashID, 999)
	})
	l.check(t)
	if got := l.target(t, added.ID).Scores.Formats; got[aID] != 4321 || got[bID] != 1234 {
		t.Fatalf("after the check %s scores %d and %s %d, want 4321 and the kept 1234", a.Format.Name, got[aID], b.Format.Name, got[bID])
	}
	m := l.mark(t, added.Name)
	field := trash.Field("score:" + b.TrashID)
	if len(m.Waiting) != 1 || m.Waiting[0].Field != field || !m.Waiting[0].Conflict || string(m.Waiting[0].Theirs) != "999" {
		t.Fatalf("the Target waits for %+v, want one conflict on %s", m.Waiting, field)
	}
	if n := l.steps(t); n != 0 {
		t.Fatalf("a second check has %d Steps, want none", n)
	}
	l.choose(t, trash.Chosen{Tracking: m.Tracking.ID, Field: field, Choice: trash.Use})
	if got := l.target(t, added.ID).Scores.Formats[bID]; got != 999 {
		t.Fatalf("Use left %s at %d, want 999", b.Format.Name, got)
	}
	if m := l.mark(t, added.Name); len(m.Waiting) != 0 || len(m.ChangedHere) != 0 {
		t.Fatalf("after Use the Target waits for %+v and is changed here at %v", m.Waiting, m.ChangedHere)
	}
}

// TestAFormatWithAConflictWaitsWhole: a format renamed on both sides
// takes none of TRaSH Guides' changes until the conflict is chosen, and
// Keep then applies the rest.
func TestAFormatWithAConflictWaitsWhole(t *testing.T) {
	l := newLib(t)
	l.add(t, trash.Recommended(trash.Radarr))
	a, _ := scored(t, l)
	stored := l.format(t, a.Format.Name)
	mine := stored.Format
	mine.Name = "Mine"
	l.change(t, targets.UpdateFormat{ID: stored.ID, Format: mine})
	l.snap = edited(t, func(fs map[string][]byte) {
		editJSON(t, fs, formatFile(t, fs, a.TrashID), func(m map[string]any) {
			m["name"] = "Theirs"
			m["includeCustomFormatWhenRenaming"] = !stored.IncludeWhenRenaming
		})
	})
	l.check(t)
	if got := l.format(t, "Mine"); got.IncludeWhenRenaming != stored.IncludeWhenRenaming {
		t.Fatal("a format with a conflict took TRaSH Guides' renaming flag")
	}
	m := l.mark(t, "Mine")
	if len(m.Waiting) != 2 {
		t.Fatalf("the format waits for %+v, want its name and its renaming flag", m.Waiting)
	}
	l.choose(t, trash.Chosen{Tracking: m.Tracking.ID, Field: "name", Choice: trash.Keep})
	if got := l.format(t, "Mine"); got.IncludeWhenRenaming == stored.IncludeWhenRenaming {
		t.Fatal("Keep left TRaSH Guides' renaming flag waiting")
	}
	if m := l.mark(t, "Mine"); len(m.Waiting) != 0 || !slices.Equal(m.ChangedHere, []trash.Field{"name"}) {
		t.Fatalf("after Keep the format waits for %+v and is changed here at %v, want only its name", m.Waiting, m.ChangedHere)
	}
}

// without is v with every object whose trash_id is id dropped from its
// arrays, and every member whose value is id dropped from its objects.
func without(v any, id string) any {
	switch v := v.(type) {
	case map[string]any:
		for k, e := range v {
			if e == id {
				delete(v, k)
				continue
			}
			v[k] = without(e, id)
		}
	case []any:
		out := v[:0]
		for _, e := range v {
			if m, ok := e.(map[string]any); ok && m["trash_id"] == id {
				continue
			}
			out = append(out, without(e, id))
		}
		return out
	}
	return v
}

// TestARemovedFormatKeepsItsScoresUntilDeleted holds invariant 5.
func TestARemovedFormatKeepsItsScoresUntilDeleted(t *testing.T) {
	l := newLib(t)
	added := l.add(t, trash.Recommended(trash.Radarr))
	a, _ := scored(t, l)
	stored := l.format(t, a.Format.Name)
	was := l.target(t, added.ID).Scores.Formats[stored.ID]
	l.snap = edited(t, func(fs map[string][]byte) {
		delete(fs, formatFile(t, fs, a.TrashID))
		for path := range fs {
			if strings.HasPrefix(path, "docs/json/radarr/") && strings.HasSuffix(path, ".json") {
				var v any
				if err := json.Unmarshal(fs[path], &v); err != nil {
					t.Fatal(err)
				}
				fs[path] = must(json.Marshal(without(v, a.TrashID)))(t)
			}
		}
	})
	l.check(t)
	if got := l.target(t, added.ID).Scores.Formats[stored.ID]; got != was {
		t.Fatalf("a removed format's score went from %d to %d before Delete", was, got)
	}
	m := l.mark(t, a.Format.Name)
	if !m.Tracking.Removed || len(m.Waiting) != 1 || m.Waiting[0].Field != "" {
		t.Fatalf("the removed format is Removed %t and waits for %+v, want one whole-thing Review", m.Tracking.Removed, m.Waiting)
	}
	l.choose(t, trash.Chosen{Tracking: m.Tracking.ID, Choice: trash.Delete})
	fs := must(l.goals.ListFormats(t.Context(), identity.Admin{}))(t)
	if slices.ContainsFunc(fs, func(f targets.StoredFormat) bool { return f.ID == stored.ID }) {
		t.Fatal("Delete left the format")
	}
	if _, ok := l.target(t, added.ID).Scores.Formats[stored.ID]; ok {
		t.Fatal("Delete left the format's score")
	}
}

// TestAFormatUnderANewIDKeepsItsScoresAndEdits holds invariant 6: a
// format TRaSH Guides gives a new trash_id under the same name stays the
// same format, with the Admin's score.
func TestAFormatUnderANewIDKeepsItsScoresAndEdits(t *testing.T) {
	l := newLib(t)
	added := l.add(t, trash.Recommended(trash.Radarr))
	a, _ := scored(t, l)
	stored := l.format(t, a.Format.Name)
	l.score(t, added.ID, stored.ID, 1234)
	count := len(must(l.goals.ListFormats(t.Context(), identity.Admin{}))(t))
	moved := strings.Repeat("f", 32)
	l.snap = edited(t, func(fs map[string][]byte) {
		for path, body := range fs {
			fs[path] = bytes.ReplaceAll(body, []byte(a.TrashID), []byte(moved))
		}
	})
	l.check(t)
	if n := len(must(l.goals.ListFormats(t.Context(), identity.Admin{}))(t)); n != count {
		t.Fatalf("the check left %d formats, want %d", n, count)
	}
	if got := l.target(t, added.ID).Scores.Formats[stored.ID]; got != 1234 {
		t.Fatalf("the moved format scores %d, want the Admin's 1234", got)
	}
	if m := l.mark(t, a.Format.Name); m.Tracking.Key.Upstream != moved || m.Tracking.Local.Format != stored.ID {
		t.Fatalf("the moved format tracks %s as %v", m.Tracking.Key.Upstream, m.Tracking.Local.Format)
	}
	if m := l.mark(t, added.Name); !slices.Contains(m.ChangedHere, trash.Field("score:"+moved)) || len(m.Waiting) != 0 {
		t.Fatalf("the Target is changed here at %v and waits for %+v, want its edit under the new id", m.ChangedHere, m.Waiting)
	}
}

// TestANamingChangeWaitsUntilApplied holds invariant 7.
func TestANamingChangeWaitsUntilApplied(t *testing.T) {
	l := newLib(t)
	plex := trash.Plex
	if _, _, err := l.trash.SetFileNames(t.Context(), identity.Admin{}, contenttypetest.ID, &plex, save); err != nil {
		t.Fatal(err)
	}
	was := l.templates(t)["file.standard"]
	if !strings.Contains(was, "tmdb-") {
		t.Fatalf("Plex's file name is %q, want TRaSH Guides' tmdb one", was)
	}
	l.snap = edited(t, func(fs map[string][]byte) {
		editJSON(t, fs, "docs/json/radarr/naming/radarr-naming.json", func(m map[string]any) {
			file, _ := m["file"].(map[string]any)
			text, _ := file["plex-tmdb"].(string)
			file["plex-tmdb"] = strings.Replace(text, "{-Release Group}", "", 1)
		})
	})
	l.check(t)
	if got := l.templates(t)["file.standard"]; got != was {
		t.Fatalf("a check changed the file name to %q before Apply", got)
	}
	m := l.mark(t, "file.standard")
	if len(m.Waiting) != 1 || m.Waiting[0].Conflict {
		t.Fatalf("the file name waits for %+v, want one held change", m.Waiting)
	}
	l.choose(t, trash.Chosen{Tracking: m.Tracking.ID, Field: "template", Choice: trash.Apply})
	if got := l.templates(t)["file.standard"]; got == was {
		t.Fatalf("Apply left the file name %q", got)
	}
}

// TestAddingAdoptsAndRefuses: adding adopts a held format by the trash_id
// in its pasted document, keeping its edit as "Changed here", and one of
// the same name, and refuses a quality profile already added or not in
// the snapshot.
func TestAddingAdoptsAndRefuses(t *testing.T) {
	l := newLib(t)
	a, b := scored(t, l)
	fs, _ := bundleFiles(t)
	pasted := must(formats.Paste(fs[formatFile(t, fs, a.TrashID)]))(t)[0]
	pasted.ID, pasted.IncludeWhenRenaming = targets.NewFormatID(), !pasted.IncludeWhenRenaming
	named := must(formats.Paste(fs[formatFile(t, fs, b.TrashID)]))(t)[0]
	named.ID, named.Source = targets.NewFormatID(), nil
	l.change(t, targets.AddFormats{Dialect: formats.Radarr, Add: []formats.Format{pasted, named}})
	added := l.add(t, trash.Recommended(trash.Radarr))
	for _, f := range []formats.Format{pasted, named} {
		if got := l.format(t, f.Name).ID; got != f.ID {
			t.Fatalf("adding didn't adopt %s", f.Name)
		}
	}
	if m := l.mark(t, pasted.Name); !slices.Equal(m.ChangedHere, []trash.Field{"includeWhenRenaming"}) {
		t.Fatalf("the adopted format is changed here at %v, want its renaming flag", m.ChangedHere)
	}
	if m := l.mark(t, named.Name); m.Tracking.Key.Upstream != b.TrashID {
		t.Fatalf("the format adopted by name tracks %s, want %s", m.Tracking.Key.Upstream, b.TrashID)
	}
	if n := l.steps(t); n != 0 {
		t.Fatalf("a check after adding has %d Steps, want none", n)
	}
	again := trash.Adding{App: trash.Radarr, QualityProfile: trash.Recommended(trash.Radarr), Profiles: []targets.ProfileID{l.profile.ID}}
	var tracked *trash.TrackedError
	if _, _, err := l.trash.AddTarget(t.Context(), identity.Admin{}, again, save); !errors.As(err, &tracked) || tracked.Target != added.ID {
		t.Fatalf("adding it again answered %v, want the Target it already is", err)
	}
	again.QualityProfile = "nope"
	if _, _, err := l.trash.AddTarget(t.Context(), identity.Admin{}, again, save); !errors.Is(err, trash.ErrNotInSnapshot) {
		t.Fatalf("adding a quality profile the snapshot lacks answered %v", err)
	}
}

// TestKeepingAFormatAsMyOwnStopsTrackingItsScores: a format adopted by
// name and then kept as the Admin's own leaves no score of it tracked on
// the Target, so a score TRaSH Guides changes later neither applies nor
// waits, and the Target reads no field changed here.
func TestKeepingAFormatAsMyOwnStopsTrackingItsScores(t *testing.T) {
	l := newLib(t)
	_, b := scored(t, l)
	fs, _ := bundleFiles(t)
	named := must(formats.Paste(fs[formatFile(t, fs, b.TrashID)]))(t)[0]
	named.ID, named.Source = targets.NewFormatID(), nil
	l.change(t, targets.AddFormats{Dialect: formats.Radarr, Add: []formats.Format{named}})
	added := l.add(t, trash.Recommended(trash.Radarr))
	was := l.target(t, added.ID).Scores.Formats[named.ID]
	l.choose(t, trash.Chosen{Tracking: l.mark(t, named.Name).Tracking.ID, Choice: trash.Own})
	if m := l.mark(t, added.Name); len(m.ChangedHere) != 0 {
		t.Fatalf("after Keep as my own the Target is changed here at %v, want nothing", m.ChangedHere)
	}
	l.snap = edited(t, func(fs map[string][]byte) { setScore(t, fs, b.TrashID, was+7) })
	l.check(t)
	if got := l.target(t, added.ID).Scores.Formats[named.ID]; got != was {
		t.Fatalf("a check moved the kept format's score from %d to %d", was, got)
	}
	if m := l.mark(t, added.Name); len(m.Waiting) != 0 || len(m.ChangedHere) != 0 {
		t.Fatalf("the Target waits for %+v and is changed here at %v, want neither", m.Waiting, m.ChangedHere)
	}
}

// TestFirstRunSwapsTheStarter: first-run setup's TRaSH Guides step takes
// the starter Target out of the default Profile, deletes it and its name,
// and adds the recommended Target with TRaSH Guides' file names.
func TestFirstRunSwapsTheStarter(t *testing.T) {
	l := newLib(t)
	starter := l.profile.Entries[0].Target
	plex := trash.Plex
	rows := []trash.FirstRunRow{{ContentType: contenttypetest.ID, QualityProfile: trash.Recommended(trash.Radarr)}}
	added, _, err := l.trash.FirstRun(t.Context(), identity.Admin{}, rows, &plex, save)
	if err != nil {
		t.Fatal(err)
	}
	ts := must(l.goals.ListTargets(t.Context(), identity.Admin{}))(t)
	if slices.ContainsFunc(ts, func(x targets.Target) bool { return x.ID == starter }) {
		t.Fatal("first-run setup left the starter Target")
	}
	if len(added) != 1 || strings.Contains(added[0].Name, "(") {
		t.Fatalf("first-run setup added %+v, want one Target under its own name", added)
	}
	ps := must(l.goals.ListProfiles(t.Context(), identity.Admin{}))(t)
	i := slices.IndexFunc(ps, func(p targets.Profile) bool { return p.ID == l.profile.ID })
	if len(ps[i].Entries) != 1 || ps[i].Entries[0].Target != added[0].ID {
		t.Fatalf("the default Profile holds %+v, want only the new Target", ps[i].Entries)
	}
	if got := l.templates(t)["file.standard"]; !strings.Contains(got, "tmdb-") {
		t.Fatalf("first-run setup left the file name %q", got)
	}
}

// TestANewChoiceInAPickedGroupIsListed: a format TRaSH Guides adds,
// unticked, to a group the Target picked is listed on the Target as a new
// choice, beside the score set its quality profile reads.
func TestANewChoiceInAPickedGroupIsListed(t *testing.T) {
	l := newLib(t)
	added := l.add(t, trash.Recommended(trash.Radarr))
	l.snap = edited(t, func(fs map[string][]byte) {
		var hfr any
		editJSON(t, fs, "docs/json/radarr/cf-groups/optional-miscellaneous.json", func(m map[string]any) {
			cfs, _ := m["custom_formats"].([]any)
			for _, cf := range cfs {
				if f, _ := cf.(map[string]any); f["name"] == "HFR" {
					hfr = f
				}
			}
		})
		editJSON(t, fs, "docs/json/radarr/cf-groups/optional-golden-rule-hd.json", func(m map[string]any) {
			cfs, _ := m["custom_formats"].([]any)
			m["custom_formats"] = append(cfs, hfr)
		})
	})
	m := l.mark(t, added.Name)
	if len(m.NewChoices) != 1 || m.NewChoices[0].Format.Name != "HFR" || m.ScoreSet != "default" {
		t.Fatalf("the Target lists new choices %+v in score set %q, want HFR in default", m.NewChoices, m.ScoreSet)
	}
}
