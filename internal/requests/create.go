package requests

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/requests/internal/picks"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// NoPicksError is a create naming nothing for a Content Type whose Works
// hold many Items. Level and Item are the type's nouns for its outermost
// level and its Items.
type NoPicksError struct{ Level, Item string }

func (e *NoPicksError) Error() string { return "a Request names no " + e.Level + " and no " + e.Item }

// Asking is one create, parsed in requestsapi.
type Asking struct {
	Type works.TypeID
	Key  works.Key
	// Ask is the key form; none is the whole Work.
	Ask    library.Picks
	Future bool
	Note   Note
}

// Followable is another active Request a create found covering some of
// what it asked for.
type Followable struct {
	ID ID
	// Requester is the display name, nil for a Former Member.
	Requester *string
	Stage     Stage
	Following bool
	// Covers is what of the ask it already names.
	Covers Picks
}

// Made is a create's Request, and the active Requests that already named
// some of what it asked for.
type Made struct {
	Request Seen
	Covered []Followable
}

// created is what a create's Write did.
type created struct {
	request  ID
	covered  []coverage
	approved []library.Approved
}

// coverage is an active Request that named some of a create's ask, and
// what of it.
type coverage struct {
	ID     ID
	Covers Picks
}

// touched is what the next pass settles: the Request made, the ones that
// covered it, which a concurrent create may have just written, and the
// Works approval changed.
func (m created) touched() touch {
	var t touch
	for _, c := range m.covered {
		t.requests = append(t.requests, c.ID)
	}
	if !m.request.IsZero() {
		t.requests = append(t.requests, m.request)
	}
	for _, ap := range m.approved {
		t.works = append(t.works, ap.Work.ID)
	}
	return t
}

// Create asks for a.Key's picks as by. Everything the library already has
// or another active Request names is left out. An Admin's own Request, a
// Member's within their auto-approve limit and one the library already
// monitors are approved in the same Write.
func (s *Requests) Create(ctx context.Context, by identity.Account, a Asking) (Made, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Made{}, err
	}
	if err := s.askable(ctx, a.Type); err != nil {
		return Made{}, err
	}
	if err := open(snap.settings, by); err != nil {
		return Made{}, err
	}
	if err := s.picked(a); err != nil {
		return Made{}, err
	}
	if err := s.searches.take(by, snap.settings.SearchesAMinute); err != nil {
		return Made{}, err
	}
	p, err := s.prepare(ctx, a.Type, a.Key)
	switch {
	case errors.Is(err, works.ErrNotFound):
		return Made{}, ErrNotInCatalog
	case errors.As(err, new(*library.RefusedError)):
		return Made{}, ErrNotRequestable
	case err != nil:
		return Made{}, err
	}
	var m created
	err = s.preparedWrite(ctx, a.Type, a.Key, p, func(ctx context.Context, tx *storage.Tx[storage.Library], p library.Prepared) error {
		var err error
		m, err = s.createIn(ctx, tx, by, p, a)
		return err
	})
	refused, covered := errors.AsType[*AlreadyRequestedError](err)
	if err != nil && !covered {
		return Made{}, err
	}
	s.cfg.Composer.Settled(ctx, m.approved...)
	if err := s.settleNow(ctx, m.touched()); err != nil {
		return Made{}, err
	}
	next := s.snap()
	if covered {
		refused.Follow = followables(next, by, m.covered)
		return Made{}, refused
	}
	row, ok := next.rows[m.request]
	if !ok {
		return Made{}, ErrNotFound
	}
	return Made{Request: seenBy(by, row), Covered: followables(next, by, m.covered)}, nil
}

// picked refuses an empty ask on a type whose Works hold many Items.
func (s *Requests) picked(a Asking) error {
	desc, _ := s.cfg.Works.Describe(a.Type)
	if desc.Items == works.ItemsMany && len(a.Ask.Levels) == 0 && len(a.Ask.Items) == 0 {
		return &NoPicksError{Level: strings.ToLower(desc.Levels[0].One), Item: strings.ToLower(desc.Item.One)}
	}
	return nil
}

// open refuses a Member while taking Requests is off. An Admin's own
// Request ignores it.
func open(set settingsRead, by identity.Account) error {
	if !set.Open && !by.Profile().Admin {
		return ErrClosed
	}
	return nil
}

