package requests

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

func (s *Requests) Deny(ctx context.Context, by identity.Admin, id ID, r Reason) error {
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return s.denyIn(ctx, tx, byAdmin(by), id, r)
	})
	if err != nil {
		return err
	}
	return s.settleNow(ctx, touch{requests: []ID{id}})
}

func (s *Requests) Delete(ctx context.Context, by identity.Admin, id ID) error {
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return s.adminDeleteIn(ctx, tx, byAdmin(by), id)
	})
	if err != nil {
		return err
	}
	return s.settleNow(ctx, touch{requests: []ID{id}})
}

func (s *Requests) denyIn(ctx context.Context, tx *storage.Tx[storage.Library], by actor, id ID, r Reason) error {
	if _, err := pendingIn(ctx, tx, id); err != nil {
		return err
	}
	if err := s.decideIn(ctx, tx, id, decided{By: by.account, Reason: &r}); err != nil {
		return err
	}
	f, err := factsIn(ctx, tx, id)
	if err != nil {
		return err
	}
	return requestDenied.Record(ctx, tx, s.cfg.History, f.by(by))
}

// adminDeleteIn deletes Request id, whatever its decision, with its picks
// and Watchers, and records it.
func (s *Requests) adminDeleteIn(ctx context.Context, tx *storage.Tx[storage.Library], by actor, id ID) error {
	f, err := factsIn(ctx, tx, id)
	if err != nil {
		return err
	}
	if err := db.New(tx).DeleteRequest(ctx, id); err != nil {
		return err
	}
	return requestDeleted.Record(ctx, tx, s.cfg.History, f.by(by))
}

// decided is a Pending Request's decision: approved as Approval, or denied
// when Approval is NotApproved.
type decided struct {
	Approval Approval
	// By is the deciding Admin's Account, nil for the API key and an
	// automatic approval.
	By *identity.AccountID
	// Work is the approved Work, zero to keep the stored one.
	Work   works.WorkID
	Reason *Reason
}

// decideIn stores d on Request id, clearing blocked.
func (s *Requests) decideIn(ctx context.Context, tx *storage.Tx[storage.Library], id ID, d decided) error {
	p := db.DecideParams{ID: id, Decision: decisionColumn[Denied], DecidedAt: storage.FromTime(s.cfg.Clock()), WorkID: d.Work}
	if d.Approval != NotApproved {
		word := approvalColumn[d.Approval]
		p.Decision, p.Approval = decisionColumn[Approved], &word
	}
	if d.By != nil {
		p.DecidedBy = *d.By
	}
	if d.Reason != nil {
		reason := d.Reason.String()
		p.Reason = &reason
	}
	return db.New(tx).Decide(ctx, p)
}

// rowIn is Request id as stored in r, ErrNotFound when there is none.
func rowIn(ctx context.Context, r storage.Reader[storage.Library], id ID) (stored, error) {
	st, _, err := readIn(ctx, r, id)
	return st, err
}

// pendingIn is rowIn, *NotPendingError unless the Request is Pending.
func pendingIn(ctx context.Context, r storage.Reader[storage.Library], id ID) (stored, error) {
	st, err := rowIn(ctx, r, id)
	if err == nil && st.Decision != Pending {
		return stored{}, &NotPendingError{Decision: st.Decision}
	}
	return st, err
}

func readIn(ctx context.Context, r storage.Reader[storage.Library], id ID) (stored, map[identity.AccountID]identity.Contacted, error) {
	rows, err := loadStored(ctx, r, false, []ID{id})
	switch {
	case err != nil:
		return stored{}, nil, err
	case len(rows) == 0:
		return stored{}, nil, ErrNotFound
	}
	all, names, err := storedOf(ctx, r, rows)
	if err != nil {
		return stored{}, nil, err
	}
	return all[0], names, nil
}

// factsIn is what History tells of Request id as r holds it now.
func factsIn(ctx context.Context, r storage.Reader[storage.Library], id ID) (Facts, error) {
	st, names, err := readIn(ctx, r, id)
	if err != nil {
		return Facts{}, err
	}
	f := Facts{Request: st.ID, Type: st.Type, Work: st.Work, Label: st.Label, Picks: st.Picks.all(), Reason: st.Reason.String()}
	if st.Requester != nil {
		name := names[*st.Requester].Name
		f.Requester = &name
	}
	return f, nil
}

// removing is f with the picks an approval left out.
func (f Facts) removing(p Picks) Facts {
	if !p.Whole() {
		f.Removed = p.all()
	}
	return f
}

func (f Facts) by(a actor) Facts {
	f.By = a.entry
	return f
}

// all is every pick, levels first.
func (p Picks) all() []Pick { return slices.Concat([]Pick{}, p.Levels, p.Items) }
