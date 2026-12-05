// Package acme is fake-acme: an ACME CA the Node's certificates client
// orders from, Pebble run in the world's process. Fake stands in for
// Let's Encrypt in every Scenario, so endpoints.certificates.lets_encrypt
// never names Let's Encrypt, and EAB is another ACME CA that requires
// External Account Binding. Each validates tls-alpn-01 through a front of
// its own, which reaches the relay the challenged name's A record names,
// the way Let's Encrypt reaches it from the internet.
package acme

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"sync"
	"time"

	"github.com/letsencrypt/pebble/v2/wfe"

	fakedns "github.com/jatassi/slipstream/fakes/dns"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/certificates/certificatestest"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

// Each play turns on from now on, and off with {"off": true}.
var (
	// RefuseOrder answers every new order with rejectedIdentifier.
	RefuseOrder = fake.CueSpec{Name: "refuse-order"}
	// FailChallenge closes every validation connection, so the VA fails
	// the challenge as it fails against a relay it can't reach.
	FailChallenge = fake.CueSpec{Name: "fail-challenge"}
	// RateLimit answers every new order with rateLimited and a
	// Retry-After of an hour.
	RateLimit = fake.CueSpec{Name: "rate-limit-orders"}
	// CAARefuse answers every new order with a CAA problem.
	CAARefuse = fake.CueSpec{Name: "caa-refuse"}
	// ChangeTerms has the directory list terms at /terms/changed in place
	// of Pebble's own.
	ChangeTerms = fake.CueSpec{Name: "change-terms"}
)

// SetRenewalInfo moves the ARI window of a certificate, with
// RenewalInfo's arguments.
var SetRenewalInfo = fake.CueSpec{Name: "set-renewal-info"}

