package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

// AccountUse is one Account's auto-approved Requests this week.
type AccountUse struct {
	Account identity.AccountID
	Total   int
	Types   []TypeCount
}

type TypeCount struct {
	Type works.TypeID
	Used int
}

func (s *Requests) Usage(context.Context, identity.Admin) ([]AccountUse, error) {
	return nil, errNotBuilt
}
