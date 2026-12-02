package serving_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/serving"
	"github.com/jatassi/slipstream/internal/storage"
)

type forward struct {
	net.Conn
	client netip.AddrPort
	relay  role.NodeID
}

func (f forward) RemoteAddr() net.Addr   { return net.TCPAddrFromAddrPort(f.client) }
func (f forward) RelayedBy() role.NodeID { return f.relay }

// A forward the Relay Node offers is served over TLS, and the Controller
// reads its client and the Relay Node from the connection, whatever the
// request's headers say.
func TestAForwardArrivesOverTLSFromItsClientThroughItsRelay(t *testing.T) {
	r := api.NewRouter(api.Services{})
	arrived := make(chan api.Arrival, 1)
	api.Register(r.Owner("fixture", api.Public), api.Public, api.Op{ID: "getFixture", Method: http.MethodGet, Path: "/fixture"},
		func(ctx context.Context, _ identity.Anyone, _ *struct{}) (*struct{}, error) {
			arrived <- api.ArrivalOf(ctx)
			return &struct{}{}, nil
		})
	ln := serving.NewRelayed()
	srv := httptest.NewUnstartedServer(r.Handler())
	srv.Listener = ln
	srv.Config.ConnContext = api.OverRelay
	srv.StartTLS()
	t.Cleanup(srv.Close)

	relay, client := role.NodeID{UUID: storage.NewUUID()}, netip.MustParseAddrPort("[2001:db8::5]:50000")
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: "example.com", MinVersion: tls.VersionTLS12},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			player, controller := net.Pipe()
			go ln.Offer(forward{Conn: controller, client: client, relay: relay})
			return player, nil
		},
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/api/v1/fixture", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Forwarded-For", "192.0.2.44")
	res, err := (&http.Client{Transport: transport}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	want := api.Arrival{Listener: api.Relayed, Via: relay, Peer: client.Addr(), Source: client.Addr(), Host: "relay"}
	if got := <-arrived; res.StatusCode != http.StatusNoContent || got != want {
		t.Fatalf("status %d, arrival %+v; want 204 and %+v", res.StatusCode, got, want)
	}
}
