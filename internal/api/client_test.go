package api

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

type relayedConn struct {
	net.Conn
	by role.NodeID
}

func (c relayedConn) RelayedBy() role.NodeID { return c.by }

func TestARelayedRequestsClientIsItsConnectionsRemoteAddress(t *testing.T) {
	var proxy Proxy
	if err := proxy.UnmarshalText([]byte("127.0.0.0/8")); err != nil {
		t.Fatal(err)
	}
	relay := role.NodeID{UUID: storage.NewUUID()}
	for _, tc := range []struct {
		name    string
		from    string
		headers map[string]string
		want    netip.Addr
	}{
		{name: "an IPv4 player", from: "203.0.113.5:50000", want: netip.MustParseAddr("203.0.113.5")},
		{name: "an IPv6 player", from: "[2001:db8::5]:50000", want: netip.MustParseAddr("2001:db8::5")},
		{name: "an IPv4-mapped player", from: "[::ffff:203.0.113.5]:50000", want: netip.MustParseAddr("203.0.113.5")},
		{
			name:    "a player at a trusted proxy's address forging X-Forwarded-For",
			from:    "127.0.0.1:50000",
			headers: map[string]string{"X-Forwarded-For": "192.0.2.44", "X-Forwarded-Proto": "http"},
			want:    netip.MustParseAddr("127.0.0.1"),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := OverRelay(t.Context(), tls.Server(relayedConn{by: relay}, &tls.Config{}))
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/fixture", http.NoBody)
			req.RemoteAddr, req.TLS = tc.from, &tls.ConnectionState{}
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			if addr, https := (proxies{proxy}).clientOf(req); addr != tc.want || !https {
				t.Errorf("clientOf = %v, https %v; want %v over HTTPS", addr, https, tc.want)
			}
		})
	}
}
