// Package outside is the outside dialer: the internet as a tester Node
// reaches another Node through it, for S51 (Reachability diagnostic), and
// as a Scenario's players reach a relay, for S52 (Relay Node). It answers
// SOCKS5 CONNECT and UDP ASSOCIATE on a front per origin and routes each
// through the site model: the site's NAT and forwards, hairpin for a
// same-site source, the IPv6 firewall, each Node's firewall and bind, a
// CGNAT site's missing inbound path, the Admin's proxies, which it hands
// to fake-proxy's front for the same origin, and each Node's relay
// listeners. On plain HTTP to a Node it adds X-Forwarded-For with the
// address the connection comes from, and to a relay listener it opens
// with a PROXY v2 header naming it, which the relay-source divergence has
// the relay read. A SOCKS5 username names a player, whose scripted address
// the connection comes from and whose names the dialer resolves.
package outside

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"sync"

	"github.com/pires/go-proxyproto"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/internal/netsite"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
)

// Connections is the capture of every CONNECT, and of each destination a
// UDP association first sends to, in outside.connect records whose node is
// the origin of the front it came to.
var Connections = fake.CaptureSpec{Name: "outside-connections", Kind: "outside.connect"}

// Connect is one CONNECT or UDP destination as its record holds it: the
// address asked, the player asking, where it arrived, or why it didn't.
type Connect struct {
	To      string `json:"to"`
	Player  string `json:"player,omitempty"`
	UDP     bool   `json:"udp,omitempty"`
	Node    string `json:"node,omitempty"`
	Service string `json:"service,omitempty"`
	Proxy   string `json:"proxy,omitempty"`
	Source  string `json:"source,omitempty"`
	Hairpin bool   `json:"hairpin,omitempty"`
	Refused string `json:"refused,omitempty"`
}

// ProxyTarget is the fault target of the fake that plays the Admin's
// proxies, whose front for the same origin a proxy arrival goes to.
const ProxyTarget fault.Target = "proxy"

var Fake = fake.Spec{
	Name:   "outside",
	Scheme: "socks5",
	Plays:  netsite.Plays,
	New: func(s scenario.Scenario, env fake.Env) (fake.Server, error) {
		site, err := netsite.From(env, s)
		if err != nil {
			return nil, err
		}
		connections, err := env.Capture(Connections.Name)
		if err != nil {
			return nil, err
		}
		players := map[string]netip.Addr{}
		for _, p := range s.Players {
			players[p.Name] = netip.MustParseAddr(p.Address)
		}
		return &server{site: site, players: players, fronts: env.Fronts, connections: connections}, nil
	},
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Network.OutsideDialer = endpoint.Optional{endpoint.MustParseHostPort(at.AddrPort.String())}
	},
	Online:   fake.NoOnlineRun("the internet reaches the Fake world's TEST-NET sites only through the world's own model of them"),
	Captures: []fake.CaptureSpec{Connections},
}

type server struct {
	site        *netsite.Model
	players     map[string]netip.Addr
	fronts      fake.Fronts
	connections *fake.Capture
}

func (s *server) Serve(ctx context.Context, l net.Listener) error {
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()
	for {
		c, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept socks5: %w", err)
		}
		go s.serve(fake.ConnContext(ctx, c), c)
	}
}

// SOCKS5's commands, address types and reply codes (RFC 1928), and its
// username method (RFC 1929).
const (
	cmdConnect   = 1
	cmdAssociate = 3

	atypIPv4   = 1
	atypDomain = 3
	atypIPv6   = 4

	methodNone     = 0
	methodUsername = 2

	replyOK          = 0
	replyFailure     = 1
	replyUnreachable = 4
	replyRefused     = 5
	replyCommand     = 7
	replyAddrType    = 8
)

// request is a SOCKS5 request: the player its username named, if any, and
// the address it asks for, which only a player may give as a name.
type request struct {
	cmd    byte
	player string
	from   netip.Addr
	to     netip.AddrPort
}

func (s *server) serve(ctx context.Context, c net.Conn) {
	defer func() { _ = c.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = c.Close() })
	defer stop()
	r := bufio.NewReader(c)
	req, code, err := s.greet(r, c)
	if err != nil {
		return
	}
	if code != replyOK {
		reply(c, code, netip.AddrPort{})
		return
	}
	if req.cmd == cmdAssociate {
		s.associate(ctx, c, r, req)
		return
	}
	s.connect(ctx, c, r, req)
}

