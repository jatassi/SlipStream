package requests

import (
	"context"
	"errors"
	"slices"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type Search uint8

const (
	SearchNow Search = iota
	SearchByHand
)

type Choices struct {
	// Picks nil keeps every pick.
	Picks   *library.Picks
	Future  *bool
	Profile *targets.ProfileID
	Root    *roots.ID
	// Reason is optional: 1 to 200 characters when present.
	Reason *Reason
	Search Search
}

func (c Choices) FutureOr(stored bool) bool {
	if c.Future == nil {
		return stored
	}
	return *c.Future
}

var (
	// ErrNotNew is a Profile or root chosen for a Work already in the
	// library, which keeps its own.
	ErrNotNew = errors.New("the Work is already in the library, so it keeps its Profile and root")
	// ErrEmptyTrim is a trim that keeps none of the Request's picks, which
	// would ask for the whole Work.
	ErrEmptyTrim = errors.New("an approval keeps at least one of the Request's picks")
)

// ApproveResult is an approved Request, its Work, and the released Items
// its approval monitored, which Manual search can look for.
type ApproveResult struct {
	Request Row
	Work    works.WorkID
	Items   []works.ItemID
}

func (s *Requests) Approve(ctx context.Context, by identity.Admin, id ID, c Choices) (ApproveResult, error) {
	var row stored
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		row, err = pendingIn(ctx, r, id)
		return err
	})
	if err != nil {
		return ApproveResult{}, err
	}
	p, err := s.prepare(ctx, row.Type, row.Key)
	if err != nil {
		return ApproveResult{}, err
	}
	var ap library.Approved
	err = s.preparedWrite(ctx, row.Type, row.Key, p, func(ctx context.Context, tx *storage.Tx[storage.Library], p library.Prepared) error {
		var err error
		ap, err = s.approveOneIn(ctx, tx, byAdmin(by), id, p, c)
		return err
	})
	if err != nil {
		return ApproveResult{}, err
	}
	s.cfg.Composer.Settled(ctx, ap)
	if err := s.settleNow(ctx, touch{requests: []ID{id}, works: []works.WorkID{ap.Work.ID}}); err != nil {
		return ApproveResult{}, err
	}
	var ready map[works.WorkID]files.WorkReadiness
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		ready, err = s.cfg.Files.Readiness(ctx, r, works.Only([]works.WorkID{ap.Work.ID}))
		return err
	})
	if err != nil {
		return ApproveResult{}, err
	}
	released := slices.DeleteFunc(ap.Items, func(it works.ItemID) bool { return !ready[ap.Work.ID].Items[it].Released })
	return ApproveResult{Request: *s.snap().rows[id], Work: ap.Work.ID, Items: released}, nil
}

// approveOneIn is one Request's approval by an Admin in tx. It re-reads
// the Request, so a second press answers *NotPendingError.
func (s *Requests) approveOneIn(ctx context.Context, tx *storage.Tx[storage.Library], by actor, id ID, p library.Prepared, c Choices) (library.Approved, error) {
	row, err := pendingIn(ctx, tx, id)
	if err != nil {
		return library.Approved{}, err
	}
	kept, removed, err := row.Picks.Trim(c.Picks)
	switch {
	case err != nil:
		return library.Approved{}, err
	case kept.Whole() && !row.Picks.Whole():
		return library.Approved{}, ErrEmptyTrim
	}
	if c.Profile != nil || c.Root != nil {
		_, held, err := works.SummaryByKeyIn(ctx, tx, row.Type, row.Key)
		switch {
		case err != nil:
			return library.Approved{}, err
		case held:
			return library.Approved{}, ErrNotNew
		}
	}
	if err := dropPicksIn(ctx, tx, id, removed); err != nil {
		return library.Approved{}, err
	}
	return s.approveIn(ctx, tx, id, approving{
		Actor: by, Prep: p, Picks: kept, Removed: removed, Reason: c.Reason,
		Future: c.FutureOr(row.Future), Profile: c.Profile, Root: c.Root, Search: c.Search == SearchNow, Kind: ByAdmin,
	})
}

