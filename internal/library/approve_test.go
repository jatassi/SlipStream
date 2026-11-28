package library_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/searches"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// stockSeries puts Work key in the fixture with two main boxes and two
// spare boxes.
func (s shelf) stockSeries(key works.Key) {
	s.fx.Put(key, contenttypetest.Record{Tree: works.Fetched{Label: "Series " + string(key), Children: []works.Entry{
		{Key: "b1", Label: "Box 1", Children: []works.Entry{{Key: "c1", Label: "Clip 1"}, {Key: "c2", Label: "Clip 2"}, {Key: "c3", Label: "Clip 3"}}},
		{Key: "b2", Label: "Box 2", Children: []works.Entry{{Key: "c4", Label: "Clip 4"}, {Key: "c5", Label: "Clip 5"}}},
		{Key: "s1", Label: "Spare 1", Aside: true, Children: []works.Entry{{Key: "x1", Label: "Extra 1"}, {Key: "x2", Label: "Extra 2"}}},
		{Key: "s2", Label: "Spare 2", Aside: true, Children: []works.Entry{{Key: "x3", Label: "Extra 3"}}},
	}}})
}

// withOther is the shelf's Works with a second Content Type, "other",
// turned on beside the fixture's, so the fixture's can turn off.
func (s shelf) withOther(t *testing.T) *works.Works {
	t.Helper()
	w, err := works.Open(t.Context(), works.Config{
		Library: s.lib, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: s.fx, "other": undated{s.fx}}, Source: s.fx.SourceAs(contenttypetest.ID, "other"), Artwork: s.fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{}, Removed: discard[works.Removed]{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// undated is the Fixture as a type that dates nothing, so it can sit
// beside the fixture's own.
type undated struct{ *contenttypetest.Fixture }

func (undated) Describe() works.Description {
	d := contenttypetest.Description
	d.Dated = nil
	return d
}

// namedAdmin is a signed-in Admin whose display name is "Member", the
// name identitytest gives every Account.
func namedAdmin(t *testing.T, s shelf) identity.Admin {
	t.Helper()
	svc, err := identity.New(t.Context(), identity.Config{Library: s.lib, Hub: identitytest.Hub(t)})
	if err != nil {
		t.Fatal(err)
	}
	token := identitytest.Session(t, s.lib, identitytest.Admin(t, s.lib, "ada@example.com"))
	c, _, err := svc.Authenticate(t.Context(), identity.Request{Session: token})
	if err != nil {
		t.Fatal(err)
	}
	a, err := c.Admin()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// readBack is Work key as the library holds it after an approval.
type readBack struct {
	held                      bool
	work                      works.WorkID
	monitored                 []works.Key
	monitorNew, monitorAsides bool
	profile                   targets.ProfileID
	root                      roots.ID
	items                     map[works.Key]works.Item
}

func (s shelf) readBack(t *testing.T, key works.Key) readBack {
	t.Helper()
	var out readBack
	err := s.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		w, held, err := works.SummaryByKeyIn(ctx, r, contenttypetest.ID, key)
		if err != nil || !held {
			return err
		}
		trees, err := works.OutlinesIn(ctx, r, works.Only([]works.WorkID{w.ID}))
		if err != nil {
			return err
		}
		out = readBack{held: true, work: w.ID, monitorNew: w.MonitorNew, monitorAsides: w.MonitorAsides, items: map[works.Key]works.Item{}}
		for _, it := range trees[0].Items {
			out.items[it.Key] = it
			if it.Monitored {
				out.monitored = append(out.monitored, it.Key)
			}
		}
		goals, err := targets.GoalsIn(ctx, r, w.ID)
		if err != nil {
			return err
		}
		root, err := roots.OfWork(ctx, r, w.ID)
		out.profile, out.root = goals.Profile.ID, root.ID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// approveWant is what an approval leaves.
type approveWant struct {
	refused                   library.Refusal
	created                   bool
	monitored                 []works.Key
	monitorNew, monitorAsides bool
	asked                     bool
	gone                      []works.Key
	// addedBy is Works added's subject, "" when none is recorded.
	addedBy string
}

// arrange readies the shelf for an approval, and may change it.
type arrange func(t *testing.T, s shelf, a *library.Approval)

func existing(p works.Preset, asides bool) arrange {
	return func(t *testing.T, s shelf, _ *library.Approval) {
		t.Helper()
		if _, err := s.library(nil).Add(t.Context(), identity.Admin{}, library.Adding{Type: contenttypetest.ID, Key: "w1", Preset: &p, IncludeAsides: &asides}); err != nil {
			t.Fatal(err)
		}
	}
}

func noRoot(t *testing.T, s shelf, _ *library.Approval) {
	t.Helper()
	if err := s.roots.Delete(t.Context(), identity.Admin{}, s.root.ID, nil); err != nil {
		t.Fatal(err)
	}
}

func otherRoot(t *testing.T, s shelf, a *library.Approval) {
	t.Helper()
	other := rootstest.Root(t, s.lib, role.NodeID{UUID: storage.NewUUID()}, "other", t.TempDir())
	a.Root = &other.ID
}

func unknownProfile(_ *testing.T, _ shelf, a *library.Approval) {
	a.Profile = &targets.ProfileID{UUID: storage.NewUUID()}
}

func ownProfile(t *testing.T, s shelf, a *library.Approval) {
	t.Helper()
	goals, err := targets.Open(t.Context(), targets.Config{Library: s.lib, Works: s.works, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: s.fx}, Changed: discard[targets.Changed]{}})
	if err != nil {
		t.Fatal(err)
	}
	p, err := goals.CreateProfile(t.Context(), identity.Admin{}, targets.ProfileSpec{Name: "Own", ContentType: contenttypetest.ID, Entries: []targets.Entry{{Target: s.hd, Sourcing: targets.Download}}})
	if err != nil {
		t.Fatal(err)
	}
	a.Profile = &p.ID
}

func TestApproveIn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		arrange arrange
		// typeOff turns the type off between the prepare and the Write.
		typeOff  bool
		by       func(*testing.T, shelf) library.Actor
		approval library.Approval
		want     approveWant
	}{
		{
			name:     "a new Work with a box and a spare Item monitors only the picks",
			approval: library.Approval{Picks: library.Picks{Levels: []works.Key{"b1"}, Items: []works.Key{"x1"}}, Future: true, Search: true},
			want:     approveWant{created: true, monitored: []works.Key{"c1", "c2", "c3", "x1"}, monitorNew: true, asked: true, addedBy: "An app using the API key"},
		},
		{
			name:     "a new Work with a spare box monitors asides and none of the other spares",
			arrange:  ownProfile,
			by:       func(*testing.T, shelf) library.Actor { return library.Automatic("Sam") },
			approval: library.Approval{Picks: library.Picks{Levels: []works.Key{"s1"}, Items: []works.Key{"c4"}}, Search: true},
			want:     approveWant{created: true, monitored: []works.Key{"c4", "x1", "x2"}, monitorAsides: true, asked: true, addedBy: "Automatic approval for Sam"},
		},
		{
			name:     "an Admin's approval names the Admin",
			by:       func(t *testing.T, s shelf) library.Actor { return library.ByAdmin(namedAdmin(t, s)) },
			approval: library.Approval{Picks: library.Picks{Items: []works.Key{"c2"}}, Search: true},
			want:     approveWant{created: true, monitored: []works.Key{"c2"}, asked: true, addedBy: "Member"},
		},
		{
			name:     "an existing Work gains the picks and monitor_new, its asides untouched",
			arrange:  existing(works.PresetNone, false),
			approval: library.Approval{Picks: library.Picks{Levels: []works.Key{"s1"}}, Future: true, Search: true},
			want:     approveWant{monitored: []works.Key{"x1", "x2"}, monitorNew: true, asked: true},
		},
		{
			name:     "an existing Work never turns monitor_new or asides off",
			arrange:  existing(works.PresetAll, true),
			approval: library.Approval{Picks: library.Picks{Items: []works.Key{"c1"}}, Search: true},
			want:     approveWant{monitored: []works.Key{"c1", "c2", "c3", "c4", "c5", "x1", "x2", "x3"}, monitorNew: true, monitorAsides: true, asked: true},
		},
		{
			name:     "an approval searching by hand queues nothing",
			approval: library.Approval{Picks: library.Picks{Levels: []works.Key{"b2"}}},
			want:     approveWant{created: true, monitored: []works.Key{"c4", "c5"}, addedBy: "An app using the API key"},
		},
		{
			name:     "a pick the Work no longer has is gone",
			approval: library.Approval{Picks: library.Picks{Items: []works.Key{"c1", "zz"}}, Search: true},
			want:     approveWant{created: true, monitored: []works.Key{"c1"}, asked: true, gone: []works.Key{"zz"}, addedBy: "An app using the API key"},
		},
		{name: "a type turned off after the prepare refuses", typeOff: true, want: approveWant{refused: library.RefusedTypeOff}},
		{name: "no default root refuses", arrange: noRoot, want: approveWant{refused: library.RefusedNoRoot}},
		{name: "a root of another type refuses", arrange: otherRoot, want: approveWant{refused: library.RefusedNoRoot}},
		{name: "an unknown Profile refuses", arrange: unknownProfile, want: approveWant{refused: library.RefusedNoProfile}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newShelf(t)
			s.stockSeries("w1")
			a := c.approval
			if c.arrange != nil {
				c.arrange(t, s, &a)
			}
			before := s.readBack(t, "w1")
			by := library.ByAdmin(identity.Admin{})
			if c.by != nil {
				by = c.by(t, s)
			}
			ap := s.approve(t, by, a, c.typeOff, c.want.refused)
			if c.want.refused != 0 {
				s.checkUntouched(t, before)
				return
			}
			s.checkApproved(t, a, ap, c.want)
		})
	}
}

// approve prepares w1 and approves it with a in one Write, which commits
// when the approval answers refused. typeOff turns the type off between
// the prepare and the Write.
func (s shelf) approve(t *testing.T, by library.Actor, a library.Approval, typeOff bool, refused library.Refusal) library.Approved {
	t.Helper()
	ctx := t.Context()
	l := s.library(nil)
	prep, err := l.Prepare(ctx, contenttypetest.ID, "w1")
	if err != nil {
		t.Fatal(err)
	}
	if typeOff {
		if _, err := s.withOther(t).SetEnabled(ctx, identity.Admin{}, contenttypetest.ID, false); err != nil {
			t.Fatal(err)
		}
	}
	var ap library.Approved
	err = s.lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		var err error
		ap, err = l.ApproveIn(ctx, tx, by, prep, a)
		var why *library.RefusedError
		if errors.As(err, &why) && why.Why == refused {
			return nil
		}
		return err
	})
	if err != nil {
		t.Fatalf("the approval answers %v, want refusal %d", err, refused)
	}
	return ap
}