type RenewalInfo struct {
	CertID string    `json:"certId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type Toggle struct {
	Off bool `json:"off"`
}

// The External Account Binding EAB requires, as another ACME CA hands it
// to the Admin: a key id and a base64url HMAC key.
const (
	EABKeyID = "fake-acme-eab"
	EABHMAC  = "c2xpcHN0cmVhbS1mYWtlLWFjbWUtZWFiLWhtYWMta2V5"
)

const online = "Let's Encrypt issues only for a name its validation reaches on the public internet, which the Fake world's TEST-NET sites can't be"

var Fake = fake.Spec{
	Name: "acme",
	TLS:  fake.FrontTLS,
	New:  func(s scenario.Scenario, env fake.Env) (fake.Server, error) { return newServer(s, env, nil) },
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Certificates.LetsEncrypt = endpoint.MustParseURL(at.URL(wfe.DirectoryPath))
	},
	Online: fake.NoOnlineRun(online),
	Cues:   []fake.CueSpec{RefuseOrder, FailChallenge, RateLimit, CAARefuse, ChangeTerms, SetRenewalInfo},
}

// EAB is the CA an Admin types as another ACME CA, at its URL plus
// /dir, with EABKeyID and EABHMAC.
var EAB = fake.Spec{
	Name:  "acme-eab",
	TLS:   fake.FrontTLS,
	Plays: netsite.Plays,
	New: func(s scenario.Scenario, env fake.Env) (fake.Server, error) {
		hmac, err := base64.RawURLEncoding.DecodeString(EABHMAC)
		if err != nil {
			return nil, fmt.Errorf("decode the EAB HMAC key: %w", err)
		}
		return newServer(s, env, map[string][]byte{EABKeyID: hmac})
	},
	Endpoints: func(*node.EndpointsBlock, fake.Address) {},
	Online:    fake.NoOnlineRun(online),
}

// env is what Pebble reads with os.Getenv: no VA sleep, no nonce
// rejections and no authorization reuse, so each order validates once.
var env = map[string]string{
	"PEBBLE_VA_NOSLEEP":      "1",
	"PEBBLE_WFE_NONCEREJECT": "0",
	"PEBBLE_AUTHZREUSE":      "0",
	"PEBBLE_VA_ALWAYS_VALID": "0",
}

const (
	lifetime     = 45 * 24 * time.Hour
	changedTerms = "/terms/changed"
	newOrderPath = "/order-plz"
)

type server struct {
	env      fake.Env
	eab      map[string][]byte
	site     *netsite.Model
	resolver string

	// validation is the front Pebble's VA dials for tls-alpn-01.
	validation net.Listener
	pebble     *certificatestest.Pebble

	mu sync.Mutex
	on map[string]bool
}

func newServer(s scenario.Scenario, env fake.Env, eab map[string][]byte) (*server, error) {
	srv := &server{env: env, eab: eab, on: map[string]bool{}}
	if netsite.Plays(s) {
		site, err := netsite.From(env, s)
		if err != nil {
			return nil, err
		}
		srv.site = site
		if at, ok := env.Fronts.Find(fault.Target(fakedns.TCP.Name), netsite.World); ok {
			srv.resolver = at.AddrPort.String()
		}
	}
	if err := srv.build(); err != nil {
		return nil, err
	}
	if eab != nil {
		return srv, nil
	}
	for _, cue := range []fake.CueSpec{RefuseOrder, FailChallenge, RateLimit, CAARefuse, ChangeTerms} {
		if err := fake.OnCue(env, cue.Name, func(_ context.Context, a Toggle) (any, error) { return srv.set(cue.Name, !a.Off), nil }); err != nil {
			return nil, err
		}
	}
	if err := fake.OnCue(env, SetRenewalInfo.Name, srv.setRenewalInfo); err != nil {
		return nil, err
	}
	return srv, nil
}

type was struct {
	Was bool `json:"was"`
}

func (s *server) set(cue string, on bool) was {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.on[cue]
	s.on[cue] = on
	return was{before}
}

func (s *server) playing(cue fake.CueSpec) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.on[cue.Name]
}

func (s *server) setRenewalInfo(_ context.Context, a RenewalInfo) (any, error) {
	return nil, s.pebble.SetRenewalInfo(a.CertID, a.Start, a.End)
}

// build binds the validation front and builds Pebble on it, so its roots
// are known before any Node starts.
func (s *server) build() error {
	for k, v := range env {
		if err := os.Setenv(k, v); err != nil {
			return fmt.Errorf("set %s: %w", k, err)
		}
	}
	validation, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("bind the validation front: %w", err)
	}
	p, err := certificatestest.NewPebble(certificatestest.PebbleConfig{
		EAB:      s.eab,
		Profiles: map[string]time.Duration{"tlsserver": lifetime},
		TLSPort:  int(netip.MustParseAddrPort(validation.Addr().String()).Port()),
		Resolver: s.resolver,
	})
	if err != nil {
		return errors.Join(err, validation.Close())
	}
	s.validation, s.pebble = validation, p
	return nil
}

// Roots is the PEM of the roots Pebble issues from.
func (s *server) Roots() []byte { return s.pebble.RootsPEM() }

// Serve serves the validation front and the WFE on l until ctx ends.
func (s *server) Serve(ctx context.Context, l net.Listener) error {
	defer s.pebble.Close()
	var wg sync.WaitGroup
	defer wg.Wait()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	wg.Go(func() { s.front(ctx, s.validation) })
	pebble := s.pebble.Handler()
	return fake.HTTP(s.env, fake.Routes{
		"directory": {Pattern: wfe.DirectoryPath, Handler: s.directory(pebble)},
		"new-order": {Pattern: "POST " + newOrderPath, Handler: s.newOrder(pebble)},
		"terms":     {Pattern: "GET " + changedTerms, Handler: terms},
		"pebble":    {Pattern: "/", Handler: forwarded(pebble)},
	}).Serve(ctx, l)
}

// forwarded has Pebble write https URLs, since the world's front ends
// TLS before a request reaches it.
func forwarded(pebble http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Forwarded-Proto", "https")
		pebble.ServeHTTP(w, r)
	}
}

// directory is Pebble's directory, listing the changed terms while
// ChangeTerms plays.
func (s *server) directory(pebble http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.playing(ChangeTerms) {
			forwarded(pebble)(w, r)
			return
		}
		rec := httptest.NewRecorder()
		forwarded(pebble)(rec, r)
		var dir map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &dir); err != nil {
			http.Error(w, "Pebble's directory isn't JSON", http.StatusInternalServerError)
			return
		}
		meta, _ := dir["meta"].(map[string]any)
		meta["termsOfService"] = "https://" + r.Host + changedTerms
		body, err := json.Marshal(dir)
		if err != nil {
			http.Error(w, "encode the directory", http.StatusInternalServerError)
			return
		}
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.Header().Del("Content-Length")
		w.WriteHeader(rec.Code)
		_, _ = w.Write(body)
	}
}

func terms(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("These are the changed terms of the fake ACME CA.\n"))
}

// problem is an ACME problem document a play answers a new order with.
type problem struct {
	status     int
	kind       string
	detail     string
	retryAfter string
}

func (s *server) newOrder(pebble http.Handler) http.HandlerFunc {
	plays := []struct {
		cue fake.CueSpec
		problem
	}{
		{RateLimit, problem{http.StatusTooManyRequests, "rateLimited", "too many certificates already issued for this name", "3600"}},
		{CAARefuse, problem{http.StatusForbidden, "caa", "a CAA record for this name forbids the CA from issuing", ""}},
		{RefuseOrder, problem{http.StatusBadRequest, "rejectedIdentifier", "the CA refuses to issue for this name", ""}},
	}
	return func(w http.ResponseWriter, r *http.Request) {
		for _, p := range plays {
			if s.playing(p.cue) {
				p.write(w)
				return
			}
		}
		forwarded(pebble)(w, r)
	}
}

type problemDocument struct {
	Type   string `json:"type"`
	Detail string `json:"detail"`
	Status int    `json:"status"`
}

func (p problem) write(w http.ResponseWriter) {
	body, err := json.Marshal(problemDocument{Type: "urn:ietf:params:acme:error:" + p.kind, Detail: p.detail, Status: p.status})
	if err != nil {
		http.Error(w, "encode the problem", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json")
	if p.retryAfter != "" {
		w.Header().Set("Retry-After", p.retryAfter)
	}
	w.WriteHeader(p.status)
	_, _ = w.Write(body)
}