func (s *Requests) createIn(ctx context.Context, tx *storage.Tx[storage.Library], by identity.Account, p library.Prepared, a Asking) (created, error) {
	set, err := settingsIn(ctx, tx)
	if err != nil {
		return created{}, err
	}
	if err := open(set, by); err != nil {
		return created{}, err
	}
	tree, held, err := s.cfg.Composer.TreeIn(ctx, tx, p)
	if err != nil {
		return created{}, err
	}
	have, err := s.haveIn(ctx, tx, a.Type, a.Key, held)
	if err != nil {
		return created{}, err
	}
	sub, refused := picks.Subtract(tree, picks.Ask{Levels: a.Ask.Levels, Items: a.Ask.Items}, have)
	covered := coveredBy(tree, a.Ask, have, sub)
	switch refused {
	case picks.None:
	case picks.NotInWork:
		return created{}, ErrNotInCatalog
	case picks.AlreadyAvailable:
		return created{}, ErrAlreadyAvailable
	case picks.AlreadyRequested:
		return created{covered: covered}, &AlreadyRequestedError{}
	}
	now := s.cfg.Clock()
	start, _ := WeekOf(now, s.cfg.Zone())
	kind, err := approvalFor(ctx, tx, by, a, sub, held, set.Defaults, start)
	if err != nil {
		return created{}, err
	}
	stored := picksOf(sub.Picks, tree)
	id, err := insertIn(ctx, tx, by, p, a, stored, held, now)
	if err != nil {
		return created{}, err
	}
	m, err := s.afterInsertIn(ctx, tx, by, id, p, a, stored, kind)
	m.covered = covered
	return m, err
}

// coveredBy is each active Request that named some of ask, in the order
// they were made, with what of ask it names.
func coveredBy(tree works.KeyTree, ask library.Picks, have picks.Have, sub picks.Result) []coverage {
	var out []coverage
	for _, n := range have.Active {
		if keys, ok := sub.Covered[n.Request]; ok {
			named := picks.Covering(tree, picks.Ask{Levels: ask.Levels, Items: ask.Items}, keys)
			out = append(out, coverage{ID: ID{UUID: n.Request}, Covers: picksOf(named, tree)})
		}
	}
	return out
}

// followables words each of covered as by would follow it, from snap. One
// deleted since leaves the list.
func followables(snap *snapshot, by identity.Account, covered []coverage) []Followable {
	out := make([]Followable, 0, len(covered))
	for _, c := range covered {
		r, ok := snap.rows[c.ID]
		if !ok {
			continue
		}
		f := Followable{ID: c.ID, Stage: r.Reading.Stage, Following: follows(r.stored, by.Profile().ID), Covers: c.Covers}
		if r.Requester != nil {
			f.Requester = &r.Requester.Name
		}
		out = append(out, f)
	}
	return out
}

// approvalFor is how a create is approved in tx, NotApproved for one that
// waits on an Admin. The first row that holds decides. A Member's use
// counts their auto-approved Requests of the type made since week.
func approvalFor(ctx context.Context, tx *storage.Tx[storage.Library], by identity.Account, a Asking, sub picks.Result, held *works.Summary, defaults Defaults, week time.Time) (Approval, error) {
	switch {
	case held != nil && sub.AllMonitored && (!a.Future || held.MonitorNew):
		return ByLibrary, nil
	case by.Profile().Admin:
		return ByOwn, nil
	}
	m, err := memberIn(ctx, tx, by.Profile().ID)
	if err != nil || !m.AutoApprove {
		return NotApproved, err
	}
	used, err := db.New(tx).CountAutoSince(ctx, db.CountAutoSinceParams{AccountID: by.Profile().ID, ContentType: a.Type, Since: storage.FromTime(week)})
	if err != nil || !m.LimitOf(a.Type, defaults).Allows(int(used)) {
		return NotApproved, err
	}
	return ByAuto, nil
}

