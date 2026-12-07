package requests

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/requests/internal/picks"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// NewRequest is a Request an Intake brings in, decided as it stood.
type NewRequest struct {
	Type  works.TypeID
	Key   works.Key
	Label string
	// Poster is zero for none.
	Poster artwork.Ref
	// Requester is nil for a Former Member.
	Requester *identity.AccountID
	Future    bool
	MadeAt    time.Time
	Decision  Decision
	// Approval is NotApproved unless Decision is Approved.
	Approval Approval
	// DecidedBy is nil for none. DecidedAt is zero while Pending.
	DecidedBy *identity.AccountID
	DecidedAt time.Time
	// Reason is a Denied Request's.
	Reason Reason
	// AvailableAt is when it was ready to watch, zero for not yet. It
	// records no History.
	AvailableAt time.Time
	Picks       Picks
	Watchers    []NewWatcher
}

type NewWatcher struct {
	Account identity.AccountID
	At      time.Time
}

// BringInIn writes n in tx, naming its Work when the library holds it.
// An approved Request Delayed already gets delayed_at with no History.
// Call SettleAll once the Write commits.
func (s *Requests) BringInIn(ctx context.Context, tx *storage.Tx[storage.Library], n NewRequest) (ID, error) {
	q := db.New(tx)
	id := ID{UUID: storage.NewUUID()}
	row := db.BringInRequestParams{
		ID: id, ContentType: n.Type, WorkKey: n.Key, Label: n.Label, Future: n.Future, MadeAt: storage.FromTime(n.MadeAt),
		Decision: decisionColumn[n.Decision], DecidedAt: storage.FromTime(n.DecidedAt), AvailableAt: storage.FromTime(n.AvailableAt),
	}
	held, ok, err := works.SummaryByKeyIn(ctx, tx, n.Type, n.Key)
	if err != nil {
		return ID{}, err
	}
	if ok {
		row.WorkID = held.ID
	}
	if !n.Poster.IsZero() {
		row.PosterSource, row.PosterPath = new(string(n.Poster.Source)), &n.Poster.Path
	}
	if n.Requester != nil {
		row.AccountID = *n.Requester
	}
	if n.Approval != NotApproved {
		row.Approval = &approvalColumn[n.Approval]
	}
	if n.DecidedBy != nil {
		row.DecidedBy = *n.DecidedBy
	}
	if r := n.Reason.String(); r != "" {
		row.Reason = &r
	}
	if err := q.BringInRequest(ctx, row); err != nil {
		return ID{}, err
	}
	if err := insertPicksIn(ctx, q, id, n.Picks); err != nil {
		return ID{}, err
	}
	for _, w := range n.Watchers {
		if err := q.InsertWatcher(ctx, db.InsertWatcherParams{RequestID: id, AccountID: w.Account, WatchedAt: storage.FromTime(w.At)}); err != nil {
			return ID{}, err
		}
	}
	return id, s.delayedIn(ctx, tx, q, id)
}

// delayedIn sets delayed_at on Request id when it reads Delayed in tx.
func (s *Requests) delayedIn(ctx context.Context, tx *storage.Tx[storage.Library], q *db.Queries, id ID) error {
	read, err := settingsIn(ctx, tx)
	if err != nil {
		return err
	}
	in, err := s.derive(ctx, tx, s.snap(), touch{requests: []ID{id}}, read.DelayedAfter)
	if err != nil || in.rows[0].Reading.Delayed == 0 {
		return err
	}
	_, err = q.MarkDelayed(ctx, db.MarkDelayedParams{At: storage.FromTime(s.cfg.Clock()), ID: id})
	return err
}

// BringInMemberIn stores m as brought-in Member a's request settings in
// tx: ErrLimitNotRequestable for a type Members can't request, and
// ErrAdminAccount for an Admin.
func (s *Requests) BringInMemberIn(ctx context.Context, tx *storage.Tx[storage.Library], a identity.AccountID, m Member) error {
	return s.setMemberIn(ctx, tx, a, m)
}

// SetDefaultLimitIn stores l as type t's default limit in tx.
func SetDefaultLimitIn(ctx context.Context, tx *storage.Tx[storage.Library], t works.TypeID, l Limit) error {
	p := db.SetDefaultLimitParams{ContentType: t}
	if n, ok := l.Weekly(); ok {
		p.Weekly = new(int64(n))
	}
	return db.New(tx).SetDefaultLimit(ctx, p)
}

// SetOpenIn stores Take Requests in tx.
func SetOpenIn(ctx context.Context, tx *storage.Tx[storage.Library], on bool) error {
	var n int64
	if on {
		n = 1
	}
	return db.New(tx).SetOpen(ctx, &n)
}

// SetSearchesIn stores Member searches a minute in tx, refusing a count
// outside its range.
func SetSearchesIn(ctx context.Context, tx *storage.Tx[storage.Library], n int) error {
	v, err := Searches.Parse(new(int64(n)))
	if err != nil {
		return err
	}
	return db.New(tx).SetSearchesAMinute(ctx, v.Override())
}

// SettleAll re-derives every Request, as after a bring-in's Write.
func (s *Requests) SettleAll(ctx context.Context) error {
	return s.settleNow(ctx, touch{all: true})
}

// BroughtInEmail is the switches a brought-in Account's built-in Email
// has on: Denied and Ready to watch.
func BroughtInEmail() []entry.Kind { return []entry.Kind{requestDenied.Kind, readyToWatch.Kind} }

// BroughtInSwitches is the switches a brought-in Member connection has on:
// Approved, Denied and Ready to watch as its source had them, and Removed
// by an Admin and Passed to you.
func BroughtInSwitches(approved, denied, ready bool) []entry.Kind {
	out := []entry.Kind{requestDeleted.Kind, passedOn.Kind}
	for _, s := range []struct {
		on   bool
		kind entry.Kind
	}{{approved, requestApproved.Kind}, {denied, requestDenied.Kind}, {ready, readyToWatch.Kind}} {
		if s.on {
			out = append(out, s.kind)
		}
	}
	return out
}

// PicksIn is p worded from tree, the record it was picked from: each key's
// label, and each Item key's level.
func PicksIn(p library.Picks, tree works.KeyTree) Picks {
	return picksOf(picks.Ask{Levels: p.Levels, Items: p.Items}, tree)
}