func (s *server) connect(ctx context.Context, c net.Conn, r *bufio.Reader, req request) {
	rec := Connect{To: req.to.String(), Player: req.player}
	arrival, err := s.route(ctx, req, netsite.TCP)
	if err != nil {
		rec.Refused = err.Error()
		s.connections.Record(ctx, rec)
		reply(c, map[bool]byte{true: replyRefused, false: replyUnreachable}[errors.Is(err, netsite.ErrRefused)], netip.AddrPort{})
		return
	}
	rec.Source, rec.Hairpin = arrival.Source.String(), arrival.Hairpin
	at, err := s.target(ctx, arrival)
	if err != nil {
		rec.Refused = err.Error()
		s.connections.Record(ctx, rec)
		reply(c, replyFailure, netip.AddrPort{})
		return
	}
	rec.Node, rec.Service, rec.Proxy = arrival.Service.Node, arrival.Service.Kind, arrival.Proxy
	s.connections.Record(ctx, rec)
	up, err := netsite.Dialer.DialContext(ctx, "tcp", at.String())
	if err != nil {
		reply(c, replyRefused, netip.AddrPort{})
		return
	}
	defer func() { _ = up.Close() }()
	if arrival.Service.Kind == netsite.Relay {
		src := netip.AddrPortFrom(arrival.Source, addrPortOf(c.RemoteAddr()).Port())
		if _, err := proxyproto.HeaderProxyFromAddrs(2, net.TCPAddrFromAddrPort(src), net.TCPAddrFromAddrPort(req.to)).WriteTo(up); err != nil {
			reply(c, replyFailure, netip.AddrPort{})
			return
		}
	}
	reply(c, replyOK, netip.AddrPort{})
	go func() {
		_, _ = io.Copy(c, up)
		_ = c.Close()
	}()
	if arrival.Service.Kind == netsite.HTTP {
		forwardHTTP(r, up, arrival.Source)
		return
	}
	_, _ = io.Copy(up, r)
}

// route is where req's connection or datagrams of transport land: from
// the origin's own address, or from the player's, which reaches only its
// own family.
func (s *server) route(ctx context.Context, req request, transport string) (netsite.Arrival, error) {
	if req.player == "" {
		return s.site.Route(fake.OriginOf(ctx), req.to, transport)
	}
	if req.from.Is6() != req.to.Addr().Unmap().Is6() {
		return netsite.Arrival{}, netsite.ErrUnreachable
	}
	a, err := s.site.Route(netsite.World, req.to, transport)
	a.Source = req.from
	return a, err
}

// target is where an arrival's bytes go: the service's listener, or
// fake-proxy's front for the same origin.
func (s *server) target(ctx context.Context, a netsite.Arrival) (netip.AddrPort, error) {
	if a.Proxy == "" {
		return s.site.Where(a.Service)
	}
	at, ok := s.fronts.Find(ProxyTarget, fake.OriginOf(ctx))
	if !ok {
		return netip.AddrPort{}, fmt.Errorf("no %s front for %s", ProxyTarget, fake.OriginOf(ctx))
	}
	return at.AddrPort, nil
}