// approving is one approval as approveIn runs it.
type approving struct {
	Actor   actor
	Prep    library.Prepared
	Picks   Picks
	Removed Picks
	Reason  *Reason
	Future  bool
	Profile *targets.ProfileID
	Root    *roots.ID
	Search  bool
	Kind    Approval
}

// approveIn is every approval's one body: library.ApproveIn, the
// decision and its History, in the caller's Write. A *library.RefusedError
// leaves tx untouched.
func (s *Requests) approveIn(ctx context.Context, tx *storage.Tx[storage.Library], id ID, a approving) (library.Approved, error) {
	ap, err := s.cfg.Composer.ApproveIn(ctx, tx, a.Actor.lib, a.Prep, library.Approval{
		Picks: a.Picks.Within(), Future: a.Future, Profile: a.Profile, Root: a.Root, Search: a.Search,
	})
	if err != nil {
		return library.Approved{}, err
	}
	if err := s.decideIn(ctx, tx, id, decided{Approval: a.Kind, By: a.Actor.account, Work: ap.Work.ID, Reason: a.Reason}); err != nil {
		return library.Approved{}, err
	}
	row := requestApproved
	if a.Kind == ByAuto {
		row = autoApproved
	}
	n, err := s.noticeIn(ctx, tx, row, id, a.Actor, window{})
	if err != nil {
		return library.Approved{}, err
	}
	return ap, n.removing(a.Removed.all()).recordIn(ctx, tx, s.cfg.History)
}

// dropPicksIn deletes the picks an Admin's trim removed.
func dropPicksIn(ctx context.Context, tx *storage.Tx[storage.Library], id ID, removed Picks) error {
	if removed.Whole() {
		return nil
	}
	return db.New(tx).DeletePicks(ctx, db.DeletePicksParams{RequestID: id, LevelKeys: keysOf(removed.Levels), ItemKeys: keysOf(removed.Items)})
}

func keysOf(ps []Pick) []*works.Key {
	out := make([]*works.Key, len(ps))
	for i := range ps {
		out[i] = &ps[i].Key
	}
	return out
}

// prepare is library.Prepare, a type turned off reading as the refusal
// an approval of it gives.
func (s *Requests) prepare(ctx context.Context, t works.TypeID, key works.Key) (library.Prepared, error) {
	p, err := s.cfg.Composer.Prepare(ctx, t, key)
	if errors.Is(err, works.ErrTypeOff) {
		return library.Prepared{}, &library.RefusedError{Why: library.RefusedTypeOff}
	}
	return p, err
}

// preparedWrite runs fn with p in one Write. When the Work left the
// library after p was prepared, it prepares key once more and runs the
// Write again.
func (s *Requests) preparedWrite(ctx context.Context, t works.TypeID, key works.Key, p library.Prepared, fn func(context.Context, *storage.Tx[storage.Library], library.Prepared) error) error {
	write := func() error {
		return s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error { return fn(ctx, tx, p) })
	}
	err := write()
	if !errors.Is(err, works.ErrNotPrepared) {
		return err
	}
	if p, err = s.prepare(ctx, t, key); err != nil {
		return err
	}
	return write()
}

// actor is who decides, in the forms library and History take.
type actor struct {
	lib     library.Actor
	entry   entry.Actor
	account *identity.AccountID
	// admin: an Admin or the API key acted.
	admin bool
}

func byAdmin(by identity.Admin) actor {
	a := actor{lib: library.ByAdmin(by), entry: entry.Actor{APIKey: true}, admin: true}
	if acc, ok := by.Account(); ok {
		a.entry = entry.Actor{Name: acc.Profile().DisplayName}
	}
	a.account = a.lib.Account()
	return a
}

// automatic is an automatic approval for the Member named member.
func automatic(member string) actor {
	return actor{lib: library.Automatic(member), entry: entry.Actor{For: member}}
}

// member is a Member's own action on their Request.
func member(by identity.Account) actor {
	id := by.Profile().ID
	return actor{entry: entry.Actor{Name: by.Profile().DisplayName}, account: &id}
}

// byLoop is what the loop passes on and deletes on its own.
var byLoop = actor{entry: bySlipStream}
