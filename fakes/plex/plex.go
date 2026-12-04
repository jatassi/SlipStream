// Package plex is fake-plex: one Plex Media Server over the shared Media
// Server core, the same server at every Node's front. It copies Plex Media
// Server 1.43.4.10903 (#71, #101) and 1.43.5.11029 (the recorded runs of
// 2026-11-14): sections with their Locations, partial and section
// refreshes with refreshing and scannedAt, the item refresh, items with
// Media[].Part[].file and their Sidecar streams, the 404 HTML body of a
// gone item, /status/sessions and /transcode/sessions, and the
// notification socket. Sessions copy the recorded run of 2026-11-26 (PMS
// 1.43.5.11079): every Media of the item with the played one selected,
// the stream decisions, what the player receives, the chosen streams, the
// player's machineIdentifier, and a direct play carrying its player's
// last TranscodeSession. A partial refresh takes forward slashes or
// backslashes and stores backslashes on Windows. A same-folder rename
// keeps the ratingKey, a destination-first move carries the play count
// and collections to a new item, and a source-first refresh with
// autoEmptyTrash purges the item. A Move's copy-then-delete follows
// MoveRules. Editions are their own items only under
// Plex Pass. Every route but /identity answers 401 without a token the
// server issued, the account's JWT included. It answers JSON whatever the
// Accept header asks for.
package plex

import (
	"cmp"
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/internal/mediaserver"
	"github.com/jatassi/slipstream/fakes/internal/plexaccount"
	"github.com/jatassi/slipstream/fakes/internal/serverfake"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/node"
)

const name = "plex"

// Versions are the versions this fake plays.
var Versions = []string{"1.43.4.10903", "1.43.5.11029"}

// MoveRules are what Plex 1.43.5.11029 did with a Move's copy-then-delete
// (recorded run 2026-11-23): a copy in its section joins the item, a copy
// in another section is a new item with the guid's watch data, and a
// partial refresh of the vacated folder destroys the item.
var MoveRules = mediaserver.MoveRules{SameSection: true, CrossSection: true, AfterDelete: true}

// Fake is the Plex an Admin picks from plex.tv's resources, at every
// Node's front. Its address is typed, so Endpoints sets nothing.
var Fake = fake.Spec{
	Name:      name,
	New:       newServer,
	Endpoints: func(*node.EndpointsBlock, fake.Address) {},
	Online:    fake.OnlineSuite("plex"),
	Cues:      []fake.CueSpec{{Name: "plex-play"}, {Name: "plex-select"}, {Name: "plex-stop"}, {Name: "plex-restart"}, {Name: "plex-scan"}, {Name: "plex-streams"}, {Name: "plex-skip"}, {Name: "plex-looked"}, SetPrefs},
	Captures:  []fake.CaptureSpec{Refreshes, Items, Prefs},
	Entered:   serverfake.Entered(name),
}

var (
	// Refreshes records each refresh a front took: partial, section and
	// item.
	Refreshes = fake.CaptureSpec{Name: "plex-refreshes", Kind: "plex.refresh"}
	// Items records each item the server added, changed or removed.
	Items = fake.CaptureSpec{Name: "plex-items", Kind: "plex.item"}
	// Prefs records each PUT /:/prefs, with the settings it set.
	Prefs = fake.CaptureSpec{Name: "plex-prefs", Kind: "plex.prefs"}
	// SetPrefs is the Admin changing the server's settings by hand, such as
	// adding a relay's URL to customConnections while SlipStream's write is
	// unmeasured. Its arguments are the settings, as PUT /:/prefs takes
	// them.
	SetPrefs = fake.CueSpec{Name: "plex-set-prefs"}
)

// Refresh is a Refreshes record's data. Path is the folder as the server
// stores it, empty for a section refresh, and Item is set for an item
// refresh.
type Refresh struct {
	Section string `json:"section,omitempty"`
	Path    string `json:"path,omitempty"`
	Item    string `json:"item,omitempty"`
}

// ItemRecord is an Items record's data.
type ItemRecord struct {
	Event     string   `json:"event"`
	RatingKey string   `json:"ratingKey"`
	Section   string   `json:"section"`
	Files     []string `json:"files"`
}

