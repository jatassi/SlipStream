package requests

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/requests/internal/stage"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// pass re-derives the Requests t touches, writes the stamps and pass-ons
// they call for, stores the next snapshot and publishes what moved. After
// the Write commits, it emails that each Request it stamped Available is
// ready to watch.
func (s *Requests) pass(ctx context.Context, t touch) error {
	old := s.snap()
	var (
		in       derived
		settings settingsRead
	)
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		if s.cfg.ReadHook != nil {
			if err := s.cfg.ReadHook(); err != nil {
				return err
			}
		}
		var err error
		if settings, err = settingsIn(ctx, r); err != nil {
			return err
		}
		in, err = s.derive(ctx, r, old, t, settings.DelayedAfter)
		return err
	})
	if err != nil {
		return err
	}
	next := old.with(in.rows, in.gone)
	next.settings = settings
	if todo := plan(next, in.reconciling); !todo.empty() {
		var done applied
		err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			var err error
			done, err = s.applyIn(ctx, tx, old, todo, settings.DelayedAfter)
			return err
		})
		if err != nil {
			return err
		}
		next = next.with(done.rows, done.gone)
		defer s.postReady(ctx, next, done.available)
	}
	s.current.Store(next)
	s.publish(ctx, old.diff(next))
	return nil
}

// derived is the Rows a derive read, the touched Requests no longer
// stored, and whether the Controller is Reconciling.
type derived struct {
	rows        []*Row
	gone        []ID
	reconciling bool
}

// todo is the stamps and pass-ons a pass calls for.
type todo struct {
	stamps  []ID
	passOns []ID
}

func (t todo) empty() bool { return len(t.stamps) == 0 && len(t.passOns) == 0 }

// plan is the Requests of next due a stamp, none while Reconciling, and
// the ones the pass-on rule moves, oldest first.
func plan(next *snapshot, reconciles bool) todo {
	var t todo
	for _, r := range slices.SortedFunc(maps.Values(next.rows), byMade) {
		if !reconciles && slices.ContainsFunc(stamps[:], func(st stamp) bool { return st.due(r) }) {
			t.stamps = append(t.stamps, r.ID)
		}
		if _, ok := passOnOf(r.stored); ok {
			t.passOns = append(t.passOns, r.ID)
		}
	}
	return t
}

// applied is the Rows of a todo's Requests after applyIn, and the ones it
// stamped Available.
type applied struct {
	derived
	available []ID
}

// applyIn writes t's stamps and pass-ons where they still hold in tx.
func (s *Requests) applyIn(ctx context.Context, tx *storage.Tx[storage.Library], old *snapshot, t todo, delayed time.Duration) (applied, error) {
	available, err := s.stampIn(ctx, tx, old, t.stamps, delayed)
	if err != nil {
		return applied{}, err
	}
	for _, id := range t.passOns {
		if err := s.passOnIn(ctx, tx, id); err != nil {
			return applied{}, err
		}
	}
	after, err := s.derive(ctx, tx, old, touch{requests: append(slices.Clone(t.stamps), t.passOns...)}, delayed)
	return applied{derived: after, available: available}, err
}

// derive reads the Requests t touches and the facts of their Works, and
// derives each one's Row.
func (s *Requests) derive(ctx context.Context, r storage.Reader[storage.Library], old *snapshot, t touch, delayed time.Duration) (derived, error) {
	read, err := touchedIn(ctx, r, t)
	if err != nil {
		return derived{}, err
	}
	all, names, err := storedOf(ctx, r, read)
	if err != nil {
		return derived{}, err
	}
	var held []works.WorkID
	for _, st := range all {
		if st.Work != nil {
			held = append(held, *st.Work)
		}
	}
	var ready map[works.WorkID]files.WorkReadiness
	if len(held) > 0 {
		if ready, err = s.cfg.Files.Readiness(ctx, r, works.Only(unique(held))); err != nil {
			return derived{}, err
		}
	}
	reconciles, err := reconciling.Blocked(ctx, r)
	if err != nil {
		return derived{}, err
	}
	now, zone := s.cfg.Clock(), s.cfg.Zone()
	rows := make([]*Row, len(all))
	var downloads []grabs.GrabID
	for i, st := range all {
		rows[i] = rowOf(st, names, ready, reconciles, now, delayed, zone)
		for _, g := range rows[i].Reading.Downloads {
			downloads = append(downloads, grabs.GrabID{UUID: g})
		}
	}
	var progress map[grabs.GrabID]grabs.Progress
	if len(downloads) > 0 {
		if progress, err = s.cfg.Grabs.ProgressIn(ctx, r, unique(downloads)); err != nil {
			return derived{}, err
		}
	}
	for _, row := range rows {
		row.Progress = progressOf(row.Reading.Downloads, progress)
		row.LevelProgress = levelProgressOf(row.Reading.Levels, progress)
	}
	return derived{rows: rows, gone: goneOf(old, t, rows), reconciling: reconciles}, nil
}

