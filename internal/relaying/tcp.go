package relaying

import (
	"io"
	"net"
	"sync/atomic"

	"github.com/jatassi/slipstream/internal/link"
)

// serveTCP forwards one client on public: the PROXY header when it comes
// from proxy_from, the SNI peek on 443, then a Forward stream to the
// forward's target, or this Node's own sink when the target is this Node.
// A client no forward lists is closed.
func (r *Relay) serveTCP(public uint16, raw net.Conn) {
	tracked, ok := r.track(raw)
	if !ok {
		return
	}
	c, err := r.proxied(tracked)
	if err != nil {
		r.cfg.Log.Debug("closed a relayed connection without a PROXY header", "err", err.Error())
		_ = tracked.Close()
		return
	}
	var name string
	if public == httpsPort {
		var hello []byte
		if name, hello, err = peekSNI(c, r.cfg.Section.HelloMax, r.cfg.Timings.HelloWait); err != nil {
			r.cfg.Log.Debug("closed a relayed connection that sent no ClientHello", "err", err.Error())
			_ = c.Close()
			return
		}
		c = &prefixed{Conn: c, hello: hello}
	}
	f, ok := r.routes.Load().tcpRoute(public, name)
	if !ok {
		_ = c.Close()
		return
	}
	hdr := link.Forward{ID: f.ID, Client: addrPortOf(c.RemoteAddr()), Public: addrPortOf(c.LocalAddr()), Transport: link.TCP}
	life := r.lifetime()
	if f.Target == r.cfg.Self {
		r.cfg.Local.Local(life, hdr, c)
		return
	}
	s, err := r.cfg.Link.OpenForward(life, f.Target, hdr)
	if err != nil {
		r.cfg.Log.Debug("couldn't open a forward to its target", "target", f.Target.Fingerprint(), "err", err.Error())
		_ = c.Close()
		return
	}
	n := r.meter.open(f.ID)
	defer r.meter.close(f.ID)
	pipe(c, s, &n.in, &n.out)
}

// pipe copies a to b and b to a, counting each way, until either ends,
// then closes both.
func pipe(a, b net.Conn, aToB, bToA *atomic.Int64) {
	done := make(chan struct{}, 2)
	copyCounted := func(dst, src net.Conn, n *atomic.Int64) {
		_, _ = io.Copy(counted{dst, n}, src)
		done <- struct{}{}
	}
	go copyCounted(b, a, aToB)
	go copyCounted(a, b, bToA)
	<-done
	_ = a.Close()
	_ = b.Close()
	<-done
}

type counted struct {
	w io.Writer
	n *atomic.Int64
}

func (c counted) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	c.n.Add(int64(n))
	return n, err //nolint:wrapcheck // io.Copy reads the writer's own error
}
