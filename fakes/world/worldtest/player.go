package worldtest

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"testing"

	"golang.org/x/net/proxy"

	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/outside"
	"github.com/jatassi/slipstream/fakes/world"
)

// PlayerClient is a Scenario's player as a test drives it: every
// connection goes through the outside dialer signed in as the player, so
// it comes from the player's scripted address and the dialer resolves its
// names as fake-dns answers them.
type PlayerClient struct {
	Name string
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
	p := &PlayerClient{Name: name, Roots: x509.NewCertPool(), dial: dial}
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
