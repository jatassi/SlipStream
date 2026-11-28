package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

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

func (s *Requests) MemberOf(context.Context, identity.Admin, identity.AccountID) (MemberUse, error) {
	return MemberUse{}, errNotBuilt
}

func (s *Requests) SetMember(context.Context, identity.Admin, identity.AccountID, Member) (MemberUse, error) {
	return MemberUse{}, errNotBuilt
}
