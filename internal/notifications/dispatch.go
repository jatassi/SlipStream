package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/notifying"
	"github.com/jatassi/slipstream/internal/storage"
)

// The bounds of one pass's bulk steps. A pass that reaches one runs again
// at once, so a backlog is many short Writes and never one long one.
const (
	giveUpBound = 1000
	dropBound   = 1000
	// claimBound is how many cleared messages narrowed to nothing one
	// connection may skip in one pass.
	claimBound = 50
)

// published is what a pass changed that screens read.
type published struct {
	// feed and connections are the Admins'.
	feed, connections bool
	// health is whether a built-in Email's line changed state, which
	// Health reads and the Admins' list doesn't show.
	health bool
	mine   map[identity.AccountID]MyChanged
}

// inFlight is each connection's send in flight.
type inFlight map[ConnectionID]flight

type flight struct {
	event EventID
	// email is whether it goes to a built-in Email.
	email bool
}

// job is one message to send, outside any Write.
type job struct {
	conn Connection
	// event is the event with its Health items cut to the delivery's.
	event    event
	items    []string
	accepted []string
	dial     notifying.DialRule
}

// result is what a job's send answered, kept in memory until a pass that
// settles it commits.
type result struct {
	conn     ConnectionID
	event    EventID
	kind     entry.Kind
	revision int64
	verdict  providers.Verdict
}

