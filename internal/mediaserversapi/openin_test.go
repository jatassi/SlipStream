package mediaserversapi_test

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	fakeplextv "github.com/jatassi/slipstream/fakes/plextv"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/mediaservers/access"
	"github.com/jatassi/slipstream/internal/mediaservers/mstest"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

const browser = "https://den.example.invalid:8920"

// newBrowsed is Den as kind, which seedbox reaches, with a browser
// address and the Shelves root shown in its library, which Den never
// scanned with content.
func newBrowsed(t *testing.T, kind, version string) shelf {
	t.Helper()
	r := newRig(t)
	s := shelf{rig: r}
	if kind == "emby" {
		s.den = r.w.Emby(t, host, den(version))
	} else {
		s.den = r.w.Jellyfin(t, host, den(version))
	}
	draft := `{"kind":"` + kind + `","name":"Den","address":"` + address + `","browserAddress":"` + browser + `/","reachingNodeId":"` +
		r.w.Seedbox.String() + `","apiKey":"` + denKey + `"}`
	status, body := r.o.Call(t, http.MethodPost, servers, draft)
	if status != http.StatusCreated {
		t.Fatalf("add Den = %d %s", status, body)
	}
	s.id = decode[serverOut](t, body).ID
	s.root = r.w.Root(t, "Shelves").ID
	s.mapTo(t, shelves)
	settle(15 * time.Second)
	return s
}

// holds gives a new Work the files at rels of root.
func (s shelf) holds(t *testing.T, ids fileIDs, root roots.ID, rels ...string) works.WorkID {
	t.Helper()
	work := works.WorkID{UUID: storage.NewUUID()}
	fs := make([]files.File, len(rels))
	for i, rel := range rels {
		fs[i] = files.File{ID: ids.of(rel), WorkID: work, RootID: root, Path: rel}
	}
	s.w.Holds(work, fs...)
	return work
}

func (s shelf) openIn(t *testing.T, work works.WorkID) []mediaservers.OpenIn {
	t.Helper()
	got, err := s.w.Service.OpenIn(t.Context(), work)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// expectFound fails unless media-servers.items-found named work.
func (s shelf) expectFound(t *testing.T, work works.WorkID) {
	t.Helper()
	for _, f := range s.w.Found() {
		if slices.Contains(f.WorkIDs, work.String()) {
			return
		}
	}
	t.Errorf("media-servers.items-found published %v, want it to name %s", s.w.Found(), work)
}

// expectLink fails unless links is one link to Den's item at path,
// through want.
func (s shelf) expectLink(t *testing.T, links []mediaservers.OpenIn, kind link.KindName, want func(mstest.Item) string, path string) {
	t.Helper()
	p, err := link.ParsePath(path)
	if err != nil {
		t.Fatal(err)
	}
	it, ok := s.w.Item(t, s.id, p)
	if !ok {
		t.Fatalf("the index holds no item at %s", path)
	}
	if len(links) != 1 || links[0].Server.String() != s.id || links[0].Kind != kind || links[0].URL != want(it) {
		t.Errorf("Open in = %+v, want one %s link to %s", links, kind, want(it))
	}
}

// lookedUp lands rels on the server and gives a Work their files: the
// index holds none of them yet, so the Work's page shows no link and the
// server looks them up, then items-found names the Work.
func (s shelf) lookedUp(t *testing.T, media, prefix string, rels ...string) works.WorkID {
	t.Helper()
	ids := fileIDs{}
	for _, rel := range rels {
		place(t, media, prefix+rel)
		s.tell(t, at(t, files.PathAdded, ids.of(rel), rel))
	}
	settle(3 * time.Minute)
	work := s.holds(t, ids, s.root, rels...)
	if got := s.openIn(t, work); len(got) != 0 {
		t.Fatalf("Open in = %+v before a lookup found the item", got)
	}
	settle(time.Minute)
	s.expectFound(t, work)
	return work
}

// TestOpenInJellyfinLooksUpTheItem opens a Work whose file Den holds but
// the path index doesn't yet: a lookup finds it, and the page links to
// the item in Den's web app at its browser address.
func TestOpenInJellyfinLooksUpTheItem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newBrowsed(t, "jellyfin", floorVer)
		links := s.openIn(t, s.lookedUp(t, s.den.Media, "Shelves/", "Trip/Trip.mkv"))
		s.expectLink(t, links, "jellyfin", func(it mstest.Item) string {
			return browser + "/web/#/details?id=" + it.Key + "&serverId=" + denID
		}, p+"Trip/Trip.mkv")
	})
}

