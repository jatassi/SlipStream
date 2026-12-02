package relaying

import (
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/link"
)

// maxFlows bounds one UDP listener's clients. A new client beyond it is
// dropped.
const maxFlows = 4096

// udpFlows is one UDP listener's flows: one Forward stream per client,
// framed uint16 length plus datagram, closed after UDPIdle.
type udpFlows struct {
	r        *Relay
	l        *listening
	mu       sync.Mutex
	byClient map[netip.AddrPort]*flow
	max      int
	refusing atomic.Bool
}

func (r *Relay) newFlows(l *listening) *udpFlows {
	return &udpFlows{r: r, l: l, byClient: map[netip.AddrPort]*flow{}, max: maxFlows}
}

// refuseNew keeps the flows that are open and drops new clients, for
// Release's drain.
func (u *udpFlows) refuseNew() { u.refusing.Store(true) }

// serve reads datagrams until the listener closes.
func (u *udpFlows) serve() {
	buf := make([]byte, 1<<16)
	for {
		n, addr, err := u.l.pc.ReadFrom(buf)
		if err != nil {
			if u.l.closed.Load() {
				return
			}
			u.r.cfg.Log.Warn("the relay stopped reading a public UDP port", "port", u.l.public, "err", err.Error())
			u.r.mu.Lock()
			u.l.err = err
			u.r.mu.Unlock()
			u.l.close()
			return
		}
		if fl := u.flowOf(addrPortOf(addr)); fl != nil {
			fl.send(buf[:n])
		}
	}
}

// flowOf is client's flow, opened on its first datagram. It is nil when
// no forward lists the port, the listener has its most flows or refuses
// new ones, or the target can't be reached.
func (u *udpFlows) flowOf(client netip.AddrPort) *flow {
	u.mu.Lock()
	fl := u.byClient[client]
	full := len(u.byClient) >= u.max
	u.mu.Unlock()
	if fl != nil {
		return fl
	}
	f, ok := u.r.routes.Load().udp[u.l.public]
	if full || !ok || u.refusing.Load() {
		return nil
	}
	hdr := link.Forward{ID: f.ID, Client: client, Public: addrPortOf(u.l.pc.LocalAddr()), Transport: link.UDP}
	life := u.r.lifetime()
	var end io.ReadWriteCloser
	if f.Target == u.r.cfg.Self {
		near, far := net.Pipe()
		go u.r.cfg.Local.Local(life, hdr, far)
		end = near
	} else {
		s, err := u.r.cfg.Link.OpenForward(life, f.Target, hdr)
		if err != nil {
			u.r.cfg.Log.Debug("couldn't open a UDP forward to its target", "target", f.Target.Fingerprint(), "err", err.Error())
			return nil
		}
		end = s
	}
	fl = &flow{u: u, id: f.ID, client: client, end: end, n: u.r.meter.open(f.ID)}
	fl.idle = time.AfterFunc(u.r.cfg.Timings.UDPIdle, func() { _ = fl.Close() })
	if !u.r.hold(fl) {
		fl.idle.Stop()
		u.r.meter.close(f.ID)
		_ = end.Close()
		return nil
	}
	u.mu.Lock()
	u.byClient[client] = fl
	u.mu.Unlock()
	go fl.back()
	return fl
}

type flow struct {
	u      *udpFlows
	id     [16]byte
	client netip.AddrPort
	end    io.ReadWriteCloser
	n      *counts
	idle   *time.Timer
	once   sync.Once
}

// send writes one datagram from the client to the target as a frame.
func (fl *flow) send(b []byte) {
	frame := make([]byte, 2+len(b))
	binary.BigEndian.PutUint16(frame, uint16(len(b))) //nolint:gosec // a UDP datagram is shorter than 64 KiB
	copy(frame[2:], b)
	if _, err := fl.end.Write(frame); err != nil {
		_ = fl.Close()
		return
	}
	fl.n.in.Add(int64(len(b)))
	fl.idle.Reset(fl.u.r.cfg.Timings.UDPIdle)
}

// back writes each frame from the target to the client as a datagram,
// until the stream ends.
func (fl *flow) back() {
	defer func() { _ = fl.Close() }()
	var size [2]byte
	buf := make([]byte, 1<<16)
	to := net.UDPAddrFromAddrPort(fl.client)
	for {
		if _, err := io.ReadFull(fl.end, size[:]); err != nil {
			return
		}
		b := buf[:binary.BigEndian.Uint16(size[:])]
		if _, err := io.ReadFull(fl.end, b); err != nil {
			return
		}
		if _, err := fl.u.l.pc.WriteTo(b, to); err != nil {
			return
		}
		fl.n.out.Add(int64(len(b)))
		fl.idle.Reset(fl.u.r.cfg.Timings.UDPIdle)
	}
}

func (fl *flow) Close() error {
	var err error
	fl.once.Do(func() {
		fl.idle.Stop()
		err = fl.end.Close()
		fl.u.mu.Lock()
		delete(fl.u.byClient, fl.client)
		fl.u.mu.Unlock()
		fl.u.r.meter.close(fl.id)
		fl.u.r.untrack(fl)
	})
	return err //nolint:wrapcheck // Close returns the stream's own error
}
