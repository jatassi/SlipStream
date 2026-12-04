package notifications

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// Shown is what a connection's row, its sentence and its Health item say.
type Shown string

const (
	ShownOff     Shown = "off"
	ShownOK      Shown = "ok"
	ShownFailing Shown = "failing"
	ShownWaiting Shown = "waiting"
	ShownPaused  Shown = "paused"
	// ShownHolding: a Custom Script whose Node is offline. Its messages
	// wait, and Nodes already says the Node is offline.
	ShownHolding Shown = "holding"
)

// Status is the one reading of a connection, shared by the dispatcher,
// Health and the API.
type Status struct {
	Shown Shown
	Since time.Time
	// Until is when a waiting connection sends again.
	Until time.Time
	// Reason is worded when read, by wording.reason.
	Reason   providers.Reason
	Level    health.Level
	Waiting  int
	GivenUp  int
	LastSent time.Time
}

// NodeView is what statusOf reads of a Custom Script's Node.
type NodeView struct {
	ID     role.NodeID
	Name   string
	InStep bool
	// Removed: the Admin removed the Node or wrote off its Notifying Role.
	Removed bool
}

// statusOf reads, in order: off; a script whose Node was removed; a fresh
// line, which starts afresh; a paused line; a script whose Node is
// offline; then the line's own state. Paused is an Error at once. Failing
// or waiting is a Warning once it has lasted warn.
func statusOf(c Connection, l Line, n NodeView, waiting int, now time.Time, warn time.Duration, fresh bool) Status {
	s := Status{Waiting: waiting, GivenUp: l.GivenUp, LastSent: l.LastSent}
	switch {
	case !c.On:
		s.Shown = ShownOff
		return s
	case c.script() && n.Removed:
		s.Shown, s.Level = ShownPaused, health.Fail
		s.Reason = providers.Reason{Code: nodeRemoved, Node: n.ID}
		return s
	case fresh:
		s.Shown, s.GivenUp = ShownOK, 0
		return s
	case l.State == Paused:
		s.Shown, s.Since, s.Reason, s.Level = ShownPaused, l.Since, l.Reason, health.Fail
		return s
	case c.script() && !n.InStep:
		s.Shown = ShownHolding
		s.Reason = providers.Reason{Code: nodeOffline, Node: n.ID}
		return s
	case l.State == OK:
		s.Shown = ShownOK
		return s
	}
	s.Shown, s.Since, s.Reason = ShownFailing, l.Since, l.Reason
	if l.State == Waiting {
		s.Shown, s.Until = ShownWaiting, l.Next
	}
	if now.Sub(l.Since) >= warn {
		s.Level = health.Warn
	}
	return s
}

// MaySend is whether the dispatcher may claim the connection's next
// message now.
func (s Status) MaySend(l Line, now time.Time) bool {
	switch s.Shown {
	case ShownOK:
		return true
	case ShownFailing, ShownWaiting:
		return !now.Before(l.Next)
	case ShownOff, ShownPaused, ShownHolding:
	}
	return false
}

// statusRead is one read of the statuses of a list of connections.
type statusRead struct {
	views []View
	// world is what their pauses were read against.
	world world
	// warn is Warn when a connection has failed for.
	warn time.Duration
}

// statusesIn reads through r the status of each connection list answers.
func (s *Service) statusesIn(ctx context.Context, r storage.Reader[file], list rows) (statusRead, error) {
	q := db.New(r)
	rows, err := list(ctx, q)
	if err != nil {
		return statusRead{}, err
	}
	conns := make([]Connection, len(rows))
	ids := make([]ConnectionID, len(rows))
	for i, row := range rows {
		if conns[i], err = connectionOf(row); err != nil {
			return statusRead{}, err
		}
		ids[i] = row.ID
	}
	lines, err := linesOf(ctx, q, ids)
	if err != nil {
		return statusRead{}, err
	}
	counts, err := q.CountDue(ctx)
	if err != nil {
		return statusRead{}, err
	}
	settings, err := q.GetSettings(ctx)
	if err != nil {
		return statusRead{}, err
	}
	w, err := s.worldIn(ctx, r, recipients(conns, lines))
	if err != nil {
		return statusRead{}, err
	}
	due := map[ConnectionID]int{}
	for _, c := range counts {
		due[c.ConnectionID] = int(c.Due)
	}
	read := statusRead{views: make([]View, len(conns)), world: w, warn: WarnAfter.Value(settings.WarnSeconds)}
	now := time.Now()
	for i, c := range conns {
		l := lineFor(lines, c)
		read.views[i] = View{Connection: c, Status: statusOf(c, l, s.nodeView(c), due[c.ID], now, read.warn, fresh(c, l, w))}
	}
	return read, nil
}

// linesOf is the stored line of each of ids that has one.
func linesOf(ctx context.Context, q *db.Queries, ids []ConnectionID) (map[ConnectionID]Line, error) {
	rows, err := q.ListLinesOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	lines := make(map[ConnectionID]Line, len(rows))
	for _, row := range rows {
		if lines[row.ConnectionID], err = lineOf(row); err != nil {
			return nil, err
		}
	}
	return lines, nil
}