// TestOpenInEmbyLooksUpTheItem is the Jellyfin case on Emby, which looks
// up by path and has its own item page.
func TestOpenInEmbyLooksUpTheItem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newBrowsed(t, "emby", "4.10.1.0")
		links := s.openIn(t, s.lookedUp(t, s.den.Media, "Shelves/", "Trip/Trip.mkv"))
		s.expectLink(t, links, "emby", func(it mstest.Item) string {
			return browser + "/web/index.html#!/item?id=" + it.Key + "&serverId=" + denID
		}, p+"Trip/Trip.mkv")
	})
}

// TestOpenInPlexLinksTheTopItem opens a Work of two episodes on Living
// room Plex: the link opens their show in Plex's web app, which the
// plex.tv Endpoints entry names.
func TestOpenInPlexLinksTheTopItem(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, px := newFresh(t)
		links := s.openIn(t, s.lookedUp(t, px.Server.Media, "Shows/", "Voyage/Season 01/Voyage - S01E01.mkv", "Voyage/Season 01/Voyage - S01E02.mkv"))
		s.expectLink(t, links, "plex", func(it mstest.Item) string {
			if it.Top == it.Key {
				t.Errorf("the episode's top item is the episode itself, %s", it.Key)
			}
			return "https://app.plex.invalid/desktop/#!/server/" + plexID + "/details?key=/library/metadata/" + it.Top
		}, `C:\Media\Shows\Voyage\Season 01\Voyage - S01E01.mkv`)
	})
}

// TestOpenInBeforePlexScansTheFile opens a Work's page as soon as its
// file lands, before Living room Plex was told of it, so the lookup finds
// no item. Once Plex scans the file and pushes that its items changed,
// the lookup goes again: items-found names the Work and the page links to
// the show, long before a missed path is asked again on its own.
func TestOpenInBeforePlexScansTheFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, px := newFresh(t)
		const ep = "Voyage/Season 01/Voyage - S01E01.mkv"
		ids := fileIDs{}
		work := s.holds(t, ids, s.root, ep)
		if got := s.openIn(t, work); len(got) != 0 {
			t.Fatalf("Open in = %+v before Plex holds the file", got)
		}
		settle(time.Minute)
		place(t, px.Server.Media, "Shows/"+ep)
		s.tell(t, at(t, files.PathAdded, ids.of(ep), ep))
		settle(time.Minute)
		s.expectFound(t, work)
		s.expectLink(t, s.openIn(t, work), "plex", func(it mstest.Item) string {
			return "https://app.plex.invalid/desktop/#!/server/" + plexID + "/details?key=/library/metadata/" + it.Top
		}, `C:\Media\Shows\Voyage\Season 01\Voyage - S01E01.mkv`)
	})
}

// TestOpenInNeedsABrowserAddress opens a Work on Den with no browser
// address: no link, and no lookup.
func TestOpenInNeedsABrowserAddress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newShelf(t, "")
		place(t, s.den.Media, "Shelves/Trip/Trip.mkv")
		ids := fileIDs{}
		s.tell(t, at(t, files.PathAdded, ids.of("Trip/Trip.mkv"), "Trip/Trip.mkv"))
		settle(3 * time.Minute)
		work := s.holds(t, ids, s.root, "Trip/Trip.mkv")
		if got := s.openIn(t, work); len(got) != 0 {
			t.Errorf("Open in = %+v with no browser address", got)
		}
		settle(time.Minute)
		if got := s.w.Found(); len(got) != 0 {
			t.Errorf("media-servers.items-found published %v with no browser address", got)
		}
	})
}

