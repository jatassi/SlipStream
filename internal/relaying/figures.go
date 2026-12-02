package relaying

import (
	"bytes"
	"context"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/storage"
)

// counts is one forward's open connections and bytes since the relay
// started: in from clients, out to them.
type counts struct {
	open    atomic.Int32
	in, out atomic.Int64
}

// meter is every forward's counts, the rates the last tick measured and
// the bytes already queued as results.
type meter struct {
	mu       sync.Mutex
	by       map[[16]byte]*counts
	seen     map[[16]byte][2]int64
	rates    map[[16]byte][2]int64
	at       time.Time
	reported [2]int64
}

func newMeter() *meter {
	return &meter{by: map[[16]byte]*counts{}, seen: map[[16]byte][2]int64{}, rates: map[[16]byte][2]int64{}, at: time.Now()}
}

func (m *meter) of(id [16]byte) *counts {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.by[id]
	if c == nil {
		c = &counts{}
		m.by[id] = c
	}
	return c
}

func (m *meter) open(id [16]byte) *counts {
	c := m.of(id)
	c.open.Add(1)
	return c
}

func (m *meter) close(id [16]byte) { m.of(id).open.Add(-1) }

// tick measures each forward's rate in bits per second since the last
// tick, and returns the bytes not yet queued as results.
func (m *meter) tick(now time.Time) (in, out int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	secs := now.Sub(m.at).Seconds()
	m.at = now
	var total [2]int64
	for id, c := range m.by {
		now := [2]int64{c.in.Load(), c.out.Load()}
		was := m.seen[id]
		if secs > 0 {
			m.rates[id] = [2]int64{int64(float64(now[0]-was[0]) * 8 / secs), int64(float64(now[1]-was[1]) * 8 / secs)}
		}
		m.seen[id] = now
		total[0] += now[0]
		total[1] += now[1]
	}
	return total[0] - m.reported[0], total[1] - m.reported[1]
}

func (m *meter) queued(in, out int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reported[0] += in
	m.reported[1] += out
}

func (m *meter) live(id [16]byte) *relayingv1.Live {
	c := m.of(id)
	m.mu.Lock()
	defer m.mu.Unlock()
	rate := m.rates[id]
	open := uint32(c.open.Load()) //nolint:gosec // a forward never closes more connections than it opened
	return &relayingv1.Live{ForwardId: id[:], Open: open, InBps: rate[0], OutBps: rate[1]}
}

// report sends the facts every Figures, binds again any listener that
// failed, and queues the bytes forwarded since the last tick as the UTC
// day's result, until ctx ends.
func (r *Relay) report(ctx context.Context, h Holder) {
	tick := time.NewTicker(r.cfg.Timings.Figures)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			r.listen(r.routes.Load().binds())
			in, out := r.meter.tick(now)
			h.SetFacts(r.facts())
			if in == 0 && out == 0 {
				continue
			}
			res := &relayingv1.Result{Day: now.UTC().Format(time.DateOnly), In: in, Out: out}
			err := r.cfg.DB.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
				return h.Report(ctx, tx, res)
			})
			if err != nil {
				if ctx.Err() == nil {
					r.cfg.Log.Error("queue the relay's forwarded bytes", "err", err.Error())
				}
				continue
			}
			r.meter.queued(in, out)
		}
	}
}

// facts is each forward's listeners and live figures, and the relay's
// direct session to each key it admits.
func (r *Relay) facts() *relayingv1.Facts {
	bound := r.Bound()
	f := &relayingv1.Facts{}
	for _, fw := range r.routes.Load().all() {
		for _, l := range bound {
			if l.Transport == fw.Transport && l.Public == fw.Public {
				f.Listeners = append(f.Listeners, &relayingv1.Listener{
					ForwardId: fw.ID[:], Public: uint32(l.Public), Family: familyOnWire(l.Family), Error: l.Err,
				})
			}
		}
		f.Live = append(f.Live, r.meter.live(fw.ID))
	}
	for _, k := range slices.SortedFunc(maps.Keys(*r.admit.Load()), func(a, b link.Key) int { return bytes.Compare(a[:], b[:]) }) {
		if s, ok := r.cfg.Link.State(k).(link.Live); ok && s.Via == (link.Key{}) {
			f.Sessions = append(f.Sessions, &relayingv1.Session{Key: k[:], Family: familyOnWire(familyOf(s.Remote.Addr()))})
		}
	}
	return f
}

func familyOf(a netip.Addr) netmodel.Family {
	if a.Unmap().Is4() {
		return netmodel.IPv4
	}
	return netmodel.IPv6
}

func familyOnWire(f netmodel.Family) relayingv1.Family {
	if f == netmodel.IPv6 {
		return relayingv1.Family_FAMILY_IPV6
	}
	return relayingv1.Family_FAMILY_IPV4
}
