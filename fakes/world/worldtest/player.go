package worldtest

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"os"
	"testing"

	"golang.org/x/net/proxy"

	"github.com/jatassi/slipstream/fakes/acme"
	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/outside"
	"github.com/jatassi/slipstream/fakes/world"
)

// PlayerClient is a Scenario's player as a test drives it: every
// connection goes through the outside dialer signed in as the player, so
// it comes from the player's scripted address and the dialer resolves its
// names as fake-dns answers them.
type PlayerClient struct {
	Name     string
	manifest world.Manifest
	// HTTP is the player's browser, which trusts what Roots holds.
	HTTP  *http.Client
	Roots *x509.CertPool
	dial  proxy.ContextDialer
}

// Player is the Scenario's player name in the run m describes.
func Player(t *testing.T, m world.Manifest, name string) *PlayerClient {
	t.Helper()
	var front string
	for _, f := range m.Fronts {
		if f.Target == outside.Fake.Name && f.Node == events.World {
			front = f.Address
		}
	}
	if front == "" {
		t.Fatalf("the run has no outside dialer for player %s", name)
	}
	d, err := proxy.SOCKS5("tcp", front, &proxy.Auth{User: name}, proxy.Direct)
	if err != nil {
		t.Fatal(err)
	}
	dial, ok := d.(proxy.ContextDialer)
	if !ok {
		t.Fatal("x/net/proxy's SOCKS5 dialer takes no context")
	}
	p := &PlayerClient{Name: name, manifest: m, Roots: x509.NewCertPool(), dial: dial}
	p.HTTP = &http.Client{Transport: &http.Transport{
		DialContext:     p.DialContext,
		TLSClientConfig: &tls.Config{RootCAs: p.Roots, MinVersion: tls.VersionTLS12},
	}}
	t.Cleanup(p.HTTP.CloseIdleConnections)
	return p
}

// DialContext connects to address, a name or an address with its port,
// as the player.
func (p *PlayerClient) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return p.dial.DialContext(ctx, network, address) //nolint:wrapcheck // the dialer's error names the refusal
}

// TrustPebble adds the roots of fake-acme and of the EAB CA, read from
// each one's GET /roots/0, to the player's trust, so a certificate either
// issued verifies through the relay. Only the player trusts them.
func (p *PlayerClient) TrustPebble(t *testing.T) {
	t.Helper()
	pem, err := os.ReadFile(p.manifest.CA.File)
	if err != nil {
		t.Fatal(err)
	}
	run := x509.NewCertPool()
	run.AppendCertsFromPEM(pem)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: run, MinVersion: tls.VersionTLS12}}}
	defer client.CloseIdleConnections()
	for _, ca := range []string{acme.Fake.Name, acme.EAB.Name} {
		var url string
		for _, f := range p.manifest.Fronts {
			if f.Target == ca && f.Node == events.World {
				url = f.URL
			}
		}
		if url == "" {
			continue
		}
		req, err := http.NewRequestWithContext(Context(t), http.MethodGet, url+"/roots/0", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		root, err := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if err != nil || res.StatusCode != http.StatusOK || !p.Roots.AppendCertsFromPEM(root) {
			t.Fatalf("%s's root: status %d, %v", ca, res.StatusCode, err)
		}
	}
}