const memberAddress = "https://den.example.test"

// openCase is who opens a Work's page and the access, Show to Members,
// Libraries for Members and Address for Members behind it.
type openCase struct {
	name string
	plex bool
	// to is Sam's access to the server, None for no row.
	to access.State
	// hidden turns Show to Members off once Sam's access stands.
	hidden    bool
	outside   bool
	noAddress bool
	admin     bool
	link      bool
}

// TestMemberOpenIn opens a Work the server holds as Sam, with each access
// and each of the server's Members fields, and as an Admin: Sam gets a
// link only through active access to a server shown to Members, inside
// its Libraries for Members, on Jellyfin at the Address for Members. The
// lookup that finds the item reaches Sam only while that access is
// active, and never Lin, offered the same server.
func TestMemberOpenIn(t *testing.T) {
	for _, c := range []openCase{
		{name: "no access", to: access.None},
		{name: "offered", to: access.Offered},
		{name: "active", to: access.Active, link: true},
		{name: "removed", to: access.Removed},
		{name: "not shown to Members", to: access.Active, hidden: true},
		{name: "outside Libraries for Members", to: access.Active, outside: true},
		{name: "no Address for Members", to: access.Active, noAddress: true},
		{name: "an Admin", to: access.Active, noAddress: true, outside: true, admin: true, link: true},
		{name: "Plex", plex: true, to: access.Active, link: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { c.open(t) })
		})
	}
}

// watching is a server Sam may watch on: the Work page lookedUp opens,
// and the one link want expects Open in to give.
type watching struct {
	shelf
	sam    identity.AccountID
	opened func() works.WorkID
	want   func(t *testing.T, links []mediaservers.OpenIn)
}

func (c openCase) open(t *testing.T) {
	t.Helper()
	var w watching
	if c.plex {
		w = plexWatched(t)
	} else {
		w = denWatched(t, c)
	}
	who := w.sam
	if c.admin {
		who = identitytest.Admin(t, w.w.Lib, "bea@example.test")
	}
	tap := w.w.Tap(t.Context())
	work := w.opened()
	msgs, _ := tap.Take()
	told := 0
	for _, m := range msgs {
		if m.Name == mediaservers.MyAccessChangedEvent.Name() {
			told++
		}
	}
	wantTold := 0
	if c.to == access.Active {
		wantTold = 1
	}
	if told != wantTold {
		t.Errorf("the lookup told %d Members their access changed, want %d", told, wantTold)
	}
	got, err := w.w.Moves().OpenInFor(t.Context(), who, work)
	switch {
	case err != nil:
		t.Fatal(err)
	case c.link:
		w.want(t, got)
	case len(got) != 0:
		t.Errorf("Open in = %+v, want none", got)
	}
}

