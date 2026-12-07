package requests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// ErrLimitNotRequestable is a Member's limit for a Content Type Members
// can't request.
var ErrLimitNotRequestable = errors.New("a Member's limit names a kind of media Members can't request")

// MemberUse is one Account's request settings with this week's use.
type MemberUse struct {
	AutoApprove bool
	Types       []MemberLimit
}

type MemberLimit struct {
	Type  works.TypeID
	Noun  works.Noun
	Used  int
	Limit Limit
	// Override is the Account's own limit, nil when it uses the default.
	Override *Limit
	Default  Limit
}

// MemberOf is Member a's request settings and this week's use of each
// requestable type: identity.ErrNoAccount, or ErrAdminAccount for an
// Admin, whose Requests never wait.
func (s *Requests) MemberOf(ctx context.Context, _ identity.Admin, a identity.AccountID) (MemberUse, error) {
	var out MemberUse
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		out, err = s.useIn(ctx, r, a)
		return err
	})
	return out, err
}

// SetMember stores m as Member a's request settings, a type m leaves out
// using the default: ErrLimitNotRequestable for a type Members can't request.
func (s *Requests) SetMember(ctx context.Context, _ identity.Admin, a identity.AccountID, m Member) (MemberUse, error) {
	var out MemberUse
	err := s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := s.setMemberIn(ctx, tx, a, m); err != nil {
			return err
		}
		var err error
		out, err = s.useIn(ctx, tx, a)
		return err
	})
	if err != nil {
		return MemberUse{}, err
	}
	s.cfg.Changed.Publish(ctx, Changed{})
	s.cfg.Mine.Publish(ctx, a.UUID, MyChanged{})
	return out, nil
}

func (s *Requests) setMemberIn(ctx context.Context, tx *storage.Tx[storage.Library], a identity.AccountID, m Member) error {
	stored := make(map[works.TypeID]*int, len(m.Limits))
	for t, l := range m.Limits {
		if !slices.Contains(s.cfg.Requestable, t) {
			return ErrLimitNotRequestable
		}
		var weekly *int
		if n, ok := l.Weekly(); ok {
			weekly = &n
		}
		stored[t] = weekly
	}
	limits, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("encode the Member's limits: %w", err)
	}
	if err := memberAccountIn(ctx, tx, a); err != nil {
		return err
	}
	return db.New(tx).UpsertMember(ctx, db.UpsertMemberParams{AccountID: a, AutoApprove: m.AutoApprove, Limits: string(limits)})
}

func (s *Requests) useIn(ctx context.Context, r storage.Reader[storage.Library], a identity.AccountID) (MemberUse, error) {
	if err := memberAccountIn(ctx, r, a); err != nil {
		return MemberUse{}, err
	}
	m, err := memberIn(ctx, r, a)
	if err != nil {
		return MemberUse{}, err
	}
	defaults, err := defaultLimitsIn(ctx, r)
	if err != nil {
		return MemberUse{}, err
	}
	since, _ := WeekOf(s.cfg.Clock(), s.cfg.Zone())
	q := db.New(r)
	out := MemberUse{AutoApprove: m.AutoApprove, Types: make([]MemberLimit, len(s.cfg.Requestable))}
	for i, t := range s.cfg.Requestable {
		used, err := q.CountAutoSince(ctx, db.CountAutoSinceParams{AccountID: a, ContentType: t, Since: storage.FromTime(since)})
		if err != nil {
			return MemberUse{}, err
		}
		d, _ := s.cfg.Works.Describe(t)
		ml := MemberLimit{Type: t, Noun: d.Work, Used: int(used), Limit: m.LimitOf(t, defaults), Default: Member{}.LimitOf(t, defaults)}
		if l, ok := m.Limits[t]; ok {
			ml.Override = &l
		}
		out.Types[i] = ml
	}
	return out, nil
}

// memberAccountIn refuses an Account that isn't a Member's.
func memberAccountIn(ctx context.Context, r storage.Reader[storage.Library], a identity.AccountID) error {
	c, err := identity.Contact(ctx, r, a)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return identity.ErrNoAccount
	case err != nil:
		return err
	case c.Admin:
		return ErrAdminAccount
	}
	return nil
}

// memberIn is Account a's request settings, the zero Member when it has
// none stored.
func memberIn(ctx context.Context, r storage.Reader[storage.Library], a identity.AccountID) (Member, error) {
	row, err := db.New(r).GetMember(ctx, a)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return Member{}, nil
	case err != nil:
		return Member{}, err
	}
	var weekly map[works.TypeID]*int64
	if err := json.Unmarshal([]byte(row.Limits), &weekly); err != nil {
		return Member{}, fmt.Errorf("read the request limits of Account %s: %w", a, err)
	}
	m := Member{AutoApprove: row.AutoApprove, Limits: make(map[works.TypeID]Limit, len(weekly))}
	for t, n := range weekly {
		if m.Limits[t], err = limitOf(n); err != nil {
			return Member{}, err
		}
	}
	return m, nil
}

// defaultLimitsIn is the stored default limit of each type that has one.
func defaultLimitsIn(ctx context.Context, r storage.Reader[storage.Library]) (Defaults, error) {
	rows, err := db.New(r).ListDefaultLimits(ctx)
	if err != nil {
		return nil, err
	}
	out := make(Defaults, len(rows))
	for _, row := range rows {
		if out[row.ContentType], err = limitOf(row.Weekly); err != nil {
			return nil, err
		}
	}
	return out, nil
}