// Run is the dispatcher: one pass after each doorbell, roster change, job
// result or due time. A pass is one Write; sends run outside it, at most
// one per connection. A result leaves memory only with the commit that
// settles it, so a failed pass sends nothing twice. It returns when ctx
// ends.
func (s *Service) Run(ctx context.Context) error {
	results := make(chan result)
	busy := inFlight{}
	var unsettled []result
	failed := 0
	var accounts <-chan struct{}
	if s.cfg.AccountsChanged != nil {
		accounts = s.cfg.AccountsChanged(ctx)
	}
	for {
		wake := s.cfg.Roster.Changed()
		next, claimed, pub, err := s.pass(ctx, unsettled, busy)
		if err != nil {
			if ctx.Err() == nil {
				s.cfg.Log.Error("run the notifications pass", "err", err.Error())
			}
			next = time.Now().Add(s.cfg.Timings.Ladder[min(failed, len(s.cfg.Timings.Ladder)-1)])
			failed++
		} else {
			failed = 0
			for _, r := range unsettled {
				delete(busy, r.conn)
			}
			unsettled = unsettled[:0]
			s.publish(ctx, pub)
			s.start(ctx, claimed, busy, results)
		}
		timer := time.NewTimer(time.Until(next))
		if next.IsZero() {
			timer.Stop()
		}
		select {
		case <-ctx.Done():
			return nil
		case r := <-results:
			unsettled = drain(results, append(unsettled, r))
		case <-accounts:
			if err := s.Freshened(ctx); err != nil && ctx.Err() == nil {
				s.cfg.Log.Error("resume the Emails paused for a changed address", "err", err.Error())
			}
		case <-s.doorbell:
		case <-wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

// start sends each claimed job on its own goroutine.
func (s *Service) start(ctx context.Context, claimed []job, busy inFlight, results chan<- result) {
	for _, j := range claimed {
		busy[j.conn.ID] = flight{event: j.event.ID, email: j.conn.Builtin()}
		go func() {
			r := s.send(ctx, j)
			select {
			case results <- r:
			case <-ctx.Done():
			}
		}()
	}
}

// drain adds every result already waiting.
func drain(results <-chan result, unsettled []result) []result {
	for {
		select {
		case r := <-results:
			unsettled = append(unsettled, r)
		default:
			return unsettled
		}
	}
}

func (s *Service) publish(ctx context.Context, p published) {
	if p.feed || p.connections || p.health {
		s.cfg.Changed.Publish(ctx, Changed{Feed: p.feed, Connections: p.connections})
	}
	for a, m := range p.mine {
		s.cfg.Mine.Publish(ctx, a.UUID, m)
	}
}

// pass is one Write: settle what came back, release due events, give up
// old messages, drop those of connections and kinds turned off, start
// lines whose connection changed afresh, and claim each idle connection's
// oldest message. On an error nothing it did is kept.
func (s *Service) pass(ctx context.Context, unsettled []result, busy inFlight) (time.Time, []job, published, error) {
	if s.cfg.BeforePass != nil {
		if err := s.cfg.BeforePass(ctx); err != nil {
			return time.Time{}, nil, published{}, err
		}
	}
	// A connection whose result this pass settles may claim its next
	// message in the same pass.
	busy = maps.Clone(busy)
	for _, r := range unsettled {
		delete(busy, r.conn)
	}
	var p *passing
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		var err error
		if p, err = s.begin(ctx, tx, unsettled); err != nil {
			return err
		}
		for _, step := range []func(context.Context) error{
			func(ctx context.Context) error { return p.settle(ctx, unsettled) },
			p.release, func(ctx context.Context) error { return p.giveUp(ctx, busy) }, p.drop, p.refresh,
			func(ctx context.Context) error { return p.claim(ctx, busy) },
			func(ctx context.Context) error { return p.claimEmail(ctx, busy) },
			func(ctx context.Context) error { return p.nextAt(ctx, busy) },
		} {
			if err := step(ctx); err != nil {
				return err
			}
		}
		return p.save(ctx)
	})
	if err != nil {
		return time.Time{}, nil, published{}, err
	}
	return p.next, p.claimed, p.pub, nil
}

// passing is one pass's state inside its Write.
type passing struct {
	s      *Service
	tx     *storage.Tx[file]
	q      *db.Queries
	now    time.Time
	admins []Connection
	// conns are the connections the pass loaded: the Admins', those with
	// a message due or a result to settle, and its readers'.
	conns       []Connection
	byID        map[ConnectionID]Connection
	lines       map[ConnectionID]Line
	dirty       map[ConnectionID]bool
	giveUpAfter time.Duration
	warn        time.Duration
	world       world
	hit         bool
	pub         published
	claimed     []job
	next        time.Time
}

// begin loads the Admins' connections, those with a message due and
// those of unsettled results, with their lines, and reads the world their
// pauses read.
func (s *Service) begin(ctx context.Context, tx *storage.Tx[file], unsettled []result) (*passing, error) {
	q := db.New(tx)
	settings, err := q.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	admins, err := q.ListAdminConnections(ctx)
	if err != nil {
		return nil, err
	}
	due, err := q.ListDueConnections(ctx)
	if err != nil {
		return nil, err
	}
	rows := slices.Concat(admins, due)
	for _, r := range unsettled {
		row, err := q.GetConnection(ctx, r.conn)
		if errors.Is(err, storage.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	conns := make([]Connection, len(rows))
	for i, row := range rows {
		if conns[i], err = connectionOf(row); err != nil {
			return nil, err
		}
	}
	p := &passing{
		s: s, tx: tx, q: q, now: time.Now(), admins: conns[:len(admins)], byID: map[ConnectionID]Connection{}, lines: map[ConnectionID]Line{}, dirty: map[ConnectionID]bool{},
		giveUpAfter: GiveUp.Value(settings.GiveUpSeconds), warn: WarnAfter.Value(settings.WarnSeconds),
	}
	if p.world, err = s.worldIn(ctx, tx, nil); err != nil {
		return nil, err
	}
	if err := p.adopt(ctx, conns); err != nil {
		return nil, err
	}
	return p, nil
}

// adopt adds conns the pass hasn't loaded, with their lines.
func (p *passing) adopt(ctx context.Context, conns []Connection) error {
	var ids []ConnectionID
	for _, c := range conns {
		if _, ok := p.byID[c.ID]; ok {
			continue
		}
		p.conns, p.byID[c.ID] = append(p.conns, c), c
		ids = append(ids, c.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	lines, err := linesOf(ctx, p.q, ids)
	maps.Copy(p.lines, lines)
	return err
}

// moved notes that what c's row says changed, for whoever reads it.
func (p *passing) moved(c Connection) {
	if c.Owner == nil {
		p.pub.connections = true
		return
	}
	p.tell(*c.Owner, MyChanged{Connections: true})
}

// tell adds m to what the pass publishes to a.
func (p *passing) tell(a identity.AccountID, m MyChanged) {
	if p.pub.mine == nil {
		p.pub.mine = map[identity.AccountID]MyChanged{}
	}
	was := p.pub.mine[a]
	p.pub.mine[a] = MyChanged{Feed: was.Feed || m.Feed, Connections: was.Connections || m.Connections}
}

func (p *passing) line(c Connection) Line { return lineFor(p.lines, c) }

func (p *passing) setLine(id ConnectionID, l Line) {
	if c := p.byID[id]; c.Builtin() && p.line(c).State != l.State {
		p.pub.health = true
	}
	p.lines[id], p.dirty[id] = l, true
}

func (p *passing) settle(ctx context.Context, unsettled []result) error {
	for _, r := range unsettled {
		c, ok := p.byID[r.conn]
		if !ok {
			continue
		}
		row, err := p.q.GetDelivery(ctx, db.GetDeliveryParams{EventID: r.event, ConnectionID: r.conn})
		due := err == nil && DeliveryState(row.State) == Due
		if err != nil && !errors.Is(err, storage.ErrNoRows) {
			return err
		}
		l := p.line(c)
		if !due {
			nl, _ := applyVerdict(l, Delivery{}, r.revision, r.verdict, p.now, p.s.cfg.Timings.Ladder, p.s.cfg.Rand)
			nl.GivenUp = l.GivenUp
			p.setLine(c.ID, nl)
			continue
		}
		d, err := deliveryOf(row)
		if err != nil {
			return err
		}
		nl, nd := applyVerdict(l, d, r.revision, r.verdict, p.now, p.s.cfg.Timings.Ladder, p.s.cfg.Rand)
		p.setLine(c.ID, nl)
		if nl.State != l.State || nd.State != Due {
			p.moved(c)
		}
		if err := p.store(ctx, c, r, nd); err != nil {
			return err
		}
	}
	return nil
}

// store writes a settled delivery: a sent one goes, and tells its
// connection the Health items it carried or untells those it cleared.
func (p *passing) store(ctx context.Context, c Connection, r result, d Delivery) error {
	key := db.GetDeliveryParams{EventID: r.event, ConnectionID: c.ID}
	switch d.State {
	case Due:
		return p.q.UpdateDue(ctx, db.UpdateDueParams{EventID: key.EventID, ConnectionID: c.ID, Attempts: int64(d.Attempts), Accepted: *jsonText(slices.Clip(d.Accepted))})
	case GivenUp:
		return p.giveUpOne(ctx, key.EventID, c.ID, d.Reason, d.Response)
	case Sent, Dropped:
	}
	if err := p.q.DeleteDelivery(ctx, db.DeleteDeliveryParams(key)); err != nil {
		return err
	}
	switch r.kind {
	case history.NewItemsRow.Kind:
		events, err := eventsOf(ctx, p.tx, []head{{ID: r.event, Kind: r.kind}})
		if err != nil {
			return err
		}
		for _, it := range events[r.event].Items {
			if slices.Contains(d.Items, it.Key) {
				if err := p.q.UpsertTold(ctx, toldParams(c.ID.String(), it, p.now)); err != nil {
					return err
				}
			}
		}
	case history.ClearedRow.Kind:
		for _, k := range d.Items {
			if err := p.q.DeleteTold(ctx, db.DeleteToldParams{Target: c.ID.String(), Key: k}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *passing) giveUpOne(ctx context.Context, e EventID, conn ConnectionID, why providers.Reason, response []byte) error {
	var text *string
	if response != nil {
		t := string(response)
		text = &t
	}
	_, err := p.q.GiveUp(ctx, db.GiveUpParams{EventID: e, ConnectionID: conn, Reason: jsonText(why), Response: text, At: storage.FromTime(p.now)})
	return err
}

// giveUp gives up the messages that waited longer than Give up on a
// message after, counting each on its connection's line. A message in
// flight is left to its send.
func (p *passing) giveUp(ctx context.Context, busy inFlight) error {
	old, err := p.q.ListDueOlderThan(ctx, db.ListDueOlderThanParams{At: storage.FromTime(p.now.Add(-p.giveUpAfter)), Limit: giveUpBound})
	if err != nil {
		return err
	}
	for _, d := range old {
		if f, sending := busy[d.ConnectionID]; sending && f.event == d.EventID {
			continue
		}
		if err := p.giveUpOne(ctx, d.EventID, d.ConnectionID, providers.Reason{Code: providers.TooOld}, nil); err != nil {
			return err
		}
		c := p.byID[d.ConnectionID]
		l := p.line(c)
		l.GivenUp++
		p.setLine(c.ID, l)
		p.moved(c)
	}
	p.hit = p.hit || len(old) == giveUpBound
	return nil
}

// drop deletes the messages of connections turned off and of kinds a
// connection no longer sends.
func (p *passing) drop(ctx context.Context) error {
	off, err := p.q.ListDueOff(ctx, dropBound)
	if err != nil {
		return err
	}
	for _, d := range off {
		if err := p.q.DeleteDelivery(ctx, db.DeleteDeliveryParams(d)); err != nil {
			return err
		}
		p.moved(p.byID[d.ConnectionID])
	}
	p.hit = p.hit || len(off) == dropBound
	return nil
}

// refresh starts afresh each line whose connection was edited, or passed a
// Test of its saved values, since the line was judged, and each Member's
// line whose pause the world lifted. It first reads the address of each
// owner whose Email the mail server refused, this pass included.
func (p *passing) refresh(ctx context.Context) error {
	if err := p.world.learn(ctx, p.tx, recipients(p.conns, p.lines)); err != nil {
		return err
	}
	for _, c := range p.conns {
		if l := p.line(c); fresh(c, l, p.world) {
			p.setLine(c.ID, l.fresh(c.Revision, p.now))
			p.moved(c)
		}
	}
	return nil
}

// claim reads the oldest message of each idle connection that may send,
// but the built-in Emails. A clear is first cut to the items its
// connection was told, and goes when none are left.
func (p *passing) claim(ctx context.Context, busy inFlight) error {
	for _, c := range p.conns {
		if c.Builtin() || !p.maySend(c, busy) {
			continue
		}
		if err := p.claimOne(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

// claimEmail claims the built-in Email whose oldest due delivery is
// oldest, when no built-in Email is in flight, so one mail server sees
// one Member's message at a time.
func (p *passing) claimEmail(ctx context.Context, busy inFlight) error {
	for _, f := range busy {
		if f.email {
			return nil
		}
	}
	due, err := p.q.ListDueEmails(ctx)
	if err != nil {
		return err
	}
	for _, id := range due {
		if c := p.byID[id]; p.maySend(c, busy) {
			return p.claimOne(ctx, c)
		}
	}
	return nil
}

// maySend is whether c is idle and its line lets it send now.
func (p *passing) maySend(c Connection, busy inFlight) bool {
	l := p.line(c)
	_, sending := busy[c.ID]
	return !sending && statusOf(c, l, p.s.nodeView(c), 0, p.now, p.warn, fresh(c, l, p.world)).MaySend(l, p.now)
}

// claimOne claims c's oldest message, skipping at most claimBound clears
// narrowed to nothing.
func (p *passing) claimOne(ctx context.Context, c Connection) error {
	for range claimBound {
		j, ok, err := p.oldest(ctx, c)
		if err != nil || !ok {
			return err
		}
		if j != nil {
			p.claimed = append(p.claimed, *j)
			return nil
		}
	}
	p.hit = true
	return nil
}

// oldest is c's oldest message as a job. It answers no job and true when
// it dropped a clear narrowed to nothing, and false when c has none due.
func (p *passing) oldest(ctx context.Context, c Connection) (*job, bool, error) {
	row, err := p.q.OldestDue(ctx, c.ID)
	if errors.Is(err, storage.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	d, err := deliveryOf(row)
	if err != nil {
		return nil, false, err
	}
	events, err := eventsOf(ctx, p.tx, []head{{ID: row.EventID, Kind: row.Kind, At: row.At.Time()}})
	if err != nil {
		return nil, false, err
	}
	e := events[row.EventID]
	if e.Kind == history.ClearedRow.Kind {
		if d.Items, err = p.narrowed(ctx, c, d); err != nil || len(d.Items) == 0 {
			return nil, err == nil, err
		}
	}
	if e, err = e.cut(d.Items); err != nil {
		return nil, false, err
	}
	return &job{conn: c, event: e, items: d.Items, accepted: d.Accepted, dial: c.dial(p.world)}, true, nil
}

// narrowed is cleared delivery d cut to the items c was told. One left
// with none is deleted.
func (p *passing) narrowed(ctx context.Context, c Connection, d Delivery) ([]string, error) {
	told, err := p.q.ListToldFor(ctx, d.Items)
	if err != nil {
		return nil, err
	}
	was := map[string]bool{}
	for _, t := range told {
		if t.Target == c.ID.String() {
			was[t.Key] = true
		}
	}
	keep := narrow(d.Items, was)
	switch {
	case len(keep) == 0:
		p.moved(c)
		return nil, p.q.DeleteDelivery(ctx, db.DeleteDeliveryParams{EventID: d.Event, ConnectionID: c.ID})
	case len(keep) < len(d.Items):
		return keep, p.q.SetItems(ctx, db.SetItemsParams{EventID: d.Event, ConnectionID: c.ID, Items: jsonText(keep)})
	}
	return keep, nil
}

// nextAt is when the next pass is due if nothing wakes the dispatcher:
// now after a bound was reached, else the earliest of the next entry's due
// time, the next retry of a connection with a message due, and the next
// give-up.
func (p *passing) nextAt(ctx context.Context, busy inFlight) error {
	if p.hit {
		p.next = p.now
		return nil
	}
	earliest := func(t time.Time) {
		if !t.IsZero() && (p.next.IsZero() || t.Before(p.next)) {
			p.next = t
		}
	}
	due, err := p.q.NextPending(ctx)
	if err != nil && !errors.Is(err, storage.ErrNoRows) {
		return err
	}
	earliest(due.Time())
	counts, err := p.q.CountDue(ctx)
	if err != nil {
		return err
	}
	for _, n := range counts {
		c, ok := p.byID[n.ConnectionID]
		if _, sending := busy[c.ID]; !ok || sending || slices.ContainsFunc(p.claimed, func(j job) bool { return j.conn.ID == c.ID }) {
			continue
		}
		l := p.line(c)
		if st := statusOf(c, l, p.s.nodeView(c), 0, p.now, p.warn, fresh(c, l, p.world)).Shown; st == ShownFailing || st == ShownWaiting {
			earliest(l.Next)
		}
	}
	oldest, err := p.q.OldestDueAt(ctx)
	if err != nil && !errors.Is(err, storage.ErrNoRows) {
		return err
	}
	// A message is given up once it is older than the limit, so the first
	// instant after it, at storage's precision. One already past it is in
	// flight, and its result wakes the next pass.
	if at := oldest.Time().Add(p.giveUpAfter + time.Microsecond); !oldest.IsZero() && at.After(p.now) {
		earliest(at)
	}
	return nil
}

func (p *passing) save(ctx context.Context) error {
	for id := range p.dirty {
		if err := p.q.UpsertLine(ctx, p.lines[id].params(id)); err != nil {
			return err
		}
	}
	return nil
}

func deliveryOf(row db.NotificationsDelivery) (Delivery, error) {
	d := Delivery{Event: row.EventID, State: DeliveryState(row.State), Attempts: int(row.Attempts)}
	var err error
	if d.Items, err = keysFrom(row.Items); err != nil {
		return Delivery{}, err
	}
	if err := json.Unmarshal([]byte(row.Accepted), &d.Accepted); err != nil {
		return Delivery{}, fmt.Errorf("decode the accepted addresses of a delivery: %w", err)
	}
	return d, nil
}