// Server is the one Plex a test or the world plays.
type Server struct {
	Name       string
	Version    string
	Identifier string
	// Tokens are server tokens it accepts beside those fake-plex-tv issues
	// for it.
	Tokens []string
	// Owner is the account owner, whose watch data the token reads.
	Owner string
	// PlexPass is the Plex Pass the server starts with, which fake-plex-tv's
	// plextv-plex-pass cue changes. Editions follow the one it starts with.
	PlexPass bool
	// NoIPv6 turns off Enable server support for IPv6.
	NoIPv6 bool
	// KeepTrash turns autoEmptyTrash off, which is on by default.
	KeepTrash bool
	// Root is the folder the media dir is, as Plex names it, such as /media
	// or C:\Media.
	Root     string
	Sections []Section
	// Streamed are the files whose streams the server reports from the
	// start.
	Streamed []serverfake.Streamed
	// Node is the Node the server runs on. Remote is Remote Access. Custom
	// is customConnections and Published the connections plex.tv lists
	// beside each Node's front; a URL with no port names the port the
	// fake listens on for Node, since the world draws every port. Mapping
	// is where Plex's own check left it: mapped, failed, pending or empty.
	Node              string
	Remote            bool
	Custom, Published []string
	Mapping           string
}

// Section is one library section. Folders are its Locations, under Root.
type Section struct {
	Key     string
	Title   string
	Type    string
	Folders []string
	// Scanned is a section that was scanned with its content before the
	// fake started.
	Scanned bool
}

// Playing is Fake playing srv, for a test that names it.
func Playing(srv Server) fake.Spec {
	spec := Fake
	spec.New = func(_ scenario.Scenario, env fake.Env) (fake.Server, error) { return serve(env, &srv) }
	return spec
}

// newServer plays the Plex the Scenario names, or none, as fake-plex-tv's
// account owns it, with a section per Content Type of the roots it holds
// and per section a root names.
func newServer(s scenario.Scenario, env fake.Env) (fake.Server, error) {
	p, ok, err := serverfake.Playing(s, name, Versions)
	if err != nil {
		return nil, err
	}
	if !ok {
		return serve(env, nil)
	}
	srv := &Server{
		Name: p.Name, Version: p.Version, Identifier: p.ID(40), Owner: plexAdmin, PlexPass: p.HasPlexPass(), NoIPv6: p.IPv6 == "off", Root: p.Root,
		Node: cmp.Or(p.RunsOn, p.Node), Remote: p.Remote, Custom: p.Custom, Published: p.Published, Mapping: p.Mapping,
		Streamed: p.Streamed,
	}
	for i, l := range p.Libraries {
		title, typ, ok := sectionOf(l.ContentType)
		if !ok {
			return nil, fmt.Errorf("plex %s holds a %s root, and fake-plex plays no section of it", p.Name, l.ContentType)
		}
		srv.Sections = append(srv.Sections, Section{Key: strconv.Itoa(i + 1), Title: cmp.Or(l.Name, title), Type: typ, Folders: l.Folders, Scanned: true})
	}
	return serve(env, srv)
}

func claimed(sections []Section) []plexaccount.Section {
	out := make([]plexaccount.Section, len(sections))
	for i, sec := range sections {
		out[i] = plexaccount.Section{Key: sec.Key, Title: sec.Title, Type: sec.Type}
	}
	return out
}

// plexAdmin is the plex.tv account fake-plex-tv signs a world in to.
const plexAdmin = "plex-admin"

func sectionOf(contentType string) (title, typ string, ok bool) {
	switch contentType {
	case "movie":
		return "Movies", "movie", true
	case "series":
		return "TV Shows", "show", true
	}
	return "", "", false
}

type server struct {
	env     fake.Env
	srv     *Server
	account *plexaccount.Account
	core    *mediaserver.Server
	http    fake.Server
	items   *fake.Capture
	writes  *fake.Capture

	mu      sync.Mutex
	allowed string
	// stale is each player's last transcode, unselected the sessions whose
	// Media none is selected.
	stale      map[string]*transcode
	unselected map[string]bool
}

