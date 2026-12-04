// Package mediabrowser is what fake-jellyfin and fake-emby share: their
// one API family over the shared Media Server core, with a Product per
// fake holding how each signs a call in, which routes it serves and how
// the core behaves under it. Bodies copy recorded run 2026-11-14 for
// Jellyfin and #71's probes for Emby.
package mediabrowser

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/internal/mediaserver"
	"github.com/jatassi/slipstream/fakes/internal/serverfake"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
)

// Flavor is which product a fake plays.
type Flavor int

const (
	Jellyfin Flavor = iota
	Emby
)

// Product is one fake's product.
type Product struct {
	// Name is the fake's Spec name, the prefix of its cues and captures.
	Name   string
	Flavor Flavor
	// ProductName and TaskName are the product's own words in
	// /System/Info/Public and its scan task.
	ProductName string
	TaskName    string
	TaskID      string
	Behavior    mediaserver.Behavior
}

// Server is the one Jellyfin or Emby a test or the world plays.
type Server struct {
	Name    string
	Version string
	// ID is the server Id, 32 hex characters.
	ID string
	// Keys are the API keys it accepts.
	Keys  []string
	Users []User
	// MonitorDelay is the configured delay, the product's default when
	// zero.
	MonitorDelay time.Duration
	// Root is the folder the media dir is, as the server names it, such
	// as /media or D:\Media.
	Root      string
	Libraries []Library
	// Remote is Jellyfin's EnableRemoteAccess and IPv6 its EnableIPv6.
	// Published are the addresses the server publishes: Jellyfin's
	// published server addresses, Emby's WAN address then its remote
	// addresses. The names are unconfirmed until a run against the product
	// records them.
	Remote, IPv6 bool
	Published    []string
	// Streamed are the files whose streams the server reports from the
	// start.
	Streamed []serverfake.Streamed
	// Behind is how far the server's clock runs behind its callers', as
	// its task times read.
	Behind time.Duration
}

// User is one server user. The first administrator owns the watch data a
// key's calls read when they name no user.
type User struct {
	Name     string
	Password string
	Admin    bool
}

// Library is one library. Type is its CollectionType, such as movies or
// tvshows, and Folders are under Root.
type Library struct {
	Name    string
	Type    string
	Folders []string
	// Scanned is a library scanned before the fake started.
	Scanned bool
}

// Captures are a Product's capture specs.
func Captures(name string) (reports, scans, items, users fake.CaptureSpec) {
	return fake.CaptureSpec{Name: name + "-reports", Kind: name + ".report"},
		fake.CaptureSpec{Name: name + "-scans", Kind: name + ".scan"},
		fake.CaptureSpec{Name: name + "-items", Kind: name + ".item"},
		fake.CaptureSpec{Name: name + "-users", Kind: name + ".users"}
}

// Cues are a Product's cue specs: a playback, its stop, a restart,
// another server answering at the address, the server's own scheduled
// scan, a 500 on a route's next call, a file's streams and files the
// server doesn't list.
func Cues(name string) []fake.CueSpec {
	return []fake.CueSpec{
		{Name: name + "-play"}, {Name: name + "-stop"}, {Name: name + "-restart"}, {Name: name + "-become"}, {Name: name + "-scan"}, {Name: name + "-fail-next"},
		{Name: name + "-streams"}, {Name: name + "-skip"}, {Name: name + "-looked"},
	}
}

// Report is a reports record's data: one POST /Library/Media/Updated.
type Report struct {
	Updates []ReportedPath `json:"updates"`
}

type ReportedPath struct {
	Path       string `json:"path"`
	UpdateType string `json:"updateType"`
}

// Scan is a scans record's data: the library refreshed, empty for every
// library.
type Scan struct {
	Library string `json:"library,omitempty"`
}

// ItemRecord is an items record's data.
type ItemRecord struct {
	Event   string   `json:"event"`
	ID      string   `json:"id"`
	Library string   `json:"library"`
	Files   []string `json:"files"`
}

type server struct {
	env     fake.Env
	p       Product
	srv     *Server
	core    *mediaserver.Server
	http    fake.Server
	reports *fake.Capture
	scans   *fake.Capture
	itemLog *fake.Capture
	userLog *fake.Capture
	// became is the Id another server answers with at the address once
	// the become cue swaps it in, nil until then.
	became atomic.Pointer[string]

	mu       sync.Mutex
	keys     []string
	keyApps  []keyApp
	tokens   map[string]session
	users    []*user
	failNext map[string]bool
	minted   int
}

// session is a user's access token, by the user's id, and the DeviceId it
// signed in with.
type session struct {
	user   string
	device string
}