// settingsIn is the stored settings, each unset one at its default.
func settingsIn(ctx context.Context, r storage.Reader[storage.Library]) (settingsRead, error) {
	q := db.New(r)
	row, err := q.GetSettings(ctx)
	if err != nil {
		return settingsRead{}, err
	}
	limits, err := q.ListDefaultLimits(ctx)
	if err != nil {
		return settingsRead{}, err
	}
	var open *bool
	if row.Open != nil {
		open = new(*row.Open == 1)
	}
	out := settingsRead{
		Open:            Open.Value(open),
		DelayedAfter:    DelayedAfter.Value(row.DelayedAfterSeconds),
		LongestGap:      LongestGap.Value(row.LongestGapSeconds),
		SearchesAMinute: int(Searches.Value(row.SearchesAMinute)),
		Defaults:        make(Defaults, len(limits)),
	}
	for _, l := range limits {
		if out.Defaults[l.ContentType], err = limitOf(l.Weekly); err != nil {
			return settingsRead{}, err
		}
	}
	return out, nil
}

// limitOf is a stored weekly limit, NULL for No limit.
func limitOf(weekly *int64) (Limit, error) {
	if weekly == nil {
		return NoLimit(), nil
	}
	return WeeklyOf(int(*weekly))
}

// touchedIn is the stored rows of the Requests t touches: every Request
// on all, else those it names and the active ones of the Works it names.
func touchedIn(ctx context.Context, r storage.Reader[storage.Library], t touch) ([]db.RequestsRequest, error) {
	if t.all {
		return loadStored(ctx, r, true, nil)
	}
	out, err := loadStored(ctx, r, false, unique(t.requests))
	if err != nil {
		return nil, err
	}
	q := db.New(r)
	for chunk := range slices.Chunk(unique(t.works), works.Batch) {
		rows, err := q.ListActiveOfWorks(ctx, chunk)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	seen := make(map[ID]bool, len(out))
	return slices.DeleteFunc(out, func(row db.RequestsRequest) bool {
		was := seen[row.ID]
		seen[row.ID] = true
		return was
	}), nil
}

// goneOf is each Request t touched that no longer has a row: every one
// of old's not in rows on all, else each one t names not in rows.
func goneOf(old *snapshot, t touch, rows []*Row) []ID {
	found := make(map[ID]bool, len(rows))
	for _, r := range rows {
		found[r.ID] = true
	}
	named := t.requests
	if t.all {
		named = make([]ID, 0, len(old.rows))
		for id := range old.rows {
			named = append(named, id)
		}
	}
	var out []ID
	for _, id := range named {
		if !found[id] {
			out = append(out, id)
		}
	}
	return out
}

// rowOf derives st's Row from its Work's readiness.
func rowOf(st stored, names map[identity.AccountID]identity.Contacted, ready map[works.WorkID]files.WorkReadiness, reconciles bool, now time.Time, delayed time.Duration, zone *time.Location) *Row {
	row := &Row{stored: st}
	if st.RequesterID != nil {
		c := names[*st.RequesterID]
		row.Requester = &Person{Account: *st.RequesterID, Name: c.Name, Disabled: c.Disabled}
	}
	in := stage.Request{
		Decision:     stage.Decision(st.Decision),
		DecidedAt:    st.DecidedAt,
		AvailableAt:  st.AvailableAt,
		InLibrary:    st.Work != nil,
		Reconciling:  reconciles,
		Now:          now,
		DelayedAfter: delayed,
	}
	if st.Work != nil {
		w := ready[*st.Work]
		var items []works.Item
		items, row.GonePicks = resolve(w.Tree, st.Picks)
		for _, it := range items {
			row.Items = append(row.Items, it.ID)
			in.Items = append(in.Items, itemOf(w, it, zone))
		}
	}
	row.Reading = stage.Of(in)
	if st.Work == nil {
		row.Reading.Levels = pickedLevels(st.Picks, row.Reading.Stage)
	}
	return row
}

// pickedLevels is each top level p's picks name, in pick order, at is:
// the levels of a Request whose Work isn't in the library, which has no
// tree to read them from.
func pickedLevels(p Picks, is Stage) []stage.Level {
	var keys []works.Key
	for _, l := range p.Levels {
		keys = append(keys, l.Key)
	}
	for _, it := range p.Items {
		if it.In != nil {
			keys = append(keys, it.In.Key)
		}
	}
	var out []stage.Level
	for _, k := range unique(keys) {
		out = append(out, stage.Level{Key: k, Stage: is})
	}
	return out
}

// resolve is the live Items of tree that p names, in tree order, and each
// pick the tree no longer holds. The whole Work is every live Item.
func resolve(tree works.Tree, p Picks) (items []works.Item, gone []Pick) {
	named, gone := namedBy(tree, p)
	for _, it := range tree.Items {
		if it.Live() && (p.Whole() || named[it.ID]) {
			items = append(items, it)
		}
	}
	return items, gone
}

// namedBy is the live Items p's picks name, a level naming every one at
// any depth below it, and each pick tree doesn't hold.
func namedBy(tree works.Tree, p Picks) (map[works.ItemID]bool, []Pick) {
	named := map[works.ItemID]bool{}
	var gone []Pick
	levels := map[works.Key]works.LevelID{}
	for _, l := range tree.Levels {
		levels[l.Key] = l.ID
	}
	live := map[works.Key]works.ItemID{}
	for _, it := range tree.Items {
		if it.Live() {
			live[it.Key] = it.ID
		}
	}
	for _, pick := range p.Levels {
		id, ok := levels[pick.Key]
		if !ok {
			gone = append(gone, pick)
			continue
		}
		for _, it := range tree.Items {
			if it.Live() && under(tree, it.LevelID, id) {
				named[it.ID] = true
			}
		}
	}
	for _, pick := range p.Items {
		id, ok := live[pick.Key]
		if !ok {
			gone = append(gone, pick)
			continue
		}
		named[id] = true
	}
	return named, gone
}

// under is whether level is ancestor or sits anywhere below it.
func under(tree works.Tree, level, ancestor works.LevelID) bool {
	parents := make(map[works.LevelID]works.LevelID, len(tree.Levels))
	for _, l := range tree.Levels {
		parents[l.ID] = l.ParentID
	}
	for l := level; !l.IsZero(); l = parents[l] {
		if l == ancestor {
			return true
		}
	}
	return false
}

// topLevel is the key of the top level above level, "" for none.
func topLevel(tree works.Tree, level works.LevelID) works.Key {
	byID := make(map[works.LevelID]works.Level, len(tree.Levels))
	for _, l := range tree.Levels {
		byID[l.ID] = l
	}
	var key works.Key
	for l := level; !l.IsZero(); l = byID[l].ParentID {
		key = byID[l].Key
	}
	return key
}

var grabOf = map[files.Step]stage.Grab{
	files.StepFetching:    stage.GrabFetching,
	files.StepDownloading: stage.GrabDownloading,
	files.StepReading:     stage.GrabImporting,
	files.StepWaiting:     stage.GrabImporting,
	files.StepSending:     stage.GrabImporting,
	files.StepPlacing:     stage.GrabImporting,
}

func itemOf(w files.WorkReadiness, it works.Item, zone *time.Location) stage.Item {
	ready := w.Items[it.ID]
	out := stage.Item{
		Key:        it.Key,
		Level:      topLevel(w.Tree, it.LevelID),
		Playable:   ready.Playable,
		Released:   ready.Released,
		Monitored:  it.Monitored,
		Grab:       grabOf[ready.Step],
		Grabs:      ready.Grabs,
		Converting: ready.Converting,
		Failed:     ready.Failed,
	}
	if from, ok := ready.Timing.From(); ok {
		out.ReleaseDay = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, zone)
	}
	return out
}

