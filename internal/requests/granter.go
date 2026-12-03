package requests

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Granter takes a Signup link's request grant.
func (s *Requests) Granter() identity.Granter { return granter{s: s} }

type granter struct{ s *Requests }

func (g granter) requestable(t string) bool {
	return slices.Contains(g.s.cfg.Requestable, works.TypeID(t))
}

func (g granter) CheckGrants(_ context.Context, _ storage.Reader[storage.Library], gr identity.Grants) error {
	if gr.Requests == nil {
		return nil
	}
	for _, l := range gr.Requests.Limits {
		if !g.requestable(l.ContentType) {
			return &identity.NotGrantableError{Name: l.ContentType, Why: identity.RequestTypeUnknown}
		}
		if l.Weekly == nil {
			continue
		}
		if _, err := WeeklyOf(*l.Weekly); err != nil {
			return &identity.NotGrantableError{Name: g.noun(l.ContentType), Why: identity.RequestLimitOutOfRange}
		}
	}
	return nil
}

// noun is t's plural noun, or t itself once no Content Type has the id.
func (g granter) noun(t string) string {
	if d, ok := g.s.cfg.Works.Describe(works.TypeID(t)); ok {
		return d.Work.Many
	}
	return t
}

func (g granter) Describe(_ context.Context, _ storage.Reader[storage.Library], gr identity.Grants) (identity.Described, error) {
	if gr.Requests == nil {
		return identity.Described{}, nil
	}
	d := &identity.DescribedRequests{AutoApprove: gr.Requests.AutoApprove}
	for _, l := range gr.Requests.Limits {
		d.Limits = append(d.Limits, identity.DescribedLimit{
			ContentType: l.ContentType, Noun: g.noun(l.ContentType), Weekly: l.Weekly, Present: g.requestable(l.ContentType),
		})
	}
	return identity.Described{Requests: d}, nil
}

// Redeemed stores the grant as the new Account's request settings. A
// limit of a type Members can no longer request is left out.
func (g granter) Redeemed(ctx context.Context, tx *storage.Tx[storage.Library], rd identity.Redemption) (func(context.Context), error) {
	gr := rd.Grants.Requests
	if gr == nil {
		return func(context.Context) {}, nil
	}
	limits := map[string]*int{}
	for _, l := range gr.Limits {
		if !g.requestable(l.ContentType) {
			continue
		}
		if l.Weekly != nil {
			if _, err := WeeklyOf(*l.Weekly); err != nil {
				return nil, err
			}
		}
		limits[l.ContentType] = l.Weekly
	}
	stored, err := json.Marshal(limits)
	if err != nil {
		return nil, fmt.Errorf("encode the Member's limits: %w", err)
	}
	err = db.New(tx).RedeemMember(ctx, db.RedeemMemberParams{AccountID: rd.Account, AutoApprove: gr.AutoApprove, Limits: string(stored)})
	return func(context.Context) {}, err
}

// Preview answers what a Signup link shows before the Account exists.
func (g granter) Preview(context.Context, storage.Reader[storage.Library]) (identity.LinkPreview, error) {
	return identity.LinkPreview{}, nil
}

func (g granter) Leaving(context.Context, identity.AccountID) (func(), error) { return func() {}, nil }
