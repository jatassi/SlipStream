// Package certificatestest runs Pebble, Let's Encrypt's test ACME
// directory, in process, so the certificates package's tests and the
// acme fake order against a real ACME server.
package certificatestest

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/letsencrypt/pebble/v2/ca"
	"github.com/letsencrypt/pebble/v2/db"
	"github.com/letsencrypt/pebble/v2/va"
	"github.com/letsencrypt/pebble/v2/wfe"
)

type PebbleConfig struct {
	// AlwaysValid has the VA skip validation. Start sets
	// PEBBLE_VA_ALWAYS_VALID from it; NewPebble reads the env as it is.
	AlwaysValid bool
	// EAB is each External Account Binding key by id. Nil requires none.
	EAB map[string][]byte
	// Profiles is each profile's lifetime, such as tlsserver for 45 days.
	// Nil is one default profile.
	Profiles map[string]time.Duration
	// TLSPort is where the VA validates tls-alpn-01.
	TLSPort int
	// Resolver is the DNS server the VA queries over TCP, empty for the
	// system's.
	Resolver string
}

type Pebble struct {
	server  *httptest.Server
	handler http.Handler
	db      *db.MemoryStore
	ca      *ca.CAImpl
}

// NewPebble builds Pebble's db, CA, VA and WFE in this process and serves
// the WFE on an httptest TLS server. Pebble reads its PEBBLE_* env with
// os.Getenv, so the caller sets the env first.
func NewPebble(cfg PebbleConfig) (*Pebble, error) {
	logger := slog.NewLogLogger(slog.DiscardHandler, slog.LevelInfo)
	store := db.NewMemoryStore()
	profiles := map[string]ca.Profile{"default": {Description: "The default profile"}}
	if cfg.Profiles != nil {
		profiles = map[string]ca.Profile{}
		for name, life := range cfg.Profiles {
			profiles[name] = ca.Profile{Description: name, ValidityPeriod: uint64(life / time.Second)} //nolint:gosec // a profile's lifetime is positive
		}
	}
	authority := ca.New(logger, store, "", "ecdsa", 0, 1, profiles)
	validator := va.New(logger, 0, cfg.TLSPort, false, cfg.Resolver, store)
	for id, key := range cfg.EAB {
		if err := store.AddExternalAccountKeyByID(id, base64.RawURLEncoding.EncodeToString(key)); err != nil {
			return nil, fmt.Errorf("add the EAB key %s: %w", id, err)
		}
	}
	front := wfe.New(logger, store, validator, authority, []string{"pebble.letsencrypt.org"}, false, cfg.EAB != nil, 0, 0)
	handler := http.NewServeMux()
	handler.Handle("/", front.Handler())
	handler.Handle(wfe.RootCertPath, front.ManagementHandler())
	return &Pebble{server: httptest.NewTLSServer(front.Handler()), handler: handler, db: store, ca: authority}, nil
}

// Start runs one Pebble for t with its env set, and closes it when t ends.
func Start(t testing.TB, cfg PebbleConfig) *Pebble {
	t.Helper()
	t.Setenv("PEBBLE_VA_NOSLEEP", "1")
	t.Setenv("PEBBLE_WFE_NONCEREJECT", "0")
	t.Setenv("PEBBLE_AUTHZREUSE", "0")
	valid := "0"
	if cfg.AlwaysValid {
		valid = "1"
	}
	t.Setenv("PEBBLE_VA_ALWAYS_VALID", valid)
	p, err := NewPebble(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

// Directory is the ACME directory's URL.
func (p *Pebble) Directory() string { return p.server.URL + wfe.DirectoryPath }

// Handler is the WFE with GET /roots/0, the root that issues, for a
// caller that serves Pebble on a listener of its own.
func (p *Pebble) Handler() http.Handler { return p.handler }

// Roots trusts the WFE's own certificate and the root that issues.
func (p *Pebble) Roots() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(p.server.Certificate())
	for i := range p.ca.GetNumberOfRootCerts() {
		pool.AddCert(p.ca.GetRootCert(i).Cert)
	}
	return pool
}

// RootsPEM is the PEM of the roots that issue.
func (p *Pebble) RootsPEM() []byte {
	var out []byte
	for i := range p.ca.GetNumberOfRootCerts() {
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: p.ca.GetRootCert(i).Cert.Raw})...)
	}
	return out
}

// SetRenewalInfo is the ARI window Pebble answers for the certificate
// with ARI id certID.
func (p *Pebble) SetRenewalInfo(certID string, start, end time.Time) error {
	_, serial, ok := strings.Cut(certID, ".")
	if !ok {
		return fmt.Errorf("%q isn't an ARI certificate id", certID)
	}
	raw, err := base64.RawURLEncoding.DecodeString(serial)
	if err != nil {
		return fmt.Errorf("decode the serial of %q: %w", certID, err)
	}
	window, err := json.Marshal(map[string]any{"suggestedWindow": map[string]time.Time{"start": start, "end": end}})
	if err != nil {
		return fmt.Errorf("encode the renewal window: %w", err)
	}
	if err := p.db.SetARIResponse(new(big.Int).SetBytes(raw), string(window)); err != nil {
		return fmt.Errorf("set the renewal window of %q: %w", certID, err)
	}
	return nil
}

func (p *Pebble) Close() { p.server.Close() }