// greet reads the method negotiation, a player's username, and a CONNECT
// or UDP ASSOCIATE request, answering the request, or the reply code that
// refuses it.
func (s *server) greet(r *bufio.Reader, w io.Writer) (request, byte, error) {
	var head [2]byte
	if _, err := io.ReadFull(r, head[:]); err != nil || head[0] != 5 {
		return request{}, 0, errors.New("not socks5")
	}
	methods := make([]byte, head[1])
	if _, err := io.ReadFull(r, methods); err != nil {
		return request{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
	}
	var req request
	if slices.Contains(methods, methodUsername) {
		if _, err := w.Write([]byte{5, methodUsername}); err != nil {
			return request{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
		}
		var err error
		if req.player, req.from, err = s.signIn(r, w); err != nil {
			return request{}, 0, err
		}
	} else if _, err := w.Write([]byte{5, methodNone}); err != nil {
		return request{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
	}
	var req4 [4]byte
	if _, err := io.ReadFull(r, req4[:]); err != nil {
		return request{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
	}
	req.cmd = req4[1]
	to, code, err := s.address(r, req4[3], req.from)
	if err != nil || code != replyOK {
		return request{}, code, err
	}
	req.to = to
	if req.cmd != cmdConnect && req.cmd != cmdAssociate {
		return request{}, replyCommand, nil
	}
	return req, replyOK, nil
}

// signIn reads a username and password (RFC 1929) and answers the player
// the username names and its address. Any other username fails.
func (s *server) signIn(r *bufio.Reader, w io.Writer) (string, netip.Addr, error) {
	user, err := readAuth(r)
	if err != nil {
		return "", netip.Addr{}, err
	}
	from, ok := s.players[user]
	if !ok {
		_, _ = w.Write([]byte{1, 1})
		return "", netip.Addr{}, fmt.Errorf("no player %s", user)
	}
	if _, err := w.Write([]byte{1, 0}); err != nil {
		return "", netip.Addr{}, err //nolint:wrapcheck // the caller drops the connection on any error
	}
	return user, from, nil
}

func readAuth(r *bufio.Reader) (string, error) {
	var ver [2]byte
	if _, err := io.ReadFull(r, ver[:]); err != nil || ver[0] != 1 {
		return "", errors.New("not a username and password")
	}
	user := make([]byte, ver[1])
	if _, err := io.ReadFull(r, user); err != nil {
		return "", err //nolint:wrapcheck // the caller drops the connection on any error
	}
	n, err := r.ReadByte()
	if err != nil {
		return "", err //nolint:wrapcheck // the caller drops the connection on any error
	}
	if _, err := r.Discard(int(n)); err != nil {
		return "", err //nolint:wrapcheck // the caller drops the connection on any error
	}
	return string(user), nil
}

// address reads an address of type atyp and its port. A name resolves as
// fake-dns answers it in the family of player, the address a player's
// connections come from; with no player it is refused, since a tester
// resolves its names itself.
func (s *server) address(r io.Reader, atyp byte, player netip.Addr) (netip.AddrPort, byte, error) {
	var ip netip.Addr
	switch atyp {
	case atypIPv4, atypIPv6:
		addr := make([]byte, map[byte]int{atypIPv4: 4, atypIPv6: 16}[atyp])
		if _, err := io.ReadFull(r, addr); err != nil {
			return netip.AddrPort{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
		}
		ip, _ = netip.AddrFromSlice(addr)
	case atypDomain:
		var n [1]byte
		if _, err := io.ReadFull(r, n[:]); err != nil {
			return netip.AddrPort{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
		}
		name := make([]byte, n[0])
		if _, err := io.ReadFull(r, name); err != nil {
			return netip.AddrPort{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
		}
		if !player.IsValid() {
			return netip.AddrPort{}, replyAddrType, nil
		}
		q := netsite.QueryA
		if player.Is6() {
			q = netsite.QueryAAAA
		}
		addrs := s.site.Lookup(netsite.World, string(name), q).Addrs
		if len(addrs) == 0 {
			return netip.AddrPort{}, replyUnreachable, nil
		}
		ip = addrs[0]
	default:
		return netip.AddrPort{}, replyAddrType, nil
	}
	var port [2]byte
	if _, err := io.ReadFull(r, port[:]); err != nil {
		return netip.AddrPort{}, 0, err //nolint:wrapcheck // the caller drops the connection on any error
	}
	return netip.AddrPortFrom(ip, binary.BigEndian.Uint16(port[:])), replyOK, nil
}

// reply answers a request with code and the address bound, zero for none.
func reply(w io.Writer, code byte, bound netip.AddrPort) {
	_, _ = w.Write(appendAddr([]byte{5, code, 0}, netip.AddrPortFrom(bound.Addr().Unmap(), bound.Port())))
}

// appendAddr is b with a's address type, address and port.
func appendAddr(b []byte, a netip.AddrPort) []byte {
	switch {
	case a.Addr().Is6():
		b = append(append(b, atypIPv6), a.Addr().AsSlice()...)
	case a.Addr().Is4():
		b = append(append(b, atypIPv4), a.Addr().AsSlice()...)
	default:
		b = append(b, atypIPv4, 0, 0, 0, 0)
	}
	return binary.BigEndian.AppendUint16(b, a.Port())
}

// associate is a UDP association: it answers the socket the client sends
// its datagrams to, each with a SOCKS5 UDP header, and lasts until the
// client closes c. Each datagram to a relay listener goes from one socket
// of the association's own, and each answer comes back headed with the
// address the client sent to.
func (s *server) associate(ctx context.Context, c net.Conn, r *bufio.Reader, req request) {
	listen := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	client, err := net.ListenUDP("udp4", listen)
	if err != nil {
		reply(c, replyFailure, netip.AddrPort{})
		return
	}
	defer func() { _ = client.Close() }()
	up, err := net.ListenUDP("udp4", listen)
	if err != nil {
		reply(c, replyFailure, netip.AddrPort{})
		return
	}
	defer func() { _ = up.Close() }()
	reply(c, replyOK, netip.MustParseAddrPort(client.LocalAddr().String()))
	go func() {
		_, _ = io.Copy(io.Discard, r)
		_ = client.Close()
		_ = up.Close()
	}()
	a := &association{s: s, ctx: ctx, req: req, client: client, up: up, sent: map[netip.AddrPort]netip.AddrPort{}}
	go a.answer()
	a.send()
}

type association struct {
	s          *server
	ctx        context.Context
	req        request
	client, up *net.UDPConn

	mu sync.Mutex
	// from is where the client sends from, sent each relay listener's
	// public address the client sent to.
	from netip.AddrPort
	sent map[netip.AddrPort]netip.AddrPort
}

// send carries each of the client's datagrams to its relay listener,
// dropping one the site model refuses.
func (a *association) send() {
	buf := make([]byte, 1<<16)
	for {
		n, from, err := a.client.ReadFromUDPAddrPort(buf)
		if err != nil {
			return
		}
		to, data, ok := a.parse(buf[:n])
		if !ok {
			continue
		}
		at, ok := a.land(to)
		if !ok {
			continue
		}
		a.mu.Lock()
		a.from = from
		a.mu.Unlock()
		_, _ = a.up.WriteToUDPAddrPort(data, at)
	}
}

// parse reads a datagram's UDP header (RFC 1928 section 7), which carries
// no fragments.
func (a *association) parse(b []byte) (netip.AddrPort, []byte, bool) {
	if len(b) < 4 || b[2] != 0 {
		return netip.AddrPort{}, nil, false
	}
	r := bufio.NewReader(bytes.NewReader(b[4:]))
	to, code, err := a.s.address(r, b[3], a.req.from)
	if err != nil || code != replyOK {
		return netip.AddrPort{}, nil, false
	}
	data, _ := io.ReadAll(r)
	return to, data, true
}

// land is the relay listener a datagram to to goes to, recording its
// first datagram.
func (a *association) land(to netip.AddrPort) (netip.AddrPort, bool) {
	a.mu.Lock()
	for at, public := range a.sent {
		if public == to {
			a.mu.Unlock()
			return at, true
		}
	}
	a.mu.Unlock()
	req := a.req
	req.to = to
	rec := Connect{To: to.String(), Player: req.player, UDP: true}
	arrival, err := a.s.route(a.ctx, req, netsite.UDP)
	if err == nil {
		rec.Source, rec.Node, rec.Service = arrival.Source.String(), arrival.Service.Node, arrival.Service.Kind
	}
	var at netip.AddrPort
	if err == nil {
		at, err = a.s.site.Where(arrival.Service)
	}
	if err != nil {
		rec.Refused = err.Error()
		a.s.connections.Record(a.ctx, rec)
		return netip.AddrPort{}, false
	}
	a.s.connections.Record(a.ctx, rec)
	a.mu.Lock()
	a.sent[at] = to
	a.mu.Unlock()
	return at, true
}

// answer carries each datagram a relay listener sends back to the client.
func (a *association) answer() {
	buf := make([]byte, 1<<16)
	for {
		n, from, err := a.up.ReadFromUDPAddrPort(buf)
		if err != nil {
			return
		}
		a.mu.Lock()
		to, ok := a.sent[netip.AddrPortFrom(from.Addr().Unmap(), from.Port())]
		client := a.from
		a.mu.Unlock()
		if !ok {
			continue
		}
		_, _ = a.client.WriteToUDPAddrPort(append(appendAddr([]byte{0, 0, 0}, to), buf[:n]...), client)
	}
}

// forwardHTTP writes each request from r to up with X-Forwarded-For set
// to src, or splices r when the stream isn't plain HTTP, such as TLS.
func forwardHTTP(r *bufio.Reader, up io.Writer, src netip.Addr) {
	if first, err := r.Peek(1); err != nil || first[0] == 0x16 {
		_, _ = io.Copy(up, r)
		return
	}
	for {
		req, err := http.ReadRequest(r)
		if err != nil {
			return
		}
		req.Header.Set("X-Forwarded-For", src.String())
		if err := req.Write(up); err != nil {
			return
		}
	}
}

// addrPortOf is a conn address unmapped, zero when it isn't TCP.
func addrPortOf(a net.Addr) netip.AddrPort {
	t, ok := a.(*net.TCPAddr)
	if !ok {
		return netip.AddrPort{}
	}
	ap := t.AddrPort()
	return netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())
}