func serve(env fake.Env, srv *Server) (fake.Server, error) {
	s := &server{env: env, srv: srv, account: plexaccount.Of(env.Shared), stale: map[string]*transcode{}, unselected: map[string]bool{}}
	if srv != nil {
		custom, published := srv.Custom, srv.Published
		// With no front drawn for its Node, a URL with no port keeps its
		// scheme's default.
		if listen, ok := env.Fronts.Find(fault.Target(env.Name), srv.Node); ok {
			custom, published = withPort(custom, listen.AddrPort.Port()), withPort(published, listen.AddrPort.Port())
		}
		s.account.Claim(plexaccount.Server{
			Target: fault.Target(env.Name), Name: srv.Name, Identifier: srv.Identifier, Version: srv.Version, Node: srv.Node,
			Remote: plexaccount.Remote{
				On: srv.Remote, Custom: custom, Published: published,
				Mapping: plexaccount.MappingOf(srv.Mapping, netip.AddrPort{}),
			},
			Sections: claimed(srv.Sections), PlexPass: srv.PlexPass,
		})
		core, err := newCore(env, srv)
		if err != nil {
			return nil, err
		}
		s.core = core
		if err := serverfake.Streams(env, name, core, srv.Streamed); err != nil {
			return nil, err
		}
		if err := serverfake.Looks(env, name, core); err != nil {
			return nil, err
		}
		if s.items, err = env.Capture(Items.Name); err != nil {
			return nil, err
		}
		if s.writes, err = env.Capture(Prefs.Name); err != nil {
			return nil, err
		}
		if err := s.cues(); err != nil {
			return nil, err
		}
	}
	refreshes, err := env.Capture(Refreshes.Name)
	if err != nil {
		return nil, err
	}
	s.http = fake.HTTP(env, s.routes(refreshes))
	return s, nil
}

func newCore(env fake.Env, srv *Server) (*mediaserver.Server, error) {
	root, err := link.ParsePath(srv.Root)
	if err != nil {
		return nil, err
	}
	libs := make([]mediaserver.Library, len(srv.Sections))
	for i, sec := range srv.Sections {
		libs[i] = mediaserver.Library{Key: sec.Key, Name: sec.Title, Type: sec.Type, Scanned: sec.Scanned}
		for _, f := range sec.Folders {
			p, err := link.ParsePath(f)
			if err != nil {
				return nil, err
			}
			libs[i].Folders = append(libs[i].Folders, p)
		}
	}
	return mediaserver.New(mediaserver.Behavior{
		FreshSectionIgnores: true, StableKeyInFolder: true, PurgesVacated: !srv.KeepTrash, Editions: srv.PlexPass,
		ScanTime: 250 * time.Millisecond, Move: MoveRules,
	}, mediaserver.Disk{Media: env.Media, Root: root}, libs), nil
}

// Serve returns once the recorder has stopped too, so no capture writes
// after the fake is gone.
func (s *server) Serve(ctx context.Context, l net.Listener) error {
	if s.core == nil {
		return s.http.Serve(ctx, l)
	}
	ctx, cancel := context.WithCancel(ctx)
	recorded := make(chan struct{})
	go func() {
		defer close(recorded)
		s.record(ctx)
	}()
	err := s.http.Serve(ctx, l)
	cancel()
	<-recorded
	return err
}

// record writes each item event to the Items capture until ctx ends.
func (s *server) record(ctx context.Context) {
	for {
		sub := s.core.Subscribe()
		for done := false; !done; {
			select {
			case <-ctx.Done():
				sub.Cancel()
				return
			case <-sub.Done:
				done = true
			case e := <-sub.C:
				s.recordItem(ctx, e)
			}
		}
	}
}

func (s *server) recordItem(ctx context.Context, e mediaserver.Event) {
	events := map[mediaserver.EventKind]string{mediaserver.ItemAdded: "added", mediaserver.ItemChanged: "changed", mediaserver.ItemRemoved: "removed"}
	event, ok := events[e.Kind]
	if !ok {
		return
	}
	rec := ItemRecord{Event: event, RatingKey: e.Item.Key, Section: e.Library, Files: []string{}}
	for _, p := range e.Item.Parts {
		rec.Files = append(rec.Files, p.File.String())
	}
	s.items.Record(ctx, rec)
}

// withPort is urls with port on each that names none.
func withPort(urls []string, port uint16) []string {
	out := make([]string, len(urls))
	for i, u := range urls {
		p, err := url.Parse(u)
		if err == nil && p.Port() == "" {
			p.Host = net.JoinHostPort(p.Hostname(), strconv.Itoa(int(port)))
			u = p.String()
		}
		out[i] = u
	}
	return out
}