// Serve is the fake for p playing srv, nil for a world that names none.
func Serve(env fake.Env, p Product, srv *Server) (fake.Server, error) {
	s := &server{env: env, p: p, srv: srv, tokens: map[string]session{}, failNext: map[string]bool{}}
	reports, scans, items, users := Captures(p.Name)
	routes := s.routes()
	var err error
	if s.reports, err = env.Capture(reports.Name); err != nil {
		return nil, err
	}
	if s.scans, err = env.Capture(scans.Name); err != nil {
		return nil, err
	}
	if srv != nil {
		if s.core, err = newCore(env, p, srv); err != nil {
			return nil, err
		}
		if err := serverfake.Streams(env, p.Name, s.core, srv.Streamed); err != nil {
			return nil, err
		}
		if err := serverfake.Looks(env, p.Name, s.core); err != nil {
			return nil, err
		}
		s.keys = append(s.keys, srv.Keys...)
		for _, u := range srv.Users {
			s.addUser(u.Name, u.Password, u.Admin)
		}
		if s.itemLog, err = env.Capture(items.Name); err != nil {
			return nil, err
		}
		if s.userLog, err = env.Capture(users.Name); err != nil {
			return nil, err
		}
		if err := s.cues(routes); err != nil {
			return nil, err
		}
	}
	s.http = fake.HTTP(env, routes)
	return s, nil
}

// id is a 32 hex id for seed, as both products show ids.
func id(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:16])
}

func libraryKey(name string) string { return id("library " + name) }

// libraryGUID is Emby's Guid for the library key, in Guid form so it
// can't be taken for the ItemId.
func libraryGUID(key string) string {
	h := id("guid " + key)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func collectionID(name string) string { return id("collection " + name) }

func newCore(env fake.Env, p Product, srv *Server) (*mediaserver.Server, error) {
	root, err := link.ParsePath(srv.Root)
	if err != nil {
		return nil, err
	}
	libs := make([]mediaserver.Library, len(srv.Libraries))
	for i, l := range srv.Libraries {
		libs[i] = mediaserver.Library{Key: libraryKey(l.Name), Name: l.Name, Type: l.Type, Scanned: l.Scanned}
		for _, f := range l.Folders {
			fp, err := link.ParsePath(f)
			if err != nil {
				return nil, err
			}
			libs[i].Folders = append(libs[i].Folders, fp)
		}
	}
	b := p.Behavior
	if srv.MonitorDelay > 0 {
		b.MonitorDelay = srv.MonitorDelay
	}
	return mediaserver.New(b, mediaserver.Disk{Media: env.Media, Root: root}, libs), nil
}

// mint is a new id for what, such as a token or a user. The caller
// holds s.mu.
func (s *server) mint(what string) string {
	s.minted++
	return id(what + " " + s.srv.ID + " " + strconv.Itoa(s.minted))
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

// record writes each item event to the items capture until ctx ends.
func (s *server) record(ctx context.Context) {
	events := map[mediaserver.EventKind]string{mediaserver.ItemAdded: "added", mediaserver.ItemChanged: "changed", mediaserver.ItemRemoved: "removed"}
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
				event, ok := events[e.Kind]
				if !ok {
					continue
				}
				rec := ItemRecord{Event: event, ID: e.Item.Key, Library: e.Library, Files: []string{}}
				for _, p := range e.Item.Parts {
					rec.Files = append(rec.Files, p.File.String())
				}
				s.itemLog.Record(ctx, rec)
			}
		}
	}
}

// ServeScenario is the fake for p playing the server the Scenario names
// for p, or none: a library per Content Type of the roots it holds, its
// key, its administrator and the Scenario's users.
func ServeScenario(env fake.Env, p Product, s scenario.Scenario, versions []string) (fake.Server, error) {
	played, ok, err := serverfake.Playing(s, p.Name, versions)
	if err != nil {
		return nil, err
	}
	if !ok {
		return Serve(env, p, nil)
	}
	srv := &Server{
		Name: played.Name, Version: played.Version, ID: played.ID(32), Keys: []string{played.Key()},
		Users: []User{{Name: serverfake.Admin, Password: serverfake.AdminPassword, Admin: true}}, Root: played.Root,
		Remote: played.Remote, Published: played.Published, Streamed: played.Streamed,
	}
	for _, u := range played.Users {
		srv.Users = append(srv.Users, User{Name: u})
	}
	for _, l := range played.Libraries {
		name, typ, ok := libraryOf(l.ContentType)
		if !ok {
			return nil, fmt.Errorf("%s %s holds a %s root, and fake-%s plays no library of it", p.Name, played.Name, l.ContentType, p.Name)
		}
		srv.Libraries = append(srv.Libraries, Library{Name: cmp.Or(l.Name, name), Type: typ, Folders: l.Folders, Scanned: true})
	}
	return Serve(env, p, srv)
}

func libraryOf(contentType string) (name, typ string, ok bool) {
	switch contentType {
	case "movie":
		return "Movies", "movies", true
	case "series":
		return "Shows", "tvshows", true
	}
	return "", "", false
}