// denWatched is Den shown to Members as c says, with Sam's access in c.to
// and Lin offered it.
func denWatched(t *testing.T, c openCase) watching {
	t.Helper()
	s := newBrowsed(t, "jellyfin", floorVer)
	patch := `{"membersSee":true`
	if !c.noAddress {
		patch += `,"memberAddress":"` + memberAddress + `"`
	}
	if c.outside {
		patch += `,"memberLibraries":[{"key":"elsewhere","name":"Elsewhere"}]`
	}
	s.members(t, patch+"}")
	sam, lin := s.w.Member(t, "sam"), s.w.Member(t, "lin")
	s.offered(t, lin)
	if c.to != access.None {
		row := s.offered(t, sam)
		if c.to != access.Offered {
			s.o.CallAs(t, http.MethodPost, "/api/v1/account/media-servers/"+row+"/account", `{"username":"sam","password":"sam-password"}`, sam.Session)
			settle(time.Minute)
		}
		if c.to == access.Removed {
			if status, body := s.o.CallSignedIn(t, http.MethodDelete, servers+"/access/"+row, ""); status != http.StatusOK {
				t.Fatalf("remove = %d %s", status, body)
			}
			settle(time.Minute)
		}
	}
	s.expectAccess(t, sam, c.to)
	if c.hidden {
		s.members(t, `{"membersSee":false}`)
	}
	base := memberAddress
	if c.admin {
		base = browser
	}
	return watching{
		shelf: s, sam: sam.ID,
		opened: func() works.WorkID { return s.lookedUp(t, s.den.Media, "Shelves/", "Trip/Trip.mkv") },
		want: func(t *testing.T, links []mediaservers.OpenIn) {
			s.expectLink(t, links, "jellyfin", func(it mstest.Item) string {
				return base + "/web/#/details?id=" + it.Key + "&serverId=" + denID
			}, p+"Trip/Trip.mkv")
		},
	}
}

// plexWatched is Living room Plex shown to Members, with Sam's Plex
// account signed in and the server shared with it.
func plexWatched(t *testing.T) watching {
	t.Helper()
	r := plexRig{rig: newRig(t)}
	r.plex = r.w.Plex(t, freshPlex, fakeplextv.Account{Username: "plex-admin", PlexPass: true}, samOnPlex)
	r.signIn(t)
	s := shelf{rig: r.rig, id: r.addPlex(t, r.w.Seedbox.String()).ID, root: r.w.Root(t, "Shows").ID}
	s.mapTo(t, `C:\Media\Shows`)
	settle(15 * time.Second)
	s.members(t, `{"membersSee":true}`)
	sam := s.w.Member(t, "sam")
	row := s.offered(t, sam)
	if state := r.memberSignIn(t, sam, samOnPlex.Username); state.State != mediaservers.PinSignedIn {
		t.Fatalf("Sam's Plex sign-in is %+v", state)
	}
	if status, body := s.o.CallSignedIn(t, http.MethodPost, servers+"/access/"+row+"/share", `{"as":"friend"}`); status != http.StatusOK {
		t.Fatalf("share = %d %s", status, body)
	}
	s.expectAccess(t, sam, access.Active)
	return watching{
		shelf: s, sam: sam.ID,
		opened: func() works.WorkID {
			return s.lookedUp(t, r.plex.Server.Media, "Shows/", "Voyage/Season 01/Voyage - S01E01.mkv")
		},
		want: func(t *testing.T, links []mediaservers.OpenIn) {
			s.expectLink(t, links, "plex", func(it mstest.Item) string {
				return "https://app.plex.invalid/desktop/#!/server/" + plexID + "/details?key=/library/metadata/" + it.Top
			}, `C:\Media\Shows\Voyage\Season 01\Voyage - S01E01.mkv`)
		},
	}
}

// members patches the server's Members fields.
func (s shelf) members(t *testing.T, patch string) {
	t.Helper()
	if status, body := s.o.Call(t, http.MethodPatch, servers+"/"+s.id, patch); status != http.StatusOK {
		t.Fatalf("patch %s = %d %s", patch, status, body)
	}
}

// offered offers the server to m and is the row's id.
func (s shelf) offered(t *testing.T, m mstest.Member) string {
	t.Helper()
	if status, body := s.offer(t, m.ID, s.id, false); status != http.StatusOK {
		t.Fatalf("offer = %d %s", status, body)
	}
	return s.accessOf(t, m.ID).Rows[0].ID
}

func (s shelf) expectAccess(t *testing.T, m mstest.Member, want access.State) {
	t.Helper()
	got := access.None
	if rows := s.accessOf(t, m.ID).Rows; len(rows) > 0 {
		got = rows[0].State
	}
	if got != want {
		t.Fatalf("Sam's access is %q, want %q", got, want)
	}
}
