package relaying

import (
	"cmp"
	"errors"
	"io/fs"
	"net"
	"net/netip"
	"slices"
	"sync/atomic"
	"syscall"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/reachability/judge"
)

type Listener struct {
	Transport link.Transport
	Public    uint16
	Family    netmodel.Family
	// Err is why the listener didn't bind, empty when it is bound.
	Err   string
	cause error
}

// Kind is l's transport as the judge names it; both number TCP 1 and UDP 2.
func (l Listener) Kind() judge.Transport { return judge.Transport(l.Transport) }

var families = []netmodel.Family{netmodel.IPv4, netmodel.IPv6}

// bind is one listener: a transport and public port on one family.
type bind struct {
	transport link.Transport
	public    uint16
	family    netmodel.Family
}

type listening struct {
	bind
	ln    net.Listener
	pc    net.PacketConn
	flows *udpFlows
	err   error
	// closed is set before Release or a new intent closes the socket, so
	// the accept loop's error reads as the end.
	closed atomic.Bool
}

func (l *listening) close() {
	l.closed.Store(true)
	switch {
	case l.ln != nil:
		_ = l.ln.Close()
	case l.pc != nil:
		_ = l.pc.Close()
	}
}

// fixable reports whether a failed bind is the Node's to fix: every IPv4
// failure, and an IPv6 one only when the port is taken or refused, since a
// Node with no IPv6 relays on IPv4 alone.
func fixable(err error, fam netmodel.Family) bool {
	return fam == netmodel.IPv4 || errors.Is(err, syscall.EADDRINUSE) || errors.Is(err, fs.ErrPermission)
}

// address is where b binds: the unspecified address of its family, on its
// public port plus the offset. "tcp6" and "udp6" set IPV6_V6ONLY, so both
// families bind one port.
func (b bind) address(offset uint16) (network, address string) {
	unspecified := netip.IPv4Unspecified()
	suffix := "4"
	if b.family == netmodel.IPv6 {
		unspecified, suffix = netip.IPv6Unspecified(), "6"
	}
	network = "tcp" + suffix
	if b.transport == link.UDP {
		network = "udp" + suffix
	}
	return network, netip.AddrPortFrom(unspecified, b.public+offset).String()
}

// listen binds every listener in want that isn't bound and closes every
// one want leaves out. Connections already accepted stay open.
func (r *Relay) listen(want map[bind]bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for b, l := range r.listeners {
		if !want[b] {
			l.close()
			delete(r.listeners, b)
		}
	}
	for b := range want {
		if l, ok := r.listeners[b]; ok && l.err == nil {
			continue
		}
		delete(r.listeners, b)
		if l := r.open(b); l != nil {
			r.listeners[b] = l
		}
	}
}

// open binds b and starts serving it. It is nil when b's family is one
// this Node can't open.
func (r *Relay) open(b bind) *listening {
	network, address := b.address(r.cfg.Section.PortOffset)
	l := &listening{bind: b}
	if b.transport == link.UDP {
		l.pc, l.err = r.cfg.Net.ListenPacket(network, address)
	} else {
		l.ln, l.err = r.cfg.Net.Listen(network, address)
	}
	switch {
	case l.err != nil && !fixable(l.err, b.family):
		return nil
	case l.err != nil:
		r.cfg.Log.Warn("the relay couldn't bind a public port", "port", b.public, "family", int(b.family), "err", l.err.Error())
		return l
	case l.pc != nil:
		l.flows = r.newFlows(l)
		go l.flows.serve()
	default:
		go r.accept(l)
	}
	return l
}

// accept serves l's connections until l closes. Another accept error
// closes l and marks it failed, so the next figures tick binds it again.
func (r *Relay) accept(l *listening) {
	for {
		c, err := l.ln.Accept()
		if err != nil {
			if l.closed.Load() {
				return
			}
			r.cfg.Log.Warn("the relay stopped accepting on a public port", "port", l.public, "err", err.Error())
			r.mu.Lock()
			l.err = err
			r.mu.Unlock()
			l.close()
			return
		}
		go r.serveTCP(l.public, c)
	}
}

// Bound is the listeners this Node holds now, for the probe and the facts.
func (r *Relay) Bound() []Listener {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Listener, 0, len(r.listeners))
	for b, l := range r.listeners {
		bl := Listener{Transport: b.transport, Public: b.public, Family: b.family, cause: l.err}
		if l.err != nil {
			bl.Err = l.err.Error()
		}
		out = append(out, bl)
	}
	slices.SortFunc(out, func(a, b Listener) int {
		return cmp.Or(cmp.Compare(a.Transport, b.Transport), cmp.Compare(a.Public, b.Public), cmp.Compare(a.Family, b.Family))
	})
	return out
}
