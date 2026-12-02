package relaying

import (
	"context"
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Figures is what the Relay section and the tower show. Month and Last30
// are UTC days.
type Figures struct {
	Forwards  []ForwardFigures
	Listeners []Listener
	Month     Bytes
	Last30    Bytes
	Move      *MoveView
}

type MoveView struct {
	From, To role.NodeID
	Since    time.Time
	Waiting  []Waiting
}

type ForwardFigures struct {
	Exposure judge.ExposureID
	Open     int
	InBps    int64
	OutBps   int64
}

type Bytes struct{ In, Out int64 }

const dayLayout = time.DateOnly

// kept is the UTC days relaying_traffic keeps, today's included.
const kept = 31

// Apply adds one result's bytes to the relay's UTC day and prunes the days
// older than kept.
func (c *Control) Apply(ctx context.Context, tx *storage.Tx[storage.Library], node role.NodeID, r *relayingv1.Result) error {
	day, err := time.Parse(dayLayout, r.GetDay())
	if err != nil || r.GetIn() < 0 || r.GetOut() < 0 {
		return fmt.Errorf("a relay reported traffic for day %q of %d and %d bytes", r.GetDay(), r.GetIn(), r.GetOut())
	}
	q := db.New(tx)
	if err := q.AddTraffic(ctx, db.AddTrafficParams{NodeID: node, Day: day.Format(dayLayout), InBytes: r.GetIn(), OutBytes: r.GetOut()}); err != nil {
		return fmt.Errorf("add a relay's traffic: %w", err)
	}
	if err := q.PruneTraffic(ctx, daysBefore(c.cfg.Now(), kept-1)); err != nil {
		return fmt.Errorf("prune old relay traffic: %w", err)
	}
	return nil
}

func daysBefore(now time.Time, n int) string {
	return now.UTC().AddDate(0, 0, -n).Format(dayLayout)
}

// Figures is node's Relay section, false unless node holds Relaying or is
// the served relay.
func (c *Control) Figures(ctx context.Context, node role.NodeID) (Figures, bool, error) {
	board := c.cfg.Roster.Board()
	var (
		out Figures
		a   Assignment
		t   judge.Table
	)
	err := c.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[file]) error {
		q := db.New(rd)
		row, err := q.GetServed(ctx)
		if err != nil {
			return fmt.Errorf("read the served relay: %w", err)
		}
		a = AssignmentOf(board, row.NodeID, func(role.NodeID) (link.Key, bool) { return link.Key{}, false }, row.ServedAt.Time())
		if t, err = c.cfg.Reach.Table(ctx, rd); err != nil {
			return err
		}
		out.Month, out.Last30, err = sums(ctx, q, node, c.cfg.Now())
		return err
	})
	if err != nil {
		return Figures{}, false, err
	}
	holds := a.Holder != nil && a.Holder.Node == node
	if !holds && (a.Move == nil || a.Move.From != node) {
		return Figures{}, false, nil
	}
	if a.Move != nil {
		c.mu.Lock()
		f := c.facts
		c.mu.Unlock()
		out.Move = &MoveView{From: a.Move.From, To: a.Move.To, Since: a.Move.Since, Waiting: WaitingOf(f)}
	}
	facts, _ := c.cfg.Facts(node)
	out.Forwards, out.Listeners = liveOf(facts, t)
	return out, true, nil
}

// sums is node's bytes this UTC month and in the last 30 UTC days.
func sums(ctx context.Context, q *db.Queries, node role.NodeID, now time.Time) (month, last30 Bytes, err error) {
	now = now.UTC()
	for _, s := range []struct {
		since string
		into  *Bytes
	}{
		{time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format(dayLayout), &month},
		{daysBefore(now, 29), &last30},
	} {
		sum, err := q.SumTraffic(ctx, db.SumTrafficParams{NodeID: node, Since: s.since})
		if err != nil {
			return Bytes{}, Bytes{}, fmt.Errorf("sum a relay's traffic: %w", err)
		}
		*s.into = Bytes{In: sum.InBytes, Out: sum.OutBytes}
	}
	return month, last30, nil
}

// liveOf is a relay's live figures and listeners, each listener of a
// forward t lists.
func liveOf(facts *relayingv1.Facts, t judge.Table) ([]ForwardFigures, []Listener) {
	var (
		forwards  []ForwardFigures
		listeners []Listener
	)
	for _, l := range facts.GetLive() {
		if id, ok := exposureOf(l.GetForwardId()); ok {
			forwards = append(forwards, ForwardFigures{Exposure: id, Open: int(l.GetOpen()), InBps: l.GetInBps(), OutBps: l.GetOutBps()})
		}
	}
	for _, l := range facts.GetListeners() {
		id, ok := exposureOf(l.GetForwardId())
		if !ok {
			continue
		}
		if f, ok := t.Find(id); ok {
			listeners = append(listeners, Listener{Transport: linkTransports[f.Transport], Public: f.Public, Family: families[l.GetFamily()], Err: l.GetError()})
		}
	}
	return forwards, listeners
}

var (
	linkTransports = map[judge.Transport]link.Transport{judge.TCP: link.TCP, judge.UDP: link.UDP}
	families       = map[relayingv1.Family]netmodel.Family{relayingv1.Family_FAMILY_IPV4: netmodel.IPv4, relayingv1.Family_FAMILY_IPV6: netmodel.IPv6}
)

func exposureOf(b []byte) (judge.ExposureID, bool) {
	u, err := storage.UUIDFromBytes(b)
	return judge.ExposureID{UUID: u}, err == nil
}
