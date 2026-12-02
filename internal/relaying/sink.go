package relaying

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"sync"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/serving"
)

// Target is where an admitted forward goes on this Node.
type Target struct {
	// Local is the host:port to dial, empty for the UI and portal.
	Local     string
	Transport link.Transport
	Via       role.NodeID
	// Relayed hands the connection to the relayed TLS listener.
	Relayed bool
}

// Admit checks one Forward header from peer.
type Admit func(peer link.Key, h link.Forward) (Target, error)

var (
	ErrNotRelay       = errors.New("relaying: the peer has no Relaying Role")
	ErrUnknownForward = errors.New("relaying: no forward with that id targets this Node")
)

// Sink is the receiving end of every Forward on a Node.
type Sink struct {
	admit   Admit
	self    link.Key
	net     Net
	relayed Offerer
	log     *slog.Logger
}

// Offerer is the relayed HTTPS server's listener, which serves the UI and
// portal on the Controller.
type Offerer interface {
	Offer(c serving.RelayedConn)
}

// NewSink delivers what admit lets in. self is this Node's key, the peer a
// forward to this Node itself comes from.
func NewSink(admit Admit, self link.Key, n Net, relayed Offerer, log *slog.Logger) *Sink {
	return &Sink{admit: admit, self: self, net: n, relayed: relayed, log: log}
}

// Serve is the KindForward handler: it reads the header, admits it by
// this Node's own intent and delivers the stream, or resets it.
func (s *Sink) Serve(peer link.Key, st link.Stream) {
	h, err := link.ReadForward(st)
	if err != nil {
		_ = st.Reset()
		s.log.Info("refused a forward with a malformed header", "peer", peer, "err", err.Error())
		return
	}
	t, err := s.admit(peer, h)
	if err != nil {
		_ = st.Reset()
		s.log.Info("refused a forward", "peer", peer, "err", err.Error())
		return
	}
	if err := s.deliver(context.Background(), h, t, st); err != nil {
		_ = st.Reset()
		s.log.Info("couldn't deliver a forward", "local", t.Local, "err", err.Error())
	}
}

// Local delivers a forward whose target is this Node without the link,
// admitted by the same check.
func (s *Sink) Local(ctx context.Context, h link.Forward, c net.Conn) {
	t, err := s.admit(s.self, h)
	if err == nil {
		err = s.deliver(ctx, h, t, c)
	}
	if err != nil {
		_ = c.Close()
		s.log.InfoContext(ctx, "couldn't deliver a forward to this Node", "err", err.Error())
	}
}

// deliver hands c to the relayed HTTPS server, or connects it to t's local
// address and copies both ways until either end closes.
func (s *Sink) deliver(ctx context.Context, h link.Forward, t Target, c net.Conn) error {
	switch {
	case t.Relayed:
		s.relayed.Offer(relayedConn{Conn: c, client: h.Client, via: t.Via})
		return nil
	case t.Transport == link.UDP:
		local, err := s.net.DialContext(ctx, "udp", t.Local)
		if err != nil {
			return fmt.Errorf("connect to %s: %w", t.Local, err)
		}
		go datagrams(c, local)
	default:
		local, err := s.net.DialContext(ctx, "tcp", t.Local)
		if err != nil {
			return fmt.Errorf("connect to %s: %w", t.Local, err)
		}
		go join(c, local)
	}
	return nil
}

func join(a, b net.Conn) {
	var once sync.Once
	end := func() {
		_ = a.Close()
		_ = b.Close()
	}
	var wg sync.WaitGroup
	for _, p := range [][2]net.Conn{{a, b}, {b, a}} {
		wg.Go(func() {
			_, _ = io.Copy(p[0], p[1])
			once.Do(end)
		})
	}
	wg.Wait()
}

// maxDatagram bounds one framed datagram: a big-endian uint16 length,
// then that many bytes.
const maxDatagram = 1<<16 - 1

// datagrams carries framed datagrams on st to the connected UDP socket
// udp, and each datagram it receives back framed, until either ends.
func datagrams(st, udp net.Conn) {
	var once sync.Once
	end := func() {
		_ = st.Close()
		_ = udp.Close()
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		defer once.Do(end)
		var n [2]byte
		b := make([]byte, maxDatagram)
		for {
			if _, err := io.ReadFull(st, n[:]); err != nil {
				return
			}
			size := binary.BigEndian.Uint16(n[:])
			if _, err := io.ReadFull(st, b[:size]); err != nil {
				return
			}
			if _, err := udp.Write(b[:size]); err != nil {
				return
			}
		}
	})
	wg.Go(func() {
		defer once.Do(end)
		b := make([]byte, 2+maxDatagram)
		for {
			n, err := udp.Read(b[2:])
			if err != nil {
				return
			}
			binary.BigEndian.PutUint16(b, uint16(n)) //nolint:gosec // G115: n is at most maxDatagram
			if _, err := st.Write(b[:2+n]); err != nil {
				return
			}
		}
	})
	wg.Wait()
}

// relayedConn is a forward to the UI and portal: its remote address is
// the client's, and it was relayed by via.
type relayedConn struct {
	net.Conn
	client netip.AddrPort
	via    role.NodeID
}

func (c relayedConn) RemoteAddr() net.Addr   { return net.TCPAddrFromAddrPort(c.client) }
func (c relayedConn) RelayedBy() role.NodeID { return c.via }
