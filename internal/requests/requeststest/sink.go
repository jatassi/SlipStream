package requeststest

import (
	"encoding/json"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"testing"
	"time"
)

// sinkAt is the Sink's address, which the World's Nodes count as public
// through endpoints.notifying.public.
var sinkAt = netip.AddrPortFrom(netip.MustParseAddr("192.0.2.80"), 80)

// privateAt is the Sink's address on the home network, which a Member's
// connection reaches only while the Admin allows the local network.
var privateAt = netip.AddrPortFrom(netip.MustParseAddr("192.168.1.20"), 8123)

// publicEnv is the setting that has a Node count sinkAt as public.
var publicEnv = "SLIPSTREAM_ENDPOINTS_NOTIFYING_PUBLIC=" + netip.PrefixFrom(sinkAt.Addr(), sinkAt.Addr().BitLen()).String()

// Post is one Webhook message a Sink received.
type Post struct {
	Path  string
	Event string
	Title string
}

// Sink is a Webhook server on the World's network at a public address,
// which keeps every message it receives.
type Sink struct {
	mu    sync.Mutex
	posts []Post
}

// ServeSink starts a Sink on the World's network, at a public address and
// a private one.
func (w *World) ServeSink(t *testing.T) *Sink {
	t.Helper()
	s := &Sink{}
	for _, at := range []netip.AddrPort{sinkAt, privateAt} {
		l, err := w.sim.Listen(at)
		if err != nil {
			t.Fatal(err)
		}
		srv := &http.Server{Handler: s, ReadHeaderTimeout: time.Minute}
		go func() { _ = srv.Serve(l) }()
		t.Cleanup(func() { _ = srv.Close() })
	}
	return s
}

// URL is the Webhook URL that posts to the Sink at path.
func (*Sink) URL(path string) string { return "http://" + sinkAt.String() + path }

// PrivateURL is the Webhook URL that posts to the Sink at path through its
// private address.
func (*Sink) PrivateURL(path string) string { return "http://" + privateAt.String() + path }

func (s *Sink) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	var body struct {
		Event string `json:"event"`
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.posts = append(s.posts, Post{Path: r.URL.Path, Event: body.Event, Title: body.Title})
	s.mu.Unlock()
	rw.WriteHeader(http.StatusNoContent)
}

// Received is every message received so far, oldest first.
func (s *Sink) Received() []Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.posts)
}

// Connect adds conn, a createMyConnection body, as as's connection and
// answers its id.
func (w *World) Connect(t *testing.T, as Person, conn any) string {
	t.Helper()
	return Decode[struct {
		ID string `json:"id"`
	}](t, w.Call(t, as, http.MethodPost, "/api/v1/account/notifications/connections", conn), http.StatusCreated).ID
}
