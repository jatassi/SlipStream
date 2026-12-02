package acme

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/pires/go-proxyproto"

	"github.com/jatassi/slipstream/fakes/internal/netsite"
)

// helloWait is how long the front waits for the VA's ClientHello.
const helloWait = 10 * time.Second

// front is Pebble's tlsPort: fake-dns-tcp answers a name on a Node's own
// address with the loopback, so the VA connects here. Each connection
// goes to the relay listener for port 443 of the Node the name's public A
// record names, behind a PROXY v2 header from the address the internet's
// clients come from, so validation takes the relay's SNI path.
func (s *server) front(ctx context.Context, l net.Listener) {
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		wg.Go(func() { s.validate(ctx, c) })
	}
}

func (s *server) validate(ctx context.Context, c net.Conn) {
	defer func() { _ = c.Close() }()
	if s.site == nil || s.playing(FailChallenge) {
		return
	}
	_ = c.SetReadDeadline(time.Now().Add(helloWait))
	name, hello, err := peekServerName(ctx, c)
	if err != nil {
		s.env.Log.Warn("validation front", "err", err.Error())
		return
	}
	_ = c.SetReadDeadline(time.Time{})
	relay, header, ok := s.relayOf(name)
	if !ok {
		s.env.Log.Warn("validation front: no relay listens for the name", "name", name)
		return
	}
	up, err := new(net.Dialer).DialContext(ctx, "tcp", relay.String())
	if err != nil {
		s.env.Log.Warn("validation front: connect to the relay", "name", name, "err", err.Error())
		return
	}
	defer func() { _ = up.Close() }()
	if _, err := header.WriteTo(up); err != nil {
		return
	}
	if _, err := up.Write(hello); err != nil {
		return
	}
	splice(c, up)
}

// relayOf is the relay listener for port 443 of the Node name's public A
// record names, and the PROXY header naming where the connection comes
// from and the address it was for.
func (s *server) relayOf(name string) (netip.AddrPort, *proxyproto.Header, bool) {
	for _, a := range s.site.Lookup(netsite.World, name, netsite.QueryA).Addrs {
		to := netip.AddrPortFrom(a, 443)
		arrival, err := s.site.Route(netsite.World, to, netsite.TCP)
		if err != nil || arrival.Service.Kind != netsite.Relay {
			continue
		}
		at, err := s.site.Where(arrival.Service)
		if err != nil {
			continue
		}
		from := &net.TCPAddr{IP: arrival.Source.AsSlice(), Port: 40000}
		return at, proxyproto.HeaderProxyFromAddrs(2, from, net.TCPAddrFromAddrPort(to)), true
	}
	return netip.AddrPort{}, nil, false
}

var errPeeked = errors.New("peeked")

// peekServerName reads c's ClientHello and answers its SNI and the bytes
// it read, which the relay must still see.
func peekServerName(ctx context.Context, c net.Conn) (name string, hello []byte, err error) {
	var read bytes.Buffer
	err = tls.Server(peeking{Conn: c, r: io.TeeReader(c, &read)}, &tls.Config{
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			name = h.ServerName
			return nil, errPeeked
		},
	}).HandshakeContext(ctx)
	if !errors.Is(err, errPeeked) {
		return "", nil, fmt.Errorf("read the ClientHello: %w", err)
	}
	if name == "" {
		return "", nil, errors.New("the ClientHello names no server")
	}
	return name, read.Bytes(), nil
}

// peeking reads through r and writes nowhere, so the alert the peek's
// handshake ends with never reaches the VA.
type peeking struct {
	net.Conn
	r io.Reader
}

func (p peeking) Read(b []byte) (int, error)  { return p.r.Read(b) } //nolint:wrapcheck // a conn passes its reads through
func (p peeking) Write(b []byte) (int, error) { return len(b), nil }

// splice copies each way until both ends finish.
func splice(a, b net.Conn) {
	var wg sync.WaitGroup
	half := func(dst, src net.Conn) {
		_, _ = io.Copy(dst, src)
		if tc, ok := dst.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}
	wg.Go(func() { half(b, a) })
	half(a, b)
	wg.Wait()
}
