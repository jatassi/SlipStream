package requests

import (
	"context"
	"errors"

	"golang.org/x/sync/errgroup"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type OutcomeKind uint8

const (
	OutcomeApproved OutcomeKind = iota + 1
	OutcomeDenied
	OutcomeDeleted
	OutcomeNotPending
	OutcomeNotFound
	OutcomeTypeOff
	OutcomeNoRoot
	OutcomeCatalogUnreachable
)

// Outcome is one Request's part of a batch.
type Outcome struct {
	ID ID
	Is OutcomeKind
}

// prepares is how many Works ApproveMany fetches from their catalogs at
// once.
const prepares = 4

// ApproveMany approves each of ids with every pick and the defaults, one
// Write per Request after one Prepare per Work, so a catalog failure costs
// only that Work's Requests and a refusal only its own.
func (s *Requests) ApproveMany(ctx context.Context, by identity.Admin, ids []ID) ([]Outcome, error) {
	var rows []stored
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		read, err := loadStored(ctx, r, false, ids)
		if err != nil {
			return err
		}
		rows, _, err = storedOf(ctx, r, read)
		return err
	})
	if err != nil {
		return nil, err
	}
	byID := make(map[ID]stored, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	keys := s.prepareEach(ctx, rows)
	out := make([]Outcome, len(ids))
	var approved []library.Approved
	a := byAdmin(by)
	for i, id := range ids {
		row, ok := byID[id]
		var err error
		switch {
		case !ok:
			err = ErrNotFound
		case row.Decision != Pending:
			err = &NotPendingError{Decision: row.Decision}
		default:
			p := keys[workKey{row.Type, row.Key}]
			if err = p.err; err == nil {
				err = s.preparedWrite(ctx, row.Type, row.Key, p.p, func(ctx context.Context, tx *storage.Tx[storage.Library], p library.Prepared) error {
					ap, err := s.approveOneIn(ctx, tx, a, id, p, Choices{})
					if err == nil {
						approved = append(approved, ap)
					}
					return err
				})
			}
		}
		is, err := outcomeOf(err, OutcomeApproved)
		if err != nil {
			return nil, err
		}
		out[i] = Outcome{ID: id, Is: is}
	}
	s.cfg.Composer.Settled(ctx, approved...)
	touched := touch{requests: ids}
	for _, ap := range approved {
		touched.works = append(touched.works, ap.Work.ID)
	}
	return out, s.settleNow(ctx, touched)
}

// workKey is a Work by its catalog key.
type workKey struct {
	t   works.TypeID
	key works.Key
}

type preparedWork struct {
	p   library.Prepared
	err error
}

// prepareEach prepares the Work of each Pending row once, prepares at a
// time.
func (s *Requests) prepareEach(ctx context.Context, rows []stored) map[workKey]*preparedWork {
	keys := map[workKey]*preparedWork{}
	for _, row := range rows {
		if row.Decision == Pending {
			keys[workKey{row.Type, row.Key}] = &preparedWork{}
		}
	}
	var g errgroup.Group
	g.SetLimit(prepares)
	for k, p := range keys {
		g.Go(func() error {
			p.p, p.err = s.prepare(ctx, k.t, k.key)
			return nil
		})
	}
	_ = g.Wait()
	return keys
}

// DenyMany denies each of ids with one reason in one Write.
func (s *Requests) DenyMany(ctx context.Context, by identity.Admin, ids []ID, reason Reason) ([]Outcome, error) {
	a := byAdmin(by)
	return s.inOneWrite(ctx, ids, OutcomeDenied, func(ctx context.Context, tx *storage.Tx[storage.Library], id ID) error {
		return s.denyIn(ctx, tx, a, id, reason)
	})
}

// DeleteMany deletes each of ids in one Write.
func (s *Requests) DeleteMany(ctx context.Context, by identity.Admin, ids []ID) ([]Outcome, error) {
	a := byAdmin(by)
	return s.inOneWrite(ctx, ids, OutcomeDeleted, func(ctx context.Context, tx *storage.Tx[storage.Library], id ID) error {
		return s.adminDeleteIn(ctx, tx, a, id)
	})
}

// inOneWrite runs each of ids through one in a single Write, answering
// done for each that went through. An error no outcome words rolls the
// batch back.
func (s *Requests) inOneWrite(ctx context.Context, ids []ID, done OutcomeKind, one func(context.Context, *storage.Tx[storage.Library], ID) error) ([]Outcome, error) {
	out := make([]Outcome, len(ids))
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for i, id := range ids {
			is, err := outcomeOf(one(ctx, tx, id), done)
			if err != nil {
				return err
			}
			out[i] = Outcome{ID: id, Is: is}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, s.settleNow(ctx, touch{requests: ids})
}

// catalogErrors are the Prepare failures a batch answers as
// catalog_unreachable: the catalog couldn't give the Work.
var catalogErrors = []error{works.ErrUnavailable, works.ErrRefused, works.ErrNotFound, works.ErrInvalid, works.ErrNotOnSource}

// outcomeOf words err as one batch outcome, done when it is nil. Any
// other error is the batch's.
func outcomeOf(err error, done OutcomeKind) (OutcomeKind, error) {
	if err == nil {
		return done, nil
	}
	if _, ok := errors.AsType[*NotPendingError](err); ok {
		return OutcomeNotPending, nil
	}
	if r, ok := errors.AsType[*library.RefusedError](err); ok {
		switch r.Why {
		case library.RefusedTypeOff:
			return OutcomeTypeOff, nil
		case library.RefusedNoRoot:
			return OutcomeNoRoot, nil
		case library.RefusedNoProfile:
		}
		return 0, err
	}
	if errors.Is(err, ErrNotFound) {
		return OutcomeNotFound, nil
	}
	for _, c := range catalogErrors {
		if errors.Is(err, c) {
			return OutcomeCatalogUnreachable, nil
		}
	}
	return 0, err
}
