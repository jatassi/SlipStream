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

func getMemberRequests(n Owner) func(context.Context, identity.Admin, *accountInput) (*memberRequestsOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *accountInput) (*memberRequestsOutput, error) {
		id, err := accountOf(in.ID)
		if err != nil {
			return nil, err
		}
		return memberAnswer(owned(n).MemberOf(ctx, by, id))
	}
}

func updateMemberRequests(n Owner) func(context.Context, identity.Admin, *memberRequestsInput) (*memberRequestsOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *memberRequestsInput) (*memberRequestsOutput, error) {
		id, err := accountOf(in.ID)
		if err != nil {
			return nil, err
		}
		m := requests.Member{AutoApprove: in.Body.AutoApprove, Limits: map[works.TypeID]requests.Limit{}}
		for _, l := range in.Body.Limits {
			limit := requests.NoLimit()
			if l.Weekly != nil {
				if limit, err = requests.WeeklyOf(*l.Weekly); err != nil {
					return nil, answer(err)
				}
			}
			m.Limits[works.TypeID(l.ContentType)] = limit
		}
		return memberAnswer(owned(n).SetMember(ctx, by, id, m))
	}
}

func accountOf(s string) (identity.AccountID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return identity.AccountID{}, accountNotFound
	}
	return identity.AccountID{UUID: u}, nil
}

func memberAnswer(use requests.MemberUse, err error) (*memberRequestsOutput, error) {
	if errors.Is(err, identity.ErrNoAccount) {
		return nil, accountNotFound
	}
	if err != nil {
		return nil, answer(err)
	}
	out := memberRequests{AutoApprove: use.AutoApprove, Types: make([]memberLimit, len(use.Types))}
	for i, t := range use.Types {
		out.Types[i] = memberLimit{
			ContentType: string(t.Type), Noun: noun{One: t.Noun.One, Many: t.Noun.Many}, Used: t.Used,
			Limit: weeklyOf(t.Limit), Default: weeklyOf(t.Default),
		}
		if t.Override != nil {
			out.Types[i].Override = api.Some(weekly{Weekly: weeklyOf(*t.Override)})
		}
	}
	return &memberRequestsOutput{Body: out}, nil
}

// weeklyOf is l's count, nil for No limit.
func weeklyOf(l requests.Limit) *int {
	if n, ok := l.Weekly(); ok {
		return &n
	}
	return nil
}
