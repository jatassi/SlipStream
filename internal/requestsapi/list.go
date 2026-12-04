package requestsapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

var views = map[string]requests.View{"pending": requests.ViewPending, "in-progress": requests.ViewInProgress, "available": requests.ViewAvailable, "denied": requests.ViewDenied}

var sorts = map[string]requests.Sort{"newest": requests.SortNewest, "recently-available": requests.SortRecentlyAvailable, "title": requests.SortTitle}

var staleCursor = api.Invalid.Fields(api.FieldError{Location: "query.cursor", Message: "This list changed. Load it again from the first page."})

func listRequests(n Owner) func(context.Context, identity.Admin, *listInput) (*adminPageOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *listInput) (*adminPageOutput, error) {
		q := requests.Query{View: views[in.View], Type: works.TypeID(in.ContentType), Cursor: in.Cursor}
		if in.Account != "" {
			u, err := storage.ParseUUID(in.Account)
			if err != nil {
				return nil, api.Invalid.Fields(api.FieldError{Location: "query.account", Message: "Send an Account's id."})
			}
			q.Account = &identity.AccountID{UUID: u}
		}
		p, err := owned(n).List(ctx, by, q)
		if errors.Is(err, requests.ErrStaleCursor) {
			return nil, staleCursor
		}
		if err != nil {
			return nil, answer(err)
		}
		m := minted(n)
		c := p.Counts
		out := adminPage{
			Rows: make([]AdminRequest, len(p.Rows)), Next: p.Next,
			Counts: viewCounts{Pending: c.Pending, InProgress: c.InProgress, Available: c.Available, Denied: c.Denied, Delayed: c.Delayed},
		}
		for i, r := range p.Rows {
			out.Rows[i] = adminRequestOf(m, r)
		}
		return &adminPageOutput{Body: out}, nil
	}
}

func listMyRequests(n Owner) func(context.Context, identity.Account, *memberListInput) (*memberPageOutput, error) {
	return func(ctx context.Context, by identity.Account, in *memberListInput) (*memberPageOutput, error) {
		q := requests.MemberQuery{
			View: views[in.View], Sort: sorts[in.Sort],
			Type: works.TypeID(in.ContentType), Cursor: in.Cursor,
		}
		if in.Scope == "all" {
			q.Scope = requests.ScopeAll
		}
		p, err := owned(n).Mine(ctx, by, q)
		if errors.Is(err, requests.ErrStaleCursor) {
			return nil, staleCursor
		}
		if err != nil {
			return nil, answer(err)
		}
		m := minted(n)
		out := memberPage{Rows: make([]memberRequest, len(p.Rows)), Next: p.Next}
		if c := p.Counts; c != nil {
			out.Counts = api.Some(memberCounts{Pending: c.Pending, InProgress: c.InProgress, Available: c.Available, Denied: c.Denied})
		}
		for i, s := range p.Rows {
			out.Rows[i] = memberRequestOf(m, s)
		}
		return &memberPageOutput{Body: out}, nil
	}
}

func listRequestUsage(n Owner) func(context.Context, identity.Admin, *struct{}) (*usageOutput, error) {
	return func(ctx context.Context, by identity.Admin, _ *struct{}) (*usageOutput, error) {
		us, err := owned(n).Usage(ctx, by)
		if err != nil {
			return nil, answer(err)
		}
		out := usage{Accounts: make([]accountUse, len(us))}
		for i, u := range us {
			a := accountUse{AccountID: u.Account.String(), Total: u.Total, Types: make([]typeCount, len(u.Types))}
			for j, t := range u.Types {
				a.Types[j] = typeCount{ContentType: string(t.Type), Used: t.Used}
			}
			out.Accounts[i] = a
		}
		return &usageOutput{Body: out}, nil
	}
}
