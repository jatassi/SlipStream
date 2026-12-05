package notifying_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/notifying"
)

// counted is a listener that counts the bytes its connections read.
type counted struct {
	net.Listener
	read *atomic.Int64
}

func (l counted) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	return reading{c, l.read}, err //nolint:wrapcheck // the listener it wraps answers
}

type reading struct {
	net.Conn
	read *atomic.Int64
}

func (c reading) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.read.Add(int64(n))
	return n, err //nolint:wrapcheck // a Reader returns io.EOF as itself
}

// landed is a connection to the test's server that says it reached at,
// as a dial to a name DNS resolved would.
type landed struct {
	net.Conn
	at net.Addr
}

func (c landed) RemoteAddr() net.Addr { return c.at }

// landing dials every address at srv, and counts its dials. A name in
// resolves lands at its address.
func landing(srv string, resolves map[string]string, dials *atomic.Int64) notifying.Dial {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		dials.Add(1)
		host, port, _ := net.SplitHostPort(address)
		if a, ok := resolves[host]; ok {
			host = a
		}
		c, err := (&net.Dialer{}).DialContext(ctx, network, srv)
		if err != nil {
			return nil, fmt.Errorf("dial the test server: %w", err)
		}
		return landed{c, net.TCPAddrFromAddrPort(netip.MustParseAddrPort(net.JoinHostPort(host, port)))}, nil
	}
}

// TestAPublicPostReachesOnlyGlobalAddresses posts with Dial Public to each
// host. Every dial lands on one server, at the address the host names or
// resolves to.
func TestAPublicPostReachesOnlyGlobalAddresses(t *testing.T) {
	resolves := map[string]string{"nas.home.test": "10.0.0.5"}
	testNet := []netip.Prefix{netip.MustParsePrefix("192.0.2.80/32")}
	cases := []struct {
		host   string
		public []netip.Prefix
		// dialed is whether a socket opened; refused, whether the Post
		// came back refused.
		dialed, refused bool
	}{
		{"192.168.1.20", nil, false, true},
		{"10.0.0.5", nil, false, true},
		{"127.0.0.1", nil, false, true},
		{"[::1]", nil, false, true},
		{"169.254.1.1", nil, false, true},
		{"[fd00::1]", nil, false, true},
		{"192.0.2.80", nil, false, true},
		{"192.0.2.80", testNet, true, false},
		{"nas.home.test", nil, true, true},
	}
	for _, c := range cases {
		t.Run(c.host, func(t *testing.T) {
			var read, dials atomic.Int64
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
			srv.Listener = counted{srv.Listener, &read}
			srv.Start()
			defer srv.Close()
			client := alone(notifying.Serve(mail.DefaultTimings(), landing(srv.Listener.Addr().String(), resolves, &dials), nil, notifying.Reach{Public: c.public}))
			res, err := client.Post(t.Context(), self, notifying.Request{Method: http.MethodPost, URL: "http://" + c.host + "/hook", Timeout: 5 * time.Second, Dial: notifying.Public})
			if err != nil {
				t.Fatal(err)
			}
			want := notifying.Response{Status: http.StatusOK}
			if c.refused {
				want = notifying.Response{Refused: strings.Trim(c.host, "[]")}
			}
			if res.Status != want.Status || res.Refused != want.Refused || (dials.Load() > 0) != c.dialed || (read.Load() > 0) == c.refused {
				t.Errorf("Post = %+v after %d dials with %d bytes read, want %+v, dialed %v", res, dials.Load(), read.Load(), want, c.dialed)
			}
		})
	}
}
