package acme_test

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"testing"

	legoacme "github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/certificate"
	"github.com/go-acme/lego/v5/challenge/tlsalpn01"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"
	"github.com/pires/go-proxyproto"

	"github.com/jatassi/slipstream/fakes/acme"
	fakedns "github.com/jatassi/slipstream/fakes/dns"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
)

const name = "slipstream.relay.localhost"

var relayAddress = netip.MustParseAddr("198.51.100.8")

func relayScenario() scenario.Scenario {
	return scenario.Scenario{
		Name:  "acme",
		Nodes: []scenario.Node{{Name: "relay-fra", Setup: scenario.SetupJoin, Site: "vps"}},
		Network: &scenario.Network{
			Sites: []scenario.Site{{Name: "vps", WAN: "none", Address: relayAddress.String()}},
			DNS:   []scenario.Record{{Name: name, A: []string{relayAddress.String()}}},
		},
	}
}

// validation is what the relay's 443 listener saw of one validation.
type validation struct {
	source, destination string
	serverName          string
}

// TestACMEValidationReachesTheRelayBehindAProxyHeader: an order for a
// name whose A record names relay-fra issues once the VA reaches relay-fra's
// listener for 443, which reads a PROXY v2 header from the internet's
// address and the validation's SNI before it answers the challenge.
func TestACMEValidationReachesTheRelayBehindAProxyHeader(t *testing.T) {
	s := relayScenario()
	relay, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = relay.Close() })
	shared := fake.NewShared()
	shared.Put(netsite.RelayOffsets, map[string]uint16{"relay-fra": netip.MustParseAddrPort(relay.Addr().String()).Port() - 443})

	dns := faketest.Loopback(t, fakedns.TCP, s, faketest.WithShared(shared))
	ca := faketest.Loopback(t, acme.Fake, s, faketest.WithShared(shared), faketest.WithFronts(fake.Fronts{{Target: "dns-tcp", Node: netsite.World, Address: dns.Address}}))

	challenges := &provider{certs: map[string]*tls.Certificate{}}
	seen := make(chan validation, 4)
	go answer(t.Context(), relay, challenges, seen)

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	user := &account{key: key}
	client, err := lego.NewClient(&lego.Config{CADirURL: ca.Address.URL("/dir"), User: user, HTTPClient: ca.Client, Certificate: lego.CertificateConfig{OverallRequestLimit: certificate.DefaultOverallRequestLimit}})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Challenge.SetTLSALPN01Provider(challenges); err != nil {
		t.Fatal(err)
	}
	if user.reg, err = client.Registration.Register(t.Context(), registration.RegisterOptions{TermsOfServiceAgreed: true}); err != nil {
		t.Fatal(err)
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Certificate.Obtain(t.Context(), certificate.ObtainRequest{Domains: []string{name}, PrivateKey: leafKey, Bundle: true}); err != nil {
		t.Fatalf("order for %s: %v", name, err)
	}

	got := <-seen
	want := validation{source: netsite.Outside.String(), destination: netip.AddrPortFrom(relayAddress, 443).String(), serverName: name}
	if got != want {
		t.Fatalf("relay-fra's 443 listener saw %+v, want %+v", got, want)
	}
}

// answer serves the challenge certificates on the relay listener, after
// each connection's PROXY header, and reports what each carried.
func answer(ctx context.Context, l net.Listener, p *provider, seen chan<- validation) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = c.Close() }()
			pc := proxyproto.NewConn(c, proxyproto.WithPolicy(proxyproto.REQUIRE))
			var v validation
			conn := tls.Server(pc, &tls.Config{
				NextProtos: []string{tlsalpn01.ACMETLS1Protocol},
				GetCertificate: func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
					v.serverName = h.ServerName
					return p.cert(h.ServerName), nil
				},
				MinVersion: tls.VersionTLS12,
			})
			if err := conn.HandshakeContext(ctx); err != nil {
				return
			}
			if h := pc.ProxyHeader(); h != nil && h.Version == 2 {
				v.source = netip.MustParseAddrPort(h.SourceAddr.String()).Addr().String()
				v.destination = h.DestinationAddr.String()
			}
			seen <- v
		}()
	}
}

type provider struct {
	mu    sync.Mutex
	certs map[string]*tls.Certificate
}

func (p *provider) Present(_ context.Context, domain, _, keyAuth string) error {
	cert, err := tlsalpn01.ChallengeCert(domain, keyAuth)
	if err != nil {
		return fmt.Errorf("make the challenge certificate: %w", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.certs[domain] = cert
	return nil
}

func (p *provider) CleanUp(context.Context, string, string, string) error { return nil }

func (p *provider) cert(domain string) *tls.Certificate {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.certs[domain]
}

type account struct {
	key crypto.Signer
	reg *legoacme.ExtendedAccount
}

func (a *account) GetEmail() string                           { return "" }
func (a *account) GetRegistration() *legoacme.ExtendedAccount { return a.reg }
func (a *account) GetPrivateKey() crypto.Signer               { return a.key }