// progressOf sums the recorded progress of ids, nil when none has one.
func progressOf(ids []storage.UUID, of map[grabs.GrabID]grabs.Progress) *grabs.Progress {
	var sum *grabs.Progress
	for _, id := range ids {
		p, ok := of[grabs.GrabID{UUID: id}]
		if !ok {
			continue
		}
		if sum == nil {
			sum = &grabs.Progress{}
		}
		sum.Done += p.Done
		sum.Total += p.Total
	}
	return sum
}

// levelProgressOf is each level's summed progress by its key, nil when
// no level has one.
func levelProgressOf(levels []stage.Level, of map[grabs.GrabID]grabs.Progress) map[works.Key]*grabs.Progress {
	var out map[works.Key]*grabs.Progress
	for _, l := range levels {
		if p := progressOf(l.Downloads, of); p != nil {
			if out == nil {
				out = map[works.Key]*grabs.Progress{}
			}
			out[l.Key] = p
		}
	}
	return out
}

// publish tells Admins any Request moved, each requester and Watcher of a
// moved one once, and everyone when the All list or the request gate
// moves.
func (s *Requests) publish(ctx context.Context, m moved) {
	if len(m.rows) > 0 {
		s.cfg.Changed.Publish(ctx, Changed{})
	}
	var accounts []identity.AccountID
	for _, c := range m.rows {
		for _, r := range []*Row{c.old, c.next} {
			if r == nil {
				continue
			}
			if r.Requester != nil {
				accounts = append(accounts, r.Requester.Account)
			}
			for _, w := range r.Watchers {
				accounts = append(accounts, w.Account)
			}
		}
	}
	for _, a := range unique(accounts) {
		s.cfg.Mine.Publish(ctx, a.UUID, MyChanged{})
	}
	if m.listed {
		s.cfg.Listed.Publish(ctx, Listed{})
	}
}
