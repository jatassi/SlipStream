package requests

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

// passOn is what the pass-on rule does to a Request with no requester:
// To becomes its requester, or with Delete it goes.
type passOn struct {
	To     identity.AccountID
	Delete bool
}

// passOnOf is the pass-on rule over r as stored: a Request with no
// requester passes to its earliest Watcher, and a Pending one with none
// goes. Any other stays, with no requester as Former Member.
func passOnOf(r stored) (passOn, bool) {
	switch {
	case r.RequesterID != nil:
	case len(r.Watchers) > 0:
		return passOn{To: r.Watchers[0].Account}, true
	case r.Decision == Pending:
		return passOn{Delete: true}, true
	}
	return passOn{}, false
}

// passOnIn applies the pass-on rule to id as tx holds it.
func (s *Requests) passOnIn(ctx context.Context, tx *storage.Tx[storage.Library], id ID) error {
	row, err := rowIn(ctx, tx, id)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	p, ok := passOnOf(row)
	switch {
	case !ok:
		return nil
	case p.Delete:
		return s.deleteIn(ctx, tx, row, bySlipStream)
	}
	return s.passIn(ctx, tx, row, p.To, bySlipStream)
}