// checkUntouched fails unless Work w1 and the queue are as before left
// them.
func (s shelf) checkUntouched(t *testing.T, before readBack) {
	t.Helper()
	got := s.readBack(t, "w1")
	if got.held != before.held || !slices.Equal(got.monitored, before.monitored) || len(s.queue.took(t)) != 0 {
		t.Fatalf("a refused approval that then committed left %+v and queued %v, want the library as it was", got, s.queue.took(t))
	}
}

// checkApproved fails unless approval a, answered ap, left Work w1, the
// queue and History as want says.
func (s shelf) checkApproved(t *testing.T, a library.Approval, ap library.Approved, want approveWant) {
	t.Helper()
	got := s.readBack(t, "w1")
	if ap.Created != want.created || ap.Work.ID != got.work {
		t.Errorf("the approval answers created %t for Work %v, want %t for the Work read back", ap.Created, ap.Work.ID, want.created)
	}
	if !slices.Equal(got.monitored, want.monitored) || got.monitorNew != want.monitorNew || got.monitorAsides != want.monitorAsides {
		t.Errorf("the Work monitors %v with monitor_new %t and monitor_asides %t, want %v, %t and %t", got.monitored, got.monitorNew, got.monitorAsides, want.monitored, want.monitorNew, want.monitorAsides)
	}
	if !slices.Equal(ap.Gone, want.gone) {
		t.Errorf("the approval answers gone %v, want %v", ap.Gone, want.gone)
	}
	if want.created && (got.root != s.root.ID || a.Profile != nil && got.profile != *a.Profile) {
		t.Errorf("the new Work sits in root %v with Profile %v, want the default root %v and the Profile asked for", got.root, got.profile, s.root.ID)
	}
	var calls []call
	if want.asked {
		calls = []call{{trigger: searches.Request, asks: []searches.Ask{{Work: ap.Work.ID, Items: idsOf(pickedItems(a, got.items)...)}}}}
	}
	if took := s.queue.took(t); !reflect.DeepEqual(took, calls) {
		t.Errorf("the approval queued %v, want %v", took, calls)
	}
	added := entrytest.Of(s.notices, library.AddedRow)
	switch {
	case want.addedBy == "" && len(added) != 0:
		t.Errorf("the approval recorded Works added %+v, want none", added)
	case want.addedBy != "" && (len(added) != 1 || added[0].By.Subject() != want.addedBy):
		t.Errorf("the approval recorded Works added %+v, want one by %q", added, want.addedBy)
	}
}

// pickedItems is the Items a's picks name in items: each picked Item and the
// Items of each picked box, by the fixture's key scheme.
func pickedItems(a library.Approval, items map[works.Key]works.Item) []works.Item {
	boxes := map[works.Key][]works.Key{"b1": {"c1", "c2", "c3"}, "b2": {"c4", "c5"}, "s1": {"x1", "x2"}, "s2": {"x3"}}
	var out []works.Item
	for _, b := range a.Picks.Levels {
		for _, k := range boxes[b] {
			out = append(out, items[k])
		}
	}
	for _, k := range a.Picks.Items {
		if it, ok := items[k]; ok {
			out = append(out, it)
		}
	}
	return out
}
