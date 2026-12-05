package trash_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trash"
	"github.com/jatassi/slipstream/internal/works"
)

// shelve leaves target alone in the default Profile and adds a Work
// wanting from it whose WEB-DL 1080p file fills target, and answers the
// file.
func (l *lib) shelve(t *testing.T, target targets.TargetID) files.File {
	t.Helper()
	ctx := t.Context()
	ps := must(l.goals.ListProfiles(ctx, identity.Admin{}))(t)
	p := ps[slices.IndexFunc(ps, func(p targets.Profile) bool { return p.ID == l.profile.ID })]
	p.Entries = slices.DeleteFunc(p.Entries, func(e targets.Entry) bool { return e.Target != target })
	l.change(t, targets.UpdateProfile{ID: p.ID, Spec: targets.ProfileSpec{
		Name: p.Name, ContentType: p.ContentType, Entries: p.Entries, Editions: p.Editions, Languages: p.Languages,
	}})
	l.fx.Put("w1", contenttypetest.Record{Tree: works.Fetched{Label: "The Attic", Children: []works.Entry{
		{Key: "b1", Label: "Winter", Children: []works.Entry{{Key: "c1", Label: "Scarf"}}},
	}}})
	tree, _, err := l.works.Add(ctx, identity.Admin{}, contenttypetest.ID, "w1", works.Adding{
		Monitor: true,
		Also: func(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary) error {
			if err := targets.Assign(ctx, tx, w, nil); err != nil {
				return err
			}
			return roots.Assign(ctx, tx, w, nil)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	root := rootstest.Root(t, l.db, role.NodeID{UUID: storage.NewUUID()}, contenttypetest.ID, t.TempDir())
	var held files.File
	err = l.db.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		held, err = files.Add(ctx, tx, files.File{
			WorkID: tree.ID, Items: []works.ItemID{tree.Items[0].ID}, Cut: release.Standard, RootID: root.ID,
			Path: "The Attic/The Attic - Scarf - 1080p.mkv", Size: 8000 << 20, Quality: release.WEBDL1080p,
		}, []targets.TargetID{target})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return held
}

// dropWeb1080p stops the recommended quality profile allowing WEB 1080p.
func dropWeb1080p(t *testing.T, fs map[string][]byte) {
	t.Helper()
	editJSON(t, fs, "docs/json/radarr/quality-profiles/hd-bluray-web.json", func(m map[string]any) {
		items, _ := m["items"].([]any)
		for _, it := range items {
			if q, _ := it.(map[string]any); q["name"] == "WEB 1080p" {
				q["allowed"] = false
			}
		}
	})
}

func (l *lib) follow(t *testing.T, take trash.Take) trash.Followed {
	t.Helper()
	return must(l.trash.Follow(t.Context(), l.snap, take))(t)
}

func (l *lib) holds(t *testing.T, f files.File) bool {
	t.Helper()
	var held bool
	err := l.db.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM files_file WHERE id = ?)`, f.ID).Scan(&held)
	})
	if err != nil {
		t.Fatal(err)
	}
	return held
}

// TestApplyingAutomaticallyHoldsWhatDeletesAFile holds invariant 4: a
// check whose changes together would delete a file applies the format's
// rename, which deletes nothing, and holds every change to the Target,
// whose qualities would leave the file unwanted. A second check announces
// nothing new.
func TestApplyingAutomaticallyHoldsWhatDeletesAFile(t *testing.T) {
	l := newLib(t)
	added := l.add(t, trash.Recommended(trash.Radarr))
	file := l.shelve(t, added.ID)
	a, b := scored(t, l)
	stored := l.format(t, a.Format.Name)
	l.snap = edited(t, func(fs map[string][]byte) {
		dropWeb1080p(t, fs)
		setScore(t, fs, b.TrashID, 4321)
		editJSON(t, fs, formatFile(t, fs, a.TrashID), func(m map[string]any) { m["name"] = "Theirs" })
	})
	before := l.target(t, added.ID).Spec()
	if got := l.follow(t, trash.TakeApply); got != (trash.Followed{Applied: 1, Waiting: 4}) {
		t.Fatalf("the check = %+v, want the rename applied and the Target's qualities, two sizes and score waiting", got)
	}
	if !l.holds(t, file) {
		t.Fatal("applying automatically deleted the WEB-DL file")
	}
	if got := l.target(t, added.ID).Spec(); len(got.Tiers) != len(before.Tiers) || !maps.Equal(got.Scores.Formats, before.Scores.Formats) {
		t.Fatal("the Target took TRaSH Guides' changes although one would delete a file")
	}
	if got := l.format(t, "Theirs"); got.ID != stored.ID {
		t.Fatalf("the rename made format %s, want %s renamed", got.ID, stored.ID)
	}
	m := l.mark(t, added.Name)
	fields := make([]trash.Field, len(m.Waiting))
	for i, r := range m.Waiting {
		fields[i] = r.Field
		if r.Conflict || r.Reason != "" {
			t.Fatalf("the Target waits for %+v, want changes waiting for their Impact alone", r)
		}
	}
	slices.Sort(fields)
	want := []trash.Field{"qualities", trash.Field("score:" + b.TrashID), "size:webdl-1080p.min", "size:webrip-1080p.min"}
	if !slices.Equal(fields, want) {
		t.Fatalf("the Target waits for %v, want %v", fields, want)
	}
	applied := entrytest.Of(l.history, trash.AppliedRow)
	if len(applied) != 1 || !slices.Equal(applied[0].Changes, []string{a.Format.Name + ": renamed to Theirs"}) {
		t.Fatalf("History recorded %+v applied, want the rename alone", applied)
	}
	if got := entrytest.Of(l.history, trash.ReviewRow); len(got) != 1 || got[0].Waiting != 4 {
		t.Fatalf("History recorded %+v needing review, want 4 changes once", got)
	}
	recorded := l.history.Len()
	if got := l.follow(t, trash.TakeApply); got != (trash.Followed{Waiting: 4}) {
		t.Fatalf("a second check = %+v, want the same 4 changes waiting", got)
	}
	if n := l.history.Len() - recorded; n != 0 {
		t.Fatalf("a second check recorded %d entries, want none", n)
	}
}

// TestLetMeReviewFirstHoldsEveryChange: under Let me review first a change that
// deletes nothing waits too, and History records no change applied.
func TestLetMeReviewFirstHoldsEveryChange(t *testing.T) {
	l := newLib(t)
	l.add(t, trash.Recommended(trash.Radarr))
	a, _ := scored(t, l)
	l.snap = edited(t, func(fs map[string][]byte) {
		editJSON(t, fs, formatFile(t, fs, a.TrashID), func(m map[string]any) { m["name"] = "Theirs" })
	})
	if got := l.follow(t, trash.TakeReview); got != (trash.Followed{Waiting: 1}) {
		t.Fatalf("the check = %+v, want the rename waiting", got)
	}
	if m := l.mark(t, a.Format.Name); len(m.Waiting) != 1 || m.Waiting[0].Field != "name" {
		t.Fatalf("the format waits for %+v, want its rename", m.Waiting)
	}
	if got := entrytest.Of(l.history, trash.AppliedRow); len(got) != 0 {
		t.Fatalf("History recorded %+v applied under Let me review first", got)
	}
}
