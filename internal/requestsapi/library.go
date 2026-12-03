package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
)

func listMemberLibrary(Owner) func(context.Context, identity.Account, *libraryInput) (*libraryPageOutput, error) {
	return func(context.Context, identity.Account, *libraryInput) (*libraryPageOutput, error) {
		return &libraryPageOutput{Body: libraryPage{Rows: []libraryRow{}}}, nil
	}
}
