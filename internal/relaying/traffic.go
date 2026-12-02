package relaying

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/reachability"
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

// ForwardFigures is one forward in the table and what it carries now.
type ForwardFigures struct {
	judge.Forward
	// Label is the route's name, as Remote access shows it.
	Label  string
	Open   int
	InBps  int64
	OutBps int64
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

var (
	ErrNodeNotFound = errors.New("relaying: no Node has this id")
	ErrNotRelaying  = errors.New("relaying: the Node isn't the Relay Node or a draining one")
)

// Figures is node's Relay section while it holds Relaying or is the served
// relay.
func (c *Control) Figures(ctx context.Context, node role.NodeID) (Figures, error) {
	board := c.cfg.Roster.Board()
	if _, ok := board.Node(node); !ok {
		return Figures{}, ErrNodeNotFound
	}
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
		return Figures{}, err
	}
	holds := a.Holder != nil && a.Holder.Node == node
	if !holds && (a.Move == nil || a.Move.From != node) {
		return Figures{}, ErrNotRelaying
	}
	if a.Move != nil {
		c.mu.Lock()
		f := c.facts
		c.mu.Unlock()
		out.Move = &MoveView{From: a.Move.From, To: a.Move.To, Since: a.Move.Since, Waiting: WaitingOf(f)}
	}
	facts, _ := c.cfg.Facts(node)
	out.Forwards, out.Listeners = liveOf(facts, t, c.cfg.Reach.RoutesThrough(node))
	return out, nil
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

// liveOf is each forward of t, named from labels in t's order, with a
// relay's live figures, and its listeners of a forward t lists.
func liveOf(facts *relayingv1.Facts, t judge.Table, labels []string) ([]ForwardFigures, []Listener) {
	forwards := make([]ForwardFigures, len(t.Forwards))
	for i, f := range t.Forwards {
		forwards[i].Forward = f
		if i < len(labels) {
			forwards[i].Label = labels[i]
		}
	}
	for _, l := range facts.GetLive() {
		id, ok := exposureOf(l.GetForwardId())
		if i := slices.IndexFunc(forwards, func(f ForwardFigures) bool { return f.Exposure == id }); ok && i >= 0 {
			forwards[i].Open, forwards[i].InBps, forwards[i].OutBps = int(l.GetOpen()), l.GetInBps(), l.GetOutBps()
		}
	}
	var listeners []Listener
	for _, l := range facts.GetListeners() {
		id, ok := exposureOf(l.GetForwardId())
		if !ok {
			continue
		}
		if f, ok := t.Find(id); ok {
			listeners = append(listeners, Listener{Transport: linkTransports[f.Transport], Public: f.Public, Family: familiesOffWire[l.GetFamily()], Err: l.GetError()})
		}
	}
	return forwards, listeners
}

// Live is node's listeners and Node link sessions from its latest facts,
// as reachability judges a relayed route by them.
func (c *Control) Live(node role.NodeID) (reachability.RelayLive, bool) {
	facts, ok := c.cfg.Facts(node)
	if !ok {
		return reachability.RelayLive{}, false
	}
	live := reachability.RelayLive{Links: map[role.NodeID]judge.Session{}}
	for _, l := range facts.GetListeners() {
		if id, ok := exposureOf(l.GetForwardId()); ok {
			live.Listeners = append(live.Listeners, judge.RelayListener{Forward: id, Family: familiesOffWire[l.GetFamily()], Bound: l.GetError() == "", Err: l.GetError()})
		}
	}
	for _, s := range facts.GetSessions() {
		key, err := link.KeyFromBytes(s.GetKey())
		if err != nil {
			continue
		}
		if id, ok := c.cfg.Roster.NodeOf(key); ok {
			live.Links[id] = judge.Session{Live: true, Family: familiesOffWire[s.GetFamily()]}
		}
	}
	return live, true
}

var (
	linkTransports  = map[judge.Transport]link.Transport{judge.TCP: link.TCP, judge.UDP: link.UDP}
	familiesOffWire = map[relayingv1.Family]netmodel.Family{relayingv1.Family_FAMILY_IPV4: netmodel.IPv4, relayingv1.Family_FAMILY_IPV6: netmodel.IPv6}
)

func exposureOf(b []byte) (judge.ExposureID, bool) {
	u, err := storage.UUIDFromBytes(b)
	return judge.ExposureID{UUID: u}, err == nil
}