// insertIn writes the Pending Request with the catalog's label and poster
// and its picks. It names the Work from the start when held.
func insertIn(ctx context.Context, tx *storage.Tx[storage.Library], by identity.Account, p library.Prepared, a Asking, stored Picks, held *works.Summary, now time.Time) (ID, error) {
	q := db.New(tx)
	id := ID{UUID: storage.NewUUID()}
	row := db.InsertRequestParams{
		ID: id, ContentType: a.Type, WorkKey: a.Key, Label: p.Label(), AccountID: by.Profile().ID,
		Future: a.Future, MadeAt: storage.FromTime(now),
	}
	if held != nil {
		row.WorkID = held.ID
	}
	if poster := p.Poster(); !poster.IsZero() {
		row.PosterSource, row.PosterPath = new(string(poster.Source)), &poster.Path
	}
	if note := a.Note.String(); note != "" {
		row.Note = &note
	}
	if err := q.InsertRequest(ctx, row); err != nil {
		return ID{}, err
	}
	for _, l := range stored.Levels {
		if err := q.InsertPick(ctx, db.InsertPickParams{RequestID: id, LevelKey: &l.Key, Label: l.Label}); err != nil {
			return ID{}, err
		}
	}
	for _, it := range stored.Items {
		pick := db.InsertPickParams{RequestID: id, ItemKey: &it.Key, Label: it.Label}
		if it.In != nil {
			pick.ParentKey, pick.ParentLabel = &it.In.Key, &it.In.Label
		}
		if err := q.InsertPick(ctx, pick); err != nil {
			return ID{}, err
		}
	}
	return id, nil
}

// afterInsertIn approves the Request it inserted by kind, or records it
// New. An approval ApproveIn refuses keeps the Request Pending and
// blocked, costing no limit.
func (s *Requests) afterInsertIn(ctx context.Context, tx *storage.Tx[storage.Library], by identity.Account, id ID, p library.Prepared, a Asking, stored Picks, kind Approval) (created, error) {
	m := created{request: id}
	record := func(row entry.Row[Facts], a actor) error {
		n, err := s.noticeIn(ctx, tx, row, id, a, window{})
		if err != nil {
			return err
		}
		return n.recordIn(ctx, tx, s.cfg.History)
	}
	switch kind {
	case NotApproved:
		return m, record(newRequest, member(by))
	case ByLibrary:
		if err := s.decideIn(ctx, tx, id, decided{Approval: ByLibrary}); err != nil {
			return m, err
		}
		return m, record(autoApproved, automatic(by.Profile().DisplayName))

	case ByAdmin, ByAuto, ByOwn:
	}
	ap, err := s.approveIn(ctx, tx, id, approving{
		Actor: actorOf(by, kind), Prep: p, Picks: stored, Future: a.Future, Search: true, Kind: kind,
	})
	if refused, ok := errors.AsType[*library.RefusedError](err); ok {
		if err := blockIn(ctx, tx, id, blockedOf[refused.Why]); err != nil {
			return m, err
		}
		return m, record(newRequest, member(by))
	}
	if err != nil {
		return m, err
	}
	m.approved = append(m.approved, ap)
	return m, nil
}

// actorOf is who approves by's own or auto-approved Request.
func actorOf(by identity.Account, kind Approval) actor {
	if admin, ok := by.AsAdmin(); ok && kind == ByOwn {
		return byAdmin(admin)
	}
	return automatic(by.Profile().DisplayName)
}

// blockedOf is the Blocked of each refusal a create's approval can meet.
// A create names no Profile, so it never meets RefusedNoProfile.
var blockedOf = map[library.Refusal]Blocked{
	library.RefusedTypeOff: BlockedTypeOff,
	library.RefusedNoRoot:  BlockedNoRoot,
}

func blockIn(ctx context.Context, tx *storage.Tx[storage.Library], id ID, b Blocked) error {
	return db.New(tx).Block(ctx, db.BlockParams{Blocked: &blockedColumn[b], ID: id})
}

// recordIn records row for Request id as it stands in tx, as by's.
func (s *Requests) recordIn(ctx context.Context, tx *storage.Tx[storage.Library], row entry.Row[Facts], id ID, by entry.Actor) error {
	n, err := s.noticeIn(ctx, tx, row, id, actor{entry: by}, window{})
	if err != nil {
		return err
	}
	return n.recordIn(ctx, tx, s.cfg.History)
}
